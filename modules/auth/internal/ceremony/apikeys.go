package ceremony

// API-key and client-secret ceremonies carried over from the
// reference auth module (modules/auth/internal/usecase):
// issuance with prefix + HMAC lookup hash, validation with legacy
// hash fallback, tenant-scoped revocation, and client-secret
// rotation with an overlap (retiring) window.
//
// Compat (cutover must neither lock users out nor widen access):
//   - key_hash: HMAC-SHA256(TokenSecret, raw) hex, with a legacy
//     plain-SHA-256 fallback at validation (rows minted before the
//     HMAC construction keep working).
//   - TTL: ExpiresAt nil means no expiry; otherwise the key must be
//     unexpired at validation. Status must be active, revoked_at nil.
//   - Grants are exact-only (wave-1 policy expectation): any
//     permission containing "*" is rejected at issuance, so stored
//     grants can never widen through a wildcard.
//   - Client secrets use the $argon2id-secret$ profile and validate
//     against active + retiring rows, unexpired and unrevoked.
//     Rotation overlap defaults to 24h, capped at 7d.
//   - Tenant discipline: issue/revoke/rotate take the token-context
//     tenant explicitly; raw keys are bearer values shown once.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	apikeydef "github.com/irovee/irovee/modules/auth/domain/apikey"
	clientsecretdef "github.com/irovee/irovee/modules/auth/domain/clientsecret"
	"github.com/irovee/irovee/modules/auth/store"
)

var (
	// ErrAPIKeyRevoked denies a revoked API key.
	ErrAPIKeyRevoked = errors.New("ceremony: api key revoked")
	// ErrAPIKeyExpired denies an expired API key.
	ErrAPIKeyExpired = errors.New("ceremony: api key expired")
	// ErrAPIKeyInactive denies a non-active API key.
	ErrAPIKeyInactive = errors.New("ceremony: api key inactive")
)

const (
	apiKeyStatusActive  = "active"
	apiKeyStatusRevoked = "revoked"

	secretStatusActive   = "active"
	secretStatusRetiring = "retiring"
	secretStatusRevoked  = "revoked"

	defaultSecretOverlap = 24 * time.Hour
	maxSecretOverlap     = 7 * 24 * time.Hour
)

// APIKeyParams carries issuance scope. TenantID is the token-context
// tenant; ExpiresAt nil means no expiry.
type APIKeyParams struct {
	TenantID           string
	Name               string
	OwnerType          string
	OwnerID            string
	AllowedScopes      []string
	AllowedPermissions []string
	AllowedAudiences   []string
	ExpiresAt          *time.Time
}

