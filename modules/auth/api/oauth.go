package api

// Wave-3a OAuth2/OIDC HTTP surface: authorize, token, device
// authorization, consent, and authorize-UI CSRF. Handlers are plain
// net/http functions returning explicit OAuth JSON errors (same pilot
// style as api/jwks.go). Generated api.gen.go owns Routes() and is not
// edited; harnesses/tests mount these routes through MountOAuth /
// MountWave3.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	oauthCSRFContextCookie = "pm_auth_csrf_context"
	oauthJSONBodyLimit     = 1 << 20
)

// OAuthHandler serves the wave-3a OAuth endpoints.
type OAuthHandler struct {
	store  *store.Store
	cfg    ceremony.Config
	issuer string
}

// NewOAuth builds the OAuth handler over the shared store and ceremony
// config (TokenSecret is required for sessions, refresh, and CSRF).
func NewOAuth(s *store.Store, cfg ceremony.Config, issuer ...string) *OAuthHandler {
	h := &OAuthHandler{store: s, cfg: cfg}
	if len(issuer) > 0 {
		h.issuer = strings.TrimRight(strings.TrimSpace(issuer[0]), "/")
	}
	return h
}

// MountOAuth registers wave-3a OAuth routes on mux at both the root
// and /v1 prefixes so direct/legacy mounts and harness mounts that strip
// the module name (/{name} -> "") reach the same handlers.
func (h *OAuthHandler) MountOAuth(mux *http.ServeMux) {
	for _, prefix := range []string{"", "/v1"} {
		mux.HandleFunc(prefix+"/oauth/authorize", h.Authorize)
		mux.HandleFunc(prefix+"/oauth/token", h.Token)
		mux.HandleFunc(prefix+"/oauth/device/code", h.DeviceCode)
		mux.HandleFunc(prefix+"/oauth/device/activate", h.DeviceActivate)
		mux.HandleFunc(prefix+"/oauth/consent", h.Consent)
		mux.HandleFunc(prefix+"/oauth/consents", h.ConsentList)
		mux.HandleFunc(prefix+"/oauth/consents/", h.ConsentRevoke)
		mux.HandleFunc(prefix+"/csrf", h.CSRF)
	}
}

// MountWave3 is an alias for MountOAuth.
func (h *OAuthHandler) MountWave3(mux *http.ServeMux) { h.MountOAuth(mux) }

// MountOAuth registers wave-3a OAuth routes on mux using the existing
// generated Handler's store (keeps route wiring out of api.gen.go).
func (h *Handler) MountOAuth(mux *http.ServeMux, cfg ceremony.Config, issuer ...string) {
	NewOAuth(h.store, cfg, issuer...).MountOAuth(mux)
}

// MountWave3 is an alias for MountOAuth on the generated Handler.
func (h *Handler) MountWave3(mux *http.ServeMux, cfg ceremony.Config, issuer ...string) {
	h.MountOAuth(mux, cfg, issuer...)
}

