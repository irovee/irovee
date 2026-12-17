package api

// Wave-3b MFA HTTP handlers (plain net/http funcs, pilot style like
// api/jwks.go). Mounted by MountMFA; api.gen.go and route registries
// are untouched. Tenant and subject come exclusively from the
// authenticated httpx token claims in request context (fail closed);
// client-supplied tenant fields in JSON bodies are rejected.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// MFAHandlerConfig configures ceremony secrets and clock for the
// mounted MFA routes.
type MFAHandlerConfig struct {
	Ceremony ceremony.Config
	Now      func() time.Time
}

type mfaHTTP struct {
	store *store.Store
	cfg   ceremony.Config
	now   func() time.Time
}

// MountMFA registers the wave-3b MFA routes on mux.
func (h *Handler) MountMFA(mux *http.ServeMux, cfg MFAHandlerConfig) {
	mh := &mfaHTTP{store: h.store, cfg: cfg.Ceremony, now: cfg.Now}
	if mh.now == nil {
		mh.now = func() time.Time { return time.Now().UTC() }
	}
	mux.HandleFunc("POST /v1/mfa/enroll", mh.enroll)
	mux.HandleFunc("POST /v1/mfa/challenge", mh.challenge)
	mux.HandleFunc("POST /v1/mfa/verify", mh.verify)
	mux.HandleFunc("POST /v1/mfa/recovery-codes", mh.recoveryCodes)
	mux.HandleFunc("GET /v1/mfa/factors", mh.listFactors)
	mux.HandleFunc("PATCH /v1/mfa/factors/{id}", mh.renameFactor)
	mux.HandleFunc("DELETE /v1/mfa/factors/{id}", mh.revokeFactor)
	mux.HandleFunc("GET /v1/mfa/policy", mh.getPolicy)
	mux.HandleFunc("PUT /v1/mfa/policy", mh.upsertPolicy)
	mux.HandleFunc("GET /v1/mfa/policy/evaluation", mh.evaluatePolicy)
}

func (mh *mfaHTTP) nowUTC() time.Time { return mh.now().UTC() }

func mfaHTTPPrincipal(r *http.Request, requireSubject bool) (tenantID, subject string, ok bool) {
	claims, found := httpx.ClaimsFromContext(r.Context())
	if !found || claims == nil {
		return "", "", false
	}
	tenant, err := httpx.ParseTenantID(strings.TrimSpace(claims.TenantID))
	if err != nil {
		return "", "", false
	}
	subject = strings.TrimSpace(claims.Subject)
	if requireSubject {
		if subject == "" {
			return "", "", false
		}
		if _, err := httpx.ParseTenantID(subject); err != nil {
			return "", "", false
		}
	}
	return tenant.String(), subject, true
}

func mfaDecodeJSON(r *http.Request, dst any) error {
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
		return nil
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

func mfaWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, v)
}

func mfaHTTPError(w http.ResponseWriter, status int, code, message string) {
	mfaWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func mfaWriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		mfaHTTPError(w, http.StatusInternalServerError, "mfa.misconfigured", "MFA configuration error")
	case errors.Is(err, ceremony.ErrAccountLocked):
		mfaHTTPError(w, http.StatusLocked, "auth.account_locked", "Account is locked")
	case errors.Is(err, ceremony.ErrTooManyAttempts):
		mfaHTTPError(w, http.StatusTooManyRequests, "rate_limit_exceeded", "Too many MFA attempts")
	case errors.Is(err, ceremony.ErrMFAFactorExists):
		mfaHTTPError(w, http.StatusConflict, "mfa.factor_exists", "Active MFA factor already exists")
	case errors.Is(err, ceremony.ErrMFAFactorNotFound):
		mfaHTTPError(w, http.StatusNotFound, "mfa.factor_not_found", "MFA factor not found")
	case errors.Is(err, ceremony.ErrMFAReplay):
		mfaHTTPError(w, http.StatusUnauthorized, "mfa.code_replayed", "MFA code already used")
	case errors.Is(err, ceremony.ErrMFAInvalidCode):
		mfaHTTPError(w, http.StatusUnauthorized, "mfa.invalid_factor", "Invalid MFA code")
	case errors.Is(err, ceremony.ErrMFAChallengeInvalid):
		mfaHTTPError(w, http.StatusUnauthorized, "mfa.challenge_invalid", "MFA challenge invalid")
	case errors.Is(err, ceremony.ErrMFAChallengeExpired):
		mfaHTTPError(w, http.StatusUnauthorized, "mfa.step_up_expired", "MFA challenge expired")
	case errors.Is(err, ceremony.ErrMFAUnsupportedFactor), errors.Is(err, ceremony.ErrMFAPolicyInvalid):
		mfaHTTPError(w, http.StatusBadRequest, "mfa.invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrAccountInactive):
		mfaHTTPError(w, http.StatusForbidden, "auth.account_inactive", "Account is not active")
	default:
		if strings.Contains(err.Error(), "tenant membership required") {
			mfaHTTPError(w, http.StatusForbidden, "tenant.membership_required", "Tenant membership required")
			return
		}
		mfaHTTPError(w, http.StatusInternalServerError, "mfa.internal_error", "MFA request failed")
	}
}

