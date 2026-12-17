package api

// Email-verification HTTP handlers (plain net/http funcs, pilot style
// like MFA/WebAuthn). Mounted explicitly via MountEmailVerification;
// generated api.gen.go and route registries are untouched.
//
// Issue/resend requires authenticated token claims and resolves the
// account identifier, application, and realm server-side. Request
// bodies accept only the email field: all tenant/account/application/
// realm authority keys are rejected before decoding. Raw codes are
// delivered only through the notifier port, never in HTTP responses.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
	"github.com/irovee/irovee/modules/auth/store"
)

// EmailVerificationHandlerConfig configures ceremony secrets, notifier
// delivery, clock, and resend rate-limit for the mounted routes.
type EmailVerificationHandlerConfig struct {
	Ceremony     ceremony.Config
	Notifier     notifier.EmailVerificationNotifier
	Now          func() time.Time
	ResendLimit  int
	ResendWindow time.Duration
}

type emailVerificationHTTP struct {
	store        *store.Store
	cfg          ceremony.Config
	notifier     notifier.EmailVerificationNotifier
	now          func() time.Time
	resendLimit  int
	resendWindow time.Duration
}

// MountEmailVerification registers the legacy and /v1-prefixed
// email-verification routes on mux.
func (h *Handler) MountEmailVerification(mux *http.ServeMux, cfg EmailVerificationHandlerConfig) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	if cfg.Ceremony.TokenSecret == "" && h.ceremonyCfg.TokenSecret != "" {
		cfg.Ceremony = h.ceremonyCfg
	}
	eh := &emailVerificationHTTP{
		store: h.store, cfg: cfg.Ceremony, notifier: cfg.Notifier,
		now: cfg.Now, resendLimit: cfg.ResendLimit, resendWindow: cfg.ResendWindow,
	}
	if eh.now == nil {
		eh.now = func() time.Time { return time.Now().UTC() }
	}
	for _, prefix := range []string{"", "/v1"} {
		mux.HandleFunc(prefix+"/email-verifications/resend-for-host", eh.resend)
		mux.HandleFunc(prefix+"/email-verifications/verify-by-ref", eh.verify)
	}
}

func (eh *emailVerificationHTTP) nowUTC() time.Time { return eh.now().UTC() }

var authFlowForbiddenBodyKeys = map[string]struct{}{
	"tenant_id":                 {},
	"account_id":                {},
	"user_id":                   {},
	"subject":                   {},
	"membership_id":             {},
	"application_membership_id": {},
	"application_id":            {},
	"app_id":                    {},
	"realm_id":                  {},
	"scope_type":                {},
	"platform_admin":            {},
	"partner_admin":             {},
}

func authFlowBodyHasForbiddenKey(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			normalized := strings.ToLower(strings.TrimSpace(key))
			if _, forbidden := authFlowForbiddenBodyKeys[normalized]; forbidden {
				return true
			}
			if authFlowBodyHasForbiddenKey(child) {
				return true
			}
		}
	case []any:
		for _, child := range v {
			if authFlowBodyHasForbiddenKey(child) {
				return true
			}
		}
	}
	return false
}