// IssueAPIKey mints a bearer API key: raw value returned once, only
// prefix + HMAC lookup hash persist. The raw key carries a
// pk_live_/pk_test_ prefix (test prefix unless Config.Env is a live
// value) so operators can tell environments apart at a glance.
func IssueAPIKey(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params APIKeyParams, now time.Time) (raw string, rec *apikeydef.ApiKey, err error) {
	if cfg.TokenSecret == "" {
		return "", nil, ErrMisconfigured
	}
	if strings.TrimSpace(params.TenantID) == "" {
		return "", nil, errors.New("ceremony: tenant is required (from token context)")
	}
	if strings.TrimSpace(params.Name) == "" {
		return "", nil, errors.New("ceremony: api key name is required")
	}
	for _, grant := range params.AllowedPermissions {
		if strings.Contains(grant, "*") {
			return "", nil, errors.New("ceremony: wildcard permission grants are forbidden (exact-only)")
		}
	}
	secret, err := randomBase64URL(32)
	if err != nil {
		return "", nil, err
	}
	prefix := "pk_test_"
	if isLiveEnv(cfg.Env) {
		prefix = "pk_live_"
	}
	raw = prefix + secret
	keyPrefix := raw
	if len(raw) > len(prefix)+8 {
		keyPrefix = raw[:len(prefix)+8]
	}
	scopes := dedupeStrings(params.AllowedScopes)
	record := &apikeydef.ApiKey{
		TenantID: params.TenantID, OwnerType: normalizeOwnerType(params.OwnerType),
		OwnerID:   orDefault(strings.TrimSpace(params.OwnerID), "self"),
		KeyPrefix: keyPrefix, KeyHash: apiKeyLookupHash(cfg.TokenSecret, raw),
		Name: strings.TrimSpace(params.Name), Status: apiKeyStatusActive,
		Scope: strings.Join(scopes, " "), AllowedScopes: strings.Join(scopes, " "),
		AllowedPermissionsJson: mustJSONString(dedupeStrings(params.AllowedPermissions)),
		AllowedAudiencesJson:   mustJSONString(dedupeStrings(params.AllowedAudiences)),
		ExpiresAt:              params.ExpiresAt, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateApiKeys(ctx, tx, record); err != nil {
		return "", nil, err
	}
	stored, err := st.LookupAPIKeyByHash(ctx, tx, record.KeyHash)
	if err != nil {
		return "", nil, err
	}
	if stored == nil {
		return "", nil, ErrTokenUnknown
	}
	return raw, stored, nil
}

// ValidateAPIKey checks a presented raw key: unknown hashes,
// non-active status, revocation, and expiry all fail closed. On
// success the last-used stamp is refreshed (best effort). The legacy
// plain-SHA-256 hash is tried after the HMAC construction so
// pre-HMAC rows keep validating through cutover.
func ValidateAPIKey(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, raw, ipHash string, now time.Time) (*apikeydef.ApiKey, error) {
	if cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	if strings.TrimSpace(raw) == "" {
		return nil, ErrTokenUnknown
	}
	hashes := []string{apiKeyLookupHash(cfg.TokenSecret, raw)}
	if legacy := legacyAPIKeyHash(raw); legacy != hashes[0] {
		hashes = append(hashes, legacy)
	}
	var rec *apikeydef.ApiKey
	for _, hash := range hashes {
		found, err := st.LookupAPIKeyByHash(ctx, tx, hash)
		if err != nil {
			return nil, err
		}
		if found != nil {
			rec = found
			break
		}
	}
	if rec == nil {
		return nil, ErrTokenUnknown
	}
	if rec.Status != apiKeyStatusActive {
		return nil, ErrAPIKeyInactive
	}
	if rec.RevokedAt != nil {
		return nil, ErrAPIKeyRevoked
	}
	if rec.ExpiresAt != nil && !rec.ExpiresAt.After(now) {
		return nil, ErrAPIKeyExpired
	}
	_ = st.MarkAPIKeyUsed(ctx, tx, rec.ID, ipHash, now)
	rec.LastUsedAt = &now
	return rec, nil
}

// RevokeAPIKey revokes an API key inside its tenant. Tenant comes
// from token context; cross-tenant ids report unknown.
func RevokeAPIKey(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, id, actorID, reason string, now time.Time) error {
	if strings.TrimSpace(tenantID) == "" {
		return errors.New("ceremony: tenant is required (from token context)")
	}
	if strings.TrimSpace(id) == "" {
		return errors.New("ceremony: api key id is required")
	}
	if err := st.RevokeAPIKey(ctx, tx, tenantID, id, actorID, strings.TrimSpace(reason), now); err != nil {
		if err == pgx.ErrNoRows {
			return ErrTokenUnknown
		}
		return err
	}
	return nil
}

// IssueClientSecret mints a bearer client secret (cs_test_/cs_live_)
// storing only prefix + Argon2 verifier. Raw value is shown once.
func IssueClientSecret(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, applicationID, clientID string, now time.Time) (string, *clientsecretdef.ClientSecret, error) {
	if strings.TrimSpace(applicationID) == "" || strings.TrimSpace(clientID) == "" {
		return "", nil, errors.New("ceremony: application_id and client_id are required")
	}
	secret, err := randomBase64URL(32)
	if err != nil {
		return "", nil, err
	}
	prefix := "cs_test_"
	if isLiveEnv(cfg.Env) {
		prefix = "cs_live_"
	}
	raw := prefix + secret
	keyPrefix := raw
	if len(raw) > len(prefix)+8 {
		keyPrefix = raw[:len(prefix)+8]
	}
	hash, err := HashSecret(raw)
	if err != nil {
		return "", nil, err
	}
	record := &clientsecretdef.ClientSecret{
		ApplicationID: applicationID, ClientID: clientID,
		SecretPrefix: keyPrefix, SecretHash: hash,
		Status: secretStatusActive, ActivatedAt: now,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateClientSecrets(ctx, tx, record); err != nil {
		return "", nil, err
	}
	stored, err := st.LookupClientSecretByHash(ctx, tx, hash)
	if err != nil {
		return "", nil, err
	}
	if stored == nil {
		return "", nil, ErrTokenUnknown
	}
	return raw, stored, nil
}

// RotateClientSecret retires the active secrets (overlap window) or
// revokes them immediately, then issues a successor. Overlap <= 0
// selects the 24h default; above 7d is rejected.
func RotateClientSecret(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, applicationID, clientID, actorID string, overlap time.Duration, revokePreviousNow bool, now time.Time) (string, *clientsecretdef.ClientSecret, error) {
	if strings.TrimSpace(applicationID) == "" || strings.TrimSpace(clientID) == "" {
		return "", nil, errors.New("ceremony: application_id and client_id are required")
	}
	if overlap <= 0 {
		overlap = defaultSecretOverlap
	}
	if overlap > maxSecretOverlap {
		return "", nil, errors.New("ceremony: overlap must be <= 168h")
	}
	if revokePreviousNow {
		if err := st.RevokeClientSecrets(ctx, tx, applicationID, clientID, actorID,
			[]string{secretStatusActive, secretStatusRetiring}, now); err != nil {
			return "", nil, err
		}
	} else {
		if err := st.RetireActiveClientSecrets(ctx, tx, applicationID, clientID, now.Add(overlap), now); err != nil {
			return "", nil, err
		}
	}
	return IssueClientSecret(ctx, st, tx, cfg, applicationID, clientID, now)
}

// ValidateClientSecret checks a presented secret against the active
// and retiring verifiers. Retiring rows past their overlap window
// still validate here (carried behavior) until a rotation sweeper
// revokes them.
func ValidateClientSecret(ctx context.Context, st *store.Store, tx pgx.Tx, applicationID, clientID, secret string, now time.Time) error {
	if strings.TrimSpace(secret) == "" {
		return ErrTokenUnknown
	}
	candidates, err := st.LookupClientSecretsForValidation(ctx, tx, applicationID, clientID, now)
	if err != nil {
		return err
	}
	if len(candidates) == 0 {
		return ErrTokenUnknown
	}
	for _, candidate := range candidates {
		if VerifySecret(candidate.SecretHash, secret) {
			return nil
		}
	}
	return ErrTokenMismatch
}

// apiKeyLookupHash is the current lookup construction:
// HMAC-SHA256(TokenSecret, raw), lowercase hex.
func apiKeyLookupHash(secret, raw string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil))
}

// legacyAPIKeyHash is the pre-HMAC construction (plain SHA-256 hex)
// kept as a validation fallback so cutover never locks out keys
// minted before the HMAC construction.
func legacyAPIKeyHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func randomBase64URL(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func isLiveEnv(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "live", "prod", "production":
		return true
	default:
		return false
	}
}

func normalizeOwnerType(value string) string {
	switch strings.TrimSpace(value) {
	case "service_client", "client":
		return strings.TrimSpace(value)
	default:
		return "user"
	}
}

func dedupeStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func mustJSONString(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	body, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(body)
}
