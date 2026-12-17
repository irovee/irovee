package api

// Wave-5 partner hosted entry and public signup routes. Plain net/http
// handlers in the pilot style (api/oauth.go, api/hostedlogin.go), mounted
// explicitly through MountPartnerEntry so generated api.gen.go is untouched.
//
// Tenant/partner discipline: partner identity comes only from the exact
// registered entry host (app.<base>.customer_web / admin.<base>.admin_web);
// tenant authority comes only from server-side workspace discovery. JSON
// bodies are decoded strictly and reject unknown/authority fields such as
// tenant_id/partner_id/application_id.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	partnerSignupCookieName = "__Host-pm-partner-signup"
	partnerMaxBodyBytes     = 64 << 10
)

// PartnerEntryHTTPOptions wires ceremony secrets, the OTP notifier, and the
// in-process signup gateway into the public partner routes.
type PartnerEntryHTTPOptions struct {
	Ceremony ceremony.Config
	Issuer   string
	Notifier ceremony.PartnerEntryNotifier
	Gateway  ceremony.PartnerSignupGateway
	Now      func() time.Time
}

type partnerEntryHTTP struct {
	store  *ceremony.PartnerEntryService
	issuer string
	now    func() time.Time
}

// MountPartnerEntry registers the public partner entry / signup routes.
func (h *Handler) MountPartnerEntry(mux *http.ServeMux, opts PartnerEntryHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	gateway := opts.Gateway
	if gateway == nil {
		gateway = ceremony.NewInProcessPartnerSignupGateway()
	}
	serviceOpts := []ceremony.PartnerEntryOption{ceremony.WithPartnerSignupGateway(gateway)}
	if opts.Notifier != nil {
		serviceOpts = append(serviceOpts, ceremony.WithPartnerEntryNotifier(opts.Notifier))
	}
	if opts.Now != nil {
		serviceOpts = append(serviceOpts, ceremony.WithPartnerEntryClock(opts.Now))
	}
	svc, err := ceremony.NewPartnerEntryService(h.store, opts.Ceremony, serviceOpts...)
	if err != nil {
		return
	}
	pe := &partnerEntryHTTP{store: svc, issuer: opts.Issuer, now: opts.Now}
	if pe.now == nil {
		pe.now = func() time.Time { return time.Now().UTC() }
	}
	mux.HandleFunc("/v1/public/partner-entry/bootstrap", pe.bootstrap)
	mux.HandleFunc("/v1/public/partner-admin/bootstrap", pe.adminBootstrap)
	mux.HandleFunc("/v1/public/partner-entry/challenges", pe.requestCode)
	mux.HandleFunc("/v1/public/partner-entry/challenges/verify", pe.verifyCode)
	mux.HandleFunc("/v1/public/partner-entry/handoffs", pe.createHandoff)
	mux.HandleFunc("/v1/public/partner-entry/handoffs/consume", pe.consumeHandoff)
	mux.HandleFunc("/v1/public/partner-entry/offers", pe.offers)
	mux.HandleFunc("/v1/public/partner-entry/signup/challenges", pe.requestSignupCode)
	mux.HandleFunc("/v1/public/partner-entry/signup/challenges/verify", pe.verifySignupCode)
	mux.HandleFunc("/v1/public/partner-entry/signups", pe.createSignup)
	mux.HandleFunc("/v1/public/partner-entry/signups/", pe.signupStatus)
}

type partnerEntryCodeRequest struct {
	Email string `json:"email"`
}

type partnerEntryVerifyRequest struct {
	ChallengeID string `json:"challenge_id"`
	Code        string `json:"code"`
}

type partnerEntryHandoffRequest struct {
	ChallengeID  string `json:"challenge_id"`
	CustomerHost string `json:"customer_host"`
}

type partnerEntryConsumeRequest struct {
	Handoff string `json:"handoff"`
}

type partnerSignupCreateRequest struct {
	OfferVersionRef   string         `json:"offer_version_ref"`
	CustomerName      string         `json:"customer_name"`
	CustomerCode      string         `json:"customer_code"`
	AdministratorName string         `json:"administrator_name"`
	Branding          map[string]any `json:"branding,omitempty"`
}

func (pe *partnerEntryHTTP) bootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	out, err := pe.store.Bootstrap(r.Context(), partnerRequestHost(r))
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{
		"partner_name": out.PartnerName, "partner_slug": out.PartnerSlug,
		"entry_host": out.EntryHost, "branding": out.Branding,
		"signup_enabled": out.SignupEnabled, "signup_disabled_reason": out.SignupDisabledReason,
	})
}

