package ceremony

// Password-reset ceremony ported from legacy Auth:
//   - request by email identifier only (uniform accepted response for
//     unknown/blocked/inactive accounts to avoid enumeration);
//   - hashed single-use reset token with opaque UUIDv7 reset_ref,
//     ResetTTL expiry (default 1h), attempt budget, supersede-on-request;
//   - confirm verifies ref + token, enforces password policy + history
//     reuse checks, rotates the canonical Argon2id password credential
//     (creating the first credential when absent), records history,
//     clears account lock state, revokes every session/refresh token/
//     refresh family, and consumes the token in one transaction.
//
// Raw tokens are returned to the caller for notification delivery and
// never persisted in plaintext.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	// ErrPasswordResetInvalid marks malformed reset requests.
	ErrPasswordResetInvalid = errors.New("ceremony: invalid password reset request")
	// ErrPasswordResetContextAmbiguous signals conflicting host bindings.
	ErrPasswordResetContextAmbiguous = store.ErrPasswordResetContextAmbiguous
	// ErrPasswordPolicy means the candidate password fails policy rules.
	ErrPasswordPolicy = errors.New("ceremony: password does not meet policy")
	// ErrPasswordReused means the candidate password matches a recent
	// password or the current credential.
	ErrPasswordReused = errors.New("ceremony: password was used recently")
)

// PasswordResetContextHints carries signed-token context when present
// (application/realm/tenant from authenticated claims, never the body).
type PasswordResetContextHints struct {
	ApplicationID string
	RealmID       string
	TenantID      string
}

// ResolvePasswordResetContext resolves the recovery application/realm/
// tenant context server-side: signed token claims when present, else
// exact active host binding, else the single active application.
func ResolvePasswordResetContext(ctx context.Context, st *store.Store, q store.Querier, host string, hints PasswordResetContextHints, now time.Time) (*store.PasswordResetHostContext, error) {
	if st == nil || q == nil {
		return nil, errors.New("ceremony: store is required")
	}
	if strings.TrimSpace(hints.ApplicationID) != "" || strings.TrimSpace(hints.RealmID) != "" {
		resolved, err := st.EmailVerificationResolveApplication(ctx, q, hints.RealmID, hints.ApplicationID)
		if err != nil {
			return nil, err
		}
		if resolved == nil {
			return nil, nil
		}
		out := &store.PasswordResetHostContext{
			ApplicationID: resolved.ApplicationID, RealmID: resolved.RealmID,
			AppSlug: resolved.AppSlug, TenantID: resolved.TenantID,
		}
		hintTenant := strings.TrimSpace(hints.TenantID)
		if hintTenant != "" {
			if out.TenantID != "" && out.TenantID != hintTenant {
				return nil, nil
			}
			out.TenantID = hintTenant
		}
		return out, nil
	}
	resolved, err := st.PasswordResetResolveHostContext(ctx, q, host)
	if err != nil {
		return nil, err
	}
	if resolved == nil {
		return nil, nil
	}
	hintTenant := strings.TrimSpace(hints.TenantID)
	if hintTenant != "" {
		if resolved.TenantID != "" && resolved.TenantID != hintTenant {
			return nil, nil
		}
		resolved.TenantID = hintTenant
	}
	return resolved, nil
}

// PasswordResetRequestParams carries the server-resolved context and
// the requested email.
type PasswordResetRequestParams struct {
	ApplicationID string
	AppSlug       string
	RealmID       string
	TenantID      string
	Host          string
	Email         string
}

// PasswordResetRequested is returned internally when a token was
// issued. Unknown/blocked/inactive requests return the zero value with
// no error (uniform caller response).
type PasswordResetRequested struct {
	ResetRef      string
	ApplicationID string
	AppSlug       string
	RealmID       string
	TenantID      string
	Host          string
	AccountID     string
	Email         string
	Token         string
	ExpiresAt     time.Time
}

// PasswordResetConfirmParams carries the opaque reset reference,
// single-use raw token, and candidate password. No tenant/account
// selectors are accepted; both derive from the locked token row.
type PasswordResetConfirmParams struct {
	ResetRef    string
	ResetToken  string
	NewPassword string
}

