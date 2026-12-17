package api

// Mobile phone-OTP HTTP handlers (plain net/http funcs, pilot style).
// Mounted via MountMobileAuth; generated api.gen.go untouched.
//
// Bodies accept only phone/code/client_id. Tenant/account/application/
// realm authority selectors are rejected before decoding; any context
// comes from authenticated token claims (optional) or server-side
// verified-phone membership resolution. Codes are sent through the
// notifier port, never returned in responses.

import (
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
	"github.com/irovee/irovee/modules/auth/store"
)

// MobileAuthHandlerConfig configures ceremony secrets, notifier, clock,
// and send rate-limit for the mounted mobile-auth routes.
type MobileAuthHandlerConfig struct {
	Ceremony   ceremony.Config
	Notifier   notifier.MobileOTPNotifier
	Now        func() time.Time
	SendLimit  int
	SendWindow time.Duration
}

type mobileAuthHTTP struct {
	store      *store.Store
	cfg        ceremony.Config
	notifier   notifier.MobileOTPNotifier
	now        func() time.Time
	sendLimit  int
	sendWindow time.Duration
}

// MountMobileAuth registers the legacy and /v1-prefixed mobile OAuth
// routes on mux.
func (h *Handler) MountMobileAuth(mux *http.ServeMux, cfg MobileAuthHandlerConfig) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	if cfg.Ceremony.TokenSecret == "" && h.ceremonyCfg.TokenSecret != "" {
		cfg.Ceremony = h.ceremonyCfg
	}
	mh := &mobileAuthHTTP{
		store: h.store, cfg: cfg.Ceremony, notifier: cfg.Notifier,
		now: cfg.Now, sendLimit: cfg.SendLimit, sendWindow: cfg.SendWindow,
	}
	if mh.now == nil {
		mh.now = func() time.Time { return time.Now().UTC() }
	}
	for _, prefix := range []string{"", "/v1"} {
		mux.HandleFunc(prefix+"/oauth/mobile/request-code", mh.requestCode)
		mux.HandleFunc(prefix+"/oauth/mobile/verify-code", mh.verifyCode)
	}
}

func (mh *mobileAuthHTTP) nowUTC() time.Time { return mh.now().UTC() }

type mobileAuthTokenHints struct {
	tenantID, applicationID, realmID, accountID, clientID string
}

func mobileAuthHintsFromRequest(r *http.Request, bodyClientID string) mobileAuthTokenHints {
	var hints mobileAuthTokenHints
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if ok && claims != nil {
		if v := strings.TrimSpace(claims.TenantID); authFlowUUIDLike(v) {
			hints.tenantID = v
		}
		if v := strings.TrimSpace(claims.AppID); authFlowUUIDLike(v) {
			hints.applicationID = v
		}
		if v := strings.TrimSpace(claims.RealmID); authFlowUUIDLike(v) {
			hints.realmID = v
		}
		if v := strings.TrimSpace(claims.Subject); authFlowUUIDLike(v) {
			hints.accountID = v
		}
		if v := strings.TrimSpace(claims.ClientID); authFlowUUIDLike(v) {
			hints.clientID = v
		}
	}
	if v := strings.TrimSpace(bodyClientID); v != "" {
		hints.clientID = v
	}
	return hints
}

func mobileAuthDomainReject(err error) bool {
	for _, target := range []error{
		ceremony.ErrTokenUnknown, ceremony.ErrTokenConsumed, ceremony.ErrTokenExpired,
		ceremony.ErrTokenMismatch, ceremony.ErrTooManyAttempts, ceremony.ErrRateLimited,
		ceremony.ErrAccountInactive, ceremony.ErrAccountLocked, ceremony.ErrIdentifierBlocked,
		ceremony.ErrMobileAuthAmbiguous, ceremony.ErrMobileAuthClientInvalid,
		ceremony.ErrMobileAuthPhoneInvalid,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func mobileAuthWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		authFlowWriteError(w, http.StatusInternalServerError, "mobile_auth.misconfigured", "Mobile auth configuration error")
	case errors.Is(err, ceremony.ErrMobileAuthPhoneInvalid), errors.Is(err, ceremony.ErrMobileAuthAmbiguous),
		errors.Is(err, ceremony.ErrMobileAuthClientInvalid):
		authFlowWriteError(w, http.StatusBadRequest, "auth.invalid_mobile_request", "Invalid mobile auth request")
	case errors.Is(err, ceremony.ErrTokenUnknown), errors.Is(err, ceremony.ErrTokenConsumed),
		errors.Is(err, ceremony.ErrTokenExpired), errors.Is(err, ceremony.ErrTokenMismatch):
		authFlowWriteError(w, http.StatusUnauthorized, "auth.invalid_mobile_code", "Invalid or expired mobile code")
	case errors.Is(err, ceremony.ErrTooManyAttempts):
		authFlowWriteError(w, http.StatusTooManyRequests, "auth.mobile_too_many_attempts", "Too many mobile code attempts")
	case errors.Is(err, ceremony.ErrRateLimited):
		authFlowWriteError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many mobile code requests")
	case errors.Is(err, ceremony.ErrIdentifierBlocked):
		authFlowWriteError(w, http.StatusForbidden, "auth.identifier_blocked", "Identifier is blocked")
	case errors.Is(err, ceremony.ErrAccountInactive):
		authFlowWriteError(w, http.StatusForbidden, "auth.account_inactive", "Account is not active")
	case errors.Is(err, ceremony.ErrAccountLocked):
		authFlowWriteError(w, http.StatusLocked, "auth.account_locked", "Account is locked")
	default:
		authFlowWriteError(w, http.StatusInternalServerError, "mobile_auth.internal_error", "Mobile auth request failed")
	}
}

