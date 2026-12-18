package ceremony

// Wave-3a OAuth2/OIDC shared primitives: OAuth error codes, PKCE
// (S256 only, matching the carried reference and the authorization
// code schema), exact redirect/origin/scope matching with no wildcard
// widening, client authentication against the wave-2 $argon2id-secret$
// verifier profile, and legacy-compatible SHA-256 token/code hashes.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	clientdef "github.com/irovee/irovee/modules/auth/domain/client"
	"github.com/irovee/irovee/modules/auth/store"
)

// OAuthError is the explicit OAuth error returned by wave-3a ceremonies.
type OAuthError struct {
	Code        string
	Description string
	Cause       error
}

func (e *OAuthError) Error() string {
	if e.Description == "" {
		return "oauth: " + e.Code
	}
	return "oauth: " + e.Code + ": " + e.Description
}

// Unwrap exposes an underlying sentinel (e.g. ErrReuseDetected) for
// transaction commit decisions without leaking it on the wire.
func (e *OAuthError) Unwrap() error { return e.Cause }

// NewOAuthError builds an OAuth error with a stable code.
func NewOAuthError(code, description string) *OAuthError {
	return &OAuthError{Code: code, Description: description}
}

func oauthErrCause(code, description string, cause error) error {
	return &OAuthError{Code: code, Description: description, Cause: cause}
}

func oauthErr(code, description string) error { return NewOAuthError(code, description) }

// OAuthErrorCode extracts the OAuth error code from err, if any.
func OAuthErrorCode(err error) string {
	var oe *OAuthError
	if errors.As(err, &oe) {
		return oe.Code
	}
	return ""
}

// IsOAuthError reports whether err is an OAuth error with the code.
func IsOAuthError(err error, code string) bool {
	return err != nil && OAuthErrorCode(err) == code
}

// OAuthHTTPStatus maps an OAuth error code to the carried HTTP status
// mapping: invalid_client/invalid_token -> 401, server errors -> 500,
// all other protocol errors -> 400.
func OAuthHTTPStatus(code string) int {
	switch code {
	case "invalid_client", "invalid_token":
		return 401
	case "server_error", "temporarily_unavailable":
		return 500
	default:
		return 400
	}
}

// HashOAuthToken is the carried legacy code/token lookup hash:
// SHA-256 hex lowercase. Authorization codes and device codes use this
// construction verbatim so existing rows remain consumable.
func HashOAuthToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// AppendAuthCodeRedirect appends code + optional state to a redirect URI.
func AppendAuthCodeRedirect(redirectURI, code, state string) (string, error) {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return "", err
	}
	q := parsed.Query()
	q.Set("code", code)
	if state != "" {
		q.Set("state", state)
	}
	parsed.RawQuery = q.Encode()
	return parsed.String(), nil
}

// AppendOAuthErrorRedirect appends error parameters to a redirect URI.
func AppendOAuthErrorRedirect(redirectURI, code, description, state string) string {
	parsed, err := url.Parse(redirectURI)
	if err != nil {
		return ""
	}
	q := parsed.Query()
	q.Set("error", code)
	if description != "" {
		q.Set("error_description", description)
	}
	if state != "" {
		q.Set("state", state)
	}
	parsed.RawQuery = q.Encode()
	return parsed.String()
}

// RedirectAllowed enforces exact-match allowlist semantics over a
// comma-separated redirect URI list: no prefix, no wildcard, no
// substring matching. An empty requested URI never matches.
func RedirectAllowed(redirects string, uri string) bool {
	if uri == "" || strings.Contains(uri, "*") {
		return false
	}
	for _, item := range strings.Split(redirects, ",") {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || strings.Contains(trimmed, "*") {
			continue
		}
		if trimmed == uri {
			return true
		}
	}
	return false
}

// RedirectAllowedExact additionally considers stored client redirect
// URI rows. Every entry is matched exactly; wildcard entries are
// ignored (never widened).
func RedirectAllowedExact(redirects string, extra []string, uri string) bool {
	if uri == "" || strings.Contains(uri, "*") {
		return false
	}
	if RedirectAllowed(redirects, uri) {
		return true
	}
	for _, item := range extra {
		trimmed := strings.TrimSpace(item)
		if trimmed == "" || strings.Contains(trimmed, "*") {
			continue
		}
		if trimmed == uri {
			return true
		}
	}
	return false
}

