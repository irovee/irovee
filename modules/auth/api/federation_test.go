package api_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	fedAPIRealm   = "0198f1a4-7c0e-7c31-8c31-8c318c318c31"
	fedAPIApp     = "0198f1a4-7c0e-7b31-8b31-8b318b318b31"
	fedAPITenant  = "0198f1a4-7c0e-7a31-8a31-8a318a318a31"
	fedAPIClient  = "0198f1a4-7c0e-7e31-8e31-8e318e318e31"
	fedAPIAccount = "0198f1a4-7c0e-7d31-8d31-8d318d318d31"
	fedAPISubject = "0198f1a4-7c0e-7f31-8f31-8f318f318f31"
	fedAPISecret  = "api-federation-token-secret"
)

func fedAPIPool(t *testing.T) (*pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read migration %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	now := time.Now().UTC()
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.example.test', 'API Fed Realm', 'auth.example.test', 'API Fed', 'api-fed-realm', 'active', $1::uuid, $1::uuid, $2, $2)`, []any{fedAPIRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'API Fed App', $2::uuid, 'api-fed-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{fedAPIApp, fedAPIRealm, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'API Fed Tenant', 'api-fed-tenant', true, $2::uuid, $3, $3)`, []any{fedAPITenant, fedAPIApp, now}},
		{`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'API Fed Client', '', 'https://app.example.test/callback', 'authorization_code refresh_token', 'openid profile email', false, false, true, true, 'active', 300, $3, $3)`, []any{fedAPIClient, fedAPIApp, now}},
		{`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`, []any{fedAPIAccount, fedAPIRealm, now}},
		{`INSERT INTO auth.account_identifiers (id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, verified_at, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, 'sealed', 'verified', $5, $2::uuid, $2::uuid, $5, $5)`,
			[]any{"0198f1a4-7c0e-7d41-8d41-8d418d418d41", fedAPIAccount, fedAPIRealm, ceremony.HashAccountIdentifier(fedAPISecret, "apiuser@example.test"), now}},
		{`INSERT INTO auth.application_memberships (id, application_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
			[]any{"0198f1a4-7c0e-7d42-8d42-8d428d428d42", fedAPIApp, fedAPIAccount, now}},
		{`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
			[]any{"0198f1a4-7c0e-7d43-8d43-8d438d438d43", fedAPITenant, fedAPIAccount, now}},
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s.sql, s.args...); err != nil {
			t.Fatalf("seed api federation fixture: %v", err)
		}
	}
	return pool, store.New(pool)
}

func fedAPIClaimsRequest(req *http.Request, tenantID, subject string) *http.Request {
	return fedAPIClaimsRequestWithPermissions(req, tenantID, subject, []string{
		api.PermissionFederationRead,
		api.PermissionFederationManage,
		api.PermissionIdentityConnectionRead,
		api.PermissionIdentityConnectionManage,
	})
}

func fedAPIClaimsRequestWithPermissions(req *http.Request, tenantID, subject string, permissions []string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: fedAPIApp, RealmID: fedAPIRealm, ScopeType: "tenant",
		Permissions: append([]string(nil), permissions...),
	}
	claims.Subject = subject
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func fedAPIServe(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func fedAPIJSONRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

type fedAPIMockIdP struct {
	mu    sync.Mutex
	nonce string
	key   *rsa.PrivateKey
}

const fedAPIMockIdPKeyID = "api-idp-rsa-1"

func (i *fedAPIMockIdP) idToken(issuer, nonce string) (string, error) {
	header, err := json.Marshal(map[string]any{"alg": "RS256", "kid": fedAPIMockIdPKeyID, "typ": "JWT"})
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	payload, err := json.Marshal(map[string]any{
		"iss":            issuer,
		"sub":            "api-subject",
		"aud":            "api-provider-client",
		"exp":            now.Add(5 * time.Minute).Unix(),
		"iat":            now.Add(-10 * time.Second).Unix(),
		"nonce":          nonce,
		"email":          "apiuser@example.test",
		"email_verified": true,
	})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(payload)
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, i.key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func newFedAPIMockIdP(t *testing.T) (*fedAPIMockIdP, *httptest.Server) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate idp rsa key: %v", err)
	}
	idp := &fedAPIMockIdP{key: key}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                 srv.URL,
				"authorization_endpoint": srv.URL + "/authorize",
				"token_endpoint":         srv.URL + "/token",
				"userinfo_endpoint":      srv.URL + "/userinfo",
				"jwks_uri":               srv.URL + "/jwks",
			})
		case "/jwks":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"keys": []map[string]any{{
					"kty": "RSA", "use": "sig", "alg": "RS256", "kid": fedAPIMockIdPKeyID,
					"n": base64.RawURLEncoding.EncodeToString(idp.key.PublicKey.N.Bytes()),
					"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(idp.key.PublicKey.E)).Bytes()),
				}},
			})
		case "/token":
			if err := r.ParseForm(); err != nil {
				http.Error(w, "bad form", http.StatusBadRequest)
				return
			}
			idp.mu.Lock()
			nonce := idp.nonce
			idp.mu.Unlock()
			idToken, err := idp.idToken(srv.URL, nonce)
			if err != nil {
				http.Error(w, "token signing failed", http.StatusInternalServerError)
				return
			}
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"access_token": "api-provider-access", "token_type": "Bearer",
				"expires_in": 300, "id_token": idToken,
			})
		case "/userinfo":
			w.Header().Set("content-type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sub": "api-subject", "email": "apiuser@example.test",
				"email_verified": true, "name": "API Federated User",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return idp, srv
}

func (i *fedAPIMockIdP) setNonce(nonce string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.nonce = nonce
}

func TestFederationHTTPConnectionManagementPayloadAuthorityRejectionAndFlow(t *testing.T) {
	pool, st := fedAPIPool(t)
	idp, idpServer := newFedAPIMockIdP(t)
	providerClient, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{Timeout: 2 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	handler := api.NewWithConfig(st, ceremony.Config{TokenSecret: fedAPISecret}, ceremony.WebAuthnConfig{})
	mux := http.NewServeMux()
	handler.MountIdentityConnection(mux, api.IdentityConnectionHTTPOptions{Ceremony: ceremony.Config{TokenSecret: fedAPISecret}})
	handler.MountFederation(mux, api.FederationHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: fedAPISecret}, Provider: providerClient,
	})

	// Federation ceremony start is public; connection management requires
	// verified subject + exact permission, with platform-admin jti bypass.
	if rec := fedAPIServe(mux, fedAPIJSONRequest(http.MethodPost, "/v1/federation/start", `{}`)); rec.Code != http.StatusBadRequest || routePermissionErrorCode(t, rec) != "federation.invalid_request" {
		t.Fatalf("federation start without claims = %d body=%s", rec.Code, rec.Body.String())
	}
	withPerms := func(method, target, body string, permissions ...string) *http.Request {
		return fedAPIClaimsRequestWithPermissions(fedAPIJSONRequest(method, target, body), fedAPITenant, fedAPISubject, permissions)
	}
	for _, tc := range []struct {
		name, method, path, body string
	}{
		{"provider connection list", http.MethodGet, "/v1/federation/connections", ""},
		{"provider connection create", http.MethodPost, "/v1/federation/connections", `{}`},
		{"provider connection update", http.MethodPatch, "/v1/federation/connections/" + fedAPITenant, `{}`},
		{"identity connection list", http.MethodGet, "/v1/identity-connections", ""},
		{"identity connection create", http.MethodPost, "/v1/identity-connections", `{}`},
		{"identity connection update", http.MethodPatch, "/v1/identity-connections/" + fedAPITenant, `{}`},
	} {
		rec := fedAPIServe(mux, withPerms(tc.method, tc.path, tc.body))
		if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
			t.Fatalf("%s without permission = %d body=%s", tc.name, rec.Code, rec.Body.String())
		}
	}
	// Read permissions allow list only; mutations stay denied.
	if rec := fedAPIServe(mux, withPerms(http.MethodGet, "/v1/federation/connections", "", api.PermissionFederationRead)); rec.Code != http.StatusOK {
		t.Fatalf("provider connection list with read permission = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := fedAPIServe(mux, withPerms(http.MethodPatch, "/v1/federation/connections/"+fedAPITenant, `{}`, api.PermissionFederationRead)); rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
		t.Fatalf("provider connection update with read permission = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := fedAPIServe(mux, withPerms(http.MethodGet, "/v1/identity-connections", "", api.PermissionIdentityConnectionRead)); rec.Code != http.StatusOK {
		t.Fatalf("identity connection list with read permission = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := fedAPIServe(mux, withPerms(http.MethodPost, "/v1/identity-connections", `{}`, api.PermissionIdentityConnectionRead)); rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
		t.Fatalf("identity connection create with read permission = %d body=%s", rec.Code, rec.Body.String())
	}
	// Manage permissions pass the route gate (invalid body reaches handler 400).
	if rec := fedAPIServe(mux, withPerms(http.MethodPatch, "/v1/federation/connections/"+fedAPITenant, `{`, api.PermissionFederationManage)); rec.Code != http.StatusBadRequest || routePermissionErrorCode(t, rec) != "federation.invalid_request" {
		t.Fatalf("provider connection update with manage permission = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := fedAPIServe(mux, withPerms(http.MethodPatch, "/v1/identity-connections/"+fedAPITenant, `{`, api.PermissionIdentityConnectionManage)); rec.Code != http.StatusBadRequest || routePermissionErrorCode(t, rec) != "federation.invalid_request" {
		t.Fatalf("identity connection update with manage permission = %d body=%s", rec.Code, rec.Body.String())
	}
	// Platform admin bypass requires a non-empty signed jti.
	adminClaims := &httpx.Claims{
		TenantID: fedAPITenant, AppID: fedAPIApp, RealmID: fedAPIRealm, ScopeType: "tenant",
		PlatformAdmin: true,
	}
	adminClaims.Subject = fedAPISubject
	adminReq := httptest.NewRequest(http.MethodGet, "/v1/federation/connections", nil)
	adminReq = adminReq.WithContext(httpx.WithClaims(adminReq.Context(), adminClaims))
	if rec := fedAPIServe(mux, adminReq); rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.platform_admin_invalid" {
		t.Fatalf("platform admin without jti = %d body=%s", rec.Code, rec.Body.String())
	}
	adminClaims.ID = "fed-admin-jti"
	adminReq = httptest.NewRequest(http.MethodGet, "/v1/identity-connections", nil)
	adminReq = adminReq.WithContext(httpx.WithClaims(adminReq.Context(), adminClaims))
	if rec := fedAPIServe(mux, adminReq); rec.Code != http.StatusOK {
		t.Fatalf("platform admin with jti bypass = %d body=%s", rec.Code, rec.Body.String())
	}

	// Management requires authenticated claims; bodies reject tenant/partner
	// authority selectors and unknown fields.
	if rec := fedAPIServe(mux, fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections", `{}`)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("create provider connection without claims = %d body=%s", rec.Code, rec.Body.String())
	}
	req := fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections",
		`{"name":"Bad","strategy":"database","tenant_id":"`+fedAPITenant+`"}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("create provider connection with tenant_id = %d body=%s", rec.Code, rec.Body.String())
	}
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections",
		`{"name":"Bad","strategy":"database","unexpected":true}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("create provider connection with unknown field = %d body=%s", rec.Code, rec.Body.String())
	}

	configJSON := `{"metadata_url":"` + idpServer.URL + `/.well-known/openid-configuration","issuer":"` + idpServer.URL + `","client_id":"api-provider-client","client_secret":"api-provider-secret","scopes":["openid","email"],"redirect_origins":["https://app.example.test"],"email_linking":"verified_existing_user_only"}`
	createBody := `{"name":"API OIDC","strategy":"oidc","display_name":"API OIDC","configuration":` + configJSON + `}`
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections", createBody), fedAPITenant, fedAPISubject)
	rec := fedAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create provider connection = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "api-provider-secret") {
		t.Fatalf("create provider connection response leaked client secret: %s", rec.Body.String())
	}
	created := routeMountDecode(t, rec)
	connID, _ := created["id"].(string)
	if connID == "" {
		t.Fatalf("missing connection id: %v", created)
	}
	// Authority query selectors are rejected on list.
	req = fedAPIClaimsRequest(httptest.NewRequest(http.MethodGet, "/v1/federation/connections?tenant_id="+fedAPITenant, nil), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("list connections with tenant_id query = %d body=%s", rec.Code, rec.Body.String())
	}
	req = fedAPIClaimsRequest(httptest.NewRequest(http.MethodGet, "/v1/federation/connections", nil), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), connID) {
		t.Fatalf("list connections = %d body=%s", rec.Code, rec.Body.String())
	}

	// Identity connection management rejects payload authority selectors too.
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/identity-connections",
		`{"connection_key":"api-oidc","protocol":"oidc","issuer":"https://idp.example.test","client_id":"`+fedAPIClient+`","realm_id":"`+fedAPIRealm+`"}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("create identity connection with realm_id = %d body=%s", rec.Code, rec.Body.String())
	}
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/identity-connections",
		`{"connection_key":"api-oidc","protocol":"oidc","issuer":"https://idp.example.test","client_id":"`+fedAPIClient+`"}`), fedAPITenant, fedAPISubject)
	rec = fedAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create identity connection = %d body=%s", rec.Code, rec.Body.String())
	}
	idConn := routeMountDecode(t, rec)
	idConnID, _ := idConn["id"].(string)
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/identity-connections/"+idConnID+"/enable", ""), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusOK || routeMountDecode(t, rec)["status"] != "active" {
		t.Fatalf("enable identity connection = %d body=%s", rec.Code, rec.Body.String())
	}

	// Domain lifecycle via HTTP: normalized uniqueness + verify.
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections/"+connID+"/domains", `{"domain":"  Example.Test. "}`), fedAPITenant, fedAPISubject)
	rec = fedAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("add domain = %d body=%s", rec.Code, rec.Body.String())
	}
	domainBody := routeMountDecode(t, rec)
	domainID, _ := domainBody["id"].(string)
	token, _ := domainBody["verification_token"].(string)
	if domainID == "" || token == "" || domainBody["domain"] != "example.test" {
		t.Fatalf("domain body = %v", domainBody)
	}
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections/"+connID+"/domains", `{"domain":"example.test"}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusConflict {
		t.Fatalf("duplicate domain = %d body=%s", rec.Code, rec.Body.String())
	}
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/connections/"+connID+"/domains/"+domainID+"/verify", `{"token":"`+token+`"}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusOK || routeMountDecode(t, rec)["verification_status"] != "verified" {
		t.Fatalf("verify domain = %d body=%s", rec.Code, rec.Body.String())
	}

	// Federation start rejects payload authority selectors/query selectors.
	req = fedAPIClaimsRequest(fedAPIJSONRequest(http.MethodPost, "/v1/federation/login",
		`{"connection_id":"`+connID+`","domain":"example.test","redirect_uri":"https://app.example.test/callback","client_id":"`+fedAPIClient+`","tenant_id":"`+fedAPITenant+`"}`), fedAPITenant, fedAPISubject)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("federation start with tenant_id = %d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/v1/federation/login?tenant_id="+fedAPITenant,
		strings.NewReader(`{"connection_id":"`+connID+`","domain":"example.test","redirect_uri":"https://app.example.test/callback","client_id":"`+fedAPIClient+`"}`))
	req.Header.Set("Content-Type", "application/json")
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("federation start with tenant_id query = %d body=%s", rec.Code, rec.Body.String())
	}

	loginBody := `{"connection_id":"` + connID + `","domain":"Example.Test.","redirect_uri":"https://app.example.test/callback","client_id":"` + fedAPIClient + `"}`
	req = fedAPIJSONRequest(http.MethodPost, "/v1/federation/login", loginBody)
	rec = fedAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("federation start = %d body=%s", rec.Code, rec.Body.String())
	}
	startBody := routeMountDecode(t, rec)
	state, _ := startBody["state"].(string)
	authURL, _ := startBody["authorization_url"].(string)
	if state == "" || authURL == "" {
		t.Fatalf("federation start body = %v", startBody)
	}
	parsedAuth, err := url.Parse(authURL)
	if err != nil {
		t.Fatal(err)
	}
	if parsedAuth.Query().Get("nonce") == "" || parsedAuth.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("authorization url = %s", authURL)
	}
	idp.setNonce(parsedAuth.Query().Get("nonce"))

	// Callback rejects authority query selector, mismatch redirect, then
	// succeeds with session issuance and rejects replay.
	req = httptest.NewRequest(http.MethodGet, "/v1/federation/callback?tenant_id="+fedAPITenant+"&state="+url.QueryEscape(state)+"&code=code-1", nil)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("callback with tenant_id query = %d body=%s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/federation/callback?state="+url.QueryEscape(state)+"&code=code-1&redirect_uri="+url.QueryEscape("https://app.example.test/other"), nil)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "federation.redirect_mismatch") {
		t.Fatalf("callback redirect mismatch = %d body=%s", rec.Code, rec.Body.String())
	}
	// The mismatched attempt consumed the single-use state.
	req = httptest.NewRequest(http.MethodGet, "/v1/federation/callback?state="+url.QueryEscape(state)+"&code=code-1", nil)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "federation.state_replayed") {
		t.Fatalf("callback after consumed state = %d body=%s", rec.Code, rec.Body.String())
	}

	// Fresh login + successful callback.
	req = fedAPIJSONRequest(http.MethodPost, "/v1/federation/login", loginBody)
	rec = fedAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second federation start = %d body=%s", rec.Code, rec.Body.String())
	}
	startBody = routeMountDecode(t, rec)
	state, _ = startBody["state"].(string)
	authURL, _ = startBody["authorization_url"].(string)
	parsedAuth, _ = url.Parse(authURL)
	idp.setNonce(parsedAuth.Query().Get("nonce"))
	req = httptest.NewRequest(http.MethodGet, "/v1/federation/callback?state="+url.QueryEscape(state)+"&code=code-1", nil)
	rec = fedAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("successful callback = %d body=%s", rec.Code, rec.Body.String())
	}
	cb := routeMountDecode(t, rec)
	if cb["status"] != "authenticated" || cb["account_id"] != fedAPIAccount ||
		cb["session_token"] == "" || cb["refresh_token"] == "" || cb["linked"] != true {
		t.Fatalf("callback body = %v", cb)
	}
	if rec.Header().Get("cache-control") != "no-store" {
		t.Fatalf("callback must be no-store: %q", rec.Header().Get("cache-control"))
	}
	// Replay through HTTP is rejected as conflict.
	req = httptest.NewRequest(http.MethodGet, "/v1/federation/callback?state="+url.QueryEscape(state)+"&code=code-1", nil)
	if rec := fedAPIServe(mux, req); rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), "federation.state_replayed") {
		t.Fatalf("http replay = %d body=%s", rec.Code, rec.Body.String())
	}
	var links int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM auth.federated_identities WHERE connection_id = $1::uuid AND account_id = $2::uuid`, connID, fedAPIAccount).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Fatalf("federated identities = %d", links)
	}
}