func (pe *partnerEntryHTTP) adminBootstrap(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	out, err := pe.store.AdminBootstrap(r.Context(), partnerRequestHost(r), pe.issuer)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{
		"partner_ref": out.PartnerRef, "partner_name": out.PartnerName,
		"partner_slug": out.PartnerSlug, "application_id": out.ApplicationID,
		"application_slug": out.ApplicationSlug, "host": out.Host,
		"auth_issuer": out.AuthIssuer, "auth_client_id": out.AuthClientID,
		"auth_audience": out.AuthAudience, "branding": out.Branding,
	})
}

func (pe *partnerEntryHTTP) requestCode(w http.ResponseWriter, r *http.Request) {
	pe.handleRequestCode(w, r, false)
}

func (pe *partnerEntryHTTP) requestSignupCode(w http.ResponseWriter, r *http.Request) {
	pe.handleRequestCode(w, r, true)
}

func (pe *partnerEntryHTTP) handleRequestCode(w http.ResponseWriter, r *http.Request, signup bool) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerEntryCodeRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	host := partnerRequestHost(r)
	var id string
	var err error
	if signup {
		id, err = pe.store.RequestSignupCode(r.Context(), host, req.Email)
	} else {
		id, err = pe.store.RequestCode(r.Context(), host, req.Email)
	}
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusAccepted, map[string]any{
		"status": "accepted", "challenge_id": id, "expires_in_seconds": 600,
	})
}

func (pe *partnerEntryHTTP) verifyCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerEntryVerifyRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	rows, err := pe.store.Verify(r.Context(), req.ChallengeID, req.Code)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{"name": row.Name, "slug": row.Slug, "host": row.Host})
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"workspaces": items, "count": len(items)})
}

func (pe *partnerEntryHTTP) createHandoff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerEntryHandoffRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	raw, err := pe.store.CreateHandoff(r.Context(), req.ChallengeID, req.CustomerHost)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, map[string]any{"handoff": raw, "expires_in_seconds": 300})
}

func (pe *partnerEntryHTTP) consumeHandoff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerEntryConsumeRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	email, err := pe.store.ConsumeHandoff(r.Context(), partnerRequestHost(r), req.Handoff)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"email": email})
}

func (pe *partnerEntryHTTP) offers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	rows, err := pe.store.SignupOffers(r.Context(), partnerRequestHost(r))
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	if rows == nil {
		rows = []ceremony.PartnerSignupOffer{}
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"offers": rows})
}

func (pe *partnerEntryHTTP) verifySignupCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerEntryVerifyRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	raw, err := pe.store.VerifySignup(r.Context(), partnerRequestHost(r), req.ChallengeID, req.Code)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: partnerSignupCookieName, Value: raw, Path: "/", MaxAge: 900,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode,
	})
	partnerWriteJSON(w, http.StatusOK, map[string]any{"status": "verified", "expires_in_seconds": 900})
}

func (pe *partnerEntryHTTP) createSignup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var req partnerSignupCreateRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	cookie, err := r.Cookie(partnerSignupCookieName)
	if err != nil || strings.TrimSpace(cookie.Value) == "" {
		partnerWriteError(w, http.StatusUnauthorized, "auth.partner_signup.session_invalid", "signup session is invalid or expired")
		return
	}
	signup, out, err := pe.store.CreateSignup(r.Context(), partnerRequestHost(r), cookie.Value, r.Header.Get("Idempotency-Key"),
		ceremony.PartnerSignupEnrollmentRequest{
			OfferVersionRef: req.OfferVersionRef, CustomerName: req.CustomerName,
			CustomerCode: req.CustomerCode, AdministratorName: req.AdministratorName,
			Branding: req.Branding,
		})
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	body := map[string]any{"signup_ref": signup.ID, "status": out.Status}
	if len(out.Checkout) > 0 {
		body["checkout"] = out.Checkout
	}
	if out.CustomerURL != "" {
		body["customer_url"] = out.CustomerURL
	}
	partnerWriteJSON(w, http.StatusAccepted, body)
}

func (pe *partnerEntryHTTP) signupStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	ref := strings.TrimPrefix(r.URL.Path, "/v1/public/partner-entry/signups/")
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.Contains(ref, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	signup, out, err := pe.store.SignupStatus(r.Context(), partnerRequestHost(r), ref)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	body := map[string]any{"signup_ref": signup.ID, "status": out.Status}
	if len(out.Checkout) > 0 {
		body["checkout"] = out.Checkout
	}
	if out.CustomerURL != "" {
		body["customer_url"] = out.CustomerURL
	}
	partnerWriteJSON(w, http.StatusOK, body)
}