// WebOriginAllowed enforces exact-match web origin allowlisting. A
// wildcard ("*" or pattern) never widens access.
func WebOriginAllowed(origins []string, origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" || origin == "*" || strings.Contains(origin, "*") {
		return false
	}
	for _, candidate := range origins {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" || candidate == "*" || strings.Contains(candidate, "*") {
			continue
		}
		if candidate == origin {
			return true
		}
	}
	return false
}

// VerifyPKCE validates a code verifier against an authorization code
// challenge. Only S256 is accepted; plain is rejected (matching the
// carried reference and authorization_codes schema CHECK constraint).
func VerifyPKCE(challenge, method, verifier string) error {
	if strings.TrimSpace(verifier) == "" {
		return oauthErr("invalid_grant", "code_verifier is required")
	}
	if normalizeCodeChallengeMethod(method) != "S256" {
		return oauthErr("invalid_request", "unsupported code_challenge_method")
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	if subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) != 1 {
		return oauthErr("invalid_grant", "invalid code_verifier")
	}
	return nil
}

// ValidateCodeChallengeMethod enforces the carried S256-only rule.
func ValidateCodeChallengeMethod(method string) error {
	if normalizeCodeChallengeMethod(method) != "S256" {
		return oauthErr("invalid_request", "unsupported code_challenge_method")
	}
	return nil
}

func normalizeCodeChallengeMethod(method string) string {
	return strings.ToUpper(strings.TrimSpace(method))
}

// ValidateScopesAllowed requires every requested scope token to be an
// exact member of the allowed set. Wildcard tokens are rejected.
func ValidateScopesAllowed(requested, allowed string) error {
	if strings.TrimSpace(requested) == "" {
		return nil
	}
	allowedSet := map[string]bool{}
	for _, item := range strings.Fields(allowed) {
		allowedSet[item] = true
	}
	for _, item := range strings.Fields(requested) {
		if strings.Contains(item, "*") {
			return oauthErr("invalid_scope", "wildcard scope is not allowed")
		}
		if !allowedSet[item] {
			return oauthErr("invalid_scope", "scope is not allowed")
		}
	}
	return nil
}

func normalizedUniqueValues(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out
}

func includesScope(scopes string, needle string) bool {
	for _, item := range strings.Fields(scopes) {
		if item == needle {
			return true
		}
	}
	return false
}

// LookupOAuthClient resolves a client by id. An empty id is an
// invalid_request; a missing row fails closed as invalid_client.
var oauthClientUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func LookupOAuthClient(ctx context.Context, st *store.Store, q store.Querier, clientID string) (*clientdef.Client, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil, oauthErr("invalid_request", "client_id is required")
	}
	if !oauthClientUUIDPattern.MatchString(clientID) {
		return nil, oauthErr("invalid_client", "invalid client")
	}
	rec, err := st.LookupOAuthClientByID(ctx, q, clientID)
	if err != nil {
		return nil, oauthErr("server_error", "client lookup failed")
	}
	if rec == nil {
		return nil, oauthErr("invalid_client", "invalid client")
	}
	return rec, nil
}

func ensureClientUsable(c *clientdef.Client) error {
	if c == nil {
		return oauthErr("invalid_client", "invalid client")
	}
	if c.Disabled || (c.Status != "" && !strings.EqualFold(c.Status, "active")) {
		return oauthErr("unauthorized_client", "client disabled")
	}
	return nil
}

// AuthenticateOAuthClient authenticates a client using the wave-2
// verifier profile. Active/retiring unexpired client_secrets rows are
// checked first; when no rows exist the legacy clients.secret_hash is
// checked. Any row present but non-matching fails closed.
func AuthenticateOAuthClient(ctx context.Context, st *store.Store, q store.Querier, c *clientdef.Client, secret string, now time.Time) error {
	if err := ensureClientUsable(c); err != nil {
		return err
	}
	if !c.Confidential {
		return nil
	}
	secret = strings.TrimSpace(secret)
	if secret == "" {
		return oauthErr("invalid_client", "client_secret is required")
	}
	candidates, err := st.LookupClientSecretsForValidation(ctx, q, c.ApplicationID, c.ID, now)
	if err != nil {
		return oauthErr("server_error", "client secret lookup failed")
	}
	if len(candidates) > 0 {
		for _, candidate := range candidates {
			if VerifySecret(candidate.SecretHash, secret) {
				return nil
			}
		}
		return oauthErr("invalid_client", "invalid client secret")
	}
	if c.SecretHash != "" && VerifySecret(c.SecretHash, secret) {
		return nil
	}
	return oauthErr("invalid_client", "invalid client secret")
}