// PasswordResetConfirmed is returned after a successful reset.
type PasswordResetConfirmed struct {
	Status        string
	NextAction    string
	LoginURL      string
	ResetRef      string
	ApplicationID string
	RealmID       string
	TenantID      string
	AccountID     string
}

func passwordResetTokenHash(secret, realmID, accountID, raw string) (string, error) {
	if secret == "" {
		return "", ErrMisconfigured
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte("password_reset"))
	mac.Write([]byte("|"))
	mac.Write([]byte(realmID))
	mac.Write([]byte("|"))
	mac.Write([]byte(accountID))
	mac.Write([]byte("|"))
	mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// RequestPasswordReset issues a single-use reset token for a verified
// active email identifier. Unknown, blocked, locked, or inactive
// accounts return the zero result and nil error so the HTTP response
// stays uniform.
func RequestPasswordReset(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params PasswordResetRequestParams, now time.Time) (PasswordResetRequested, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return PasswordResetRequested{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return PasswordResetRequested{}, errors.New("ceremony: store and transaction are required")
	}
	email := normalizeEmailAddress(params.Email)
	if email == "" || !strings.Contains(email, "@") {
		return PasswordResetRequested{}, fmt.Errorf("%w: email is required", ErrPasswordResetInvalid)
	}
	params.ApplicationID = strings.TrimSpace(params.ApplicationID)
	params.RealmID = strings.TrimSpace(params.RealmID)
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.Host = strings.ToLower(strings.TrimSpace(params.Host))
	if params.ApplicationID == "" || params.RealmID == "" {
		return PasswordResetRequested{}, nil
	}
	now = now.UTC()
	identifierHash := HashAccountIdentifier(cfg.TokenSecret, email)
	if params.TenantID != "" {
		blocked, err := st.LookupBlockedIdentifier(ctx, tx, params.TenantID, "email", identifierHash, now)
		if err != nil {
			return PasswordResetRequested{}, err
		}
		if blocked != nil {
			return PasswordResetRequested{}, nil
		}
	} else {
		blocked, err := st.AnyActiveBlockedIdentifier(ctx, tx, "email", identifierHash, now)
		if err != nil {
			return PasswordResetRequested{}, err
		}
		if blocked {
			return PasswordResetRequested{}, nil
		}
	}
	resolved, err := st.ResolveAccountByIdentifier(ctx, tx, params.RealmID, "email", identifierHash, []string{"verified"})
	if err != nil {
		return PasswordResetRequested{}, err
	}
	if resolved == nil || resolved.AccountStatus != "active" {
		return PasswordResetRequested{}, nil
	}
	account, err := st.LookupAccount(ctx, tx, resolved.AccountID)
	if err != nil {
		return PasswordResetRequested{}, err
	}
	if account == nil || account.DeletedAt != nil || account.Status != "active" {
		return PasswordResetRequested{}, nil
	}
	tenantID := params.TenantID
	if tenantID == "" {
		tenantID, err = st.PasswordResetActiveTenantForAccount(ctx, tx, resolved.AccountID, now)
		if err != nil {
			return PasswordResetRequested{}, err
		}
	}
	raw, err := rawToken()
	if err != nil {
		return PasswordResetRequested{}, err
	}
	hash, err := passwordResetTokenHash(cfg.TokenSecret, params.RealmID, resolved.AccountID, raw)
	if err != nil {
		return PasswordResetRequested{}, err
	}
	ref, err := newV7(now)
	if err != nil {
		return PasswordResetRequested{}, err
	}
	expiresAt := now.Add(cfg.ResetTTL)
	if err := st.PasswordResetInvalidateActiveTokens(ctx, tx, params.RealmID, resolved.AccountID, now); err != nil {
		return PasswordResetRequested{}, err
	}
	if err := st.PasswordResetInsertToken(ctx, tx, ref, params.ApplicationID, params.RealmID,
		resolved.AccountID, email, hash, params.Host, expiresAt, now); err != nil {
		return PasswordResetRequested{}, err
	}
	return PasswordResetRequested{
		ResetRef: ref, ApplicationID: params.ApplicationID, AppSlug: params.AppSlug,
		RealmID: params.RealmID, TenantID: tenantID, Host: params.Host,
		AccountID: resolved.AccountID, Email: email, Token: raw, ExpiresAt: expiresAt,
	}, nil
}

type passwordHistoryHashRow struct {
	PasswordHash string
}

func validatePasswordResetPolicy(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, accountID, email, candidate string, now time.Time) error {
	if cfg.PasswordPepper == "" {
		return ErrMisconfigured
	}
	minLen, maxLen := 8, 128
	needUpper, needLower, needNumber, needSymbol := true, true, true, false
	historyCount := 5
	if strings.TrimSpace(tenantID) != "" {
		policy, err := st.PasswordResetActivePolicy(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		if policy != nil {
			if policy.MinimumLength > 0 {
				minLen = policy.MinimumLength
			}
			if policy.MaximumLength > 0 {
				maxLen = policy.MaximumLength
			}
			needUpper = policy.RequireUppercase
			needLower = policy.RequireLowercase
			needNumber = policy.RequireNumber
			needSymbol = policy.RequireSymbol
			historyCount = policy.PasswordHistoryCount
			if historyCount < 0 {
				historyCount = 0
			}
		}
	}
	length := utf8.RuneCountInString(candidate)
	if length < minLen {
		return fmt.Errorf("%w: password must be at least %d characters", ErrPasswordPolicy, minLen)
	}
	if maxLen > 0 && length > maxLen {
		return fmt.Errorf("%w: password must be at most %d characters", ErrPasswordPolicy, maxLen)
	}
	var hasUpper, hasLower, hasNumber, hasSymbol bool
	for _, r := range candidate {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsNumber(r):
			hasNumber = true
		case unicode.IsSymbol(r), unicode.IsPunct(r):
			hasSymbol = true
		}
	}
	if needUpper && !hasUpper {
		return fmt.Errorf("%w: password must include an uppercase character", ErrPasswordPolicy)
	}
	if needLower && !hasLower {
		return fmt.Errorf("%w: password must include a lowercase character", ErrPasswordPolicy)
	}
	if needNumber && !hasNumber {
		return fmt.Errorf("%w: password must include a number", ErrPasswordPolicy)
	}
	if needSymbol && !hasSymbol {
		return fmt.Errorf("%w: password must include a symbol", ErrPasswordPolicy)
	}
	// Current credential + persisted history reuse checks.
	authn, err := st.LookupActivePasswordAuthenticator(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if authn != nil && authn.SecretHash != "" {
		if VerifyPassword(authn.SecretHash, candidate, cfg.PasswordPepper) {
			return ErrPasswordReused
		}
	}
	if historyCount > 0 && strings.TrimSpace(tenantID) != "" {
		history, err := st.PasswordResetRecentHistory(ctx, tx, tenantID, accountID, historyCount)
		if err != nil {
			return err
		}
		for _, row := range history {
			if VerifyPassword(row.PasswordHash, candidate, cfg.PasswordPepper) {
				return ErrPasswordReused
			}
		}
	}
	_ = email
	_ = now
	return nil
}

func passwordResetRecoveryHost(metadataJSON string) string {
	if strings.TrimSpace(metadataJSON) == "" {
		return ""
	}
	var meta map[string]any
	if err := json.Unmarshal([]byte(metadataJSON), &meta); err != nil {
		return ""
	}
	host, _ := meta["recovery_host"].(string)
	return strings.ToLower(strings.TrimSpace(host))
}

func passwordResetHistoryContains(rows []passwordHistoryHashRow, hash string) bool {
	for _, row := range rows {
		if hmac.Equal([]byte(row.PasswordHash), []byte(hash)) {
			return true
		}
	}
	return false
}

// ConfirmPasswordReset verifies and consumes a reset token, enforces
// password policy/history, rotates the Argon2id credential, records
// history, and revokes sessions/refresh tokens/families in the caller's
// transaction. Domain rejections that record attempts/expiry are
// written in the transaction and may be committed by the caller.
func ConfirmPasswordReset(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params PasswordResetConfirmParams, now time.Time) (PasswordResetConfirmed, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return PasswordResetConfirmed{}, ErrMisconfigured
	}
	if cfg.PasswordPepper == "" {
		return PasswordResetConfirmed{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return PasswordResetConfirmed{}, errors.New("ceremony: store and transaction are required")
	}
	ref := strings.TrimSpace(params.ResetRef)
	raw := strings.TrimSpace(params.ResetToken)
	candidate := strings.TrimSpace(params.NewPassword)
	if ref == "" || raw == "" {
		return PasswordResetConfirmed{}, fmt.Errorf("%w: reset_ref and reset_token are required", ErrPasswordResetInvalid)
	}
	if candidate == "" {
		return PasswordResetConfirmed{}, fmt.Errorf("%w: new_password is required", ErrPasswordPolicy)
	}
	now = now.UTC()
	tok, err := st.PasswordResetLockTokenByRef(ctx, tx, ref)
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	if tok == nil {
		return PasswordResetConfirmed{}, ErrTokenUnknown
	}
	switch tok.Status {
	case "consumed":
		return PasswordResetConfirmed{}, ErrTokenConsumed
	case "invalidated":
		if tok.AttemptCount >= cfg.CodeAttempts {
			return PasswordResetConfirmed{}, ErrTooManyAttempts
		}
		return PasswordResetConfirmed{}, ErrTokenExpired
	case "expired":
		return PasswordResetConfirmed{}, ErrTokenExpired
	case "active":
	default:
		return PasswordResetConfirmed{}, ErrTokenExpired
	}
	if now.After(tok.ExpiresAt) {
		if err := st.SetPasswordResetStatus(ctx, tx, tok.ID, "expired", now); err != nil {
			return PasswordResetConfirmed{}, err
		}
		return PasswordResetConfirmed{}, ErrTokenExpired
	}
	if tok.AttemptCount >= cfg.CodeAttempts {
		if err := st.SetPasswordResetStatus(ctx, tx, tok.ID, "invalidated", now); err != nil {
			return PasswordResetConfirmed{}, err
		}
		return PasswordResetConfirmed{}, ErrTooManyAttempts
	}
	expected, err := passwordResetTokenHash(cfg.TokenSecret, tok.RealmID, tok.AccountID, raw)
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	if !hmac.Equal([]byte(expected), []byte(tok.TokenHash)) {
		_, invalidated, err := st.PasswordResetRecordAttempt(ctx, tx, tok.ID, cfg.CodeAttempts, now)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if invalidated {
			return PasswordResetConfirmed{}, ErrTooManyAttempts
		}
		return PasswordResetConfirmed{}, ErrTokenMismatch
	}
	account, err := st.LookupAccount(ctx, tx, tok.AccountID)
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	if account == nil {
		return PasswordResetConfirmed{}, ErrTokenUnknown
	}
	if account.DeletedAt != nil || account.Status != "active" {
		return PasswordResetConfirmed{}, ErrAccountInactive
	}
	if account.LockedUntil != nil && now.Before(*account.LockedUntil) {
		return PasswordResetConfirmed{}, ErrAccountLocked
	}
	if account.RealmID != tok.RealmID {
		return PasswordResetConfirmed{}, ErrTokenUnknown
	}
	// The email identifier must still be verified and bound to the account.
	identifierHash := HashAccountIdentifier(cfg.TokenSecret, tok.Email)
	resolved, err := st.ResolveAccountByIdentifier(ctx, tx, tok.RealmID, "email", identifierHash, []string{"verified"})
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	if resolved == nil || resolved.AccountID != tok.AccountID {
		return PasswordResetConfirmed{}, ErrTokenUnknown
	}
	if resolved.AccountStatus != "active" {
		return PasswordResetConfirmed{}, ErrAccountInactive
	}
	recoveryHost := passwordResetRecoveryHost(tok.MetadataJson)
	tenantID := ""
	if recoveryHost != "" {
		hostCtx, err := st.PasswordResetResolveHostContext(ctx, tx, recoveryHost)
		if err != nil {
			if errors.Is(err, store.ErrPasswordResetContextAmbiguous) {
				return PasswordResetConfirmed{}, err
			}
			return PasswordResetConfirmed{}, err
		}
		if hostCtx != nil {
			if hostCtx.ApplicationID != tok.ApplicationID || hostCtx.RealmID != tok.RealmID {
				return PasswordResetConfirmed{}, ErrTokenUnknown
			}
			tenantID = hostCtx.TenantID
		}
	}
	if tenantID == "" {
		tenantID, err = st.PasswordResetActiveTenantForAccount(ctx, tx, tok.AccountID, now)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
	}
	if tenantID != "" {
		blocked, err := st.LookupBlockedIdentifier(ctx, tx, tenantID, "email", identifierHash, now)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if blocked != nil {
			return PasswordResetConfirmed{}, ErrIdentifierBlocked
		}
	} else {
		blocked, err := st.AnyActiveBlockedIdentifier(ctx, tx, "email", identifierHash, now)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if blocked {
			return PasswordResetConfirmed{}, ErrIdentifierBlocked
		}
	}
	if err := validatePasswordResetPolicy(ctx, st, tx, cfg, tenantID, tok.AccountID, tok.Email, candidate, now); err != nil {
		return PasswordResetConfirmed{}, err
	}
	newHash, err := HashPassword(candidate, cfg.PasswordPepper)
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	authn, err := st.LookupActivePasswordAuthenticator(ctx, tx, tok.AccountID)
	if err != nil {
		return PasswordResetConfirmed{}, err
	}
	historyCount := 5
	if tenantID != "" {
		policy, err := st.PasswordResetActivePolicy(ctx, tx, tenantID)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if policy != nil && policy.PasswordHistoryCount >= 0 {
			historyCount = policy.PasswordHistoryCount
		}
		recent, err := st.PasswordResetRecentHistory(ctx, tx, tenantID, tok.AccountID, maxInt(historyCount+1, 1))
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		historyHashes := make([]passwordHistoryHashRow, 0, len(recent))
		for _, row := range recent {
			historyHashes = append(historyHashes, passwordHistoryHashRow{PasswordHash: row.PasswordHash})
		}
		if authn != nil && authn.SecretHash != "" && !passwordResetHistoryContains(historyHashes, authn.SecretHash) {
			oldID, err := newV7(now.Add(-time.Millisecond))
			if err != nil {
				return PasswordResetConfirmed{}, err
			}
			if err := st.PasswordResetInsertHistory(ctx, tx, oldID, tenantID, tok.AccountID, authn.SecretHash, now.Add(-time.Millisecond)); err != nil {
				return PasswordResetConfirmed{}, err
			}
		}
		newHistoryID, err := newV7(now.Add(time.Millisecond))
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if err := st.PasswordResetInsertHistory(ctx, tx, newHistoryID, tenantID, tok.AccountID, newHash, now.Add(time.Millisecond)); err != nil {
			return PasswordResetConfirmed{}, err
		}
	}
	if authn != nil {
		if err := st.UpdateAuthenticatorSecret(ctx, tx, authn.ID, newHash, now); err != nil {
			return PasswordResetConfirmed{}, err
		}
	} else {
		authnID, err := newV7(now)
		if err != nil {
			return PasswordResetConfirmed{}, err
		}
		if err := st.PasswordResetCreatePasswordAuthenticator(ctx, tx, authnID, tok.AccountID, tok.RealmID, newHash, now); err != nil {
			return PasswordResetConfirmed{}, err
		}
	}
	if err := st.PasswordResetMarkAccountReset(ctx, tx, tok.AccountID, now); err != nil {
		return PasswordResetConfirmed{}, err
	}
	if err := st.PasswordResetRevokeSessionsAndTokens(ctx, tx, tok.RealmID, tok.AccountID, now); err != nil {
		return PasswordResetConfirmed{}, err
	}
	if err := st.SetPasswordResetStatus(ctx, tx, tok.ID, "consumed", now); err != nil {
		return PasswordResetConfirmed{}, err
	}
	loginURL := "/login"
	if recoveryHost != "" && !strings.ContainsAny(recoveryHost, "/:@?#\\") {
		loginURL = "https://" + recoveryHost + "/login"
	}
	return PasswordResetConfirmed{
		Status: "password_reset", NextAction: "login", LoginURL: loginURL,
		ResetRef: tok.ID, ApplicationID: tok.ApplicationID, RealmID: tok.RealmID,
		TenantID: tenantID, AccountID: tok.AccountID,
	}, nil
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