// Authorize serves GET/POST /oauth/authorize. Client-supplied authority
// selectors are rejected before any processing; the principal comes
// from authenticated request-context claims.
func (h *OAuthHandler) Authorize(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	contextType := strings.TrimSpace(claims.ScopeType)
	tenantID := strings.TrimSpace(claims.TenantID)
	if contextType == "" {
		if tenantID != "" {
			contextType = "tenant"
		} else {
			contextType = "app"
		}
	}
	if contextType == "app" {
		tenantID = ""
	}
	var result ceremony.AuthorizeResult
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.Authorize(r.Context(), h.store, tx, h.cfg, ceremony.AuthorizeParams{
			ResponseType: params["response_type"], ClientID: params["client_id"],
			RedirectURI: params["redirect_uri"], Scope: params["scope"],
			State: params["state"], Nonce: params["nonce"],
			CodeChallenge: params["code_challenge"], CodeChallengeMethod: params["code_challenge_method"],
			Audience:  params["audience"],
			AccountID: claims.Subject, TenantID: tenantID, RealmID: claims.RealmID,
			ApplicationID: claims.AppID, ContextType: contextType,
			MembershipID: claims.MembershipID, ApplicationMembershipID: claims.ApplicationMembershipID,
		}, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	w.Header().Set("Location", result.RedirectURI)
	w.WriteHeader(http.StatusFound)
}

// Token serves POST /oauth/token.
func (h *OAuthHandler) Token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	clientID, clientSecret, err := oauthClientCredentials(r, params)
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	req := ceremony.OAuthTokenRequest{
		GrantType: params["grant_type"], ClientID: clientID, ClientSecret: clientSecret,
		Code: params["code"], RedirectURI: params["redirect_uri"],
		CodeVerifier: params["code_verifier"], RefreshToken: params["refresh_token"],
		DeviceCode: params["device_code"], Scope: params["scope"], Audience: params["audience"],
	}
	var resp ceremony.OAuthTokenResponse
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		resp, callErr = ceremony.HandleOAuthToken(r.Context(), h.store, tx, h.cfg, req, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	body := map[string]any{
		"access_token": resp.AccessToken, "token_type": resp.TokenType,
		"expires_in": resp.ExpiresIn,
	}
	if resp.RefreshToken != "" {
		body["refresh_token"] = resp.RefreshToken
	}
	if resp.IDToken != "" {
		body["id_token"] = resp.IDToken
	}
	if resp.Scope != "" {
		body["scope"] = resp.Scope
	}
	writeOAuthJSON(w, http.StatusOK, body)
}

// DeviceCode serves POST /oauth/device/code.
func (h *OAuthHandler) DeviceCode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	clientID, clientSecret, err := oauthClientCredentials(r, params)
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	tenantID := ""
	if claims := oauthClaims(r); claims != nil {
		tenantID = strings.TrimSpace(claims.TenantID)
	}
	var result ceremony.DeviceCodeResult
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.StartDeviceAuthorization(r.Context(), h.store, tx, h.cfg, ceremony.DeviceCodeParams{
			ClientID: clientID, ClientSecret: clientSecret,
			Scope: params["scope"], Audience: params["audience"],
			TenantID: tenantID, Issuer: h.issuer,
		}, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"device_code": result.DeviceCode, "user_code": result.UserCode,
		"verification_uri":          result.VerificationURI,
		"verification_uri_complete": result.VerificationURIComplete,
		"expires_in":                result.ExpiresIn, "interval": result.Interval,
	})
}

// DeviceActivate serves GET (form) and POST (approve/deny) /oauth/device/activate.
func (h *OAuthHandler) DeviceActivate(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		userCode := html.EscapeString(r.URL.Query().Get("user_code"))
		w.Header().Set("content-type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<!doctype html><html><head><title>Device Activation</title></head><body>"+
			"<h1>Device Activation</h1><form method=\"post\" action=\"/oauth/device/activate\">"+
			"<label>User Code</label><br/><input name=\"user_code\" value=\""+userCode+"\"/><br/>"+
			"<button type=\"submit\">Activate</button></form></body></html>")
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	var result ceremony.DeviceActivateResult
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.ActivateDeviceCode(r.Context(), h.store, tx, h.cfg, ceremony.DeviceActivateParams{
			UserCode: params["user_code"], Action: params["action"],
			AccountID: claims.Subject, RealmID: claims.RealmID, TenantID: claims.TenantID,
		}, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{"status": result.Status})
}

