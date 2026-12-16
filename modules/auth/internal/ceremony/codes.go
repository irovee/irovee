package ceremony

// Challenge ceremonies: email verification codes, password-reset
// tokens, and phone OTPs. Shapes mirror the carried legacy lifecycle:
// active -> consumed | invalidated | expired, attempt budgets on
// consume, expiry enforced at read. Raw codes/tokens cross once at
// issuance; only digests persist.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	mobilecodedef "github.com/irovee/irovee/modules/auth/domain/mobilecode"
	passwordresettokendef "github.com/irovee/irovee/modules/auth/domain/passwordresettoken"
	verificationcodedef "github.com/irovee/irovee/modules/auth/domain/verificationcode"
	"github.com/irovee/irovee/modules/auth/store"
)

// IssueVerificationCode creates an email challenge for an account.
// Returns the raw code (send it); only the digest persists.
func IssueVerificationCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config,
	applicationID, realmID, accountID, identifierID, destination string, now time.Time) (code string, err error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return "", ErrMisconfigured
	}
	raw, err := numericOTP(6)
	if err != nil {
		return "", err
	}
	hash, err := tokenDigest(cfg.TokenSecret, "verification", raw)
	if err != nil {
		return "", err
	}
	vc := &verificationcodedef.VerificationCode{
		ID: hashIDMust(now), ApplicationID: applicationID, RealmID: realmID,
		AccountID: accountID, IdentifierID: identifierID, Channel: "email",
		Destination: destination, Purpose: "signup_admin", CodeHash: hash,
		ExpiresAt: now.Add(cfg.CodeTTL), Status: "active", Metadata: map[string]any{},
	}
	if err := st.CreateVerificationCodes(ctx, tx, vc); err != nil {
		return "", err
	}
	return raw, nil
}

// ConsumeVerificationCode validates a presented code: unknown digests,
// expiry, attempt budget, and lifecycle are all fail-closed. A correct
// code transitions to consumed.
func ConsumeVerificationCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, raw string, now time.Time) error {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return ErrMisconfigured
	}
	hash, err := tokenDigest(cfg.TokenSecret, "verification", raw)
	if err != nil {
		return err
	}
	vc, err := st.LookupVerificationCodeByHash(ctx, tx, hash)
	if err != nil {
		return err
	}
	if vc == nil {
		return ErrTokenUnknown
	}
	switch vc.Status {
	case "consumed":
		return ErrTokenConsumed
	case "invalidated", "expired":
		return ErrTokenExpired
	case "active":
	default:
		return ErrTokenExpired
	}
	if now.After(vc.ExpiresAt) {
		_ = st.SetVerificationStatus(ctx, tx, vc.ID, "expired", now)
		return ErrTokenExpired
	}
	if vc.AttemptCount >= cfg.CodeAttempts {
		_ = st.SetVerificationStatus(ctx, tx, vc.ID, "invalidated", now)
		return ErrTooManyAttempts
	}
	return st.SetVerificationStatus(ctx, tx, vc.ID, "consumed", now)
}

// RecordVerificationMiss counts a wrong guess against the latest live
// code for an account+destination, invalidating past budget.
func RecordVerificationMiss(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, codeID string) error {
	cfg = cfg.withDefaults()
	return st.BumpVerificationAttempt(ctx, tx, codeID)
}

// IssuePasswordResetToken creates a reset challenge for an email login.
func IssuePasswordResetToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config,
	applicationID, realmID, accountID, email string, now time.Time) (token string, err error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return "", ErrMisconfigured
	}
	raw, err := rawToken()
	if err != nil {
		return "", err
	}
	hash, err := tokenDigest(cfg.TokenSecret, "password-reset", raw)
	if err != nil {
		return "", err
	}
	prt := &passwordresettokendef.PasswordResetToken{
		ID: hashIDMust(now), ApplicationID: applicationID, RealmID: realmID,
		AccountID: accountID, Email: email, TokenHash: hash,
		Status: "active", ExpiresAt: now.Add(cfg.ResetTTL),
	}
	if err := st.CreatePasswordResetTokens(ctx, tx, prt); err != nil {
		return "", err
	}
	return raw, nil
}

// ConsumePasswordResetToken validates a reset token and marks it
// consumed. The caller then sets the new password (SetPassword) in the
// same transaction.
func ConsumePasswordResetToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, raw string, now time.Time) (accountID string, err error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return "", ErrMisconfigured
	}
	hash, err := tokenDigest(cfg.TokenSecret, "password-reset", raw)
	if err != nil {
		return "", err
	}
	tok, err := st.LookupPasswordResetTokenByHash(ctx, tx, hash)
	if err != nil {
		return "", err
	}
	if tok == nil {
		return "", ErrTokenUnknown
	}
	switch tok.Status {
	case "consumed":
		return "", ErrTokenConsumed
	case "invalidated", "expired":
		return "", ErrTokenExpired
	case "active":
	default:
		return "", ErrTokenExpired
	}
	if now.After(tok.ExpiresAt) {
		_ = st.SetPasswordResetStatus(ctx, tx, tok.ID, "expired", now)
		return "", ErrTokenExpired
	}
	if tok.AttemptCount >= cfg.CodeAttempts {
		_ = st.SetPasswordResetStatus(ctx, tx, tok.ID, "invalidated", now)
		return "", ErrTooManyAttempts
	}
	if err := st.SetPasswordResetStatus(ctx, tx, tok.ID, "consumed", now); err != nil {
		return "", err
	}
	return tok.AccountID, nil
}

// IssueMobileCode creates a phone OTP. Expiry uses legacy epoch-second
// convention. Returns the raw digit code (send it via SMS).
func IssueMobileCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config,
	tenantID, clientID, phone string, now time.Time) (code string, err error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return "", ErrMisconfigured
	}
	raw, err := numericOTP(6)
	if err != nil {
		return "", err
	}
	hash, err := tokenDigest(cfg.TokenSecret, "mobile", phone+"|"+raw)
	if err != nil {
		return "", err
	}
	mc := &mobilecodedef.MobileCode{
		ID: hashIDMust(now), TenantID: tenantID, ClientID: clientID,
		Phone: phone, CodeHash: hash, ExpiresAt: now.Unix() + cfg.MobileTTL,
	}
	if err := st.CreateMobileCodes(ctx, tx, mc); err != nil {
		return "", err
	}
	return raw, nil
}

// VerifyMobileCode checks a presented phone OTP: unknown, expired, or
// already-consumed codes fail closed; a correct code is consumed.
func VerifyMobileCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config,
	tenantID, clientID, phone, raw string, now time.Time) error {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return ErrMisconfigured
	}
	hash, err := tokenDigest(cfg.TokenSecret, "mobile", phone+"|"+raw)
	if err != nil {
		return err
	}
	mc, err := st.LookupMobileCode(ctx, tx, tenantID, clientID, phone, now.Unix())
	if err != nil {
		return err
	}
	if mc == nil || mc.CodeHash != hash {
		return ErrTokenMismatch
	}
	return st.ConsumeMobileCode(ctx, tx, mc.ID, now.Unix())
}

func hashIDMust(now time.Time) string {
	id, err := newV7(now)
	if err != nil {
		panic(err)
	}
	return id
}