// --- shared partner HTTP helpers ---

func partnerDecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, partnerMaxBodyBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > partnerMaxBodyBytes {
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

func partnerForbiddenAuthorityQuery(r *http.Request) string {
	for key := range r.URL.Query() {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "tenant_id", "tenant", "tenant_slug", "partner_id", "partner", "app_id",
			"application_id", "realm_id", "user_id", "customer_ref", "target_partner_ref":
			return key
		}
	}
	return ""
}

func partnerRequestHost(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("X-PebbleMonk-Request-Host"))
	if raw == "" {
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if parsed, err := url.Parse(origin); err == nil {
				raw = parsed.Hostname()
			}
		}
	}
	if raw == "" {
		raw = r.Host
	}
	if strings.Contains(raw, "://") {
		if parsed, err := url.Parse(raw); err == nil {
			raw = parsed.Hostname()
		}
	} else if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	raw = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(raw), "]"), "[")
	return strings.ToLower(strings.TrimSuffix(raw, "."))
}

func partnerWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func partnerWriteError(w http.ResponseWriter, status int, code, message string) {
	partnerWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func partnerErrorStatus(err error) (int, string, string) {
	switch {
	case errors.Is(err, ceremony.ErrPartnerEntryHostNotFound), errors.Is(err, ceremony.ErrPartnerAdminHostNotFound):
		return http.StatusNotFound, "auth.partner_entry.host_not_found", "partner entry host was not found"
	case errors.Is(err, ceremony.ErrPartnerEntryInvalidEmail):
		return http.StatusBadRequest, "invalid_request", "valid email is required"
	case errors.Is(err, ceremony.ErrPartnerEntryInvalidCode):
		return http.StatusBadRequest, "auth.partner_entry.invalid_code", "invalid or expired verification code"
	case errors.Is(err, ceremony.ErrPartnerEntryRateLimited):
		return http.StatusConflict, "auth.partner_entry.rate_limited", "too many verification codes were requested; try again later"
	case errors.Is(err, ceremony.ErrPartnerEntryChallengeUsed):
		return http.StatusConflict, "auth.partner_entry.challenge_used", "verification challenge is no longer usable"
	case errors.Is(err, ceremony.ErrPartnerEntryWorkspaceNotFound):
		return http.StatusNotFound, "customer_workspace_not_found", "customer workspace was not found"
	case errors.Is(err, ceremony.ErrPartnerEntryInvalidHandoff):
		return http.StatusBadRequest, "auth.partner_entry.invalid_handoff", "login handoff is invalid or expired"
	case errors.Is(err, ceremony.ErrPartnerAdminIdentityNotReady):
		return http.StatusNotFound, "auth.partner_admin.identity_not_ready", "partner administration identity is not ready"
	case errors.Is(err, ceremony.ErrPartnerEntryNotificationTenantMissing):
		return http.StatusInternalServerError, "auth.partner_entry.notification_tenant_missing", "partner notification context is not configured"
	case errors.Is(err, ceremony.ErrPartnerSignupNotConfigured):
		return http.StatusInternalServerError, "auth.partner_signup.not_configured", "partner signup is temporarily unavailable"
	case errors.Is(err, ceremony.ErrPartnerSignupSessionInvalid):
		return http.StatusUnauthorized, "auth.partner_signup.session_invalid", "signup session is invalid or expired"
	case errors.Is(err, ceremony.ErrPartnerSignupChallengeUsed):
		return http.StatusConflict, "auth.partner_signup.challenge_used", "verification challenge is no longer usable"
	case errors.Is(err, ceremony.ErrPartnerSignupIdempotencyConflict):
		return http.StatusConflict, "auth.partner_signup.idempotency_conflict", "Idempotency-Key was already used for a different signup request"
	case errors.Is(err, ceremony.ErrPartnerSignupCustomerCodeConflict):
		return http.StatusConflict, "auth.partner_signup.customer_code_conflict", "customer code is already registered"
	case errors.Is(err, ceremony.ErrPartnerSignupCustomerCodeReserved):
		return http.StatusBadRequest, "auth.partner_signup.customer_code_reserved", "customer code is reserved"
	case errors.Is(err, ceremony.ErrPartnerSignupInvalidRequest):
		return http.StatusBadRequest, "invalid_request", "valid offer, customer name/code, administrator name, and Idempotency-Key are required"
	case errors.Is(err, ceremony.ErrPartnerSignupNotFound):
		return http.StatusNotFound, "signup_not_found", "signup was not found"
	case errors.Is(err, ceremony.ErrPartnerSignupSellerWorkspaceUnavailable):
		return http.StatusConflict, "auth.partner_signup.seller_workspace_unavailable", "partner signup is temporarily unavailable"
	case errors.Is(err, ceremony.ErrPartnerScopeForbidden):
		return http.StatusForbidden, "auth.partner_scope_forbidden", "partner scope forbidden"
	case errors.Is(err, ceremony.ErrPartnerSuspended):
		return http.StatusForbidden, "auth.partner_suspended", "partner is suspended"
	case errors.Is(err, ceremony.ErrPartnerNotFound):
		return http.StatusNotFound, "partner_not_found", "partner not found"
	case errors.Is(err, ceremony.ErrPartnerAdminInviteNotFound):
		return http.StatusNotFound, "partner_admin_invite_not_found", "partner admin invite not found"
	case errors.Is(err, ceremony.ErrPartnerAdminInviteEmailMismatch):
		return http.StatusForbidden, "auth.partner_admin_invite_email_mismatch", "invite email does not match authenticated user"
	case errors.Is(err, ceremony.ErrPartnerAdminMembershipNotFound):
		return http.StatusNotFound, "partner_admin_membership_not_found", "partner admin membership not found"
	case errors.Is(err, ceremony.ErrPartnerAdminInvalidRequest):
		return http.StatusBadRequest, "invalid_request", "required fields are missing or invalid"
	case errors.Is(err, ceremony.ErrPartnerOnboardingInvalid):
		return http.StatusBadRequest, "auth.partner_onboarding.invalid", err.Error()
	case errors.Is(err, ceremony.ErrPartnerOnboardingSlugConflict):
		return http.StatusConflict, "partner_slug_conflict", "partner slug is already registered"
	case errors.Is(err, ceremony.ErrPartnerOnboardingNotFound):
		return http.StatusNotFound, "partner_onboarding_not_found", "partner onboarding not found"
	case errors.Is(err, ceremony.ErrPartnerOnboardingVersionStale):
		return http.StatusConflict, "partner_onboarding_version_stale", "partner onboarding version is stale"
	case errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition):
		return http.StatusConflict, "partner_onboarding_invalid_transition", "invalid partner onboarding transition"
	case errors.Is(err, ceremony.ErrPartnerOnboardingReceiptForbidden):
		return http.StatusForbidden, "auth.partner_onboarding.receipt_forbidden", err.Error()
	case errors.Is(err, ceremony.ErrPartnerOnboardingReceiptInvalid):
		return http.StatusBadRequest, "auth.partner_onboarding.receipt_invalid", err.Error()
	case errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict):
		return http.StatusConflict, "auth.partner_onboarding.receipt_conflict", err.Error()
	case errors.Is(err, ceremony.ErrPartnerOnboardingPortUnavailable):
		return http.StatusServiceUnavailable, "auth.partner_onboarding.port_unavailable", "partner onboarding participant port is not configured"
	case errors.Is(err, ceremony.ErrPartnerOnboardingProvisioningFailed):
		return http.StatusBadGateway, "auth.partner_onboarding.provisioning_failed", "partner control-plane provisioning failed"
	case errors.Is(err, ceremony.ErrPartnerApplicationUnavailable):
		return http.StatusConflict, "auth.partner_application_unavailable", "partner application is unavailable"
	case errors.Is(err, store.ErrPartnerWorkspaceModeDefaultMissing):
		return http.StatusConflict, "auth.workspace_mode.default_missing", "single-tenant application has no default workspace"
	case errors.Is(err, store.ErrPartnerWorkspaceModeDefaultMismatch):
		return http.StatusConflict, "auth.workspace_mode.default_mismatch", "default workspace does not belong to the application"
	case errors.Is(err, ceremony.ErrPartnerContinuityInvalid):
		return http.StatusBadRequest, "auth.partner_continuity.invalid", err.Error()
	case errors.Is(err, ceremony.ErrPartnerContinuityNotFound):
		return http.StatusNotFound, "continuity_not_found", "continuity evidence not found"
	case errors.Is(err, ceremony.ErrMisconfigured):
		return http.StatusInternalServerError, "auth_not_configured", "auth partner configuration is incomplete"
	default:
		return http.StatusInternalServerError, "internal_error", "internal error"
	}
}
