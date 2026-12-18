package api

// Wave-3b WebAuthn/passkey HTTP handlers (plain net/http funcs, pilot
// style like api/jwks.go). Mounted by MountWebAuthn; api.gen.go and
// route registries are untouched. Tenant comes from authenticated
// httpx token claims (fail closed); request bodies containing a
// tenant_id key are rejected.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	webAuthnBindingHeader   = "X-WebAuthn-Binding"
	webAuthnChallengeHeader = "X-WebAuthn-Challenge-ID"
	webAuthnNicknameHeader  = "X-Passkey-Nickname"
	oauthClientHeader       = "X-OAuth-Client-ID"
)

// WebAuthnHandlerConfig configures ceremony secrets, relying party, and
// clock for the mounted passkey routes.
type WebAuthnHandlerConfig struct {
	Ceremony ceremony.Config
	WebAuthn ceremony.WebAuthnConfig
	Now      func() time.Time
}

type webAuthnHTTP struct {
	store *store.Store
	cfg   ceremony.Config
	wcfg  ceremony.WebAuthnConfig
	now   func() time.Time
}

// MountWebAuthn registers the wave-3b passkey routes on mux.
func (h *Handler) MountWebAuthn(mux *http.ServeMux, cfg WebAuthnHandlerConfig) {
	wh := &webAuthnHTTP{store: h.store, cfg: cfg.Ceremony, wcfg: cfg.WebAuthn, now: cfg.Now}
	if wh.now == nil {
		wh.now = func() time.Time { return time.Now().UTC() }
	}
	mux.HandleFunc("POST /v1/webauthn/register/begin", wh.registerBegin)
	mux.HandleFunc("POST /v1/webauthn/register/finish", wh.registerFinish)
	mux.HandleFunc("POST /v1/webauthn/authenticate/begin", wh.authenticateBegin)
	mux.HandleFunc("POST /v1/webauthn/authenticate/finish", wh.authenticateFinish)
	mux.HandleFunc("GET /v1/webauthn/credentials", wh.listCredentials)
	mux.HandleFunc("PATCH /v1/webauthn/credentials/{id}", wh.renameCredential)
	mux.HandleFunc("DELETE /v1/webauthn/credentials/{id}", wh.revokeCredential)
}

func (wh *webAuthnHTTP) nowUTC() time.Time { return wh.now().UTC() }

func webauthnWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		mfaHTTPError(w, http.StatusInternalServerError, "webauthn.misconfigured", "WebAuthn configuration error")
	case errors.Is(err, ceremony.ErrAccountLocked):
		mfaHTTPError(w, http.StatusLocked, "auth.account_locked", "Account is locked")
	case errors.Is(err, ceremony.ErrTooManyAttempts):
		mfaHTTPError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many passkey attempts")
	case errors.Is(err, ceremony.ErrPasskeyCredentialMissing):
		mfaHTTPError(w, http.StatusNotFound, "passkey.not_found", "Passkey not found")
	case errors.Is(err, ceremony.ErrPasskeyCredentialDuplicate):
		mfaHTTPError(w, http.StatusConflict, "passkey.duplicate_credential", "Passkey credential already registered")
	case errors.Is(err, ceremony.ErrPasskeyChallengeInvalid), errors.Is(err, ceremony.ErrPasskeyChallengeExpired):
		mfaHTTPError(w, http.StatusUnauthorized, "passkey.challenge_invalid", "Passkey challenge invalid")
	case errors.Is(err, ceremony.ErrPasskeyClonedAuthenticator):
		mfaHTTPError(w, http.StatusUnauthorized, "passkey.cloned_authenticator", "Passkey sign counter regression detected")
	case errors.Is(err, ceremony.ErrPasskeyVerificationFailed):
		mfaHTTPError(w, http.StatusUnauthorized, "passkey.verification_failed", "Passkey verification failed")
	case errors.Is(err, ceremony.ErrPasskeyAttestationUnsupported):
		mfaHTTPError(w, http.StatusBadRequest, "passkey.attestation_unsupported", "Passkey attestation format unsupported")
	case errors.Is(err, ceremony.ErrPasskeyInvalidResponse),
		errors.Is(err, ceremony.ErrPasskeyBindingInvalid),
		errors.Is(err, ceremony.ErrPasskeyClientRequired):
		mfaHTTPError(w, http.StatusBadRequest, "passkey.invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrPasskeyUserInvalid), errors.Is(err, ceremony.ErrAccountInactive):
		mfaHTTPError(w, http.StatusForbidden, "passkey.user_not_eligible", "Passkey user not eligible")
	default:
		if strings.Contains(err.Error(), "tenant membership required") {
			mfaHTTPError(w, http.StatusForbidden, "tenant.membership_required", "Tenant membership required")
			return
		}
		mfaHTTPError(w, http.StatusInternalServerError, "webauthn.internal_error", "WebAuthn request failed")
	}
}

