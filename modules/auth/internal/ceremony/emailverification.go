package ceremony

// Email-verification ceremony ported from legacy Auth:
//   - issue/resend for an authenticated account identifier, hashed with
//     HMAC(secret, realm|account|purpose|code) (legacy construction),
//     6-digit numeric OTP, CodeTTL expiry (default 15m), single active
//     code per account (supersede-on-resend), persisted-count resend
//     rate limit;
//   - verify by opaque verification reference (row id) + code with
//     fail-closed lifecycle (active/consumed/invalidated/expired),
//     expiry, attempt budget (CodeAttempts), constant-time digest
//     comparison, single-use consume, account active/blocked checks,
//     and identifier verified-at/status transition.
//
// Raw codes are returned to the caller for notification delivery and
// are never persisted (only the HMAC digest is stored).

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/domain/verificationcode"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	// EmailVerificationPurpose is the only schema-permitted purpose.
	EmailVerificationPurpose = "signup_admin"
	emailVerificationChannel = "email"
)

var (
	// ErrRateLimited is returned when a resend/send exceeds its window
	// budget.
	ErrRateLimited = errors.New("ceremony: rate limit exceeded")
	// ErrEmailVerificationInvalid marks malformed verification input.
	ErrEmailVerificationInvalid = errors.New("ceremony: invalid email verification request")
)

// ErrIdentifierChanged signals the identifier row changed/ineligible
// between code issue and verification (fail closed).
var ErrIdentifierChanged = errors.New("ceremony: identifier changed")

// EmailVerificationIssueParams carries the authenticated account
// identifier and server-resolved application scope.
type EmailVerificationIssueParams struct {
	ApplicationID string
	AppSlug       string
	RealmID       string
	TenantID      string
	AccountID     string
	Email         string
	ResendLimit   int
	ResendWindow  time.Duration
}

// EmailVerificationIssued is returned after storing a new code. Code is
// the raw OTP for the notifier only.
type EmailVerificationIssued struct {
	VerificationRef string
	ApplicationID   string
	AppSlug         string
	RealmID         string
	TenantID        string
	AccountID       string
	IdentifierID    string
	Email           string
	Code            string
	Purpose         string
	ExpiresAt       time.Time
}

// EmailVerificationVerifyParams carries the opaque reference and code.
type EmailVerificationVerifyParams struct {
	VerificationRef string
	Code            string
}

// EmailVerificationVerified is the result of a verified identifier.
type EmailVerificationVerified struct {
	ApplicationID string
	RealmID       string
	AccountID     string
	IdentifierID  string
	Email         string
	VerifiedAt    time.Time
}

