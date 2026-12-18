package api_test

// Wave-2/3 runtime mount proofs through the real Handler.Routes() path:
// generated list routes stay intact while JWKS, OAuth/OIDC, MFA,
// WebAuthn, and hosted-login routes are mounted with fail-closed
// defaults when ceremony secrets/WebAuthn relying-party config are
// absent. Also covers the env-over-file runtime config loader.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	routeMountRealm   = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	routeMountApp     = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	routeMountTenant  = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	routeMountAccount = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
)

func routeMountPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func routeMountClaims(req *http.Request, tenantID, subject string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: routeMountApp, RealmID: routeMountRealm, ScopeType: "tenant",
		Permissions: wave5AllRoutePermissions(),
	}
	claims.Subject = subject
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func routeMountServe(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func routeMountDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func TestRoutesMountWave2AndWave3WithGeneratedLists(t *testing.T) {
	pool := routeMountPool(t)
	h := api.New(store.New(pool)).Routes()

	// Existing generated list route remains mounted and requires its
	// generated-list read permission.
	rec := routeMountServe(h, routeMountClaims(
		httptest.NewRequest(http.MethodGet, "/v1/accounts?limit=5", nil),
		routeMountTenant, routeMountAccount))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/accounts = %d body=%s", rec.Code, rec.Body.String())
	}
	if _, ok := routeMountDecode(t, rec)["items"]; !ok {
		t.Fatalf("accounts response missing items: %s", rec.Body.String())
	}
	rec = routeMountServe(h, httptest.NewRequest(http.MethodGet, "/v1/swagger/doc.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/swagger/doc.json = %d", rec.Code)
	}

	// Wave-2 JWKS route responds (unknown realm -> empty key list).
	rec = routeMountServe(h, httptest.NewRequest(http.MethodGet, "/v1/jwks?realm_id="+routeMountRealm, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/jwks = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("cache-control") == "" {
		t.Fatal("jwks response must be cacheable")
	}
	if _, ok := routeMountDecode(t, rec)["keys"]; !ok {
		t.Fatalf("jwks response missing keys: %s", rec.Body.String())
	}

	// Wave-3 MFA route reachable; missing claims fails closed with 401.
	rec = routeMountServe(h, httptest.NewRequest(http.MethodPost, "/v1/mfa/enroll", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /v1/mfa/enroll without claims = %d body=%s", rec.Code, rec.Body.String())
	}

	// Wave-3 WebAuthn route reachable; missing claims fails closed with 401.
	rec = routeMountServe(h, httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/begin", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /v1/webauthn/register/begin without claims = %d body=%s", rec.Code, rec.Body.String())
	}

	// Wave-3 OAuth token handler reachable with expected protocol failure.
	form := url.Values{}
	form.Set("grant_type", "password")
	form.Set("client_id", routeMountApp)
	req := httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusBadRequest || routeMountDecode(t, rec)["error"] != "unsupported_grant_type" {
		t.Fatalf("POST /oauth/token = %d body=%s", rec.Code, rec.Body.String())
	}

	// Wave-3 authorize-UI CSRF route reachable; missing claims -> 401.
	rec = routeMountServe(h, httptest.NewRequest(http.MethodGet, "/csrf", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /csrf without claims = %d body=%s", rec.Code, rec.Body.String())
	}

	// Wave-3c hosted-login routes reachable; missing bearer -> 401.
	rec = routeMountServe(h, httptest.NewRequest(http.MethodPost, "/v1/public/hosted-login/context", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /v1/public/hosted-login/context without bearer = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = routeMountServe(h, httptest.NewRequest(http.MethodPost, "/v1/public/hosted-login/session", strings.NewReader(`{}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("POST /v1/public/hosted-login/session without bearer = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRoutesMountFailClosedWithoutSecrets(t *testing.T) {
	pool := routeMountPool(t)
	h := api.New(store.New(pool)).Routes()

	// MFA with authenticated context but no token secret -> explicit config error.
	req := routeMountClaims(httptest.NewRequest(http.MethodPost, "/v1/mfa/enroll", strings.NewReader(`{}`)),
		routeMountTenant, routeMountAccount)
	rec := routeMountServe(h, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("mfa enroll without secret = %d body=%s", rec.Code, rec.Body.String())
	}
	body := routeMountDecode(t, rec)
	errBody, _ := body["error"].(map[string]any)
	if errBody["code"] != "mfa.misconfigured" {
		t.Fatalf("mfa enroll without secret body = %#v", body)
	}

	// WebAuthn with authenticated context but no token secret -> explicit config error.
	req = routeMountClaims(httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/begin", nil),
		routeMountTenant, routeMountAccount)
	req.Header.Set("X-WebAuthn-Binding", strings.Repeat("b", 32))
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("webauthn begin without secret = %d body=%s", rec.Code, rec.Body.String())
	}
	body = routeMountDecode(t, rec)
	errBody, _ = body["error"].(map[string]any)
	if errBody["code"] != "webauthn.misconfigured" {
		t.Fatalf("webauthn begin without secret body = %#v", body)
	}

	// OAuth CSRF with authenticated context but no token secret -> clear config error.
	req = routeMountClaims(httptest.NewRequest(http.MethodGet, "/csrf", nil),
		routeMountTenant, routeMountAccount)
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("csrf without secret = %d body=%s", rec.Code, rec.Body.String())
	}
	body = routeMountDecode(t, rec)
	if body["error"] != "server_error" || !strings.Contains(body["error_description"].(string), "configuration error") {
		t.Fatalf("csrf without secret body = %#v", body)
	}

	// Hosted login with bearer but no token secret -> explicit config error.
	req = httptest.NewRequest(http.MethodPost, "/v1/public/hosted-login/context", strings.NewReader(`{}`))
	req.Header.Set("Authorization", "Bearer bogus-session")
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusInternalServerError || routeMountDecode(t, rec)["error"] != "auth_not_configured" {
		t.Fatalf("hosted login without secret = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRuntimeAuthConfigLoaderEnvOverFile(t *testing.T) {
	for _, key := range []string{
		"IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER", "IROVEE_AUTH_TOKEN_SECRET",
		"IROVEE_AUTH_ISSUER", "IROVEE_AUTH_CODE_TTL", "IROVEE_DEVICE_CODE_TTL",
		"IROVEE_DEVICE_POLL_INTERVAL", "IROVEE_CSRF_TTL",
		"IROVEE_WEBAUTHN_RP_ID", "IROVEE_WEBAUTHN_RP_NAME", "IROVEE_WEBAUTHN_ORIGINS",
		"IROVEE_WEBAUTHN_CHALLENGE_TTL", "IROVEE_WEBAUTHN_TIMEOUT_MS",
		"IROVEE_AUTH_CORS_ORIGINS",
	} {
		t.Setenv(key, "")
	}

	// Missing everything is not a loader error; handlers fail closed.
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty config must load: %v", err)
	}
	if cfg.Ceremony.TokenSecret != "" || cfg.Ceremony.PasswordPepper != "" ||
		cfg.WebAuthn.RPID != "" || len(cfg.WebAuthn.RPOrigins) != 0 {
		t.Fatalf("empty config must stay zero/fail-closed: %+v", cfg)
	}

	file := map[string]string{
		"auth_pepper":            "file-pepper",
		"auth_token_secret":      "file-token-secret",
		"auth_issuer":            "https://auth.example.test/",
		"auth_code_ttl":          "7m",
		"device_code_ttl":        "12m",
		"device_poll_interval":   "9s",
		"csrf_ttl":               "20m",
		"webauthn_rp_id":         "auth.example.test",
		"webauthn_rp_name":       "Example Auth",
		"webauthn_origins":       "https://auth.example.test, https://login.example.test",
		"webauthn_challenge_ttl": "4m",
		"webauthn_timeout_ms":    "45000",
	}
	t.Setenv("IROVEE_AUTH_TOKEN_SECRET", "env-token-secret")
	t.Setenv("IROVEE_AUTH_CODE_TTL", "6m")
	cfg, err = authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Ceremony.TokenSecret != "env-token-secret" {
		t.Fatalf("env token secret must win, got %q", cfg.Ceremony.TokenSecret)
	}
	if cfg.Ceremony.PasswordPepper != "file-pepper" {
		t.Fatalf("file pepper must fill, got %q", cfg.Ceremony.PasswordPepper)
	}
	if cfg.Ceremony.AuthCodeTTL != 6*time.Minute || cfg.Ceremony.DeviceTTL != 12*time.Minute ||
		cfg.Ceremony.DeviceInterval != 9*time.Second || cfg.Ceremony.CSRFTTL != 20*time.Minute {
		t.Fatalf("ttl config mismatch: %+v", cfg.Ceremony)
	}
	if cfg.Issuer != "https://auth.example.test" {
		t.Fatalf("issuer mismatch: %q", cfg.Issuer)
	}
	if cfg.WebAuthn.RPID != "auth.example.test" || cfg.WebAuthn.RPDisplayName != "Example Auth" ||
		cfg.WebAuthn.TTL != 4*time.Minute || cfg.WebAuthn.TimeoutMs != 45000 ||
		len(cfg.WebAuthn.RPOrigins) != 2 ||
		cfg.WebAuthn.RPOrigins[0] != "https://auth.example.test" ||
		cfg.WebAuthn.RPOrigins[1] != "https://login.example.test" {
		t.Fatalf("webauthn config mismatch: %+v", cfg.WebAuthn)
	}

	t.Setenv("IROVEE_AUTH_CODE_TTL", "")
	if _, err := authmod.RuntimeAuthConfigFrom(map[string]string{"auth_code_ttl": "not-a-duration"}); err == nil {
		t.Fatal("malformed duration must fail closed")
	}
}
