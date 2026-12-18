package api

// Identity provider/connection management HTTP surface (plain net/http
// handlers in the pilot style). Mounted explicitly via
// MountIdentityConnection; generated routes are untouched.
//
// Every route is wrapped with an explicit route-level permission:
// /v1/federation/connections* reads require auth.federation.read and mutations
// require auth.federation.manage; /v1/identity-connections* reads require
// auth.identity_connection.read and mutations require
// auth.identity_connection.manage. Tenant/application/realm authority comes
// exclusively from authenticated httpx Claims in request context. Request
// bodies are decoded strictly; authority fields (tenant_id, partner_id,
// realm_id, application_id, app_id, tenant_slug, user_id) and authority query
// selectors are rejected.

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
	"github.com/irovee/irovee/modules/auth/store"
)

const identityConnectionMaxBodyBytes = 64 << 10

// IdentityConnectionHTTPOptions wires ceremony services/clock into the
// connection management routes. Zero options construct services from the
// handler store + ceremony config.
type IdentityConnectionHTTPOptions struct {
	Ceremony            ceremony.Config
	ProviderConnections *ceremony.ProviderConnectionService
	IdentityConnections *ceremony.IdentityConnectionService
	Now                 func() time.Time
}

type identityConnectionHTTP struct {
	store    *store.Store
	provider *ceremony.ProviderConnectionService
	identity *ceremony.IdentityConnectionService
	issuer   string
}