// ParseOAuthBasicAuth parses an Authorization: Basic header carrying
// client_id:client_secret (RFC 6749 form-urlencoded values).
func ParseOAuthBasicAuth(header string) (clientID, clientSecret string, present bool, err error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", "", false, nil
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Basic") {
		return "", "", false, oauthErr("invalid_client", "unsupported client authentication")
	}
	decoded, decodeErr := base64.StdEncoding.DecodeString(strings.TrimSpace(parts[1]))
	if decodeErr != nil {
		return "", "", true, oauthErr("invalid_client", "invalid basic authorization")
	}
	rawID, rawSecret, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return "", "", true, oauthErr("invalid_client", "invalid basic authorization")
	}
	clientID, err = url.QueryUnescape(rawID)
	if err != nil {
		return "", "", true, oauthErr("invalid_client", "invalid basic authorization")
	}
	clientSecret, err = url.QueryUnescape(rawSecret)
	if err != nil {
		return "", "", true, oauthErr("invalid_client", "invalid basic authorization")
	}
	if strings.TrimSpace(clientID) == "" {
		return "", "", true, oauthErr("invalid_client", "invalid basic authorization")
	}
	return clientID, clientSecret, true, nil
}

// ResolveClientAllowedScopes returns explicit client_scopes names when
// present, else the client default_scopes field. Exact values only.
func ResolveClientAllowedScopes(ctx context.Context, st *store.Store, q store.Querier, c *clientdef.Client) ([]string, error) {
	if c == nil {
		return nil, oauthErr("server_error", "client is required")
	}
	allowed := strings.Fields(c.DefaultScopes)
	if strings.TrimSpace(c.ApplicationID) != "" && strings.TrimSpace(c.ID) != "" {
		explicit, err := st.ListClientAllowedScopes(ctx, q, c.ApplicationID, c.ID)
		if err != nil {
			return nil, oauthErr("server_error", "client scope lookup failed")
		}
		if len(explicit) > 0 {
			allowed = explicit
		}
	}
	allowed = normalizedUniqueValues(allowed)
	for _, value := range allowed {
		if strings.Contains(value, "*") {
			return nil, oauthErr("invalid_scope", "wildcard scope is not allowed")
		}
	}
	return allowed, nil
}

// ClientScopeForRequest narrows the requested scope to the client's
// currently allowed scopes. Empty request defaults to the allowed set;
// any out-of-set token fails closed invalid_scope.
func ClientScopeForRequest(ctx context.Context, st *store.Store, q store.Querier, c *clientdef.Client, requested string) (string, error) {
	allowedValues, err := ResolveClientAllowedScopes(ctx, st, q, c)
	if err != nil {
		return "", err
	}
	requested = strings.TrimSpace(requested)
	allowed := strings.Join(allowedValues, " ")
	if requested == "" {
		requested = allowed
	}
	if err := ValidateScopesAllowed(requested, allowed); err != nil {
		return "", err
	}
	return strings.Join(normalizedUniqueValues(strings.Fields(requested)), " "), nil
}

// ResolveGrantedClientScope intersects client-allowed and
// resource-server-grant-allowed scopes (exact match, no wildcards).
func ResolveGrantedClientScope(clientAllowed, grantAllowed []string, requested string) (string, error) {
	clientSet := make(map[string]struct{}, len(clientAllowed))
	for _, value := range normalizedUniqueValues(clientAllowed) {
		if strings.Contains(value, "*") {
			return "", oauthErr("invalid_scope", "wildcard scope is not allowed")
		}
		clientSet[value] = struct{}{}
	}
	grantSet := make(map[string]struct{}, len(grantAllowed))
	for _, value := range normalizedUniqueValues(grantAllowed) {
		if strings.Contains(value, "*") {
			return "", oauthErr("invalid_scope", "wildcard scope is not allowed")
		}
		grantSet[value] = struct{}{}
	}
	requestedValues := strings.Fields(strings.TrimSpace(requested))
	if len(requestedValues) == 0 {
		for _, value := range normalizedUniqueValues(clientAllowed) {
			if _, ok := grantSet[value]; ok {
				requestedValues = append(requestedValues, value)
			}
		}
	}
	for _, value := range requestedValues {
		if _, ok := clientSet[value]; !ok {
			return "", oauthErr("invalid_scope", "scope is not allowed for client")
		}
		if _, ok := grantSet[value]; !ok {
			return "", oauthErr("invalid_scope", "scope is not granted for audience")
		}
	}
	return strings.Join(normalizedUniqueValues(requestedValues), " "), nil
}

