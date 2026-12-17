package api_test

// Wave-3a OAuth HTTP route proofs on isolated scratch Postgres:
// authorize 302 + exact validation, client_secret_post and
// client_secret_basic token exchange, refresh rotation, forbidden
// authority selector rejection, device activation/poll, consent
// prompt/accept/list/revoke, and CSRF cookie/token issuance. Skips
// when IROVEE_TEST_PG_DSN is unset.

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
	"github.com/irovee/starter-base/httpx"
)

const (
	aoRealm  = "0198f1a4-7c0e-7c21-8c21-8c218c218c21"
	aoApp    = "0198f1a4-7c0e-7b21-8b21-8b218b218b21"
	aoTenant = "0198f1a4-7c0e-7a21-8a21-8a218a218a21"
	aoAcct   = "0198f1a4-7c0e-7d21-8d21-8d218d218d21"
)

func aoauthV7(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := time.Now().UnixMilli()
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func oauthAPISetup(t *testing.T) (*pgxpool.Pool, *store.Store, string, ceremony.Config) {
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
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	now := time.Now().UTC()
	secretHash, err := ceremony.HashSecret("api-client-secret")
	if err != nil {
		t.Fatal(err)
	}
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.example.com', 'API Realm', 'auth.example.com', 'API', 'api-realm', 'active', $1::uuid, $1::uuid, $2, $2)`, []any{aoRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'API App', $2::uuid, 'api-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{aoApp, aoRealm, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'API Tenant', 'api-tenant', true, $2::uuid, $3, $3)`, []any{aoTenant, aoApp, now}},
		{`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`, []any{aoAcct, aoRealm, now}},
		{`INSERT INTO auth.application_memberships (id, application_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`, []any{"0198f1a4-7c0e-7d31-8d31-8d318d318d31", aoApp, aoAcct, now}},
		{`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`, []any{"0198f1a4-7c0e-7d32-8d32-8d328d328d32", aoTenant, aoAcct, now}},
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s.sql, s.args...); err != nil {
			t.Fatalf("seed api oauth base: %v", err)
		}
	}
	clientID := aoauthV7(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients
		(id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes,
		 confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, 'API OAuth Client', $3, 'https://app.example.com/callback',
			'authorization_code refresh_token urn:ietf:params:oauth:grant-type:device_code',
			'openid profile email', true, false, true, true, 'active', 300, $4, $4)`,
		clientID, aoApp, secretHash, now); err != nil {
		t.Fatalf("seed api client: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_settings (id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '{"allowed_audiences":["api"],"default_audience":"api"}'::jsonb, $4, $4)`,
		aoauthV7(t), aoApp, clientID, now); err != nil {
		t.Fatalf("seed api client settings: %v", err)
	}
	cfg := ceremony.Config{PasswordPepper: "api-pepper", TokenSecret: "api-oauth-token-secret"}
	return pool, store.New(pool), clientID, cfg
}

func withClaims(req *http.Request, tenantID, subject string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: aoApp, RealmID: aoRealm,
		ScopeType: "app",
	}
	claims.Subject = subject
	if tenantID != "" {
		claims.ScopeType = "tenant"
	}
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func decodeJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func pkceChallengeAPI(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func basicHeader(id, secret string) string {
	return "Basic " + base64.StdEncoding.EncodeToString([]byte(url.QueryEscape(id)+":"+url.QueryEscape(secret)))
}

func TestOAuthHTTPAuthorizeTokenRefreshAndClientAuth(t *testing.T) {
	_, st, clientID, cfg := oauthAPISetup(t)
	h := api.NewOAuth(st, cfg, "https://auth.example.com")
	mux := http.NewServeMux()
	h.MountOAuth(mux)

	verifier := "http-flow-verifier-1234567890abcdefghijklmnopqrstuvwxyz"
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", "https://app.example.com/callback")
	q.Set("scope", "openid email")
	q.Set("state", "state-http")
	q.Set("nonce", "nonce-http")
	q.Set("audience", "api")
	q.Set("code_challenge", pkceChallengeAPI(verifier))
	q.Set("code_challenge_method", "S256")
	req := httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+q.Encode(), nil)
	req = withClaims(req, "", aoAcct)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusFound {
		t.Fatalf("authorize status = %d body=%s", rec.Code, rec.Body.String())
	}
	location, err := url.Parse(rec.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	code := location.Query().Get("code")
	if code == "" || location.Query().Get("state") != "state-http" || location.Host != "app.example.com" {
		t.Fatalf("authorize redirect = %q", rec.Header().Get("Location"))
	}

	// authorization_code grant with client_secret_post.
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", clientID)
	form.Set("client_secret", "api-client-secret")
	form.Set("code", code)
	form.Set("redirect_uri", "https://app.example.com/callback")
	form.Set("code_verifier", verifier)
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("token status = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("cache-control") != "no-store" {
		t.Fatal("token response must be no-store")
	}
	body := decodeJSON(t, rec)
	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)
	if access == "" || refresh == "" || body["token_type"] != "Bearer" || body["scope"] != "openid email" {
		t.Fatalf("token body = %#v", body)
	}

	// refresh_token grant with client_secret_basic + scope narrowing.
	form = url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)
	form.Set("scope", "openid")
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", basicHeader(clientID, "api-client-secret"))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("refresh status = %d body=%s", rec.Code, rec.Body.String())
	}
	body = decodeJSON(t, rec)
	if body["scope"] != "openid" || body["refresh_token"] == "" || body["refresh_token"] == refresh {
		t.Fatalf("refresh body = %#v", body)
	}

	// Both basic and post secret is ambiguous -> invalid_request.
	form = url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refresh)
	form.Set("client_secret", "api-client-secret")
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", basicHeader(clientID, "api-client-secret"))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || decodeJSON(t, rec)["error"] != "invalid_request" {
		t.Fatalf("multi client auth = %d %s", rec.Code, rec.Body.String())
	}

	// Wrong basic secret -> 401 invalid_client.
	form.Del("client_secret")
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", basicHeader(clientID, "wrong-secret"))
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || decodeJSON(t, rec)["error"] != "invalid_client" {
		t.Fatalf("wrong secret = %d %s", rec.Code, rec.Body.String())
	}

	// Unsupported grant.
	form = url.Values{}
	form.Set("grant_type", "password")
	form.Set("client_id", clientID)
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || decodeJSON(t, rec)["error"] != "unsupported_grant_type" {
		t.Fatalf("unsupported grant = %d %s", rec.Code, rec.Body.String())
	}
}

