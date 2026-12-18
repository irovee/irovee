package api

// SAML/LDAP/SCIM protocol HTTP surface (plain net/http handlers in the pilot
// style). Mounted explicitly via MountFederationProtocols from the shared
// wave-5 mount composition without editing generated routes.
//
// Public protocol routes (SAML start/ACS, LDAP directory authenticate, and
// SCIM v2 provisioning) authenticate by protocol state/assertion or a
// connection-bound provisioning credential; they never accept tenant/realm/
// application authority selectors. Disabled protocol flags mount fail closed
// with stable typed errors. Admin SCIM configuration routes are mounted by
// MountSCIMAdmin and stay permission-wrapped.

import (
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const federationProtocolMaxFormBodyBytes = 4 << 20

// FederationSAMLHTTPOptions wires the SAML protocol service built from
// deployment configuration. Disabled mounts fail closed.
type FederationSAMLHTTPOptions struct {
	Enabled            bool
	AllowedConnections []string
	SettingsResolver   ceremony.SAMLSettingsResolver
	Now                func() time.Time
}

// FederationLDAPHTTPOptions wires the strict LDAP/AD directory gateway client
// and deployment directory resolver. Disabled mounts fail closed.
type FederationLDAPHTTPOptions struct {
	Enabled               bool
	GatewayURL            string
	Timeout               time.Duration
	MaxRequestBytes       int64
	MaxResponseBytes      int64
	CredentialSecretRef   string
	SecretResolver        ceremony.FederationSecretResolver
	ConfigResolver        ceremony.LDAPDirectoryConfigResolver
	AllowedConnectionIDs  []string
	AllowedApplicationIDs []string
	Now                   func() time.Time
}

// FederationProtocolHTTPOptions groups the SAML, LDAP, and SCIM protocol
// runtime options passed to MountFederationProtocols.
type FederationProtocolHTTPOptions struct {
	SAML FederationSAMLHTTPOptions
	LDAP FederationLDAPHTTPOptions
	SCIM SCIMHTTPOptions
}

type federationProtocolHTTP struct {
	saml        *ceremony.SAMLProtocolService
	samlEnabled bool
	samlErr     error
	ldap        *ceremony.LDAPDirectoryAuthService
	ldapEnabled bool
	ldapErr     error
}

func federationProtocolDisabledError(protocol string) error {
	return ceremony.NewFederationError("federation.protocol_disabled", protocol+" federation protocol is disabled")
}

func federationProtocolInitError(err error) error {
	if err == nil {
		return ceremony.NewFederationError("federation.misconfigured", "federation protocol adapter is not configured")
	}
	if ceremony.FederationErrorCode(err) != "" {
		return err
	}
	return ceremony.NewFederationError("federation.misconfigured", "federation protocol adapter is not configured")
}

// MountFederationProtocols registers SAML, LDAP/AD, and SCIM mounts on mux.
// SCIM provisioning routes stay mounted even when disabled so requests fail
// closed with a stable SCIM feature-disabled error; SCIM admin routes stay
// permission-wrapped and edge-closed.
func (h *Handler) MountFederationProtocols(mux *http.ServeMux, opts FederationProtocolHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	fph := &federationProtocolHTTP{}
	fph.samlEnabled = opts.SAML.Enabled
	if opts.SAML.Enabled {
		if opts.SAML.SettingsResolver == nil {
			fph.samlErr = ceremony.NewFederationError("federation.misconfigured", "SAML connection settings resolver is not configured")
		} else {
			fph.saml, fph.samlErr = ceremony.NewSAMLProtocolService(h.store, ceremony.SAMLServiceOptions{
				Config:           h.ceremonyCfg,
				SettingsResolver: opts.SAML.SettingsResolver,
				Now:              opts.SAML.Now,
			}, opts.SAML.AllowedConnections)
		}
	}
	fph.ldapEnabled = opts.LDAP.Enabled
	if opts.LDAP.Enabled {
		if opts.LDAP.ConfigResolver == nil {
			fph.ldapErr = ceremony.NewFederationError("federation.misconfigured", "ldap directory connection configuration resolver is not configured")
		} else {
			gateway, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
				Enabled:             true,
				GatewayURL:          opts.LDAP.GatewayURL,
				Timeout:             opts.LDAP.Timeout,
				MaxRequestBytes:     opts.LDAP.MaxRequestBytes,
				MaxResponseBytes:    opts.LDAP.MaxResponseBytes,
				CredentialSecretRef: opts.LDAP.CredentialSecretRef,
				SecretResolver:      opts.LDAP.SecretResolver,
				Now:                 opts.LDAP.Now,
			})
			if err != nil {
				fph.ldapErr = err
			} else {
				fph.ldap, fph.ldapErr = ceremony.NewLDAPDirectoryAuthService(h.store, ceremony.LDAPDirectoryAuthServiceOptions{
					Config:                h.ceremonyCfg,
					Enabled:               true,
					Gateway:               gateway,
					ConfigResolver:        opts.LDAP.ConfigResolver,
					AllowedConnectionIDs:  opts.LDAP.AllowedConnectionIDs,
					AllowedApplicationIDs: opts.LDAP.AllowedApplicationIDs,
					Timeout:               opts.LDAP.Timeout,
					Now:                   opts.LDAP.Now,
				})
			}
		}
	}

	mux.HandleFunc("POST /v1/federation/saml/login", fph.samlStart)
	mux.HandleFunc("POST /v1/federation/saml/start", fph.samlStart)
	mux.HandleFunc("POST /v1/federation/saml/acs", fph.samlACS)
	mux.HandleFunc("POST /v1/federation/ldap/login", fph.ldapLogin)
	mux.HandleFunc("POST /v1/federation/ldap/authenticate", fph.ldapLogin)

	scimSvc := h.scimServiceForMount(opts.SCIM)
	h.MountSCIM(mux, SCIMHTTPOptions{Service: scimSvc})
	h.MountSCIMAdmin(mux, SCIMAdminHTTPOptions{Service: scimSvc})
}