type mobileAuthRequestCodePayload struct {
	Phone    string `json:"phone"`
	ClientID string `json:"client_id"`
}

func (mh *mobileAuthHTTP) requestCode(w http.ResponseWriter, r *http.Request) {
	var req mobileAuthRequestCodePayload
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	if req.Phone == "" {
		authFlowWriteError(w, http.StatusBadRequest, "validation.phone_required", "Phone is required")
		return
	}
	hints := mobileAuthHintsFromRequest(r, req.ClientID)
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mobileAuthWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.SendMobileAuthCode(ctx, mh.store, tx, mh.cfg, ceremony.MobileAuthSendParams{
		Phone: req.Phone, TenantID: hints.tenantID, ApplicationID: hints.applicationID,
		RealmID: hints.realmID, AccountID: hints.accountID, ClientID: hints.clientID,
		SendLimit: mh.sendLimit, SendWindow: mh.sendWindow,
	}, mh.nowUTC())
	if err != nil {
		if mobileAuthDomainReject(err) && !errors.Is(err, ceremony.ErrTokenUnknown) {
			_ = tx.Commit(ctx)
		}
		mobileAuthWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mobileAuthWriteError(w, err)
		return
	}
	if mh.notifier != nil {
		if err := mh.notifier.SendMobileOTP(ctx, notifier.MobileOTP{
			TenantID: result.TenantID, ApplicationID: result.ApplicationID,
			ClientID: result.ClientID, Phone: result.Phone,
			Code: result.Code, ExpiresAt: result.ExpiresAt,
		}); err != nil {
			authFlowWriteError(w, http.StatusBadGateway, "auth.mobile_notification_failed", "Mobile code notification failed")
			return
		}
	}
	authFlowWriteJSON(w, http.StatusOK, map[string]any{
		"status": "sent", "expires_in": result.ExpiresIn,
	})
}

type mobileAuthVerifyCodePayload struct {
	Phone    string `json:"phone"`
	Code     string `json:"code"`
	ClientID string `json:"client_id"`
}

func (mh *mobileAuthHTTP) verifyCode(w http.ResponseWriter, r *http.Request) {
	var req mobileAuthVerifyCodePayload
	if err := authFlowDecodeJSON(r, &req); err != nil {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	req.Phone = strings.TrimSpace(req.Phone)
	req.Code = strings.TrimSpace(req.Code)
	if req.Phone == "" || req.Code == "" {
		authFlowWriteError(w, http.StatusBadRequest, "validation.invalid_body", "phone and code are required")
		return
	}
	hints := mobileAuthHintsFromRequest(r, req.ClientID)
	ip := r.RemoteAddr
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mobileAuthWriteError(w, err)
		return
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	result, err := ceremony.VerifyMobileAuthCode(ctx, mh.store, tx, mh.cfg, ceremony.MobileAuthVerifyParams{
		Phone: req.Phone, Code: req.Code, TenantID: hints.tenantID,
		ApplicationID: hints.applicationID, RealmID: hints.realmID,
		AccountID: hints.accountID, ClientID: hints.clientID,
		IpAddress: ip, UserAgent: r.UserAgent(),
	}, mh.nowUTC())
	if err != nil {
		if mobileAuthDomainReject(err) {
			_ = tx.Commit(ctx)
			committed = true
		}
		mobileAuthWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mobileAuthWriteError(w, err)
		return
	}
	committed = true
	authFlowWriteJSON(w, http.StatusOK, map[string]any{
		"access_token": result.Session.SessionToken, "refresh_token": result.Session.RefreshToken,
		"token_type": "Bearer", "expires_in": result.ExpiresIn,
		"context_type": result.Context.ContextType,
	})
}