func authFlowDecodeJSON(r *http.Request, dst any) error {
	const maxBody = 1 << 20
	if r == nil || r.Body == nil {
		return errors.New("request body is required")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(raw) > maxBody {
		return errors.New("request body too large")
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return errors.New("request body is required")
	}
	var generic any
	if err := json.Unmarshal(raw, &generic); err != nil {
		return errors.New("invalid JSON body")
	}
	if authFlowBodyHasForbiddenKey(generic) {
		return errors.New("authority fields are forbidden in request bodies")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("invalid request body")
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}

func authFlowWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func authFlowWriteError(w http.ResponseWriter, status int, code, message string) {
	authFlowWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func authFlowUUIDLike(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func emailVerificationPrincipal(r *http.Request) (accountID, realmID, appID, tenantID string, ok bool) {
	claims, found := httpx.ClaimsFromContext(r.Context())
	if !found || claims == nil {
		return "", "", "", "", false
	}
	accountID = strings.TrimSpace(claims.Subject)
	if !authFlowUUIDLike(accountID) {
		return "", "", "", "", false
	}
	realmID = strings.TrimSpace(claims.RealmID)
	if realmID != "" && !authFlowUUIDLike(realmID) {
		return "", "", "", "", false
	}
	appID = strings.TrimSpace(claims.AppID)
	if appID != "" && !authFlowUUIDLike(appID) {
		return "", "", "", "", false
	}
	tenantID = strings.TrimSpace(claims.TenantID)
	if tenantID != "" && !authFlowUUIDLike(tenantID) {
		return "", "", "", "", false
	}
	return accountID, realmID, appID, tenantID, true
}

func emailVerificationDomainReject(err error) bool {
	for _, target := range []error{
		ceremony.ErrTokenConsumed, ceremony.ErrTokenExpired, ceremony.ErrTokenMismatch,
		ceremony.ErrTooManyAttempts, ceremony.ErrIdentifierChanged,
		ceremony.ErrAccountInactive, ceremony.ErrAccountLocked, ceremony.ErrIdentifierBlocked,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func emailVerificationWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		authFlowWriteError(w, http.StatusInternalServerError, "email_verification.misconfigured", "Email verification configuration error")
	case errors.Is(err, ceremony.ErrEmailVerificationInvalid):
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid email verification request")
	case errors.Is(err, ceremony.ErrTokenUnknown):
		authFlowWriteError(w, http.StatusBadRequest, "verification.invalid_code", "Verification code is invalid")
	case errors.Is(err, ceremony.ErrTokenMismatch):
		authFlowWriteError(w, http.StatusBadRequest, "verification.invalid_code", "Verification code is invalid")
	case errors.Is(err, ceremony.ErrTokenExpired):
		authFlowWriteError(w, http.StatusBadRequest, "verification.expired_code", "Verification code has expired")
	case errors.Is(err, ceremony.ErrTokenConsumed):
		authFlowWriteError(w, http.StatusBadRequest, "verification.invalid_code", "Verification code has already been used")
	case errors.Is(err, ceremony.ErrTooManyAttempts):
		authFlowWriteError(w, http.StatusTooManyRequests, "verification.too_many_attempts", "Too many verification attempts")
	case errors.Is(err, ceremony.ErrIdentifierChanged):
		authFlowWriteError(w, http.StatusConflict, "verification.identifier_changed", "Account identifier changed")
	case errors.Is(err, ceremony.ErrRateLimited):
		authFlowWriteError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many verification resend requests")
	case errors.Is(err, ceremony.ErrIdentifierBlocked):
		authFlowWriteError(w, http.StatusForbidden, "auth.identifier_blocked", "Identifier is blocked")
	case errors.Is(err, ceremony.ErrAccountInactive):
		authFlowWriteError(w, http.StatusForbidden, "auth.account_inactive", "Account is not active")
	case errors.Is(err, ceremony.ErrAccountLocked):
		authFlowWriteError(w, http.StatusLocked, "auth.account_locked", "Account is locked")
	default:
		authFlowWriteError(w, http.StatusInternalServerError, "email_verification.internal_error", "Email verification request failed")
	}
}

type emailVerificationResendRequest struct {
	Email string `json:"email"`
}

func (eh *emailVerificationHTTP) resend(w http.ResponseWriter, r *http.Request) {
	accountID, realmID, appID, tenantID, ok := emailVerificationPrincipal(r)
	if !ok {
		authFlowWriteError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req emailVerificationResendRequest
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || !strings.Contains(req.Email, "@") {
		authFlowWriteError(w, http.StatusBadRequest, "validation.email_required", "A valid email is required")
		return
	}
	ctx := r.Context()
	tx, err := eh.store.Pool().Begin(ctx)
	if err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if realmID == "" {
		account, err := eh.store.LookupAccount(ctx, tx, accountID)
		if err != nil {
			emailVerificationWriteError(w, err)
			return
		}
		if account == nil {
			emailVerificationWriteError(w, ceremony.ErrTokenUnknown)
			return
		}
		realmID = account.RealmID
	}
	var appCtx *store.EmailVerificationApplicationContext
	if appID == "" && tenantID != "" {
		appCtx, err = eh.store.EmailVerificationResolveTenantApplication(ctx, tx, tenantID, realmID)
		if err == nil && appCtx == nil {
			appCtx, err = eh.store.EmailVerificationResolveApplication(ctx, tx, realmID, "")
		}
	} else {
		appCtx, err = eh.store.EmailVerificationResolveApplication(ctx, tx, realmID, appID)
	}
	if err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	if appCtx == nil {
		authFlowWriteError(w, http.StatusBadRequest, "email_verification.application_unavailable", "Application context is unavailable")
		return
	}
	if tenantID == "" {
		tenantID = appCtx.TenantID
	}
	issued, err := ceremony.IssueEmailVerificationCode(ctx, eh.store, tx, eh.cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: appCtx.ApplicationID, AppSlug: appCtx.AppSlug, RealmID: appCtx.RealmID,
		TenantID: tenantID, AccountID: accountID, Email: req.Email,
		ResendLimit: eh.resendLimit, ResendWindow: eh.resendWindow,
	}, eh.nowUTC())
	if err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	if eh.notifier != nil {
		if err := eh.notifier.SendEmailVerification(ctx, notifier.EmailVerification{
			ApplicationID: issued.ApplicationID, AppSlug: issued.AppSlug, RealmID: issued.RealmID,
			AccountID: issued.AccountID, VerificationRef: issued.VerificationRef, Email: issued.Email,
			Code: issued.Code, Purpose: issued.Purpose, ExpiresAt: issued.ExpiresAt,
		}); err != nil {
			authFlowWriteError(w, http.StatusBadGateway, "auth.email_verification_notification_failed", "Email verification notification failed")
			return
		}
	}
	authFlowWriteJSON(w, http.StatusOK, map[string]any{
		"status": "accepted", "next_action": "check_email", "verification_ref": issued.VerificationRef,
	})
}

type emailVerificationVerifyRequest struct {
	VerificationRef string `json:"verification_ref"`
	Code            string `json:"code"`
}

func (eh *emailVerificationHTTP) verify(w http.ResponseWriter, r *http.Request) {
	var req emailVerificationVerifyRequest
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	req.VerificationRef = strings.TrimSpace(req.VerificationRef)
	req.Code = strings.TrimSpace(req.Code)
	if req.VerificationRef == "" || req.Code == "" {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "verification_ref and code are required")
		return
	}
	ctx := r.Context()
	tx, err := eh.store.Pool().Begin(ctx)
	if err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	verified, err := ceremony.VerifyEmailVerificationCode(ctx, eh.store, tx, eh.cfg, ceremony.EmailVerificationVerifyParams{
		VerificationRef: req.VerificationRef, Code: req.Code,
	}, eh.nowUTC())
	if err != nil {
		if emailVerificationDomainReject(err) {
			_ = tx.Commit(ctx)
			committed = true
		}
		emailVerificationWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		emailVerificationWriteError(w, err)
		return
	}
	committed = true
	authFlowWriteJSON(w, http.StatusOK, map[string]any{
		"status": "verified", "application_id": verified.ApplicationID,
		"account_id": verified.AccountID, "next_action": "login",
	})
}
