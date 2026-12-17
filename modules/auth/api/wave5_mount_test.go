package api_test

// Wave-5 runtime mount proofs through the real Handler.Routes() path:
// partner entry/admin/onboarding/continuity, branding, and tenant-domain
// routes mount without duplicate-pattern panics, generated list routes stay
// intact (including the two paths shared with partner admin), CORS headers
// are emitted only for exact configured origins, and missing ceremony
// secrets skip secret-dependent partner mounts fail-closed.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func wave5RoutesHandler(t *testing.T, origins []string) (http.Handler, *store.Store) {
	t.Helper()
	pool := routeMountPool(t)
	st := store.New(pool)
	cfg := ceremony.Config{TokenSecret: "wave5-routes-test-secret"}
	webAuthn := ceremony.WebAuthnConfig{RPOrigins: origins}
	h := api.NewWithConfig(st, cfg, webAuthn, "https://auth.example.test")
	return h.Routes(), st
}

func wave5Serve(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestRoutesMountWave5AllGroupsAndKeepGeneratedLists(t *testing.T) {
	h, _ := wave5RoutesHandler(t, nil)

	// Generated list routes remain intact, including the two paths shared
	// with the wave-5 partner admin surface.
	for _, path := range []string{
		"/v1/accounts?limit=5",
		"/v1/partners",
		"/v1/partner-admin-invites",
		"/v1/tenant-domains?limit=5",
	} {
		rec := wave5Serve(h, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d body=%s", path, rec.Code, rec.Body.String())
		}
		if _, ok := routeMountDecode(t, rec)["items"]; !ok {
			t.Fatalf("GET %s response missing items: %s", path, rec.Body.String())
		}
	}

	// Partner entry public routes (secret configured -> mounted). Unknown
	// host fails closed 404; malformed/missing payloads fail 400/401.
	entryCases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v1/public/partner-entry/bootstrap", "", http.StatusNotFound},
		{http.MethodGet, "/v1/public/partner-admin/bootstrap", "", http.StatusNotFound},
		{http.MethodPost, "/v1/public/partner-entry/challenges", "{", http.StatusBadRequest},
		{http.MethodPost, "/v1/public/partner-entry/challenges/verify", "{", http.StatusBadRequest},
		{http.MethodPost, "/v1/public/partner-entry/handoffs", "{", http.StatusBadRequest},
		{http.MethodPost, "/v1/public/partner-entry/handoffs/consume", "{", http.StatusBadRequest},
		{http.MethodGet, "/v1/public/partner-entry/offers", "", http.StatusNotFound},
		{http.MethodPost, "/v1/public/partner-entry/signup/challenges", "{", http.StatusBadRequest},
		{http.MethodPost, "/v1/public/partner-entry/signup/challenges/verify", "{", http.StatusBadRequest},
		{http.MethodPost, "/v1/public/partner-entry/signups", "{}", http.StatusUnauthorized},
		{http.MethodGet, "/v1/public/partner-entry/signups/ref?tenant_id=x", "", http.StatusBadRequest},
	}
	for _, tc := range entryCases {
		rec := wave5Serve(h, tc.method, tc.path, tc.body)
		if rec.Code != tc.want {
			t.Fatalf("%s %s = %d want %d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
	// Bootstrap 404 is the handler's host-not-found, not an unmounted route.
	rec := wave5Serve(h, http.MethodGet, "/v1/public/partner-entry/bootstrap", "")
	if !strings.Contains(rec.Body.String(), "auth.partner_entry.host_not_found") {
		t.Fatalf("partner entry bootstrap mount proof body = %s", rec.Body.String())
	}

	// Partner admin routes: missing claims fail closed 401.
	adminCases := []struct {
		method, path, body string
	}{
		{http.MethodPost, "/v1/partner-admin-invites", "{}"},
		{http.MethodPost, "/v1/partner-admin-invites/accept", "{}"},
		{http.MethodPost, "/v1/partner-admin-invites/" + routeMountApp + "/revoke", "{}"},
		{http.MethodPost, "/v1/partner-admins/" + routeMountApp + "/revoke", "{}"},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/admin-invites", "{}"},
	}
	for _, tc := range adminCases {
		rec := wave5Serve(h, tc.method, tc.path, tc.body)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s without claims = %d body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
	// Exact paths delegate to wave-5 handlers when claims are present:
	// authority query selectors are rejected with 400.
	claimsReq := routeMountClaims(httptest.NewRequest(http.MethodGet, "/v1/partners?partner_id="+routeMountApp, nil),
		routeMountTenant, routeMountAccount)
	if rec := routeMountServe(h, claimsReq); rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /v1/partners with claims + authority query = %d body=%s", rec.Code, rec.Body.String())
	}
	claimsReq = routeMountClaims(httptest.NewRequest(http.MethodGet, "/v1/partner-admin-invites?partner_id="+routeMountApp, nil),
		routeMountTenant, routeMountAccount)
	if rec := routeMountServe(h, claimsReq); rec.Code != http.StatusBadRequest {
		t.Fatalf("GET /v1/partner-admin-invites with claims + authority query = %d body=%s", rec.Code, rec.Body.String())
	}

	// Onboarding and continuity require authenticated claims (401).
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/v1/platform/partner-onboardings"},
		{http.MethodPost, "/v1/internal/partner-customers/continuity"},
		{http.MethodGet, "/v1/internal/partner-customers/continuity/" + routeMountApp},
	} {
		rec := wave5Serve(h, tc.method, tc.path, "{}")
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s without claims = %d body=%s", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}

	// Branding routes mount even with nil optional provider ports and fail
	// closed on missing claims / missing resources.
	brandingCases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v1/branding", "", http.StatusUnauthorized},
		{http.MethodPut, "/v1/branding/draft", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/publish", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/restore-inherited", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/assets", "", http.StatusBadRequest},
		{http.MethodGet, "/v1/public/branding/assets/" + routeMountApp, "", http.StatusNotFound},
		{http.MethodGet, "/v1/partners/" + routeMountApp + "/branding", "", http.StatusUnauthorized},
		{http.MethodPut, "/v1/partners/" + routeMountApp + "/branding/draft", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/publish", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/assets", "", http.StatusBadRequest},
		{http.MethodGet, "/v1/branding/base-domains", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/verify", "", http.StatusInternalServerError},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/rotate-challenge", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/disable", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/partners/" + routeMountApp + "/branding/base-domains", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/verify", "", http.StatusInternalServerError},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/rotate-challenge", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/disable", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/internal/partner-branding-domains/" + routeMountApp + "/evidence", "", http.StatusForbidden},
		{http.MethodGet, "/v1/internal/partner-branding-domains:resolve-evidence", "", http.StatusForbidden},
	}
	for _, tc := range brandingCases {
		rec := wave5Serve(h, tc.method, tc.path, tc.body)
		if rec.Code != tc.want {
			t.Fatalf("%s %s = %d want %d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}

	// Tenant-domain routes mount and fail closed.
	domainCases := []struct {
		method, path, body string
		want               int
	}{
		{http.MethodGet, "/v1/domain-management/base-domains/effective", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/domain-management/tenant-domains", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/domain-management/tenant-domains/custom", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/domain-management/tenant-domains/" + routeMountApp + "/verify", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/domain-management/tenant-domains/" + routeMountApp + "/set-primary", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/domain-management/tenant-domains/" + routeMountApp + "/disable", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/public/tenant-resolution", "", http.StatusBadRequest},
		{http.MethodGet, "/v1/public/tenant-resolution?host=unknown.example.test", "", http.StatusNotFound},
		{http.MethodPost, "/v1/public/tenant-discovery", `{"login":"admin@example.com","site_key":"school"}`, http.StatusForbidden},
	}
	for _, tc := range domainCases {
		rec := wave5Serve(h, tc.method, tc.path, tc.body)
		if rec.Code != tc.want {
			t.Fatalf("%s %s = %d want %d body=%s", tc.method, tc.path, rec.Code, tc.want, rec.Body.String())
		}
	}
}

func TestRoutesWithoutSecretsSkipsPartnerMountsFailClosed(t *testing.T) {
	pool := routeMountPool(t)
	h := api.New(store.New(pool)).Routes()

	// Existing generated lists remain intact.
	for _, path := range []string{"/v1/accounts?limit=5", "/v1/partners", "/v1/partner-admin-invites"} {
		rec := wave5Serve(h, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s without secrets = %d body=%s", path, rec.Code, rec.Body.String())
		}
	}
	// Secret-dependent partner entry/admin mounts skip registration (404),
	// never panic; routes without secret dependencies still mount & fail closed.
	if rec := wave5Serve(h, http.MethodGet, "/v1/public/partner-entry/bootstrap", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("unconfigured partner entry bootstrap = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := wave5Serve(h, http.MethodPost, "/v1/partner-admin-invites", "{}"); rec.Code != http.StatusNotFound {
		t.Fatalf("unconfigured partner admin invite = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := wave5Serve(h, http.MethodPost, "/v1/platform/partner-onboardings", "{}"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("onboarding without claims = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := wave5Serve(h, http.MethodGet, "/v1/branding", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("branding without claims = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec := wave5Serve(h, http.MethodGet, "/v1/public/tenant-resolution?host=unknown.example.test", ""); rec.Code != http.StatusNotFound {
		t.Fatalf("tenant resolution unknown host = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRoutesCORSExactOriginsMiddleware(t *testing.T) {
	const allowed = "https://app.allowed.test"
	h, _ := wave5RoutesHandler(t, []string{allowed, "*"})

	request := func(method, target, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, target, nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		if method == http.MethodOptions {
			req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// Normal response for an allowed exact origin gets CORS headers.
	rec := request(http.MethodGet, "/v1/accounts?limit=5", allowed)
	if rec.Code != http.StatusOK || rec.Header().Get("Access-Control-Allow-Origin") != allowed {
		t.Fatalf("allowed origin GET = %d allow=%q body=%s", rec.Code,
			rec.Header().Get("Access-Control-Allow-Origin"), rec.Body.String())
	}
	if rec.Header().Get("Vary") != "Origin" {
		t.Fatalf("allowed origin Vary = %q", rec.Header().Get("Vary"))
	}

	// Denied origins (unknown, subdomain, wildcard) get no allow header.
	for _, origin := range []string{"https://evil.example.test", "https://sub.app.allowed.test", "*"} {
		rec = request(http.MethodGet, "/v1/accounts?limit=5", origin)
		if rec.Code != http.StatusOK {
			t.Fatalf("denied origin GET %q = %d", origin, rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("denied origin %q allow-origin = %q", origin, got)
		}
	}

	// Preflight handled by middleware (no catch-all mounted on shared mux).
	rec = request(http.MethodOptions, "/v1/partners/abc/admin-invites", allowed)
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != allowed {
		t.Fatalf("allowed preflight = %d allow=%q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	rec = request(http.MethodOptions, "/v1/partners/abc/admin-invites", "https://evil.example.test")
	if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("denied preflight = %d allow=%q", rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
	}

	// Explicit config override replaces the WebAuthn default allowlist.
	overridePool := routeMountPool(t)
	override := api.NewWithConfig(store.New(overridePool), ceremony.Config{}, ceremony.WebAuthnConfig{},
		"https://auth.example.test").WithCORSOrigins([]string{"https://explicit.example.test"}).Routes()
	req := httptest.NewRequest(http.MethodGet, "/v1/accounts?limit=5", nil)
	req.Header.Set("Origin", "https://explicit.example.test")
	rec = httptest.NewRecorder()
	override.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://explicit.example.test" {
		t.Fatalf("explicit origin allow = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/accounts?limit=5", nil)
	req.Header.Set("Origin", allowed)
	rec = httptest.NewRecorder()
	override.ServeHTTP(rec, req)
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("replaced allowlist must deny %q, got %q", allowed, got)
	}
}

func TestRuntimeAuthConfigCORSOrigins(t *testing.T) {
	for _, key := range []string{
		"IROVEE_WEBAUTHN_ORIGINS", "IROVEE_AUTH_CORS_ORIGINS",
	} {
		t.Setenv(key, "")
	}
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty config: %v", err)
	}
	if len(cfg.CORSOrigins) != 0 {
		t.Fatalf("empty config CORSOrigins = %#v", cfg.CORSOrigins)
	}

	// Unset auth_cors_origins defaults to configured WebAuthn origins.
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{
		"webauthn_origins": "https://auth.example.test, https://login.example.test",
	})
	if err != nil {
		t.Fatalf("webauthn fallback config: %v", err)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[0] != "https://auth.example.test" ||
		cfg.CORSOrigins[1] != "https://login.example.test" {
		t.Fatalf("CORSOrigins fallback = %#v", cfg.CORSOrigins)
	}

	// Explicit file key wins; env overrides file; wildcard is kept for the
	// policy to discard at evaluation (never widened).
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{
		"auth_cors_origins": " https://app.example.test , * ",
		"webauthn_origins":  "https://auth.example.test",
	})
	if err != nil {
		t.Fatalf("explicit CORS config: %v", err)
	}
	if len(cfg.CORSOrigins) != 2 || cfg.CORSOrigins[0] != "https://app.example.test" || cfg.CORSOrigins[1] != "*" {
		t.Fatalf("CORSOrigins explicit = %#v", cfg.CORSOrigins)
	}
	t.Setenv("IROVEE_AUTH_CORS_ORIGINS", "https://env.example.test")
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{
		"auth_cors_origins": "https://app.example.test",
	})
	if err != nil {
		t.Fatalf("env CORS config: %v", err)
	}
	if len(cfg.CORSOrigins) != 1 || cfg.CORSOrigins[0] != "https://env.example.test" {
		t.Fatalf("CORSOrigins env override = %#v", cfg.CORSOrigins)
	}
}