// MountIdentityConnection registers provider-connection and identity-
// connection management routes on mux.
func (h *Handler) MountIdentityConnection(mux *http.ServeMux, options ...IdentityConnectionHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts IdentityConnectionHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	cfg := opts.Ceremony
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		cfg = h.ceremonyCfg
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	providerSvc := opts.ProviderConnections
	if providerSvc == nil {
		built, err := ceremony.NewProviderConnectionService(h.store, cfg, now)
		if err != nil {
			return
		}
		providerSvc = built
	}
	identitySvc := opts.IdentityConnections
	if identitySvc == nil {
		built, err := ceremony.NewIdentityConnectionService(h.store, cfg, now)
		if err != nil {
			return
		}
		identitySvc = built
	}
	ich := &identityConnectionHTTP{
		store: h.store, provider: providerSvc, identity: identitySvc, issuer: h.issuer,
	}

	// Provider connections (auth.connections + connection_clients/domains).
	mux.HandleFunc("POST /v1/federation/connections", requireRoutePermission(PermissionFederationManage, ich.createProviderConnection))
	mux.HandleFunc("GET /v1/federation/connections", requireRoutePermission(PermissionFederationRead, ich.listProviderConnections))
	mux.HandleFunc("GET /v1/federation/connections/{id}", requireRoutePermission(PermissionFederationRead, ich.getProviderConnection))
	mux.HandleFunc("PATCH /v1/federation/connections/{id}", requireRoutePermission(PermissionFederationManage, ich.updateProviderConnection))
	mux.HandleFunc("POST /v1/federation/connections/{id}/enable", requireRoutePermission(PermissionFederationManage, ich.enableProviderConnection))
	mux.HandleFunc("POST /v1/federation/connections/{id}/disable", requireRoutePermission(PermissionFederationManage, ich.disableProviderConnection))
	mux.HandleFunc("GET /v1/federation/connections/{id}/clients", requireRoutePermission(PermissionFederationRead, ich.listProviderConnectionClients))
	mux.HandleFunc("POST /v1/federation/connections/{id}/clients", requireRoutePermission(PermissionFederationManage, ich.addProviderConnectionClient))
	mux.HandleFunc("POST /v1/federation/connections/{id}/clients/{clientID}/enable", requireRoutePermission(PermissionFederationManage, ich.enableProviderConnectionClient))
	mux.HandleFunc("POST /v1/federation/connections/{id}/clients/{clientID}/disable", requireRoutePermission(PermissionFederationManage, ich.disableProviderConnectionClient))
	mux.HandleFunc("DELETE /v1/federation/connections/{id}/clients/{clientID}", requireRoutePermission(PermissionFederationManage, ich.removeProviderConnectionClient))
	mux.HandleFunc("GET /v1/federation/connections/{id}/domains", requireRoutePermission(PermissionFederationRead, ich.listProviderConnectionDomains))
	mux.HandleFunc("POST /v1/federation/connections/{id}/domains", requireRoutePermission(PermissionFederationManage, ich.addProviderConnectionDomain))
	mux.HandleFunc("POST /v1/federation/connections/{id}/domains/{domainID}/verify", requireRoutePermission(PermissionFederationManage, ich.verifyProviderConnectionDomain))
	mux.HandleFunc("POST /v1/federation/connections/{id}/domains/{domainID}/revoke", requireRoutePermission(PermissionFederationManage, ich.revokeProviderConnectionDomain))
	mux.HandleFunc("DELETE /v1/federation/connections/{id}/domains/{domainID}", requireRoutePermission(PermissionFederationManage, ich.deleteProviderConnectionDomain))

	// Canonical identity connections (auth.identity_connections).
	mux.HandleFunc("POST /v1/identity-connections", requireRoutePermission(PermissionIdentityConnectionManage, ich.createIdentityConnection))
	mux.HandleFunc("GET /v1/identity-connections", requireRoutePermission(PermissionIdentityConnectionRead, ich.listIdentityConnections))
	mux.HandleFunc("GET /v1/identity-connections/{id}", requireRoutePermission(PermissionIdentityConnectionRead, ich.getIdentityConnection))
	mux.HandleFunc("PATCH /v1/identity-connections/{id}", requireRoutePermission(PermissionIdentityConnectionManage, ich.updateIdentityConnection))
	mux.HandleFunc("POST /v1/identity-connections/{id}/enable", requireRoutePermission(PermissionIdentityConnectionManage, ich.enableIdentityConnection))
	mux.HandleFunc("POST /v1/identity-connections/{id}/disable", requireRoutePermission(PermissionIdentityConnectionManage, ich.disableIdentityConnection))
	mux.HandleFunc("GET /v1/identity-connections/{id}/domains", requireRoutePermission(PermissionIdentityConnectionRead, ich.listIdentityConnectionDomains))
	mux.HandleFunc("POST /v1/identity-connections/{id}/domains", requireRoutePermission(PermissionIdentityConnectionManage, ich.addIdentityConnectionDomain))
	mux.HandleFunc("POST /v1/identity-connections/{id}/domains/{domainID}/verify", requireRoutePermission(PermissionIdentityConnectionManage, ich.verifyIdentityConnectionDomain))
	mux.HandleFunc("POST /v1/identity-connections/{id}/domains/{domainID}/revoke", requireRoutePermission(PermissionIdentityConnectionManage, ich.revokeIdentityConnectionDomain))
	mux.HandleFunc("DELETE /v1/identity-connections/{id}/domains/{domainID}", requireRoutePermission(PermissionIdentityConnectionManage, ich.deleteIdentityConnectionDomain))
}

func identityConnectionWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func identityConnectionWriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := ceremony.FederationErrorCode(err)
	if errors.Is(err, ceremony.ErrMisconfigured) {
		code = "federation.misconfigured"
		status = http.StatusInternalServerError
	}
	if code == "" {
		code = "federation.internal_error"
	}
	switch code {
	case "federation.unauthorized", "federation.directory_credentials_invalid",
		"federation.directory_identity_invalid", "federation.rate_limited":
		status = http.StatusUnauthorized
	case "federation.invalid_request", "federation.connection_invalid", "federation.domain_invalid",
		"federation.client_invalid", "federation.unsupported_protocol", "federation.redirect_not_allowed",
		"federation.saml_response_invalid", "federation.saml_issuer_mismatch",
		"federation.saml_audience_mismatch", "federation.saml_destination_mismatch",
		"federation.saml_recipient_mismatch", "federation.saml_inresponse_mismatch",
		"federation.saml_time_invalid", "federation.saml_signature_invalid":
		status = http.StatusBadRequest
	case "federation.connection_not_found", "federation.domain_not_found", "federation.connection_client_not_found",
		"federation.identity_not_found", "federation.directory_identity_not_found":
		status = http.StatusNotFound
	case "federation.connection_conflict", "federation.domain_conflict", "federation.connection_client_conflict",
		"federation.identity_conflict", "federation.state_replayed", "federation.saml_replay",
		"federation.account_ambiguous":
		status = http.StatusConflict
	case "federation.connection_scope_denied", "federation.client_not_allowed", "federation.connection_disabled",
		"federation.membership_required", "federation.account_not_linked", "federation.account_inactive",
		"federation.identity_inactive", "federation.email_unverified", "federation.email_domain_mismatch",
		"federation.provider_denied", "federation.protocol_disabled", "federation.saml_unsolicited_denied",
		"federation.directory_account_disabled", "federation.directory_account_locked":
		status = http.StatusForbidden
	case "federation.state_invalid", "federation.state_expired", "federation.nonce_mismatch",
		"federation.redirect_mismatch", "federation.subject_mismatch":
		status = http.StatusUnauthorized
	case "federation.misconfigured", "federation.internal_error", "federation.jit_failed":
		status = http.StatusInternalServerError
	case "federation.provider_unavailable", "federation.provider_contract", "federation.provider_timeout":
		status = http.StatusBadGateway
	}
	message := "federation operation failed"
	var fe *ceremony.FederationError
	if errors.As(err, &fe) && strings.TrimSpace(fe.Message) != "" {
		message = fe.Message
	}
	identityConnectionWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func identityConnectionRejectAuthorityFields(value any) string {
	switch v := value.(type) {
	case map[string]any:
		for key, child := range v {
			lower := strings.ToLower(strings.TrimSpace(key))
			switch lower {
			case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
				"application_id", "app_id", "user_id", "tenant_key", "app_key":
				return key
			}
			if found := identityConnectionRejectAuthorityFields(child); found != "" {
				return found
			}
		}
	case []any:
		for _, child := range v {
			if found := identityConnectionRejectAuthorityFields(child); found != "" {
				return found
			}
		}
	}
	return ""
}

func identityConnectionRejectAuthorityQuery(r *http.Request) string {
	if r == nil || r.URL == nil {
		return ""
	}
	for key := range r.URL.Query() {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
			"application_id", "app_id", "user_id", "tenant_key", "app_key":
			return key
		}
	}
	return ""
}

func identityConnectionDecodeJSON(r *http.Request, dst any, required bool) error {
	if r == nil || r.Body == nil {
		if required {
			return errors.New("request body is required")
		}
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, identityConnectionMaxBodyBytes+1))
	if err != nil {
		return err
	}
	if int64(len(raw)) > identityConnectionMaxBodyBytes {
		return errors.New("request body is too large")
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		if required {
			return errors.New("request body is required")
		}
		return nil
	}
	var generic any
	if err := json.Unmarshal(trimmed, &generic); err != nil {
		return errors.New("request body is not valid json")
	}
	if field := identityConnectionRejectAuthorityFields(generic); field != "" {
		return errors.New(field + " is not accepted")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return errors.New("request body does not match the expected schema")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("request body contains trailing json")
	}
	return nil
}

func identityConnectionActor(r *http.Request, requireTenant bool) (ceremony.FederationActor, error) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return ceremony.FederationActor{}, ceremony.NewFederationError("federation.unauthorized", "authenticated token context is required")
	}
	actor := ceremony.FederationActor{
		TenantID:      strings.TrimSpace(claims.TenantID),
		ApplicationID: strings.TrimSpace(claims.AppID),
		RealmID:       strings.TrimSpace(claims.RealmID),
		Subject:       strings.TrimSpace(claims.Subject),
	}
	if requireTenant && actor.TenantID == "" {
		return actor, ceremony.NewFederationError("federation.unauthorized", "authenticated tenant context is required")
	}
	if actor.Subject == "" {
		return actor, ceremony.NewFederationError("federation.unauthorized", "authenticated subject is required")
	}
	return actor, nil
}