func TestOAuthHTTPAuthorizeRejectsAuthoritySelectors(t *testing.T) {
	_, st, clientID, cfg := oauthAPISetup(t)
	h := api.NewOAuth(st, cfg)
	mux := http.NewServeMux()
	h.MountOAuth(mux)

	for _, field := range []string{"user_id", "tenant_id", "tenant_slug", "app_id", "realm_id"} {
		t.Run(field, func(t *testing.T) {
			body := map[string]string{
				"response_type": "code", "client_id": clientID,
				"redirect_uri": "https://app.example.com/callback",
				"scope":        "openid", "nonce": "n", "audience": "api",
				"code_challenge": pkceChallengeAPI("v"), "code_challenge_method": "S256",
				field: "forged",
			}
			raw, _ := json.Marshal(body)
			req := httptest.NewRequest(http.MethodPost, "/oauth/authorize", strings.NewReader(string(raw)))
			req.Header.Set("Content-Type", "application/json")
			req = withClaims(req, "", aoAcct)
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
			}
			resp := decodeJSON(t, rec)
			if resp["error"] != "invalid_request" || !strings.Contains(resp["error_description"].(string), field+" is not accepted") {
				t.Fatalf("body = %#v", resp)
			}
		})
	}

	// Query authority selector is rejected too.
	req := httptest.NewRequest(http.MethodGet, "/oauth/authorize?response_type=code&client_id="+clientID+"&redirect_uri=https://app.example.com/callback&tenant_id="+aoTenant, nil)
	req = withClaims(req, "", aoAcct)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("query tenant_id status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Missing authenticated principal.
	q := url.Values{}
	q.Set("response_type", "code")
	q.Set("client_id", clientID)
	q.Set("redirect_uri", "https://app.example.com/callback")
	q.Set("scope", "openid")
	q.Set("nonce", "n")
	q.Set("audience", "api")
	q.Set("code_challenge", pkceChallengeAPI("v"))
	q.Set("code_challenge_method", "S256")
	req = httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+q.Encode(), nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || decodeJSON(t, rec)["error"] != "invalid_token" {
		t.Fatalf("missing claims = %d %s", rec.Code, rec.Body.String())
	}

	// Prefix redirect URI rejected (exact allowlist).
	q.Set("redirect_uri", "https://app.example.com/callback/extra")
	req = httptest.NewRequest(http.MethodGet, "/oauth/authorize?"+q.Encode(), nil)
	req = withClaims(req, "", aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || decodeJSON(t, rec)["error"] != "invalid_request" {
		t.Fatalf("bad redirect = %d %s", rec.Code, rec.Body.String())
	}
}

func TestOAuthHTTPDeviceConsentAndCSRF(t *testing.T) {
	_, st, clientID, cfg := oauthAPISetup(t)
	h := api.NewOAuth(st, cfg, "https://auth.example.com")
	mux := http.NewServeMux()
	h.MountOAuth(mux)

	// Device code start (client authentication via secret_post).
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("client_secret", "api-client-secret")
	form.Set("scope", "openid email")
	form.Set("audience", "api")
	req := httptest.NewRequest(http.MethodPost, "/oauth/device/code", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("device start = %d %s", rec.Code, rec.Body.String())
	}
	deviceBody := decodeJSON(t, rec)
	deviceCode, _ := deviceBody["device_code"].(string)
	userCode, _ := deviceBody["user_code"].(string)
	if deviceCode == "" || userCode == "" || deviceBody["interval"].(float64) != 5 ||
		deviceBody["verification_uri"] != "https://auth.example.com/oauth/device/activate" {
		t.Fatalf("device body = %#v", deviceBody)
	}

	// Activation rejects client-supplied authority selectors.
	activateBody := map[string]any{"user_code": userCode, "action": "approve", "tenant_id": aoTenant}
	raw, _ := json.Marshal(activateBody)
	req = httptest.NewRequest(http.MethodPost, "/oauth/device/activate", strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest || decodeJSON(t, rec)["error"] != "invalid_request" {
		t.Fatalf("forbidden tenant activate = %d %s", rec.Code, rec.Body.String())
	}

	// Approve with trusted tenant/realm context.
	raw, _ = json.Marshal(map[string]any{"user_code": userCode, "action": "approve"})
	req = httptest.NewRequest(http.MethodPost, "/oauth/device/activate", strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || decodeJSON(t, rec)["status"] != "approved" {
		t.Fatalf("approve = %d %s", rec.Code, rec.Body.String())
	}
	// GET form is served.
	req = httptest.NewRequest(http.MethodGet, "/oauth/device/activate?user_code="+userCode, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "form") {
		t.Fatalf("activate form = %d %s", rec.Code, rec.Body.String())
	}
	// Approved device poll issues tokens.
	form = url.Values{}
	form.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")
	form.Set("client_id", clientID)
	form.Set("client_secret", "api-client-secret")
	form.Set("device_code", deviceCode)
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || decodeJSON(t, rec)["access_token"] == "" {
		t.Fatalf("device token = %d %s", rec.Code, rec.Body.String())
	}

	// Consent prompt -> accept -> already granted -> list -> revoke.
	consentQuery := url.Values{}
	consentQuery.Set("client_id", clientID)
	consentQuery.Set("redirect_uri", "https://app.example.com/callback")
	consentQuery.Set("scope", "email openid")
	consentQuery.Set("state", "state-consent")
	req = httptest.NewRequest(http.MethodGet, "/oauth/consent?"+consentQuery.Encode(), nil)
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("consent prompt = %d %s", rec.Code, rec.Body.String())
	}
	prompt := decodeJSON(t, rec)
	if prompt["requires_prompt"] != true || prompt["already_granted"] != false {
		t.Fatalf("consent prompt body = %#v", prompt)
	}
	decisionRaw, _ := json.Marshal(map[string]any{
		"client_id": clientID, "redirect_uri": "https://app.example.com/callback",
		"scope": "email openid", "state": "state-consent", "decision": "accept",
	})
	req = httptest.NewRequest(http.MethodPost, "/oauth/consent", strings.NewReader(string(decisionRaw)))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("consent decide = %d %s", rec.Code, rec.Body.String())
	}
	decision := decodeJSON(t, rec)
	grantID, _ := decision["grant_id"].(string)
	if decision["decision"] != "accept" || grantID == "" {
		t.Fatalf("consent decision = %#v", decision)
	}
	req = httptest.NewRequest(http.MethodGet, "/oauth/consent?"+consentQuery.Encode(), nil)
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || decodeJSON(t, rec)["already_granted"] != true {
		t.Fatalf("consent prompt after accept = %d %s", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/oauth/consents?client_id="+clientID, nil)
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("consent list = %d %s", rec.Code, rec.Body.String())
	}
	items, _ := decodeJSON(t, rec)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("consent list items = %#v", items)
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/consents/"+grantID+"/revoke", strings.NewReader(`{"reason":"user_requested"}`))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || decodeJSON(t, rec)["status"] != "revoked" {
		t.Fatalf("consent revoke = %d %s", rec.Code, rec.Body.String())
	}

	// CSRF issue requires authenticated context and sets HttpOnly cookie.
	req = httptest.NewRequest(http.MethodGet, "/csrf", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("csrf without claims = %d", rec.Code)
	}
	req = httptest.NewRequest(http.MethodGet, "/csrf", nil)
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("csrf = %d %s", rec.Code, rec.Body.String())
	}
	csrfBody := decodeJSON(t, rec)
	if csrfBody["csrf_token"] == "" {
		t.Fatalf("csrf body = %#v", csrfBody)
	}
	cookies := rec.Result().Cookies()
	var contextCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == "pm_auth_csrf_context" {
			contextCookie = c
		}
	}
	if contextCookie == nil || !contextCookie.HttpOnly || contextCookie.Value == "" {
		t.Fatalf("csrf context cookie = %+v", contextCookie)
	}
	_ = context.Background()
}