// Consent serves GET (prompt) and POST (decision) /oauth/consent.
func (h *OAuthHandler) Consent(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.consentPrompt(w, r)
	case http.MethodPost:
		h.consentDecide(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (h *OAuthHandler) consentPrompt(w http.ResponseWriter, r *http.Request) {
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	result, err := ceremony.ConsentPrompt(r.Context(), h.store, h.store.Pool(), ceremony.ConsentPrincipal{
		TenantID: strings.TrimSpace(claims.TenantID), UserID: strings.TrimSpace(claims.Subject),
	}, ceremony.ConsentPromptParams{
		ClientID: params["client_id"], RedirectURI: params["redirect_uri"],
		Scope: params["scope"], Audience: params["audience"], State: params["state"],
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	body := map[string]any{
		"client":           map[string]any{"id": result.ClientID, "name": result.ClientName, "first_party": result.FirstParty},
		"requested_scopes": result.RequestedScopes, "requested_audience": result.RequestedAudience,
		"already_granted": result.AlreadyGranted, "requires_prompt": result.RequiresPrompt,
	}
	if result.State != "" {
		body["state"] = result.State
	}
	writeOAuthJSON(w, http.StatusOK, body)
}

func (h *OAuthHandler) consentDecide(w http.ResponseWriter, r *http.Request) {
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	var result ceremony.ConsentDecisionResult
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.ConsentDecide(r.Context(), h.store, tx, ceremony.ConsentPrincipal{
			TenantID: strings.TrimSpace(claims.TenantID), UserID: strings.TrimSpace(claims.Subject),
		}, ceremony.ConsentDecisionParams{
			ClientID: params["client_id"], RedirectURI: params["redirect_uri"],
			Scope: params["scope"], Audience: params["audience"],
			State: params["state"], Decision: params["decision"],
		}, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	body := map[string]any{"decision": result.Decision}
	if result.GrantID != "" {
		body["grant_id"] = result.GrantID
	}
	if result.RedirectTo != "" {
		body["redirect_to"] = result.RedirectTo
	}
	writeOAuthJSON(w, http.StatusOK, body)
}

// ConsentList serves GET /oauth/consents.
func (h *OAuthHandler) ConsentList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	items, err := ceremony.ListConsentGrants(r.Context(), h.store, h.store.Pool(), ceremony.ConsentPrincipal{
		TenantID: strings.TrimSpace(claims.TenantID), UserID: strings.TrimSpace(claims.Subject),
	}, r.URL.Query().Get("client_id"), r.URL.Query().Get("audience"), r.URL.Query().Get("status"))
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(items))
	for _, item := range items {
		entry := map[string]any{
			"id": item.ID, "tenant_id": item.TenantID, "client_id": item.ClientID,
			"client_name": item.ClientName, "audience": item.Audience,
			"scopes": item.Scopes, "status": item.Status,
			"granted_at": item.GrantedAt.UTC().Format(time.RFC3339),
		}
		if item.RevokedAt != nil {
			entry["revoked_at"] = item.RevokedAt.UTC().Format(time.RFC3339)
		}
		out = append(out, entry)
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{"items": out, "next_cursor": ""})
}

// ConsentRevoke serves POST /oauth/consents/{id}/revoke.
func (h *OAuthHandler) ConsentRevoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	rest := r.URL.Path
	switch {
	case strings.HasPrefix(rest, "/v1/oauth/consents/"):
		rest = strings.TrimPrefix(rest, "/v1/oauth/consents/")
	case strings.HasPrefix(rest, "/oauth/consents/"):
		rest = strings.TrimPrefix(rest, "/oauth/consents/")
	default:
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if !strings.HasSuffix(rest, "/revoke") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id := strings.TrimSuffix(rest, "/revoke")
	if id == "" || strings.Contains(id, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	params, err := readOAuthParams(r)
	if err != nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", "invalid request body"))
		return
	}
	if field := forbiddenAuthorityField(params); field != "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_request", field+" is not accepted"))
		return
	}
	claims := oauthClaims(r)
	if claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated user is required"))
		return
	}
	var result ceremony.ConsentRevokeResult
	err = h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.RevokeConsentGrant(r.Context(), h.store, tx, ceremony.ConsentPrincipal{
			TenantID: strings.TrimSpace(claims.TenantID), UserID: strings.TrimSpace(claims.Subject),
		}, id, params["reason"], time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"id": result.ID, "status": result.Status, "revoked_at": result.RevokedAt,
	})
}

// CSRF serves GET /csrf: issues a one-time CSRF token for the
// authorize UI bound to the authenticated context (tenant or app).
func (h *OAuthHandler) CSRF(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	claims := oauthClaims(r)
	if claims == nil {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated context is required"))
		return
	}
	tenantID := strings.TrimSpace(claims.TenantID)
	if tenantID == "" {
		tenantID = strings.TrimSpace(claims.AppID)
	}
	if tenantID == "" {
		writeOAuthError(w, ceremony.NewOAuthError("invalid_token", "authenticated context is required"))
		return
	}
	var result ceremony.CSRFResult
	err := h.runTx(r.Context(), func(tx pgx.Tx) error {
		var callErr error
		result, callErr = ceremony.IssueCSRFToken(r.Context(), h.store, tx, h.cfg, ceremony.CSRFParams{TenantID: tenantID}, time.Now().UTC())
		return callErr
	})
	if err != nil {
		writeOAuthError(w, err)
		return
	}
	maxAge := int(time.Until(result.ExpiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name: oauthCSRFContextCookie, Value: result.ContextRaw, Path: "/",
		MaxAge: maxAge, HttpOnly: true, SameSite: http.SameSiteLaxMode,
	})
	writeOAuthJSON(w, http.StatusOK, map[string]any{
		"csrf_token": result.Token, "expires_at": result.ExpiresAt.UTC().Format(time.RFC3339),
	})
}