func (h *Handler) scimServiceForMount(opts SCIMHTTPOptions) *ceremony.SCIMService {
	if opts.Service != nil {
		return opts.Service
	}
	cfg := opts.Config
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		cfg = h.ceremonyCfg
	}
	svc, err := ceremony.NewSCIMService(h.store, ceremony.SCIMServiceOptions{
		Config:             cfg,
		Enabled:            opts.Enabled,
		AllowedConnections: opts.AllowedConnections,
		SecretResolver:     opts.SecretResolver,
		Now:                opts.Now,
		MaxBodyBytes:       opts.MaxBodyBytes,
		MaxPageSize:        opts.MaxPageSize,
		DefaultPageSize:    opts.DefaultPageSize,
		MaxFilterLength:    opts.MaxFilterLength,
	})
	if err == nil {
		return svc
	}
	// Invalid bounds fail closed: keep the routes mounted with a disabled
	// service that returns a stable SCIM error rather than panicking or 404ing.
	fallback, fallbackErr := ceremony.NewSCIMService(h.store, ceremony.SCIMServiceOptions{
		Config:  cfg,
		Enabled: false,
	})
	if fallbackErr != nil {
		return nil
	}
	return fallback
}

func federationProtocolRejectAuthorityForm(form url.Values, keys ...string) string {
	for _, key := range keys {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
			"application_id", "app_id", "user_id", "tenant_key", "app_key":
			return key
		}
	}
	for key := range form {
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
			"application_id", "app_id", "user_id", "tenant_key", "app_key":
			return key
		}
	}
	return ""
}