func webauthnDomainReject(err error) bool {
	for _, target := range []error{
		ceremony.ErrAccountLocked, ceremony.ErrTooManyAttempts, ceremony.ErrAccountInactive,
		ceremony.ErrPasskeyChallengeInvalid, ceremony.ErrPasskeyChallengeExpired,
		ceremony.ErrPasskeyCredentialMissing, ceremony.ErrPasskeyCredentialDuplicate,
		ceremony.ErrPasskeyUserInvalid, ceremony.ErrPasskeyVerificationFailed,
		ceremony.ErrPasskeyClonedAuthenticator, ceremony.ErrPasskeyAttestationUnsupported,
		ceremony.ErrPasskeyInvalidResponse, ceremony.ErrPasskeyBindingInvalid,
		ceremony.ErrPasskeyClientRequired,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

func webauthnBodyHasTenantKey(value any) bool {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			if strings.EqualFold(strings.TrimSpace(key), "tenant_id") {
				return true
			}
			if webauthnBodyHasTenantKey(child) {
				return true
			}
		}
	case []any:
		for _, child := range v {
			if webauthnBodyHasTenantKey(child) {
				return true
			}
		}
	}
	return false
}

func webauthnDecodeBody(r *http.Request, dst any) error {
	const maxBody = 1 << 20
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
		return err
	}
	if webauthnBodyHasTenantKey(generic) {
		return errors.New("tenant fields are forbidden in request bodies")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}

func webauthnRequireTenant(w http.ResponseWriter, r *http.Request, requireSubject bool) (tenantID, subject string, ok bool) {
	tenantID, subject, ok = mfaHTTPPrincipal(r, requireSubject)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
	}
	return tenantID, subject, ok
}

func (wh *webAuthnHTTP) registerBegin(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := webauthnRequireTenant(w, r, true)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.BeginWebAuthnRegistration(ctx, wh.store, tx, wh.cfg, wh.wcfg,
		tenantID, subject, r.Header.Get(webAuthnBindingHeader), wh.nowUTC())
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (wh *webAuthnHTTP) registerFinish(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := webauthnRequireTenant(w, r, true)
	if !ok {
		return
	}
	var response ceremony.WebAuthnRegistrationResponse
	if err := webauthnDecodeBody(r, &response); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid passkey registration response")
		return
	}
	nickname := r.Header.Get(webAuthnNicknameHeader)
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.FinishWebAuthnRegistration(ctx, wh.store, tx, wh.cfg, wh.wcfg, ceremony.WebAuthnRegisterFinishParams{
		TenantID: tenantID, UserID: subject,
		ChallengeID: r.Header.Get(webAuthnChallengeHeader),
		Binding:     r.Header.Get(webAuthnBindingHeader),
		Nickname:    nickname,
		Response:    response,
	}, wh.nowUTC())
	if err != nil {
		if webauthnDomainReject(err) {
			_ = tx.Commit(ctx)
		}
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusCreated, result)
}

func (wh *webAuthnHTTP) authenticateBegin(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := webauthnRequireTenant(w, r, false)
	if !ok {
		return
	}
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.BeginWebAuthnAuthentication(ctx, wh.store, tx, wh.cfg, wh.wcfg,
		tenantID, r.Header.Get(webAuthnBindingHeader), r.Header.Get(oauthClientHeader), wh.nowUTC())
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (wh *webAuthnHTTP) authenticateFinish(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := webauthnRequireTenant(w, r, false)
	if !ok {
		return
	}
	var response ceremony.WebAuthnAssertionResponse
	if err := webauthnDecodeBody(r, &response); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid passkey authentication response")
		return
	}
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.FinishWebAuthnAuthentication(ctx, wh.store, tx, wh.cfg, wh.wcfg, ceremony.WebAuthnAuthenticateParams{
		TenantID: tenantID, ChallengeID: r.Header.Get(webAuthnChallengeHeader),
		Binding: r.Header.Get(webAuthnBindingHeader), ClientID: r.Header.Get(oauthClientHeader),
		Response: response,
	}, wh.nowUTC())
	if err != nil {
		if webauthnDomainReject(err) {
			_ = tx.Commit(ctx)
		}
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (wh *webAuthnHTTP) listCredentials(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := webauthnRequireTenant(w, r, true)
	if !ok {
		return
	}
	items, err := ceremony.ListWebAuthnCredentials(r.Context(), wh.store, wh.store.Pool(), wh.cfg, tenantID, subject, wh.nowUTC())
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type webauthnRenameRequest struct {
	Nickname string `json:"nickname"`
}

func (wh *webAuthnHTTP) renameCredential(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := webauthnRequireTenant(w, r, true)
	if !ok {
		return
	}
	var req webauthnRenameRequest
	if err := webauthnDecodeBody(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid rename request")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.RenameWebAuthnCredential(ctx, wh.store, tx, wh.cfg, tenantID, subject, id, req.Nickname, wh.nowUTC())
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (wh *webAuthnHTTP) revokeCredential(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := webauthnRequireTenant(w, r, true)
	if !ok {
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	ctx := r.Context()
	tx, err := wh.store.Pool().Begin(ctx)
	if err != nil {
		webauthnWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := ceremony.RevokeWebAuthnCredential(ctx, wh.store, tx, wh.cfg, tenantID, subject, id, wh.nowUTC()); err != nil {
		webauthnWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		webauthnWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, map[string]string{"status": "revoked"})
}