func TestOAuthHTTPV1AliasesAndHarnessPrefix(t *testing.T) {
	_, st, clientID, cfg := oauthAPISetup(t)
	h := api.NewOAuth(st, cfg, "https://auth.example.com")
	mux := http.NewServeMux()
	h.MountOAuth(mux)
	harness := http.StripPrefix("/auth", mux)

	unsupportedTokenForm := func() *strings.Reader {
		form := url.Values{}
		form.Set("grant_type", "password")
		form.Set("client_id", clientID)
		return strings.NewReader(form.Encode())
	}

	// Root, /v1, and harness-prefixed token routes all reach the handler.
	for _, path := range []string{
		"/oauth/token",
		"/v1/oauth/token",
		"/auth/v1/oauth/token",
	} {
		req := httptest.NewRequest(http.MethodPost, path, unsupportedTokenForm())
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		rec := httptest.NewRecorder()
		if strings.HasPrefix(path, "/auth/") {
			harness.ServeHTTP(rec, req)
		} else {
			mux.ServeHTTP(rec, req)
		}
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("POST %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if body := decodeJSON(t, rec); body["error"] != "unsupported_grant_type" {
			t.Fatalf("POST %s body = %#v", path, body)
		}
	}

	// Every /v1 alias reaches its handler (no 404 fallback).
	reachCases := []struct {
		method string
		path   string
		status int
	}{
		{http.MethodGet, "/v1/oauth/authorize", http.StatusUnauthorized},
		{http.MethodGet, "/v1/oauth/device/code", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v1/oauth/device/activate", http.StatusOK},
		{http.MethodGet, "/v1/oauth/consent", http.StatusUnauthorized},
		{http.MethodGet, "/v1/oauth/consents", http.StatusUnauthorized},
		{http.MethodGet, "/v1/oauth/consents/not-a-path", http.StatusMethodNotAllowed},
		{http.MethodGet, "/v1/csrf", http.StatusUnauthorized},
	}
	for _, tc := range reachCases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Fatalf("%s %s = %d want %d body=%s", tc.method, tc.path, rec.Code, tc.status, rec.Body.String())
		}
	}

	// Harness-prefixed CSRF is reachable with authenticated context.
	req := withClaims(httptest.NewRequest(http.MethodGet, "/auth/v1/csrf", nil), aoTenant, aoAcct)
	rec := httptest.NewRecorder()
	harness.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /auth/v1/csrf = %d body=%s", rec.Code, rec.Body.String())
	}
	if body := decodeJSON(t, rec); body["csrf_token"] == "" {
		t.Fatalf("csrf body = %#v", body)
	}

	// Create a consent grant, then revoke it through the harness prefix.
	decisionRaw, _ := json.Marshal(map[string]any{
		"client_id": clientID, "redirect_uri": "https://app.example.com/callback",
		"scope": "email openid", "state": "state-v1", "decision": "accept",
	})
	req = httptest.NewRequest(http.MethodPost, "/v1/oauth/consent", strings.NewReader(string(decisionRaw)))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /v1/oauth/consent = %d body=%s", rec.Code, rec.Body.String())
	}
	grantID, _ := decodeJSON(t, rec)["grant_id"].(string)
	if grantID == "" {
		t.Fatal("consent decision missing grant_id")
	}
	req = httptest.NewRequest(http.MethodPost, "/auth/v1/oauth/consents/"+grantID+"/revoke", strings.NewReader(`{"reason":"user_requested"}`))
	req.Header.Set("Content-Type", "application/json")
	req = withClaims(req, aoTenant, aoAcct)
	rec = httptest.NewRecorder()
	harness.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /auth/v1/oauth/consents/{id}/revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	revoked := decodeJSON(t, rec)
	if revoked["id"] != grantID || revoked["status"] != "revoked" {
		t.Fatalf("revoke body = %#v want id=%s", revoked, grantID)
	}
}
