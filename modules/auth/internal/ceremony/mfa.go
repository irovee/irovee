package ceremony

// Wave-3b MFA/TOTP ceremonies: enrollment with sealed secrets and
// otpauth provisioning URI, challenge creation and verification with
// ±1 step skew and last_used_step replay prevention, one-time recovery
// codes, tenant MFA policies, and authenticator lifecycle operations.
//
// Tenant authority always comes from the caller (token context), and
// every operation verifies a live tenant membership + active account
// through store joins. Failures respect the wave-2 account lockout
// (accounts.locked_until and auth.login_attempts.locked_until).

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	mfaProviderTOTP            = "authy_compatible_totp"
	mfaProviderLegacyAuthy     = "legacy_authy_api"
	mfaProviderInternalTOTP    = "internal_totp"
	mfaFactorPending           = "pending"
	mfaFactorActive            = "active"
	mfaFactorRevoked           = "revoked"
	mfaFactorRetired           = "retired"
	mfaChallengePending        = "pending"
	mfaChallengeConsumed       = "consumed"
	mfaChallengeFailed         = "failed"
	mfaChallengeExpired        = "expired"
	mfaChallengeRevoked        = "revoked"
	mfaLevelTOTP               = "totp"
	mfaLevelRecoveryCode       = "recovery_code"
	mfaPeriodSeconds           = 30
	mfaDigits                  = 6
	mfaSkewSteps               = 1
	mfaChallengeTTL            = 5 * time.Minute
	mfaStepUpTTL               = 15 * time.Minute
	mfaMaxVerificationAttempts = 5
	mfaRecoveryActive          = "active"
	mfaRecoveryRevoked         = "revoked"
	mfaRecoveryUsed            = "retired"
	mfaRecoveryCodeCount       = 10
)

var (
	ErrMFAInvalidCode       = errors.New("ceremony: invalid mfa code")
	ErrMFAReplay            = errors.New("ceremony: mfa code replay detected")
	ErrMFAChallengeInvalid  = errors.New("ceremony: mfa challenge invalid")
	ErrMFAChallengeExpired  = errors.New("ceremony: mfa challenge expired")
	ErrMFAFactorExists      = errors.New("ceremony: active mfa factor already exists")
	ErrMFAFactorNotFound    = errors.New("ceremony: mfa factor not found")
	ErrMFAPolicyInvalid     = errors.New("ceremony: invalid mfa policy")
	ErrMFAUnsupportedFactor = errors.New("ceremony: unsupported mfa factor")
	ErrMFAStepUpRequired    = errors.New("ceremony: fresh mfa step-up required")
)

// mfaTOTPPayload is sealed into authenticators.encrypted_material for
// TOTP factors. Legacy rows carried the bare base32 secret; mfaOpenTOTP
// accepts that shape for cutover compatibility.
type mfaTOTPPayload struct {
	Secret       string `json:"secret"`
	LastUsedStep int64  `json:"last_used_step,omitempty"`
	DisplayName  string `json:"display_name,omitempty"`
}

// MFAEnrollParams carries token-context identity and enrollment input.
type MFAEnrollParams struct {
	TenantID    string
	AccountID   string
	Email       string
	DisplayName string
}

// MFAEnrollResult is returned once at enrollment (secret shown once).
type MFAEnrollResult struct {
	FactorID    string `json:"factor_id"`
	ChallengeID string `json:"challenge_id"`
	Provider    string `json:"provider"`
	Status      string `json:"status"`
	Secret      string `json:"secret,omitempty"`
	OTPAuthURI  string `json:"otpauth_uri"`
	Issuer      string `json:"issuer"`
	AccountName string `json:"account_name"`
	Period      int    `json:"period"`
	Digits      int    `json:"digits"`
	Algorithm   string `json:"algorithm"`
}

