package api

// Federation login HTTP surface (plain net/http handlers in the pilot
// style). Mounted via MountFederation without editing generated routes.
//
// Start and callback inputs are strictly decoded; payload/query authority
// selectors (tenant_id, partner_id, realm_id, application_id, app_id, user_id)
// are rejected. Tenant/realm/application authority derives exclusively from
// stored connection/domain/client rows and provider-verified claims.
//
// These login ceremony routes are protocol-public: they never require an edge
// bearer or route permission, and fail closed on invalid/expired/replayed
// state, nonce or redirect mismatches. The admin connection management routes
// live in identityconnection.go and stay permission-wrapped.

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// FederationHTTPOptions wires the federation ceremony and provider adapter.
type FederationHTTPOptions struct {
	Ceremony                 ceremony.Config
	Provider                 ceremony.FederationProviderPort
	Service                  *ceremony.FederationService
	IdentityProviderResolver ceremony.FederationIdentityProviderResolver
	SecretResolver           ceremony.FederationSecretResolver
	StateTTL                 time.Duration
	Now                      func() time.Time
	RequireVerifiedEmail     *bool
}

type federationHTTP struct {
	store   *store.Store
	service *ceremony.FederationService
	issuer  string
}

// MountFederation registers federation start/callback routes on mux.
func (h *Handler) MountFederation(mux *http.ServeMux, options ...FederationHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts FederationHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	cfg := opts.Ceremony
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		cfg = h.ceremonyCfg
	}
	svc := opts.Service
	if svc == nil {
		provider := opts.Provider
		if provider == nil {
			// Default to the strict HTTP provider client (construction performs
			// no network I/O) so mounted federation ceremony routes are usable
			// without a separate provider adapter injection.
			builtProvider, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{})
			if err != nil {
				return
			}
			provider = builtProvider
		}
		built, err := ceremony.NewFederationService(h.store, ceremony.FederationServiceOptions{
			Config: cfg, Provider: provider,
			IdentityProviderResolver: opts.IdentityProviderResolver,
			SecretResolver:           opts.SecretResolver,
			StateTTL:                 opts.StateTTL, Now: opts.Now,
			RequireVerifiedEmail: opts.RequireVerifiedEmail,
		})
		if err != nil {
			return
		}
		svc = built
	}
	fh := &federationHTTP{store: h.store, service: svc, issuer: h.issuer}
	mux.HandleFunc("POST /v1/federation/login", fh.startLogin)
	mux.HandleFunc("POST /v1/federation/start", fh.startLogin)
	mux.HandleFunc("GET /v1/federation/callback", fh.callback)
	mux.HandleFunc("POST /v1/federation/callback", fh.callback)
}

type federationStartRequest struct {
	ConnectionID string `json:"connection_id"`
	Domain       string `json:"domain"`
	RedirectURI  string `json:"redirect_uri"`
	ClientID     string `json:"client_id"`
	Scope        string `json:"scope"`
	LoginHint    string `json:"login_hint"`
}

func (fh *federationHTTP) startLogin(w http.ResponseWriter, r *http.Request) {
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var req federationStartRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	result, err := fh.service.StartLogin(r.Context(), ceremony.FederationStartParams{
		ConnectionID: req.ConnectionID, Domain: req.Domain,
		RedirectURI: req.RedirectURI, ClientID: req.ClientID,
		Scope: req.Scope, LoginHint: req.LoginHint,
	})
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	identityConnectionWriteJSON(w, http.StatusOK, result)
}

type federationCallbackRequest struct {
	State            string `json:"state"`
	Code             string `json:"code"`
	RedirectURI      string `json:"redirect_uri,omitempty"`
	Error            string `json:"error,omitempty"`
	ErrorDescription string `json:"error_description,omitempty"`
}

func (fh *federationHTTP) callback(w http.ResponseWriter, r *http.Request) {
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var req federationCallbackRequest
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query()
		req.State = q.Get("state")
		req.Code = q.Get("code")
		req.RedirectURI = q.Get("redirect_uri")
		req.Error = q.Get("error")
		req.ErrorDescription = q.Get("error_description")
	case http.MethodPost:
		contentType := strings.ToLower(r.Header.Get("Content-Type"))
		if strings.HasPrefix(contentType, "application/json") {
			if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
				identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
					"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
				})
				return
			}
		} else {
			raw, err := io.ReadAll(io.LimitReader(r.Body, identityConnectionMaxBodyBytes+1))
			if err != nil || len(raw) > identityConnectionMaxBodyBytes {
				identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
					"error": map[string]string{"code": "federation.invalid_request", "message": "invalid form body"},
				})
				return
			}
			form, err := url.ParseQuery(string(raw))
			if err != nil {
				identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
					"error": map[string]string{"code": "federation.invalid_request", "message": "invalid form body"},
				})
				return
			}
			r.PostForm = form
			for key := range r.PostForm {
				switch strings.ToLower(strings.TrimSpace(key)) {
				case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
					"application_id", "app_id", "user_id", "tenant_key", "app_key":
					identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
						"error": map[string]string{"code": "federation.invalid_request", "message": key + " is not accepted"},
					})
					return
				}
			}
			req.State = r.PostForm.Get("state")
			req.Code = r.PostForm.Get("code")
			req.RedirectURI = r.PostForm.Get("redirect_uri")
			req.Error = r.PostForm.Get("error")
			req.ErrorDescription = r.PostForm.Get("error_description")
		}
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	result, err := fh.service.Callback(r.Context(), ceremony.FederationCallbackParams{
		State: req.State, Code: req.Code, RedirectURI: req.RedirectURI,
		Error: req.Error, ErrorDescription: req.ErrorDescription,
	})
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	body := map[string]any{
		"status":                "authenticated",
		"session_token":         result.Pair.SessionToken,
		"refresh_token":         result.Pair.RefreshToken,
		"session_id":            result.Pair.SessionID,
		"refresh_id":            result.Pair.RefreshID,
		"expires_at":            result.ExpiresAt.UTC().Format(time.RFC3339),
		"account_id":            result.AccountID,
		"federated_identity_id": result.FederatedIdentityID,
		"connection_id":         result.ConnectionID,
		"application_id":        result.ApplicationID,
		"realm_id":              result.RealmID,
		"client_id":             result.ClientID,
		"context_type":          result.ContextType,
		"assurance_level":       result.AssuranceLevel,
		"auth_methods":          result.AuthMethods,
		"linked":                result.Linked,
		"jit_provisioned":       result.JITProvisioned,
	}
	if result.TenantID != "" {
		body["tenant_id"] = result.TenantID
	}
	identityConnectionWriteJSON(w, http.StatusOK, body)
}