func identityConnectionRequireManagement(w http.ResponseWriter, r *http.Request, requireTenant bool) (ceremony.FederationActor, bool) {
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return ceremony.FederationActor{}, false
	}
	actor, err := identityConnectionActor(r, requireTenant)
	if err != nil {
		identityConnectionWriteError(w, err)
		return ceremony.FederationActor{}, false
	}
	return actor, true
}

// --- provider connection handlers ---

func (ich *identityConnectionHTTP) createProviderConnection(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req ceremony.ProviderConnectionCreateRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.provider.CreateProviderConnection(r.Context(), actor, req)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusCreated, out)
}

func (ich *identityConnectionHTTP) listProviderConnections(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	items, err := ich.provider.ListProviderConnections(r.Context(), actor, r.URL.Query().Get("strategy"), r.URL.Query().Get("status"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ich *identityConnectionHTTP) getProviderConnection(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	out, err := ich.provider.GetProviderConnection(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) updateProviderConnection(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req ceremony.ProviderConnectionUpdateRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.provider.UpdateProviderConnection(r.Context(), actor, r.PathValue("id"), req)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) enableProviderConnection(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionAction(w, r, "enable")
}

func (ich *identityConnectionHTTP) disableProviderConnection(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionAction(w, r, "disable")
}

func (ich *identityConnectionHTTP) providerConnectionAction(w http.ResponseWriter, r *http.Request, action string) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var out *ceremony.ProviderConnectionView
	var err error
	if action == "enable" {
		out, err = ich.provider.EnableProviderConnection(r.Context(), actor, r.PathValue("id"))
	} else {
		out, err = ich.provider.DisableProviderConnection(r.Context(), actor, r.PathValue("id"))
	}
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) listProviderConnectionClients(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	items, err := ich.provider.ListProviderConnectionClients(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

type identityConnectionClientRequest struct {
	ClientID string `json:"client_id"`
}

func (ich *identityConnectionHTTP) addProviderConnectionClient(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req identityConnectionClientRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.provider.AddProviderConnectionClient(r.Context(), actor, r.PathValue("id"), req.ClientID)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusCreated, out)
}

func (ich *identityConnectionHTTP) enableProviderConnectionClient(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionClientToggle(w, r, true)
}

func (ich *identityConnectionHTTP) disableProviderConnectionClient(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionClientToggle(w, r, false)
}

func (ich *identityConnectionHTTP) providerConnectionClientToggle(w http.ResponseWriter, r *http.Request, enabled bool) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	out, err := ich.provider.SetProviderConnectionClientEnabled(r.Context(), actor, r.PathValue("id"), r.PathValue("clientID"), enabled)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) removeProviderConnectionClient(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	if err := ich.provider.RemoveProviderConnectionClient(r.Context(), actor, r.PathValue("id"), r.PathValue("clientID")); err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"status": "removed"})
}

type identityConnectionDomainRequest struct {
	Domain string `json:"domain"`
}

type identityConnectionDomainVerifyRequest struct {
	Token string `json:"token"`
}

func (ich *identityConnectionHTTP) listProviderConnectionDomains(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	items, err := ich.provider.ListProviderConnectionDomains(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ich *identityConnectionHTTP) addProviderConnectionDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req identityConnectionDomainRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.provider.AddProviderConnectionDomain(r.Context(), actor, r.PathValue("id"), req.Domain)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusCreated, out)
}

func (ich *identityConnectionHTTP) verifyProviderConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainVerify(w, r, true)
}

func (ich *identityConnectionHTTP) providerConnectionDomainVerify(w http.ResponseWriter, r *http.Request, provider bool) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req identityConnectionDomainVerifyRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	var out *ceremony.ConnectionDomainView
	var err error
	if provider {
		out, err = ich.provider.VerifyProviderConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"), req.Token)
	} else {
		out, err = ich.identity.VerifyIdentityConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"), req.Token)
	}
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) verifyIdentityConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainVerify(w, r, false)
}