// MFAChallengeResult is returned when an MFA challenge is created.
type MFAChallengeResult struct {
	ChallengeID string    `json:"challenge_id"`
	FactorID    string    `json:"factor_id"`
	Provider    string    `json:"provider"`
	Purpose     string    `json:"purpose"`
	Status      string    `json:"status"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// MFAVerifyParams carries the verification request plus optional
// request context used to record login attempts / lockout.
type MFAVerifyParams struct {
	TenantID    string
	AccountID   string
	ChallengeID string
	FactorID    string
	Code        string
	EmailHash   string
	IPAddress   string
}

// MFAVerifyResult is returned after a successful verification.
type MFAVerifyResult struct {
	Status          string     `json:"status"`
	MFALevel        string     `json:"mfa_level"`
	MFAVerifiedAt   time.Time  `json:"mfa_verified_at"`
	StepUpExpiresAt *time.Time `json:"step_up_expires_at,omitempty"`
}

// MFAFactorSummary is the safe projection of an authenticator row (never
// carries secrets, hashes, or encrypted material).
type MFAFactorSummary struct {
	ID         string     `json:"id"`
	TenantID   string     `json:"tenant_id"`
	AccountID  string     `json:"account_id"`
	UserID     string     `json:"user_id"`
	Type       string     `json:"type"`
	Provider   string     `json:"provider"`
	FactorRef  string     `json:"factor_ref"`
	Nickname   string     `json:"nickname,omitempty"`
	Status     string     `json:"status"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// mfaRandomTOTPSecret mints a 160-bit RFC 6238 secret (base32, no pad).
func mfaRandomTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("ceremony: generate totp secret: %w", err)
	}
	return strings.TrimRight(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), "="), nil
}

// MFATOTPCode computes the RFC 6238/4226 HMAC-SHA1 6-digit code for the
// 30-second step containing at. Exported for verifiers/tests.
func MFATOTPCode(secret string, at time.Time) string {
	if at.Unix() < 0 {
		return ""
	}
	return mfaTOTPCodeForStep(secret, at.Unix()/mfaPeriodSeconds)
}

func mfaTOTPCodeForStep(secret string, step int64) string {
	secret = strings.ToUpper(strings.TrimSpace(secret))
	if secret == "" || step < 0 {
		return ""
	}
	secretBytes, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return ""
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(step))
	mac := hmac.New(sha1.New, secretBytes)
	_, _ = mac.Write(buf[:])
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	if int(offset)+3 >= len(sum) {
		return ""
	}
	bin := (uint32(sum[offset])&0x7f)<<24 | uint32(sum[offset+1])<<16 | uint32(sum[offset+2])<<8 | uint32(sum[offset+3])
	return fmt.Sprintf("%06d", bin%1000000)
}

// MFAVerifyTOTP accepts a code within ±1 step (90s window total). It is
// stateless (no replay tracking); ceremonies use mfaVerifyTOTPStep which
// also enforces last_used_step monotonicity.
func MFAVerifyTOTP(secret, code string, at time.Time) bool {
	_, ok := mfaVerifyTOTPStep(secret, code, at)
	return ok
}

func mfaVerifyTOTPStep(secret, code string, at time.Time) (int64, bool) {
	if at.Unix() < 0 {
		return 0, false
	}
	base := at.Unix() / mfaPeriodSeconds
	for skew := -mfaSkewSteps; skew <= mfaSkewSteps; skew++ {
		step := base + int64(skew)
		if step < 0 {
			continue
		}
		candidate := mfaTOTPCodeForStep(secret, step)
		if candidate != "" && hmac.Equal([]byte(candidate), []byte(code)) {
			return step, true
		}
	}
	return 0, false
}

// mfaOTPAuthURI renders the standard otpauth://totp provisioning URI.
func mfaOTPAuthURI(issuer, account, secret string) string {
	label := url.PathEscape(issuer + ":" + account)
	q := url.Values{}
	q.Set("secret", secret)
	q.Set("issuer", issuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", strconv.Itoa(mfaDigits))
	q.Set("period", strconv.Itoa(mfaPeriodSeconds))
	return "otpauth://totp/" + label + "?" + q.Encode()
}

func mfaFactorRef(displayName, factorID string) string {
	value := strings.TrimSpace(displayName)
	if value == "" {
		value = "totp"
	}
	return "totp_" + mfaHashHex(value + ":" + factorID)[:16]
}

func mfaOpenTOTP(encrypted, secret string) (mfaTOTPPayload, error) {
	plain, err := mfaOpenValue(encrypted, secret)
	if err != nil {
		return mfaTOTPPayload{}, err
	}
	var payload mfaTOTPPayload
	if err := json.Unmarshal([]byte(plain), &payload); err == nil && payload.Secret != "" {
		return payload, nil
	}
	// Legacy compatibility: bare base32 secret material.
	if strings.TrimSpace(plain) != "" {
		return mfaTOTPPayload{Secret: strings.TrimSpace(plain)}, nil
	}
	return mfaTOTPPayload{}, errors.New("ceremony: empty mfa secret material")
}

func mfaSealTOTP(payload mfaTOTPPayload, secret string) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	return mfaSealValue(string(raw), secret)
}