// mfaDomainReject reports ceremony rejections whose failure-accounting
// writes (attempt count, lockout) must be committed before returning the
// error to the client.
func mfaDomainReject(err error) bool {
	for _, target := range []error{
		ceremony.ErrAccountLocked, ceremony.ErrMFAInvalidCode, ceremony.ErrMFAReplay,
		ceremony.ErrMFAChallengeInvalid, ceremony.ErrMFAChallengeExpired,
		ceremony.ErrTooManyAttempts, ceremony.ErrAccountInactive, ceremony.ErrMFAFactorNotFound,
	} {
		if errors.Is(err, target) {
			return true
		}
	}
	return false
}

type mfaEnrollRequest struct {
	DisplayName string `json:"display_name"`
}

func (mh *mfaHTTP) enroll(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req mfaEnrollRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.EnrollMFATOTP(ctx, mh.store, tx, mh.cfg, ceremony.MFAEnrollParams{
		TenantID: tenantID, AccountID: subject, Email: subject, DisplayName: req.DisplayName,
	}, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusCreated, result)
}

type mfaChallengeRequest struct {
	FactorID string `json:"factor_id"`
	Purpose  string `json:"purpose"`
}

func (mh *mfaHTTP) challenge(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req mfaChallengeRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.CreateMFAChallenge(ctx, mh.store, tx, mh.cfg, tenantID, subject, req.FactorID, req.Purpose, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusCreated, result)
}

type mfaVerifyRequest struct {
	ChallengeID string `json:"challenge_id"`
	FactorID    string `json:"factor_id"`
	Code        string `json:"code"`
}

func (mh *mfaHTTP) verify(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req mfaVerifyRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	ip := ""
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		ip = host
	} else {
		ip = r.RemoteAddr
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.VerifyMFAChallenge(ctx, mh.store, tx, mh.cfg, ceremony.MFAVerifyParams{
		TenantID: tenantID, AccountID: subject, ChallengeID: req.ChallengeID,
		FactorID: req.FactorID, Code: req.Code, IPAddress: ip,
	}, mh.nowUTC())
	if err != nil {
		if mfaDomainReject(err) {
			_ = tx.Commit(ctx)
		}
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (mh *mfaHTTP) recoveryCodes(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.GenerateMFARecoveryCodes(ctx, mh.store, tx, mh.cfg, tenantID, subject, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusCreated, result)
}

func (mh *mfaHTTP) listFactors(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	items, err := ceremony.ListMFAAuthenticators(r.Context(), mh.store, mh.store.Pool(), mh.cfg, tenantID, subject)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type mfaRenameRequest struct {
	Nickname string `json:"nickname"`
}

func (mh *mfaHTTP) renameFactor(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req mfaRenameRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	id := strings.TrimSpace(r.PathValue("id"))
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.RenameMFAAuthenticator(ctx, mh.store, tx, mh.cfg, tenantID, subject, id, req.Nickname, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

type mfaRevokeRequest struct {
	Reason string `json:"reason"`
}

func (mh *mfaHTTP) revokeFactor(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req mfaRevokeRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		req.Reason = strings.TrimSpace(r.URL.Query().Get("reason"))
	}
	if req.Reason == "" {
		req.Reason = "self_delete"
	}
	id := strings.TrimSpace(r.PathValue("id"))
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	result, err := ceremony.RevokeMFAAuthenticator(ctx, mh.store, tx, mh.cfg, tenantID, subject, subject, id, req.Reason, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, result)
}

func (mh *mfaHTTP) getPolicy(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := mfaHTTPPrincipal(r, false)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	resp, err := ceremony.GetMFAPolicy(r.Context(), mh.store, mh.store.Pool(), tenantID, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, resp)
}

func (mh *mfaHTTP) upsertPolicy(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	var req ceremony.MFAPolicyRequest
	if err := mfaDecodeJSON(r, &req); err != nil {
		mfaHTTPError(w, http.StatusBadRequest, "validation.invalid_body", "Invalid request body")
		return
	}
	ctx := r.Context()
	tx, err := mh.store.Pool().Begin(ctx)
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	defer func() { _ = tx.Rollback(ctx) }()
	resp, err := ceremony.UpsertMFAPolicy(ctx, mh.store, tx, tenantID, subject, req, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, resp)
}

func (mh *mfaHTTP) evaluatePolicy(w http.ResponseWriter, r *http.Request) {
	tenantID, subject, ok := mfaHTTPPrincipal(r, true)
	if !ok {
		mfaHTTPError(w, http.StatusUnauthorized, "auth.unauthorized", "authenticated token context required")
		return
	}
	eval, err := ceremony.EvaluateMFAPolicy(r.Context(), mh.store, mh.store.Pool(), tenantID, subject, mh.nowUTC())
	if err != nil {
		mfaWriteError(w, err)
		return
	}
	mfaWriteJSON(w, http.StatusOK, eval)
}