// NormalizeAudienceSet splits/trims/dedupes/sorts a comma-delimited
// audience value and rejects wildcards.
func NormalizeAudienceSet(raw string) ([]string, error) {
	seen := map[string]struct{}{}
	out := make([]string, 0)
	for _, candidate := range strings.Split(raw, ",") {
		audience := strings.TrimSpace(candidate)
		if audience == "" {
			continue
		}
		if audience == "*" || strings.Contains(audience, "*") {
			return nil, oauthErr("invalid_request", "audience is not allowed")
		}
		if _, ok := seen[audience]; ok {
			continue
		}
		seen[audience] = struct{}{}
		out = append(out, audience)
	}
	sort.Strings(out)
	return out, nil
}

// ResolveAudience resolves the requested (or client default) audience
// against client_settings allowed_audiences/default_audience exactly.
func ResolveAudience(ctx context.Context, st *store.Store, q store.Querier, c *clientdef.Client, requested string, required bool) (string, error) {
	if c == nil {
		return "", oauthErr("server_error", "client is required")
	}
	settingsJSON, err := st.LookupOAuthClientSettingsJSON(ctx, q, c.ID)
	if err != nil {
		return "", oauthErr("server_error", "client settings lookup failed")
	}
	var policy struct {
		Allowed []string `json:"allowed_audiences"`
		Default string   `json:"default_audience"`
	}
	if strings.TrimSpace(settingsJSON) != "" {
		if err := json.Unmarshal([]byte(settingsJSON), &policy); err != nil {
			return "", oauthErr("server_error", "client settings invalid")
		}
	}
	allowed := map[string]bool{}
	if d := strings.TrimSpace(policy.Default); d != "" && d != "*" && !strings.Contains(d, "*") {
		allowed[d] = true
	}
	for _, a := range policy.Allowed {
		a = strings.TrimSpace(a)
		if a != "" && a != "*" && !strings.Contains(a, "*") {
			allowed[a] = true
		}
	}
	audiences, err := NormalizeAudienceSet(requested)
	if err != nil {
		return "", err
	}
	if len(audiences) == 0 && strings.TrimSpace(policy.Default) != "" {
		audiences = []string{strings.TrimSpace(policy.Default)}
	}
	if len(audiences) == 0 {
		if required {
			return "", oauthErr("invalid_request", "audience is required")
		}
		return "", nil
	}
	for _, audience := range audiences {
		if !allowed[audience] {
			return "", oauthErr("invalid_request", "audience is not allowed")
		}
	}
	return strings.Join(audiences, ","), nil
}

// ParseDeviceUserCodeHash hashes a user-entered device code the carried
// way: uppercase, trimmed, SHA-256 hex.
func ParseDeviceUserCodeHash(userCode string) string {
	return HashOAuthToken(strings.ToUpper(strings.TrimSpace(userCode)))
}

func randomHexToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("ceremony: random token: %w", err)
	}
	return hex.EncodeToString(buf), nil
}

func randomUserCode() (string, error) {
	buf := make([]byte, 6)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	out := make([]byte, len(buf))
	for i, b := range buf {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}

// ClientHasGrantType reports whether the client is configured for a
// grant type, checking both the legacy CSV column and client_grant_types.
// Empty configuration fails closed.
func ClientHasGrantType(ctx context.Context, st *store.Store, q store.Querier, c *clientdef.Client, grantType string) (bool, error) {
	if c == nil {
		return false, oauthErr("invalid_client", "invalid client")
	}
	if includesScope(c.GrantTypes, grantType) {
		return true, nil
	}
	explicit, err := st.ListOAuthClientGrantTypes(ctx, q, c.ID)
	if err != nil {
		return false, oauthErr("server_error", "client grant type lookup failed")
	}
	for _, value := range explicit {
		if value == grantType {
			return true, nil
		}
	}
	return false, nil
}

// GuardOAuthTx returns the pgx.Tx passed in (kept explicit so ceremony
// callers always propagate their transaction).
func GuardOAuthTx(tx pgx.Tx) error {
	if tx == nil {
		return errors.New("ceremony: transaction is required")
	}
	return nil
}