// EnrollMFATOTP creates a pending TOTP factor plus its enrollment
// challenge. Secret is returned once; only the sealed payload persists.
func EnrollMFATOTP(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MFAEnrollParams, now time.Time) (MFAEnrollResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFAEnrollResult{}, ErrMisconfigured
	}
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.AccountID = strings.TrimSpace(params.AccountID)
	if params.TenantID == "" || params.AccountID == "" {
		return MFAEnrollResult{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	authCtx, ok, err := st.ResolveMFAAuthContext(ctx, tx, params.TenantID, params.AccountID)
	if err != nil {
		return MFAEnrollResult{}, err
	}
	if !ok {
		return MFAEnrollResult{}, ErrAccountInactive
	}
	secret, err := mfaRandomTOTPSecret()
	if err != nil {
		return MFAEnrollResult{}, err
	}
	factorID, err := newV7(now)
	if err != nil {
		return MFAEnrollResult{}, err
	}
	factorRef := mfaFactorRef(params.DisplayName, factorID)
	sealed, err := mfaSealTOTP(mfaTOTPPayload{Secret: secret, DisplayName: strings.TrimSpace(params.DisplayName)}, cfg.TokenSecret)
	if err != nil {
		return MFAEnrollResult{}, err
	}
	factor := &store.MFAAuthenticator{
		ID: factorID, TenantID: params.TenantID, AccountID: params.AccountID,
		AuthenticatorType: "totp", EncryptedMaterial: sealed, KeyReference: factorRef,
		ProfileVersion: mfaProviderTOTP, RealmID: authCtx.RealmID, Status: mfaFactorPending,
		CreatedBy: params.AccountID, UpdatedBy: params.AccountID,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateMFAAuthenticator(ctx, tx, factor); err != nil {
		return MFAEnrollResult{}, err
	}
	challengeID, err := newV7(now)
	if err != nil {
		return MFAEnrollResult{}, err
	}
	nonce, err := rawToken()
	if err != nil {
		return MFAEnrollResult{}, err
	}
	challenge := &store.MFAChallenge{
		ID: challengeID, TenantID: params.TenantID, RealmID: authCtx.RealmID,
		ApplicationID: authCtx.ApplicationID, AccountID: params.AccountID,
		SubjectRef: factorID, CeremonyKind: "enrollment",
		ChallengeHash: mfaHashHex(nonce), Status: mfaChallengePending,
		ExpiresAt: now.Add(mfaChallengeTTL), CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateMFAChallenge(ctx, tx, challenge); err != nil {
		return MFAEnrollResult{}, err
	}
	issuer := "Pebblemonk Auth " + params.TenantID
	account := strings.TrimSpace(params.Email)
	if account == "" {
		account = params.AccountID
	}
	return MFAEnrollResult{
		FactorID: factorID, ChallengeID: challengeID, Provider: mfaProviderTOTP,
		Status: mfaFactorPending, Secret: secret,
		OTPAuthURI: mfaOTPAuthURI(issuer, account, secret),
		Issuer:     issuer, AccountName: account,
		Period: mfaPeriodSeconds, Digits: mfaDigits, Algorithm: "SHA1",
	}, nil
}

// EnrollMFAFirstTOTP enrolls only when no active TOTP factor exists.
func EnrollMFAFirstTOTP(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MFAEnrollParams, now time.Time) (MFAEnrollResult, error) {
	if strings.TrimSpace(params.TenantID) == "" || strings.TrimSpace(params.AccountID) == "" {
		return MFAEnrollResult{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	count, err := st.CountMFAAuthenticators(ctx, tx, params.TenantID, params.AccountID, []string{"totp"}, []string{mfaFactorActive})
	if err != nil {
		return MFAEnrollResult{}, err
	}
	if count > 0 {
		return MFAEnrollResult{}, ErrMFAFactorExists
	}
	return EnrollMFATOTP(ctx, st, tx, cfg, params, now)
}

// CreateMFAChallenge creates a login/login-purpose challenge for an
// active TOTP factor owned by the tenant member.
func CreateMFAChallenge(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, factorID, purpose string, now time.Time) (MFAChallengeResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFAChallengeResult{}, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	factorID = strings.TrimSpace(factorID)
	if tenantID == "" || accountID == "" {
		return MFAChallengeResult{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	authCtx, ok, err := st.ResolveMFAAuthContext(ctx, tx, tenantID, accountID)
	if err != nil {
		return MFAChallengeResult{}, err
	}
	if !ok {
		return MFAChallengeResult{}, ErrAccountInactive
	}
	var factor *store.MFAAuthenticator
	if factorID != "" {
		rec, found, err := st.LookupMFAAuthenticator(ctx, tx, tenantID, accountID, factorID, []string{"totp"}, []string{mfaFactorActive})
		if err != nil {
			return MFAChallengeResult{}, err
		}
		if !found {
			return MFAChallengeResult{}, ErrMFAFactorNotFound
		}
		factor = rec
	} else {
		rows, err := st.ListMFAAuthenticators(ctx, tx, tenantID, accountID, []string{"totp"}, []string{mfaFactorActive})
		if err != nil {
			return MFAChallengeResult{}, err
		}
		if len(rows) == 0 {
			return MFAChallengeResult{}, ErrMFAFactorNotFound
		}
		factor = &rows[0]
	}
	purpose = strings.TrimSpace(purpose)
	if purpose == "" {
		purpose = "login"
	}
	challengeID, err := newV7(now)
	if err != nil {
		return MFAChallengeResult{}, err
	}
	nonce, err := rawToken()
	if err != nil {
		return MFAChallengeResult{}, err
	}
	challenge := &store.MFAChallenge{
		ID: challengeID, TenantID: tenantID, RealmID: authCtx.RealmID,
		ApplicationID: authCtx.ApplicationID, AccountID: accountID,
		SubjectRef: factor.ID, CeremonyKind: purpose,
		ChallengeHash: mfaHashHex(nonce), Status: mfaChallengePending,
		ExpiresAt: now.Add(mfaChallengeTTL), CreatedAt: now, UpdatedAt: now,
	}
	if err := st.CreateMFAChallenge(ctx, tx, challenge); err != nil {
		return MFAChallengeResult{}, err
	}
	return MFAChallengeResult{
		ChallengeID: challengeID, FactorID: factor.ID, Provider: mfaProviderTOTP,
		Purpose: purpose, Status: mfaChallengePending, ExpiresAt: challenge.ExpiresAt,
	}, nil
}

// VerifyMFAChallenge verifies a challenge with a TOTP or recovery code.
// It enforces expiry, attempt budget, ±1 step skew, last_used_step
// replay prevention, one-time recovery consumption, and lockout/attempt
// accounting.
func VerifyMFAChallenge(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MFAVerifyParams, now time.Time) (MFAVerifyResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFAVerifyResult{}, ErrMisconfigured
	}
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.AccountID = strings.TrimSpace(params.AccountID)
	params.ChallengeID = strings.TrimSpace(params.ChallengeID)
	params.FactorID = strings.TrimSpace(params.FactorID)
	if params.TenantID == "" || params.AccountID == "" {
		return MFAVerifyResult{}, errors.New("ceremony: tenant and account are required (from token context)")
	}
	if params.ChallengeID == "" && params.FactorID == "" {
		return MFAVerifyResult{}, ErrMFAChallengeInvalid
	}
	if err := mfaCheckAccountUnlocked(ctx, st, tx, params.TenantID, params.AccountID, params.EmailHash, now); err != nil {
		return MFAVerifyResult{}, err
	}
	challenge, found, err := st.LoadPendingMFAChallengeForUpdate(ctx, tx, params.TenantID, params.AccountID, params.ChallengeID, params.FactorID)
	if err != nil {
		return MFAVerifyResult{}, err
	}
	if !found {
		return MFAVerifyResult{}, ErrMFAChallengeInvalid
	}
	if !challenge.ExpiresAt.After(now) {
		_ = st.ExpireMFAChallenge(ctx, tx, challenge.ID, now)
		return MFAVerifyResult{}, ErrMFAChallengeExpired
	}
	if challenge.AttemptCount >= mfaMaxVerificationAttempts {
		_ = st.FailMFAChallenge(ctx, tx, challenge.ID, now)
		return MFAVerifyResult{}, ErrTooManyAttempts
	}
	code := mfaNormalizeCode(params.Code)
	level, baseErr := mfaVerifyMFACode(ctx, st, tx, cfg, params, challenge, code, now)
	if baseErr != nil {
		_ = st.IncrementMFAChallengeAttempt(ctx, tx, challenge.ID, now)
		lockErr := mfaRecordFailure(ctx, st, tx, cfg, params.TenantID, params.AccountID, params.EmailHash, params.IPAddress, "auth.mfa.invalid_code", now)
		if lockErr != nil {
			return MFAVerifyResult{}, lockErr
		}
		return MFAVerifyResult{}, baseErr
	}
	stepUpExpiresAt := now.Add(mfaStepUpTTL)
	if err := st.VerifyMFAChallenge(ctx, tx, challenge.ID, level, now, stepUpExpiresAt); err != nil {
		return MFAVerifyResult{}, err
	}
	if err := st.ResetAccountFailures(ctx, tx, params.AccountID, now); err != nil {
		return MFAVerifyResult{}, err
	}
	if params.EmailHash != "" {
		if err := RecordLoginAttempt(ctx, st, tx, AttemptParams{
			TenantID: params.TenantID, EmailHash: params.EmailHash,
			IpAddress: params.IPAddress, Result: "success",
		}, now); err != nil {
			return MFAVerifyResult{}, err
		}
	}
	return MFAVerifyResult{
		Status: "verified", MFALevel: level, MFAVerifiedAt: now,
		StepUpExpiresAt: &stepUpExpiresAt,
	}, nil
}

func mfaNormalizeCode(code string) string {
	return strings.TrimSpace(strings.ReplaceAll(code, " ", ""))
}

func mfaVerifyMFACode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MFAVerifyParams, challenge *store.MFAChallenge, code string, now time.Time) (string, error) {
	if code == "" {
		return "", ErrMFAInvalidCode
	}
	factorID := params.FactorID
	if factorID == "" {
		factorID = challenge.SubjectRef
	}
	if factorID != "" {
		factor, found, err := st.LookupMFAAuthenticator(ctx, tx, params.TenantID, params.AccountID, factorID, []string{"totp"}, []string{mfaFactorActive, mfaFactorPending})
		if err != nil {
			return "", err
		}
		if found {
			payload, err := mfaOpenTOTP(factor.EncryptedMaterial, cfg.TokenSecret)
			if err != nil {
				return "", fmt.Errorf("%w: %v", ErrMFAInvalidCode, err)
			}
			step, ok := mfaVerifyTOTPStep(payload.Secret, code, now)
			if ok {
				if payload.LastUsedStep > 0 && step <= payload.LastUsedStep {
					return "", ErrMFAReplay
				}
				payload.LastUsedStep = step
				sealed, err := mfaSealTOTP(payload, cfg.TokenSecret)
				if err != nil {
					return "", err
				}
				rows, err := st.UpdateMFAAuthenticatorMaterial(ctx, tx, factor.ID, sealed, true, true, now)
				if err != nil {
					return "", err
				}
				if rows == 0 {
					return "", ErrMFAFactorNotFound
				}
				return mfaLevelTOTP, nil
			}
		}
	}
	rows, err := st.ListMFAAuthenticators(ctx, tx, params.TenantID, params.AccountID, []string{"recovery"}, []string{mfaRecoveryActive})
	if err != nil {
		return "", err
	}
	for _, row := range rows {
		if row.SecretHash != "" && VerifySecret(row.SecretHash, code) {
			consumed, err := st.ConsumeMFARecoveryCode(ctx, tx, row.ID, now)
			if err != nil {
				return "", err
			}
			if !consumed {
				return "", ErrMFAReplay
			}
			return mfaLevelRecoveryCode, nil
		}
	}
	return "", ErrMFAInvalidCode
}

// mfaCheckAccountUnlocked checks account status/locked_until and wave-2
// login_attempts lockout state for the request identifier.
func mfaCheckAccountUnlocked(ctx context.Context, st *store.Store, q store.Querier, tenantID, accountID, emailHash string, now time.Time) error {
	acc, err := st.LookupAccount(ctx, q, accountID)
	if err != nil {
		return err
	}
	if acc == nil {
		return ErrAccountInactive
	}
	switch acc.Status {
	case "active":
	case "locked":
		return ErrAccountLocked
	default:
		return ErrAccountInactive
	}
	if acc.LockedUntil != nil && now.Before(*acc.LockedUntil) {
		return ErrAccountLocked
	}
	if emailHash != "" {
		locked, err := st.HasActiveLoginAttemptLockout(ctx, q, tenantID, emailHash, now)
		if err != nil {
			return err
		}
		if locked {
			return ErrAccountLocked
		}
	}
	return nil
}

// mfaRecordFailure records the failed attempt in login_attempts (when
// an identifier hash is available) and increments account failures using
// wave-2's RecordAccountFailure helper. Returns ErrAccountLocked when
// this failure locks the account.
func mfaRecordFailure(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, emailHash, ip, errorCode string, now time.Time) error {
	if emailHash != "" {
		if err := RecordLoginAttempt(ctx, st, tx, AttemptParams{
			TenantID: tenantID, EmailHash: emailHash, IpAddress: ip,
			Result: "failed", ErrorCode: errorCode,
		}, now); err != nil {
			return err
		}
	}
	locked, err := st.RecordAccountFailure(ctx, tx, accountID, now, cfg.MaxAttempts, cfg.LockDuration)
	if err != nil {
		return err
	}
	if locked {
		return ErrAccountLocked
	}
	return nil
}

func mfaSummaryFromRow(ctx context.Context, row store.MFAAuthenticator, cfg Config) (MFAFactorSummary, error) {
	summary := MFAFactorSummary{
		ID: row.ID, TenantID: row.TenantID, AccountID: row.AccountID, UserID: row.AccountID,
		Type: row.AuthenticatorType, Provider: row.ProfileVersion,
		FactorRef: row.KeyReference, Status: row.Status,
		VerifiedAt: row.LastUsedAt, LastUsedAt: row.LastUsedAt,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	switch row.AuthenticatorType {
	case "totp":
		payload, err := mfaOpenTOTP(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
		summary.Nickname = payload.DisplayName
	case "passkey":
		material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
		summary.Nickname = material.Nickname
	}
	return summary, nil
}

// ListMFAAuthenticators lists a tenant member's authenticators (safe
// projection, tenant-scoped from token context).
func ListMFAAuthenticators(ctx context.Context, st *store.Store, q store.Querier, cfg Config, tenantID, accountID string) ([]MFAFactorSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if tenantID == "" || accountID == "" {
		return nil, errors.New("ceremony: tenant and account are required (from token context)")
	}
	member, err := st.IsTenantMember(ctx, q, tenantID, accountID, time.Now().UTC())
	if err != nil {
		return nil, err
	}
	if !member {
		return nil, errors.New("ceremony: tenant membership required")
	}
	rows, err := st.ListMFAAuthenticators(ctx, q, tenantID, accountID, nil, nil)
	if err != nil {
		return nil, err
	}
	out := make([]MFAFactorSummary, 0, len(rows))
	for _, row := range rows {
		summary, err := mfaSummaryFromRow(ctx, row, cfg)
		if err != nil {
			return nil, err
		}
		out = append(out, summary)
	}
	return out, nil
}

// RevokeMFAAuthenticator revokes a tenant-owned authenticator and
// invalidates verified MFA step-up challenges for TOTP factors.
func RevokeMFAAuthenticator(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, actorID, targetAccountID, id, reason string, now time.Time) (MFAFactorSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFAFactorSummary{}, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	actorID = strings.TrimSpace(actorID)
	targetAccountID = strings.TrimSpace(targetAccountID)
	id = strings.TrimSpace(id)
	if tenantID == "" || actorID == "" || targetAccountID == "" || id == "" {
		return MFAFactorSummary{}, errors.New("ceremony: tenant, actor, account and factor are required")
	}
	actorMember, err := st.IsTenantMember(ctx, tx, tenantID, actorID, now)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if !actorMember {
		return MFAFactorSummary{}, errors.New("ceremony: tenant membership required")
	}
	row, found, err := st.LookupMFAAuthenticator(ctx, tx, tenantID, targetAccountID, id, []string{"totp", "passkey", "recovery"}, nil)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if !found {
		return MFAFactorSummary{}, ErrMFAFactorNotFound
	}
	rows, err := st.SetMFAAuthenticatorStatus(ctx, tx, tenantID, targetAccountID, id,
		[]string{"totp", "passkey", "recovery"}, nil, mfaFactorRevoked, actorID, now)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if rows == 0 {
		return MFAFactorSummary{}, ErrMFAFactorNotFound
	}
	if row.AuthenticatorType == "totp" {
		if err := st.InvalidateVerifiedMFAChallenges(ctx, tx, tenantID, targetAccountID, now); err != nil {
			return MFAFactorSummary{}, err
		}
	}
	row.Status = mfaFactorRevoked
	row.UpdatedAt = now
	summary, err := mfaSummaryFromRow(ctx, *row, cfg)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	_ = reason
	return summary, nil
}

// RenameMFAAuthenticator updates a passkey nickname or TOTP display
// name inside the sealed material (metadata only; never touches secret
// or counter semantics).
func RenameMFAAuthenticator(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, id, nickname string, now time.Time) (MFAFactorSummary, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MFAFactorSummary{}, ErrMisconfigured
	}
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	id = strings.TrimSpace(id)
	nickname = strings.TrimSpace(nickname)
	if tenantID == "" || accountID == "" || id == "" {
		return MFAFactorSummary{}, errors.New("ceremony: tenant, account and factor are required (from token context)")
	}
	if nickname == "" || len(nickname) > 120 {
		return MFAFactorSummary{}, fmt.Errorf("%w: nickname is required and must not exceed 120 characters", ErrMFAPolicyInvalid)
	}
	member, err := st.IsTenantMember(ctx, tx, tenantID, accountID, now)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if !member {
		return MFAFactorSummary{}, errors.New("ceremony: tenant membership required")
	}
	row, found, err := st.LookupMFAAuthenticator(ctx, tx, tenantID, accountID, id, []string{"totp", "passkey"}, []string{mfaFactorActive})
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if !found {
		return MFAFactorSummary{}, ErrMFAFactorNotFound
	}
	var sealed string
	switch row.AuthenticatorType {
	case "totp":
		payload, err := mfaOpenTOTP(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
		payload.DisplayName = nickname
		sealed, err = mfaSealTOTP(payload, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
	case "passkey":
		material, err := mfaOpenPasskeyMaterial(row.EncryptedMaterial, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
		material.Nickname = nickname
		sealed, err = mfaSealPasskeyMaterial(material, cfg.TokenSecret)
		if err != nil {
			return MFAFactorSummary{}, err
		}
	default:
		return MFAFactorSummary{}, ErrMFAFactorNotFound
	}
	rows, err := st.UpdateMFAAuthenticatorDisplay(ctx, tx, tenantID, accountID, id, []string{row.AuthenticatorType}, sealed, accountID, now)
	if err != nil {
		return MFAFactorSummary{}, err
	}
	if rows == 0 {
		return MFAFactorSummary{}, ErrMFAFactorNotFound
	}
	row.EncryptedMaterial = sealed
	row.UpdatedAt = now
	return mfaSummaryFromRow(ctx, *row, cfg)
}

// HasFreshMFAStepUp reports an unexpired verified MFA proof for the
// tenant member.
func HasFreshMFAStepUp(ctx context.Context, st *store.Store, q store.Querier, tenantID, accountID string, now time.Time) (bool, error) {
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if tenantID == "" || accountID == "" {
		return false, errors.New("ceremony: tenant and account are required (from token context)")
	}
	return st.HasFreshMFAStepUp(ctx, q, tenantID, accountID, now)
}