func writeFederationSessionResult(w http.ResponseWriter, result *ceremony.FederationCallbackResult) {
	if result == nil {
		identityConnectionWriteError(w, ceremony.NewFederationError("federation.internal_error", "federation operation failed"))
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

type federationSAMLStartRequest struct {
	ConnectionID string `json:"connection_id"`
	Domain       string `json:"domain"`
	RedirectURI  string `json:"redirect_uri"`
	ClientID     string `json:"client_id"`
	LoginHint    string `json:"login_hint"`
}

func (fph *federationProtocolHTTP) samlStart(w http.ResponseWriter, r *http.Request) {
	if fph.saml == nil {
		if !fph.samlEnabled {
			identityConnectionWriteError(w, federationProtocolDisabledError("SAML"))
			return
		}
		identityConnectionWriteError(w, federationProtocolInitError(fph.samlErr))
		return
	}
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var req federationSAMLStartRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	result, err := fph.saml.StartLogin(r.Context(), ceremony.SAMLStartParams{
		ConnectionID: req.ConnectionID, Domain: req.Domain,
		RedirectURI: req.RedirectURI, ClientID: req.ClientID, LoginHint: req.LoginHint,
	})
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	identityConnectionWriteJSON(w, http.StatusOK, result)
}

type federationSAMLCallbackRequest struct {
	SAMLResponse string `json:"SAMLResponse"`
	RelayState   string `json:"RelayState"`
}

func (fph *federationProtocolHTTP) samlACS(w http.ResponseWriter, r *http.Request) {
	if fph.saml == nil {
		if !fph.samlEnabled {
			identityConnectionWriteError(w, federationProtocolDisabledError("SAML"))
			return
		}
		identityConnectionWriteError(w, federationProtocolInitError(fph.samlErr))
		return
	}
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var params ceremony.SAMLCallbackParams
	contentType := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if strings.HasPrefix(contentType, "application/json") {
		var req federationSAMLCallbackRequest
		if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
			identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
				"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
			})
			return
		}
		params = ceremony.SAMLCallbackParams{SAMLResponse: req.SAMLResponse, RelayState: req.RelayState}
	} else {
		raw, err := io.ReadAll(io.LimitReader(r.Body, federationProtocolMaxFormBodyBytes+1))
		if err != nil || len(raw) > federationProtocolMaxFormBodyBytes {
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
		if field := federationProtocolRejectAuthorityForm(form); field != "" {
			identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
				"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
			})
			return
		}
		params = ceremony.SAMLCallbackParams{
			SAMLResponse: form.Get("SAMLResponse"),
			RelayState:   form.Get("RelayState"),
		}
	}
	if strings.TrimSpace(params.SAMLResponse) == "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": "SAMLResponse is required"},
		})
		return
	}
	result, err := fph.saml.Callback(r.Context(), params)
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	writeFederationSessionResult(w, result)
}

type federationLDAPLoginRequest struct {
	ConnectionID string `json:"connection_id"`
	Domain       string `json:"domain"`
	ClientID     string `json:"client_id"`
	RedirectURI  string `json:"redirect_uri"`
	Identity     string `json:"identity"`
	Password     string `json:"password"`
}

func (fph *federationProtocolHTTP) ldapLogin(w http.ResponseWriter, r *http.Request) {
	if fph.ldap == nil {
		if !fph.ldapEnabled {
			identityConnectionWriteError(w, federationProtocolDisabledError("LDAP"))
			return
		}
		identityConnectionWriteError(w, federationProtocolInitError(fph.ldapErr))
		return
	}
	if field := identityConnectionRejectAuthorityQuery(r); field != "" {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": field + " is not accepted"},
		})
		return
	}
	var req federationLDAPLoginRequest
	if err := identityConnectionDecodeJSON(r, &req, true); err != nil {
		identityConnectionWriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": map[string]string{"code": "federation.invalid_request", "message": err.Error()},
		})
		return
	}
	result, err := fph.ldap.Authenticate(r.Context(), ceremony.LDAPDirectoryAuthParams{
		ConnectionID: req.ConnectionID, Domain: req.Domain, ClientID: req.ClientID,
		RedirectURI: req.RedirectURI, Identity: req.Identity, Password: req.Password,
	})
	if err != nil {
		identityConnectionWriteError(w, err)
		return
	}
	writeFederationSessionResult(w, result)
}
