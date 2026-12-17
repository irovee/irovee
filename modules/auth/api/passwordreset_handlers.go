package api

// Password-reset HTTP handlers (plain net/http funcs, pilot style).
// Mounted via MountPasswordReset; generated api.gen.go untouched.
//
// Request-for-host accepts only the email field and always returns the
// same accepted/check_email response for unknown, blocked, locked, or
// inactive accounts (anti-enumeration). Notifier failures after a token
// is persisted are swallowed so the response stays uniform. Confirm
// accepts only reset_ref/reset_token/new_password; tenant/account
// authority is derived from the locked token row and its recorded
// recovery host, never from the body.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
	"github.com/irovee/irovee/modules/auth/store"
)

// PasswordResetHandlerConfig configures ceremony secrets, notifier, and
// clock for the mounted password-reset routes.
type PasswordResetHandlerConfig struct {
	Ceremony ceremony.Config
	Notifier notifier.PasswordResetNotifier
	Now      func() time.Time
}

type passwordResetHTTP struct {
	store    *store.Store
	cfg      ceremony.Config
	notifier notifier.PasswordResetNotifier
	now      func() time.Time
}

// MountPasswordReset registers the legacy and /v1-prefixed
// password-reset routes on mux.
func (h *Handler) MountPasswordReset(mux *http.ServeMux, cfg PasswordResetHandlerConfig) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	if cfg.Ceremony.TokenSecret == "" && h.ceremonyCfg.TokenSecret != "" {
		cfg.Ceremony = h.ceremonyCfg
	}
	ph := &passwordResetHTTP{store: h.store, cfg: cfg.Ceremony, notifier: cfg.Notifier, now: cfg.Now}
	if ph.now == nil {
		ph.now = func() time.Time { return time.Now().UTC() }
	}
	for _, prefix := range []string{"", "/v1"} {
		mux.HandleFunc(prefix+"/password-resets/request-for-host", ph.request)
		mux.HandleFunc(prefix+"/password-resets/confirm-by-ref", ph.confirm)
	}
}

func (ph *passwordResetHTTP) nowUTC() time.Time { return ph.now().UTC() }

func passwordResetRequestHints(r *http.Request) ceremony.PasswordResetContextHints {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return ceremony.PasswordResetContextHints{}
	}
	var hints ceremony.PasswordResetContextHints
	if app := strings.TrimSpace(claims.AppID); authFlowUUIDLike(app) {
		hints.ApplicationID = app
	}
	if realm := strings.TrimSpace(claims.RealmID); authFlowUUIDLike(realm) {
		hints.RealmID = realm
	}
	if tenant := strings.TrimSpace(claims.TenantID); authFlowUUIDLike(tenant) {
		hints.TenantID = tenant
	}
	return hints
}

func passwordResetDomainReject(err error) bool {
	for _, target := range []error{
		ceremony.ErrTokenUnknown, ceremony.ErrTokenConsumed, ceremony.ErrTokenExpired,
		ceremony.ErrTokenMismatch, ceremony.ErrTooManyAttempts, ceremony.ErrPasswordPolicy,
		ceremony.ErrPasswordReused, ceremony.ErrPasswordResetInvalid,
		ceremony.ErrAccountInactive, ceremony.ErrAccountLocked, ceremony.ErrIdentifierBlocked,
		ceremony.ErrPasswordResetContextAmbiguous,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func passwordResetWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		authFlowWriteError(w, http.StatusInternalServerError, "password_reset.misconfigured", "Password reset configuration error")
	case errors.Is(err, ceremony.ErrPasswordResetInvalid):
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid password reset request")
	case errors.Is(err, ceremony.ErrTokenUnknown), errors.Is(err, ceremony.ErrTokenMismatch),
		errors.Is(err, ceremony.ErrTokenConsumed), errors.Is(err, ceremony.ErrTokenExpired),
		errors.Is(err, ceremony.ErrPasswordResetContextAmbiguous):
		authFlowWriteError(w, http.StatusBadRequest, "auth.password_reset_invalid", "Password reset token is invalid or expired")
	case errors.Is(err, ceremony.ErrTooManyAttempts):
		authFlowWriteError(w, http.StatusTooManyRequests, "auth.password_reset_invalid", "Password reset token is invalid or expired")
	case errors.Is(err, ceremony.ErrPasswordPolicy):
		authFlowWriteError(w, http.StatusBadRequest, "auth.password_policy", err.Error())
	case errors.Is(err, ceremony.ErrPasswordReused):
		authFlowWriteError(w, http.StatusBadRequest, "auth.password_reused", "New password must not reuse a recent password")
	case errors.Is(err, ceremony.ErrIdentifierBlocked):
		authFlowWriteError(w, http.StatusForbidden, "auth.identifier_blocked", "Identifier is blocked")
	case errors.Is(err, ceremony.ErrAccountInactive):
		authFlowWriteError(w, http.StatusForbidden, "auth.account_inactive", "Account is not active")
	case errors.Is(err, ceremony.ErrAccountLocked):
		authFlowWriteError(w, http.StatusLocked, "auth.account_locked", "Account is locked")
	default:
		authFlowWriteError(w, http.StatusInternalServerError, "password_reset.internal_error", "Password reset request failed")
	}
}