func normalizeEmailAddress(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// emailVerificationCodeHash mirrors legacy hashCode: HMAC-SHA256 over
// realm|account|purpose|code, lowercase hex. The secret keys the HMAC.
func emailVerificationCodeHash(secret, realmID, accountID, purpose, code string) (string, error) {
	if secret == "" {
		return "", ErrMisconfigured
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(realmID))
	mac.Write([]byte("|"))
	mac.Write([]byte(accountID))
	mac.Write([]byte("|"))
	mac.Write([]byte(purpose))
	mac.Write([]byte("|"))
	mac.Write([]byte(code))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// IssueEmailVerificationCode issues (or resends) a verification code
// for an authenticated account email identifier.
func IssueEmailVerificationCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params EmailVerificationIssueParams, now time.Time) (EmailVerificationIssued, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return EmailVerificationIssued{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return EmailVerificationIssued{}, errors.New("ceremony: store and transaction are required")
	}
	email := normalizeEmailAddress(params.Email)
	if email == "" || !strings.Contains(email, "@") {
		return EmailVerificationIssued{}, fmt.Errorf("%w: email is required", ErrEmailVerificationInvalid)
	}
	params.ApplicationID = strings.TrimSpace(params.ApplicationID)
	params.RealmID = strings.TrimSpace(params.RealmID)
	params.AccountID = strings.TrimSpace(params.AccountID)
	params.TenantID = strings.TrimSpace(params.TenantID)
	if params.AccountID == "" || params.RealmID == "" || params.ApplicationID == "" {
		return EmailVerificationIssued{}, errors.New("ceremony: application, realm, and account are required")
	}
	now = now.UTC()
	account, err := st.LookupAccount(ctx, tx, params.AccountID)
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	if account == nil {
		return EmailVerificationIssued{}, ErrTokenUnknown
	}
	if account.DeletedAt != nil || account.Status != "active" {
		return EmailVerificationIssued{}, ErrAccountInactive
	}
	if params.RealmID != account.RealmID {
		return EmailVerificationIssued{}, ErrTokenUnknown
	}
	identifierHash := HashAccountIdentifier(cfg.TokenSecret, email)
	if params.TenantID != "" {
		blocked, err := st.LookupBlockedIdentifier(ctx, tx, params.TenantID, "email", identifierHash, now)
		if err != nil {
			return EmailVerificationIssued{}, err
		}
		if blocked != nil {
			return EmailVerificationIssued{}, ErrIdentifierBlocked
		}
	} else {
		blocked, err := st.AnyActiveBlockedIdentifier(ctx, tx, "email", identifierHash, now)
		if err != nil {
			return EmailVerificationIssued{}, err
		}
		if blocked {
			return EmailVerificationIssued{}, ErrIdentifierBlocked
		}
	}
	ident, err := st.EmailVerificationLookupIdentifier(ctx, tx, params.RealmID, params.AccountID, identifierHash)
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	if ident == nil {
		return EmailVerificationIssued{}, ErrTokenUnknown
	}
	if ident.AccountStatus != "active" {
		return EmailVerificationIssued{}, ErrAccountInactive
	}
	// Resend rate limit: persisted count over the rolling window.
	limit := params.ResendLimit
	if limit <= 0 {
		limit = 8
	}
	window := params.ResendWindow
	if window <= 0 {
		window = 15 * time.Minute
	}
	recent, err := st.EmailVerificationCountRecentCodes(ctx, tx, params.RealmID, params.AccountID, now.Add(-window))
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	if recent >= limit {
		return EmailVerificationIssued{}, ErrRateLimited
	}
	raw, err := numericOTP(6)
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	hash, err := emailVerificationCodeHash(cfg.TokenSecret, params.RealmID, params.AccountID, EmailVerificationPurpose, raw)
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	id, err := newV7(now)
	if err != nil {
		return EmailVerificationIssued{}, err
	}
	if err := st.EmailVerificationInvalidateActiveCodes(ctx, tx, params.RealmID, params.AccountID, EmailVerificationPurpose, now); err != nil {
		return EmailVerificationIssued{}, err
	}
	expiresAt := now.Add(cfg.CodeTTL)
	rec := &verificationcode.VerificationCode{
		ID: id, ApplicationID: params.ApplicationID, RealmID: params.RealmID,
		AccountID: params.AccountID, IdentifierID: ident.ID, Channel: emailVerificationChannel,
		Destination: email, Purpose: EmailVerificationPurpose, CodeHash: hash,
		ExpiresAt: expiresAt, Status: "active", AttemptCount: 0, Metadata: map[string]any{},
		CreatedBy: params.AccountID, UpdatedBy: params.AccountID, CreatedAt: now, UpdatedAt: now,
	}
	if err := st.EmailVerificationInsertCode(ctx, tx, rec); err != nil {
		return EmailVerificationIssued{}, err
	}
	return EmailVerificationIssued{
		VerificationRef: id, ApplicationID: params.ApplicationID, AppSlug: params.AppSlug,
		RealmID: params.RealmID, TenantID: params.TenantID, AccountID: params.AccountID,
		IdentifierID: ident.ID, Email: email, Code: raw, Purpose: EmailVerificationPurpose,
		ExpiresAt: expiresAt,
	}, nil
}

// VerifyEmailVerificationCode verifies a code by opaque reference and
// marks the account email identifier verified. Lifecycle/attempt/
// expiry transitions are written in the caller's transaction (callers
// persist domain rejections by committing those transitions).
func VerifyEmailVerificationCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params EmailVerificationVerifyParams, now time.Time) (EmailVerificationVerified, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return EmailVerificationVerified{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return EmailVerificationVerified{}, errors.New("ceremony: store and transaction are required")
	}
	ref := strings.TrimSpace(params.VerificationRef)
	code := strings.TrimSpace(params.Code)
	if ref == "" || code == "" {
		return EmailVerificationVerified{}, fmt.Errorf("%w: verification_ref and code are required", ErrEmailVerificationInvalid)
	}
	now = now.UTC()
	rec, err := st.EmailVerificationLockCodeByRef(ctx, tx, ref)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if rec == nil {
		return EmailVerificationVerified{}, ErrTokenUnknown
	}
	switch rec.Status {
	case "consumed":
		return EmailVerificationVerified{}, ErrTokenConsumed
	case "invalidated":
		if rec.AttemptCount >= cfg.CodeAttempts {
			return EmailVerificationVerified{}, ErrTooManyAttempts
		}
		return EmailVerificationVerified{}, ErrTokenExpired
	case "expired":
		return EmailVerificationVerified{}, ErrTokenExpired
	case "active":
	default:
		return EmailVerificationVerified{}, ErrTokenExpired
	}
	if now.After(rec.ExpiresAt) {
		if err := st.SetVerificationStatus(ctx, tx, rec.ID, "expired", now); err != nil {
			return EmailVerificationVerified{}, err
		}
		return EmailVerificationVerified{}, ErrTokenExpired
	}
	if rec.AttemptCount >= cfg.CodeAttempts {
		if err := st.SetVerificationStatus(ctx, tx, rec.ID, "invalidated", now); err != nil {
			return EmailVerificationVerified{}, err
		}
		return EmailVerificationVerified{}, ErrTooManyAttempts
	}
	expected, err := emailVerificationCodeHash(cfg.TokenSecret, rec.RealmID, rec.AccountID, rec.Purpose, code)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if !hmac.Equal([]byte(expected), []byte(rec.CodeHash)) {
		_, invalidated, err := st.EmailVerificationRecordAttempt(ctx, tx, rec.ID, cfg.CodeAttempts, now)
		if err != nil {
			return EmailVerificationVerified{}, err
		}
		if invalidated {
			return EmailVerificationVerified{}, ErrTooManyAttempts
		}
		return EmailVerificationVerified{}, ErrTokenMismatch
	}
	// Fail closed if the account/identifier changed since issue.
	account, err := st.LookupAccount(ctx, tx, rec.AccountID)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if account == nil {
		return EmailVerificationVerified{}, ErrTokenUnknown
	}
	if account.DeletedAt != nil || account.Status != "active" {
		return EmailVerificationVerified{}, ErrAccountInactive
	}
	if account.LockedUntil != nil && now.Before(*account.LockedUntil) {
		return EmailVerificationVerified{}, ErrAccountLocked
	}
	emailHash := HashAccountIdentifier(cfg.TokenSecret, rec.Destination)
	blocked, err := st.AnyActiveBlockedIdentifier(ctx, tx, "email", emailHash, now)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if blocked {
		return EmailVerificationVerified{}, ErrIdentifierBlocked
	}
	ident, err := st.EmailVerificationLookupIdentifierByID(ctx, tx, rec.IdentifierID)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if ident == nil || ident.AccountID != rec.AccountID || ident.RealmID != rec.RealmID ||
		ident.ID != rec.IdentifierID || ident.AccountStatus != "active" {
		return EmailVerificationVerified{}, ErrIdentifierChanged
	}
	if err := st.SetVerificationStatus(ctx, tx, rec.ID, "consumed", now); err != nil {
		return EmailVerificationVerified{}, err
	}
	ok, err := st.EmailVerificationMarkIdentifierVerified(ctx, tx, rec.RealmID, rec.AccountID, rec.IdentifierID, now)
	if err != nil {
		return EmailVerificationVerified{}, err
	}
	if !ok {
		return EmailVerificationVerified{}, ErrIdentifierChanged
	}
	return EmailVerificationVerified{
		ApplicationID: rec.ApplicationID, RealmID: rec.RealmID, AccountID: rec.AccountID,
		IdentifierID: rec.IdentifierID, Email: rec.Destination, VerifiedAt: now,
	}, nil
}