// --- helpers ---

func (h *OAuthHandler) runTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := h.store.Pool().Begin(ctx)
	if err != nil {
		return ceremony.NewOAuthError("server_error", "transaction start failed")
	}
	if err := fn(tx); err != nil {
		if shouldCommitOAuthFailure(err) {
			_ = tx.Commit(ctx)
		} else {
			_ = tx.Rollback(ctx)
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return ceremony.NewOAuthError("server_error", "transaction commit failed")
	}
	return nil
}

// shouldCommitOAuthFailure preserves state written before an expected
// protocol error: refresh reuse revocation and device polling/expiry
// updates must survive the error response.
func shouldCommitOAuthFailure(err error) bool {
	if errors.Is(err, ceremony.ErrReuseDetected) || errors.Is(err, ceremony.ErrCSRFInvalid) {
		return true
	}
	switch ceremony.OAuthErrorCode(err) {
	case "slow_down", "authorization_pending", "expired_token":
		return true
	default:
		return false
	}
}

func oauthClaims(r *http.Request) *httpx.Claims {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok {
		return nil
	}
	return claims
}

func forbiddenAuthorityField(params map[string]string) string {
	for _, field := range []string{"user_id", "tenant_id", "tenant_slug", "app_id", "realm_id"} {
		if _, present := params[field]; present {
			return field
		}
	}
	return ""
}

func readOAuthParams(r *http.Request) (map[string]string, error) {
	params := map[string]string{}
	for key, values := range r.URL.Query() {
		if len(values) > 0 {
			params[key] = values[0]
		} else {
			params[key] = ""
		}
	}
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Body == nil {
		return params, nil
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, oauthJSONBodyLimit+1))
	if err != nil {
		return nil, err
	}
	if len(body) > oauthJSONBodyLimit {
		return nil, errors.New("request body too large")
	}
	body = bytes.TrimSpace(body)
	if len(body) == 0 {
		return params, nil
	}
	contentType := strings.ToLower(r.Header.Get("Content-Type"))
	if strings.HasPrefix(contentType, "application/json") {
		var raw map[string]any
		dec := json.NewDecoder(bytes.NewReader(body))
		dec.UseNumber()
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			return nil, errors.New("unexpected trailing JSON")
		}
		for key, value := range raw {
			switch v := value.(type) {
			case string:
				params[key] = v
			case nil:
				params[key] = ""
			default:
				return nil, errors.New("unsupported json field type")
			}
		}
		return params, nil
	}
	values, err := url.ParseQuery(string(body))
	if err != nil {
		return nil, err
	}
	for key, vals := range values {
		if len(vals) > 0 {
			params[key] = vals[0]
		} else {
			params[key] = ""
		}
	}
	return params, nil
}

func oauthClientCredentials(r *http.Request, params map[string]string) (string, string, error) {
	basicID, basicSecret, present, err := ceremony.ParseOAuthBasicAuth(r.Header.Get("Authorization"))
	if err != nil {
		return "", "", err
	}
	bodyID := strings.TrimSpace(params["client_id"])
	bodySecret := strings.TrimSpace(params["client_secret"])
	if present {
		if bodySecret != "" {
			return "", "", ceremony.NewOAuthError("invalid_request", "multiple client authentication methods")
		}
		if bodyID != "" && bodyID != basicID {
			return "", "", ceremony.NewOAuthError("invalid_request", "client_id mismatch")
		}
		return basicID, basicSecret, nil
	}
	return bodyID, bodySecret, nil
}

func writeOAuthJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeOAuthError(w http.ResponseWriter, err error) {
	if errors.Is(err, ceremony.ErrMisconfigured) {
		writeOAuthJSON(w, http.StatusInternalServerError, map[string]any{
			"error":             "server_error",
			"error_description": "auth configuration error: token secret is not configured",
		})
		return
	}
	code := ceremony.OAuthErrorCode(err)
	description := ""
	if code == "" {
		code = "server_error"
		description = "server error"
	} else {
		var oe *ceremony.OAuthError
		if errors.As(err, &oe) {
			description = oe.Description
		}
	}
	status := ceremony.OAuthHTTPStatus(code)
	if errors.Is(err, ceremony.ErrCSRFInvalid) {
		status = http.StatusUnauthorized
	}
	writeOAuthJSON(w, status, map[string]any{
		"error": code, "error_description": description,
	})
}