type passwordResetRequestPayload struct {
	Email string `json:"email"`
}

func (ph *passwordResetHTTP) request(w http.ResponseWriter, r *http.Request) {
	var req passwordResetRequestPayload
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !strings.Contains(email, "@") {
		authFlowWriteError(w, http.StatusBadRequest, "validation.email_required", "A valid email is required")
		return
	}
	ctx := r.Context()
	tx, err := ph.store.Pool().Begin(ctx)
	if err != nil {
		passwordResetWriteError(w, err)
		return
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	host := r.Host
	resolved, err := ceremony.ResolvePasswordResetContext(ctx, ph.store, tx, host, passwordResetRequestHints(r), ph.nowUTC())
	if err != nil {
		if errors.Is(err, ceremony.ErrPasswordResetContextAmbiguous) {
			// Fail closed but keep the anti-enumeration response uniform.
			_ = tx.Rollback(ctx)
			committed = true
			authFlowWriteJSON(w, http.StatusOK, map[string]any{"status": "accepted", "next_action": "check_email"})
			return
		}
		passwordResetWriteError(w, err)
		return
	}
	if resolved == nil {
		_ = tx.Rollback(ctx)
		committed = true
		authFlowWriteJSON(w, http.StatusOK, map[string]any{"status": "accepted", "next_action": "check_email"})
		return
	}
	requested, err := ceremony.RequestPasswordReset(ctx, ph.store, tx, ph.cfg, ceremony.PasswordResetRequestParams{
		ApplicationID: resolved.ApplicationID, AppSlug: resolved.AppSlug,
		RealmID: resolved.RealmID, TenantID: resolved.TenantID,
		Host: resolved.Host, Email: email,
	}, ph.nowUTC())
	if err != nil {
		if errors.Is(err, ceremony.ErrPasswordResetInvalid) {
			passwordResetWriteError(w, err)
			return
		}
		if errors.Is(err, ceremony.ErrMisconfigured) {
			passwordResetWriteError(w, err)
			return
		}
		passwordResetWriteError(w, err)
		return
	}
	if requested.Token == "" {
		_ = tx.Rollback(ctx)
		committed = true
		authFlowWriteJSON(w, http.StatusOK, map[string]any{"status": "accepted", "next_action": "check_email"})
		return
	}
	if err := tx.Commit(ctx); err != nil {
		passwordResetWriteError(w, err)
		return
	}
	committed = true
	if ph.notifier != nil {
		_ = ph.notifier.SendPasswordReset(ctx, notifier.PasswordReset{
			ApplicationID: requested.ApplicationID, ApplicationSlug: requested.AppSlug,
			RealmID: requested.RealmID, TenantID: requested.TenantID,
			AccountID: requested.AccountID, Email: requested.Email,
			ResetRef: requested.ResetRef, Token: requested.Token,
			RecoveryHost: requested.Host, ExpiresAt: requested.ExpiresAt,
		})
	}
	authFlowWriteJSON(w, http.StatusOK, map[string]any{"status": "accepted", "next_action": "check_email"})
}

type passwordResetConfirmPayload struct {
	ResetRef    string `json:"reset_ref"`
	ResetToken  string `json:"reset_token"`
	NewPassword string `json:"new_password"`
}

func (ph *passwordResetHTTP) confirm(w http.ResponseWriter, r *http.Request) {
	var req passwordResetConfirmPayload
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	req.ResetRef = strings.TrimSpace(req.ResetRef)
	req.ResetToken = strings.TrimSpace(req.ResetToken)
	req.NewPassword = strings.TrimSpace(req.NewPassword)
	if req.ResetRef == "" || req.ResetToken == "" || req.NewPassword == "" {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "reset_ref, reset_token, and new_password are required")
		return
	}
	ctx := r.Context()
	tx, err := ph.store.Pool().Begin(ctx)
	if err != nil {
		passwordResetWriteError(w, err)
		return
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	confirmed, err := ceremony.ConfirmPasswordReset(ctx, ph.store, tx, ph.cfg, ceremony.PasswordResetConfirmParams{
		ResetRef: req.ResetRef, ResetToken: req.ResetToken, NewPassword: req.NewPassword,
	}, ph.nowUTC())
	if err != nil {
		if passwordResetDomainReject(err) {
			_ = tx.Commit(ctx)
			committed = true
		}
		passwordResetWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		passwordResetWriteError(w, err)
		return
	}
	committed = true
	authFlowWriteJSON(w, http.StatusOK, map[string]any{
		"status": confirmed.Status, "next_action": confirmed.NextAction, "login_url": confirmed.LoginURL,
	})
}