func (ich *identityConnectionHTTP) revokeProviderConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainRevoke(w, r, true)
}

func (ich *identityConnectionHTTP) revokeIdentityConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainRevoke(w, r, false)
}

func (ich *identityConnectionHTTP) providerConnectionDomainRevoke(w http.ResponseWriter, r *http.Request, provider bool) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var out *ceremony.ConnectionDomainView
	var err error
	if provider {
		out, err = ich.provider.RevokeProviderConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"))
	} else {
		out, err = ich.identity.RevokeIdentityConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"))
	}
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) deleteProviderConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainDelete(w, r, true)
}

func (ich *identityConnectionHTTP) deleteIdentityConnectionDomain(w http.ResponseWriter, r *http.Request) {
	ich.providerConnectionDomainDelete(w, r, false)
}

func (ich *identityConnectionHTTP) providerConnectionDomainDelete(w http.ResponseWriter, r *http.Request, provider bool) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var err error
	if provider {
		err = ich.provider.DeleteProviderConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"))
	} else {
		err = ich.identity.DeleteIdentityConnectionDomain(r.Context(), actor, r.PathValue("id"), r.PathValue("domainID"))
	}
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"status": "removed"})
}

// --- identity connection handlers ---

func (ich *identityConnectionHTTP) createIdentityConnection(w http.ResponseWriter, r *http.Request) {
	// Identity connections need app/realm claims; tenant claim is optional
	// here but subject/claims are authenticated.
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	actor, err := identityConnectionActor(r, false)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	var req ceremony.IdentityConnectionCreateRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.identity.CreateIdentityConnection(r.Context(), actor, req)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusCreated, out)
}

func (ich *identityConnectionHTTP) listIdentityConnections(w http.ResponseWriter, r *http.Request) {
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	actor, err := identityConnectionActor(r, false)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	items, err := ich.identity.ListIdentityConnections(r.Context(), actor, r.URL.Query().Get("protocol"), r.URL.Query().Get("status"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ich *identityConnectionHTTP) getIdentityConnection(w http.ResponseWriter, r *http.Request) {
	actor, err := identityConnectionActor(r, false)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	out, err := ich.identity.GetIdentityConnection(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) updateIdentityConnection(w http.ResponseWriter, r *http.Request) {
	actor, err := identityConnectionActor(r, false)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	var req ceremony.IdentityConnectionUpdateRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.identity.UpdateIdentityConnection(r.Context(), actor, r.PathValue("id"), req)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) enableIdentityConnection(w http.ResponseWriter, r *http.Request) {
	ich.identityConnectionAction(w, r, "enable")
}

func (ich *identityConnectionHTTP) disableIdentityConnection(w http.ResponseWriter, r *http.Request) {
	ich.identityConnectionAction(w, r, "disable")
}

func (ich *identityConnectionHTTP) identityConnectionAction(w http.ResponseWriter, r *http.Request, action string) {
	actor, err := identityConnectionActor(r, false)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	var out *ceremony.IdentityConnectionView
	if action == "enable" {
		out, err = ich.identity.EnableIdentityConnection(r.Context(), actor, r.PathValue("id"))
	} else {
		out, err = ich.identity.DisableIdentityConnection(r.Context(), actor, r.PathValue("id"))
	}
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, out)
}

func (ich *identityConnectionHTTP) listIdentityConnectionDomains(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	items, err := ich.identity.ListIdentityConnectionDomains(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ich *identityConnectionHTTP) addIdentityConnectionDomain(w http.ResponseWriter, r *http.Request) {
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var req identityConnectionDomainRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	out, err := ich.identity.AddIdentityConnectionDomain(r.Context(), actor, r.PathValue("id"), req.Domain)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusCreated, out)
}
