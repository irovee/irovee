package api_test

// Wave-5 runtime mount proofs through the real Handler.Routes() path:
// partner entry/admin/onboarding/continuity, branding, and tenant-domain
// routes mount without duplicate-pattern panics, generated list routes stay
// intact (including the two paths shared with partner admin), CORS headers
// are emitted only for exact configured origins, and missing ceremony
// secrets skip secret-dependent partner mounts fail-closed.

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"testing"
	"time"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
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
	// with the wave-5 partner admin surface. Generated list paths require
	// verified claims with their explicit read permission.
	for _, path := range []string{
		"/v1/accounts?limit=5",
		"/v1/partners",
		"/v1/partner-admin-invites",
		"/v1/tenant-domains?limit=5",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if path != "/v1/partners" && path != "/v1/partner-admin-invites" {
			req = routeMountClaims(req, routeMountTenant, routeMountAccount)
		}
		rec := routeMountServe(h, req)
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
		{http.MethodPost, "/v1/branding/assets", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/public/branding/assets/" + routeMountApp, "", http.StatusNotFound},
		{http.MethodGet, "/v1/partners/" + routeMountApp + "/branding", "", http.StatusUnauthorized},
		{http.MethodPut, "/v1/partners/" + routeMountApp + "/branding/draft", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/publish", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/assets", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/branding/base-domains", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/verify", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/rotate-challenge", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/branding/base-domains/" + routeMountApp + "/disable", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/partners/" + routeMountApp + "/branding/base-domains", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/verify", "", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/rotate-challenge", "{}", http.StatusUnauthorized},
		{http.MethodPost, "/v1/partners/" + routeMountApp + "/branding/base-domains/" + routeMountApp + "/disable", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/internal/partner-branding-domains/" + routeMountApp + "/evidence", "", http.StatusUnauthorized},
		{http.MethodGet, "/v1/internal/partner-branding-domains:resolve-evidence", "", http.StatusUnauthorized},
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

	// Existing generated lists remain intact. Generated list paths require
	// verified claims with their explicit read permission; the partner admin
	// shared paths keep their direct-mount generated list fallback.
	for _, path := range []string{"/v1/accounts?limit=5", "/v1/partners", "/v1/partner-admin-invites"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if path == "/v1/accounts?limit=5" {
			req = routeMountClaims(req, routeMountTenant, routeMountAccount)
		}
		rec := routeMountServe(h, req)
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
		if method != http.MethodOptions && strings.HasPrefix(target, "/v1/accounts") {
			req = routeMountClaims(req, routeMountTenant, routeMountAccount)
		}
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
	req := routeMountClaims(httptest.NewRequest(http.MethodGet, "/v1/accounts?limit=5", nil),
		routeMountTenant, routeMountAccount)
	req.Header.Set("Origin", "https://explicit.example.test")
	rec = httptest.NewRecorder()
	override.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "https://explicit.example.test" {
		t.Fatalf("explicit origin allow = %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
	req = routeMountClaims(httptest.NewRequest(http.MethodGet, "/v1/accounts?limit=5", nil),
		routeMountTenant, routeMountAccount)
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

var providerConfigEnvKeys = []string{
	"IROVEE_BRANDING_ASSETS_MODE",
	"IROVEE_BRANDING_FS_ROOT", "IROVEE_BRANDING_FS_MAX_BYTES",
	"IROVEE_BRANDING_S3_ENDPOINT", "IROVEE_BRANDING_S3_BUCKET", "IROVEE_BRANDING_S3_REGION",
	"IROVEE_BRANDING_S3_ACCESS_KEY_ID", "IROVEE_BRANDING_S3_SECRET_ACCESS_KEY",
	"IROVEE_BRANDING_S3_SESSION_TOKEN", "IROVEE_BRANDING_S3_VIRTUAL_HOSTED",
	"IROVEE_BRANDING_S3_TIMEOUT", "IROVEE_BRANDING_S3_MAX_BYTES",
	"IROVEE_BRANDING_DNS_TIMEOUT", "IROVEE_BRANDING_DNS_SERVERS", "IROVEE_BRANDING_DNS_MAX_HOPS",
	"IROVEE_BRANDING_PUBLISHER_ENDPOINT", "IROVEE_BRANDING_PUBLISHER_TOKEN", "IROVEE_BRANDING_PUBLISHER_TIMEOUT",
	"IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL", "IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN", "IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT",
	"IROVEE_PARTNER_SIGNUP_BASE_URL", "IROVEE_PARTNER_SIGNUP_TOKEN", "IROVEE_PARTNER_SIGNUP_TIMEOUT",
	"IROVEE_PARTNER_BILLING_BASE_URL", "IROVEE_PARTNER_BILLING_TOKEN", "IROVEE_PARTNER_BILLING_TIMEOUT",
	"IROVEE_PARTNER_SITE_BASE_URL", "IROVEE_PARTNER_SITE_TOKEN", "IROVEE_PARTNER_SITE_TIMEOUT",
	"IROVEE_AUTH_SMTP_HOST", "IROVEE_AUTH_SMTP_PORT", "IROVEE_AUTH_SMTP_FROM",
	"IROVEE_AUTH_SMTP_USERNAME", "IROVEE_AUTH_SMTP_PASSWORD", "IROVEE_AUTH_SMTP_TLS_MODE",
	"IROVEE_AUTH_SMTP_TLS_SERVER_NAME", "IROVEE_AUTH_SMTP_TIMEOUT", "IROVEE_AUTH_PASSWORD_RESET_URL",
	"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL", "IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN",
	"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL", "IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN",
	"AUTH_NOTIFICATION_BASE_URL", "AUTH_NOTIFICATION_SERVICE_TOKEN", "AUTH_PASSWORD_RESET_URL",
}

func clearProviderConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range providerConfigEnvKeys {
		t.Setenv(key, "")
	}
}

func providerSettingsWith(base map[string]string, overrides map[string]string) map[string]string {
	out := make(map[string]string, len(base)+len(overrides))
	for key, value := range base {
		out[key] = value
	}
	for key, value := range overrides {
		out[key] = value
	}
	return out
}

func TestRuntimeAuthConfigProviderSettingsEnvOverFileAndPartialFailures(t *testing.T) {
	clearProviderConfigEnv(t)
	for _, key := range []string{
		"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
	} {
		t.Setenv(key, "")
	}

	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty config must load: %v", err)
	}
	if cfg.BrandingAssets.Mode != "" || cfg.BrandingDNS.Enabled ||
		cfg.BrandingPublisher.Enabled || cfg.TenantDomainRegistry.Enabled ||
		cfg.PartnerParticipants.Signup.BaseURL != "" ||
		cfg.PartnerParticipants.Billing.BaseURL != "" ||
		cfg.PartnerParticipants.Site.BaseURL != "" {
		t.Fatalf("absent provider config must stay zero/fail-closed: %+v", cfg)
	}

	fsFileRoot := t.TempDir()
	fsEnvRoot := t.TempDir()
	file := map[string]string{
		"branding_assets_mode":            "fs",
		"branding_fs_root":                fsFileRoot,
		"branding_fs_max_bytes":           "4096",
		"branding_dns_timeout":            "2s",
		"branding_dns_servers":            "127.0.0.53:53, 127.0.0.54:53",
		"branding_dns_max_hops":           "4",
		"branding_publisher_endpoint":     "https://publisher.example.test/v1/branding",
		"branding_publisher_token":        "file-publisher-token",
		"branding_publisher_timeout":      "3s",
		"tenant_domain_registry_base_url": "https://registry.example.test/api",
		"tenant_domain_registry_token":    "file-registry-token",
		"tenant_domain_registry_timeout":  "4s",
		"partner_signup_base_url":         "https://signup.example.test",
		"partner_signup_token":            "file-signup-token",
		"partner_signup_timeout":          "5s",
		"partner_billing_base_url":        "https://billing.example.test",
		"partner_billing_token":           "file-billing-token",
		"partner_billing_timeout":         "6s",
		"partner_site_base_url":           "https://site.example.test",
		"partner_site_token":              "file-site-token",
		"partner_site_timeout":            "7s",
	}
	t.Setenv("IROVEE_BRANDING_FS_ROOT", fsEnvRoot)
	t.Setenv("IROVEE_BRANDING_PUBLISHER_TOKEN", "env-publisher-token")
	t.Setenv("IROVEE_PARTNER_SIGNUP_BASE_URL", "https://signup-env.example.test")
	t.Setenv("IROVEE_PARTNER_BILLING_TIMEOUT", "9s")

	cfg, err = authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("load provider config: %v", err)
	}
	if cfg.BrandingAssets.Mode != "fs" || cfg.BrandingAssets.FS.Root != fsEnvRoot || cfg.BrandingAssets.FS.MaxBytes != 4096 {
		t.Fatalf("branding assets config mismatch: %+v", cfg.BrandingAssets)
	}
	if !cfg.BrandingDNS.Enabled || cfg.BrandingDNS.Timeout != 2*time.Second ||
		cfg.BrandingDNS.MaxCNAMEHops != 4 || len(cfg.BrandingDNS.Servers) != 2 ||
		cfg.BrandingDNS.Servers[0] != "127.0.0.53:53" || cfg.BrandingDNS.Servers[1] != "127.0.0.54:53" {
		t.Fatalf("branding dns config mismatch: %+v", cfg.BrandingDNS)
	}
	if !cfg.BrandingPublisher.Enabled || cfg.BrandingPublisher.Endpoint != "https://publisher.example.test/v1/branding" ||
		cfg.BrandingPublisher.Token != "env-publisher-token" || cfg.BrandingPublisher.Timeout != 3*time.Second {
		t.Fatalf("publisher config mismatch: %+v", cfg.BrandingPublisher)
	}
	if !cfg.TenantDomainRegistry.Enabled || cfg.TenantDomainRegistry.BaseURL != "https://registry.example.test/api" ||
		cfg.TenantDomainRegistry.Token != "file-registry-token" || cfg.TenantDomainRegistry.Timeout != 4*time.Second {
		t.Fatalf("registry config mismatch: %+v", cfg.TenantDomainRegistry)
	}
	if cfg.PartnerParticipants.Signup.BaseURL != "https://signup-env.example.test" ||
		cfg.PartnerParticipants.Signup.Token != "file-signup-token" ||
		cfg.PartnerParticipants.Signup.Timeout != 5*time.Second {
		t.Fatalf("signup participant config mismatch: %+v", cfg.PartnerParticipants.Signup)
	}
	if cfg.PartnerParticipants.Billing.BaseURL != "https://billing.example.test" ||
		cfg.PartnerParticipants.Billing.Token != "file-billing-token" ||
		cfg.PartnerParticipants.Billing.Timeout != 9*time.Second {
		t.Fatalf("billing participant config mismatch: %+v", cfg.PartnerParticipants.Billing)
	}
	if cfg.PartnerParticipants.Site.BaseURL != "https://site.example.test" ||
		cfg.PartnerParticipants.Site.Token != "file-site-token" ||
		cfg.PartnerParticipants.Site.Timeout != 7*time.Second {
		t.Fatalf("site participant config mismatch: %+v", cfg.PartnerParticipants.Site)
	}

	// Clear precedence env overrides before the partial-failure table so each
	// case is governed only by its explicit file map.
	clearProviderConfigEnv(t)
	s3Valid := map[string]string{
		"branding_assets_mode":          "s3",
		"branding_s3_endpoint":          "https://s3.example.test",
		"branding_s3_bucket":            "branding-assets",
		"branding_s3_access_key_id":     "access-key",
		"branding_s3_secret_access_key": "s3-secret-value",
	}
	cases := []struct {
		name       string
		file       map[string]string
		wantSubstr string
		secret     string
	}{
		{"asset settings without mode", map[string]string{"branding_fs_root": fsFileRoot}, "branding_assets_mode", ""},
		{"fs without root", map[string]string{"branding_assets_mode": "fs"}, "branding_fs_root", ""},
		{"unsupported mode", map[string]string{"branding_assets_mode": "gcs", "branding_fs_root": fsFileRoot}, "branding_assets_mode", ""},
		{"fs conflicts with s3", map[string]string{"branding_assets_mode": "fs", "branding_fs_root": fsFileRoot, "branding_s3_bucket": "bucket"}, "conflicts", ""},
		{"s3 conflicts with fs", providerSettingsWith(s3Valid, map[string]string{"branding_fs_root": fsFileRoot}), "conflicts", ""},
		{"s3 missing endpoint", providerSettingsWith(s3Valid, map[string]string{"branding_s3_endpoint": ""}), "branding_s3_endpoint", "s3-secret-value"},
		{"s3 missing bucket", providerSettingsWith(s3Valid, map[string]string{"branding_s3_bucket": ""}), "branding_s3_bucket", "s3-secret-value"},
		{"s3 missing access key", providerSettingsWith(s3Valid, map[string]string{"branding_s3_access_key_id": ""}), "branding_s3_access_key_id", "s3-secret-value"},
		{"s3 missing secret key", providerSettingsWith(s3Valid, map[string]string{"branding_s3_secret_access_key": ""}), "branding_s3_secret_access_key", "s3-secret-value"},
		{"s3 invalid duration", providerSettingsWith(s3Valid, map[string]string{"branding_s3_timeout": "soon"}), "branding_s3_timeout", "s3-secret-value"},
		{"s3 invalid bool", providerSettingsWith(s3Valid, map[string]string{"branding_s3_virtual_hosted": "maybe"}), "branding_s3_virtual_hosted", "s3-secret-value"},
		{"fs invalid max bytes", map[string]string{"branding_assets_mode": "fs", "branding_fs_root": fsFileRoot, "branding_fs_max_bytes": "lots"}, "branding_fs_max_bytes", ""},
		{"fs negative max bytes", map[string]string{"branding_assets_mode": "fs", "branding_fs_root": fsFileRoot, "branding_fs_max_bytes": "-1"}, "must not be negative", ""},
		{"dns invalid duration", map[string]string{"branding_dns_timeout": "nope"}, "branding_dns_timeout", ""},
		{"dns invalid max hops", map[string]string{"branding_dns_max_hops": "many"}, "branding_dns_max_hops", ""},
		{"dns invalid server", map[string]string{"branding_dns_servers": "bad server"}, "dns server", ""},
		{"publisher token without endpoint", map[string]string{"branding_publisher_token": "publisher-secret-value"}, "branding_publisher_endpoint", "publisher-secret-value"},
		{"publisher invalid endpoint", map[string]string{"branding_publisher_endpoint": "ftp://bad", "branding_publisher_token": "publisher-secret-value"}, "endpoint", "publisher-secret-value"},
		{"registry token without base url", map[string]string{"tenant_domain_registry_token": "registry-secret-value"}, "tenant_domain_registry_base_url", "registry-secret-value"},
		{"registry invalid base url", map[string]string{"tenant_domain_registry_base_url": "ftp://bad", "tenant_domain_registry_token": "registry-secret-value"}, "base URL", "registry-secret-value"},
		{"signup token without base url", map[string]string{"partner_signup_token": "signup-secret-value"}, "partner_signup_base_url", "signup-secret-value"},
		{"billing negative timeout", map[string]string{"partner_billing_base_url": "https://billing.example.test", "partner_billing_timeout": "-3s"}, "partner_billing_timeout", ""},
		{"site invalid base url", map[string]string{"partner_site_base_url": "ftp://bad", "partner_site_token": "site-secret-value"}, "base URL", "site-secret-value"},
		{"site token control char", map[string]string{"partner_site_base_url": "https://site.example.test", "partner_site_token": "bad\nsite-secret-value"}, "partner_site_token is invalid", "site-secret-value"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authmod.RuntimeAuthConfigFrom(tc.file)
			if err == nil {
				t.Fatalf("config %+v must fail load", tc.file)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Fatalf("error %q leaked secret value", err.Error())
			}
		})
	}
}

func TestBuildWave5MountOptionsSelectsAdaptersAndFailClosedDefaults(t *testing.T) {
	clearProviderConfigEnv(t)
	for _, key := range []string{
		"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
	} {
		t.Setenv(key, "")
	}

	opts, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{})
	if err != nil {
		t.Fatalf("empty runtime config: %v", err)
	}
	if opts.BrandingAssets != nil || opts.BrandingResolver != nil || opts.BrandingPublisher != nil ||
		opts.TenantDomainResolver != nil || opts.TenantDomainRegistry != nil ||
		opts.PartnerBilling != nil || opts.PartnerSite != nil {
		t.Fatalf("empty config must leave optional adapters nil: %+v", opts)
	}
	if _, ok := opts.PartnerSignupGateway.(*ceremony.InProcessPartnerSignupGateway); !ok {
		t.Fatalf("unconfigured partner signup gateway must default in-process, got %T", opts.PartnerSignupGateway)
	}

	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{
		"branding_assets_mode":            "fs",
		"branding_fs_root":                t.TempDir(),
		"branding_dns_timeout":            "1s",
		"branding_publisher_endpoint":     "https://publisher.example.test/v1/branding",
		"branding_publisher_token":        "publisher-token",
		"tenant_domain_registry_base_url": "https://registry.example.test/api",
		"tenant_domain_registry_token":    "registry-token",
		"partner_signup_base_url":         "https://signup.example.test",
		"partner_signup_token":            "signup-token",
		"partner_billing_base_url":        "https://billing.example.test",
		"partner_billing_token":           "billing-token",
		"partner_site_base_url":           "https://site.example.test",
		"partner_site_token":              "site-token",
	})
	if err != nil {
		t.Fatalf("load runtime config: %v", err)
	}
	opts, err = authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build adapters: %v", err)
	}
	if opts.BrandingAssets == nil || opts.BrandingResolver == nil || opts.BrandingPublisher == nil ||
		opts.TenantDomainResolver == nil || opts.TenantDomainRegistry == nil {
		t.Fatalf("configured adapters must be wired: %+v", opts)
	}
	if opts.BrandingResolver != opts.TenantDomainResolver {
		t.Fatal("branding and tenant-domain resolver must share the configured DNS adapter")
	}
	if _, err := opts.BrandingResolver.LookupTXT(context.Background(), "bad name"); err == nil {
		t.Fatal("configured DNS resolver must reject invalid names locally without network")
	}
	if _, ok := opts.PartnerSignupGateway.(*partneradapters.PartnerSignupHTTPClient); !ok {
		t.Fatalf("configured signup gateway must be strict HTTP client, got %T", opts.PartnerSignupGateway)
	}
	if _, ok := opts.PartnerBilling.(*partneradapters.PartnerBillingHTTPClient); !ok {
		t.Fatalf("configured billing participant must be strict HTTP client, got %T", opts.PartnerBilling)
	}
	if _, ok := opts.PartnerSite.(*partneradapters.PartnerSiteHTTPClient); !ok {
		t.Fatalf("configured site participant must be strict HTTP client, got %T", opts.PartnerSite)
	}

	if _, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{
		BrandingAssets: authmod.RuntimeBrandingAssetStoreConfig{Mode: "gcs"},
	}); err == nil {
		t.Fatal("unsupported asset store mode must fail build")
	}
}

func wave5MountTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWave5MountWiresFilesystemBrandingAssetsThroughRoutes(t *testing.T) {
	clearProviderConfigEnv(t)
	ctx, pool, st := wave5APIPool(t)
	realmID, appID, tenantID := wave5APIV7(t), wave5APIV7(t), wave5APIV7(t)
	seedWave5APIRealmAppTenant(t, ctx, pool, realmID, appID, tenantID, "provider-fs", "Provider FS")

	root := t.TempDir()
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{
		"auth_token_secret":    "wave5-provider-mount-secret",
		"branding_assets_mode": "fs",
		"branding_fs_root":     root,
	})
	if err != nil {
		t.Fatalf("auth runtime config: %v", err)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build wave5 adapters: %v", err)
	}
	if opts.BrandingAssets == nil {
		t.Fatal("filesystem branding asset store must be wired")
	}
	h := api.NewWithConfig(st, cfg.Ceremony, cfg.WebAuthn, cfg.Issuer).WithWave5MountOptions(opts)
	routes := h.Routes()
	claims := wave5APITenantClaims(tenantID, "admin-provider-fs")
	pngBytes := wave5MountTestPNG(t)

	var form bytes.Buffer
	mw := multipart.NewWriter(&form)
	partHeader := make(textproto.MIMEHeader)
	partHeader.Set("Content-Disposition", `form-data; name="file"; filename="logo.png"`)
	partHeader.Set("Content-Type", "image/png")
	part, err := mw.CreatePart(partHeader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(pngBytes); err != nil {
		t.Fatal(err)
	}
	if err := mw.WriteField("kind", "logo_light"); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	uploadReq := httptest.NewRequest(http.MethodPost, "http://auth.example.test/v1/branding/assets", &form)
	uploadReq.Header.Set("Content-Type", mw.FormDataContentType())
	uploadReq = wave5APIWithClaims(uploadReq, claims)
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, uploadReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("upload via wired FS store = %d body=%s", rec.Code, rec.Body.String())
	}
	assetID, _ := wave5APIDecode(t, rec)["id"].(string)
	if assetID == "" {
		t.Fatalf("upload response missing id: %s", rec.Body.String())
	}

	req := wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/branding/draft",
		`{"company_name":"FS Wired","logo_light_asset_id":"`+assetID+`"}`, &claims)
	rec = httptest.NewRecorder()
	routes.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save draft = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/branding/publish", "", &claims)
	rec = httptest.NewRecorder()
	routes.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("publish = %d body=%s", rec.Code, rec.Body.String())
	}

	// Rebuild the handler from the same config so the public asset read
	// re-opens bytes from the configured filesystem store, proving wiring
	// through mountWave5 options rather than an in-memory fake.
	rebuildOpts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("rebuild wave5 adapters: %v", err)
	}
	rebuilt := api.NewWithConfig(st, cfg.Ceremony, cfg.WebAuthn, cfg.Issuer).WithWave5MountOptions(rebuildOpts).Routes()
	publicReq := httptest.NewRequest(http.MethodGet, "http://auth.example.test/v1/public/branding/assets/"+assetID, nil)
	rec = httptest.NewRecorder()
	rebuilt.ServeHTTP(rec, publicReq)
	if rec.Code != http.StatusOK {
		t.Fatalf("public asset from rebuilt FS store = %d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Content-Type") != "image/png" || !bytes.Equal(rec.Body.Bytes(), pngBytes) {
		t.Fatalf("public asset mismatch content-type=%q bytes=%d", rec.Header().Get("Content-Type"), rec.Body.Len())
	}
}

func TestWave5MountPartnerSignupGatewaySelection(t *testing.T) {
	clearProviderConfigEnv(t)
	for _, key := range []string{
		"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
	} {
		t.Setenv(key, "")
	}

	// Unconfigured gateway: wave-5 mounts the in-process signup seam.
	ctx, pool, st := partnerAPIPool(t)
	seedPartnerAPIBase(t, ctx, pool)
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{
		"auth_token_secret": paSecret,
	})
	if err != nil {
		t.Fatalf("default auth runtime config: %v", err)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build default wave5 adapters: %v", err)
	}
	if _, ok := opts.PartnerSignupGateway.(*ceremony.InProcessPartnerSignupGateway); !ok {
		t.Fatalf("default gateway must be in-process, got %T", opts.PartnerSignupGateway)
	}
	defRoutes := api.NewWithConfig(st, cfg.Ceremony, cfg.WebAuthn, cfg.Issuer).WithWave5MountOptions(opts).Routes()
	offersReq := httptest.NewRequest(http.MethodGet, "http://auth.partner.test/v1/public/partner-entry/offers", nil)
	offersReq.Header.Set("X-PebbleMonk-Request-Host", paEntryHost)
	rec := httptest.NewRecorder()
	defRoutes.ServeHTTP(rec, offersReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"offers":[]`) {
		t.Fatalf("default in-process offers = %d body=%s", rec.Code, rec.Body.String())
	}

	// Configured gateway: wave-5 passes the strict HTTP client from options.
	var gotAuth, gotPartnerRef string
	var hits int
	signupServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		gotAuth = r.Header.Get("Authorization")
		gotPartnerRef = r.URL.Query().Get("partner_ref")
		if r.Method != http.MethodGet || r.URL.Path != "/v1/internal/partner-signup/offers" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"offers":[{"offer_version_ref":"off-1","product_key":"school","name":"School","currency":"INR","capabilities":[],"limits":{}}]}`))
	}))
	defer signupServer.Close()
	httpCfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{
		"auth_token_secret":       paSecret,
		"partner_signup_base_url": signupServer.URL,
		"partner_signup_token":    "signup-token",
	})
	if err != nil {
		t.Fatalf("http gateway auth runtime config: %v", err)
	}
	httpOpts, err := authmod.BuildWave5MountOptions(httpCfg)
	if err != nil {
		t.Fatalf("build http gateway adapters: %v", err)
	}
	if _, ok := httpOpts.PartnerSignupGateway.(*partneradapters.PartnerSignupHTTPClient); !ok {
		t.Fatalf("configured gateway must be HTTP client, got %T", httpOpts.PartnerSignupGateway)
	}
	httpRoutes := api.NewWithConfig(st, httpCfg.Ceremony, httpCfg.WebAuthn, httpCfg.Issuer).WithWave5MountOptions(httpOpts).Routes()
	offersReq = httptest.NewRequest(http.MethodGet, "http://auth.partner.test/v1/public/partner-entry/offers", nil)
	offersReq.Header.Set("X-PebbleMonk-Request-Host", paEntryHost)
	rec = httptest.NewRecorder()
	httpRoutes.ServeHTTP(rec, offersReq)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"offer_version_ref":"off-1"`) {
		t.Fatalf("http gateway offers = %d body=%s", rec.Code, rec.Body.String())
	}
	if hits != 1 || gotAuth != "Bearer signup-token" || gotPartnerRef != paPartner {
		t.Fatalf("http gateway request mismatch hits=%d auth=%q partner_ref=%q", hits, gotAuth, gotPartnerRef)
	}
}

func TestWave5MountNotifierOptionsFallbackAndConfiguredWiring(t *testing.T) {
	clearProviderConfigEnv(t)
	for _, key := range []string{
		"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
	} {
		t.Setenv(key, "")
	}

	// Unconfigured runtime config leaves notifier options nil so the route
	// mounts keep their no-op defaults.
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty runtime config: %v", err)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build empty wave5 options: %v", err)
	}
	if opts.EmailVerificationNotifier != nil || opts.PasswordResetNotifier != nil || opts.MobileOTPNotifier != nil {
		t.Fatalf("unconfigured notifier options must stay nil: %+v", opts)
	}

	// Complete canonical env configuration builds the shared gateway into all
	// three notifier option fields and routes still mount.
	for key, value := range map[string]string{
		"IROVEE_AUTH_SMTP_HOST":                     "smtp.example.test",
		"IROVEE_AUTH_SMTP_PORT":                     "587",
		"IROVEE_AUTH_SMTP_FROM":                     "Auth <auth@example.test>",
		"IROVEE_AUTH_SMTP_TLS_MODE":                 "starttls",
		"IROVEE_AUTH_SMTP_TIMEOUT":                  "2s",
		"IROVEE_AUTH_PASSWORD_RESET_URL":            "https://app.example.test/reset-password",
		"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL":     "https://notify.example.test",
		"IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN":        "configured-webhook-token",
		"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL": "https://sms.example.test",
		"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN":    "configured-sms-token",
	} {
		t.Setenv(key, value)
	}
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("configured notifier runtime config: %v", err)
	}
	opts, err = authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build configured wave5 options: %v", err)
	}
	gateway, ok := opts.EmailVerificationNotifier.(*notifier.Gateway)
	if !ok || gateway == nil {
		t.Fatalf("configured email verification notifier = %T", opts.EmailVerificationNotifier)
	}
	if passwordGateway, ok := opts.PasswordResetNotifier.(*notifier.Gateway); !ok || passwordGateway != gateway {
		t.Fatalf("configured password reset notifier = %T", opts.PasswordResetNotifier)
	}
	if mobileGateway, ok := opts.MobileOTPNotifier.(*notifier.Gateway); !ok || mobileGateway != gateway {
		t.Fatalf("configured mobile OTP notifier = %T", opts.MobileOTPNotifier)
	}

	pool := routeMountPool(t)
	st := store.New(pool)
	routes := api.NewWithConfig(st, cfg.Ceremony, cfg.WebAuthn, cfg.Issuer).WithWave5MountOptions(opts).Routes()
	rec := wave5Serve(routes, http.MethodPost, "/v1/email-verifications/resend-for-host", `{"email":"person@example.test"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("configured notifier route without claims = %d body=%s, want 401", rec.Code, rec.Body.String())
	}

	// Injected recorder options prove mountWave5 passes the configured
	// notifier instances to email verification, password reset, and mobile OTP.
	clearProviderConfigEnv(t)
	ctx, flowPool, flowStore := flowAPISetup(t)
	flowSeedEmail(t, ctx, flowPool, flowAccount, "verify@example.test", "pending")
	flowSeedEmail(t, ctx, flowPool, flowAccount, "reset@example.test", "verified")
	flowSeedPhone(t, ctx, flowPool, flowAccount, flowPhone, "verified")
	recorder := notifier.NewRecorder()
	flowCfg := ceremony.Config{PasswordPepper: "pepper", TokenSecret: flowSecret}
	flowRoutes := api.NewWithConfig(flowStore, flowCfg, ceremony.WebAuthnConfig{}).
		WithWave5MountOptions(api.Wave5MountOptions{
			EmailVerificationNotifier: recorder,
			PasswordResetNotifier:     recorder,
			MobileOTPNotifier:         recorder,
		}).Routes()
	serve := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		flowRoutes.ServeHTTP(rec, req)
		return rec
	}

	req := flowClaims(httptest.NewRequest(http.MethodPost, "/v1/email-verifications/resend-for-host",
		strings.NewReader(`{"email":"verify@example.test"}`)), flowAccount)
	req.Header.Set("Content-Type", "application/json")
	rec = serve(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wired email verification resend = %d body=%s", rec.Code, rec.Body.String())
	}
	if recorder.LastEmailVerification().Code == "" {
		t.Fatal("configured email verification notifier was not invoked")
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/password-resets/request-for-host",
		strings.NewReader(`{"email":"reset@example.test"}`))
	req.Host = "app.example.test"
	req.Header.Set("Content-Type", "application/json")
	rec = serve(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wired password reset request = %d body=%s", rec.Code, rec.Body.String())
	}
	if recorder.LastPasswordReset().Token == "" {
		t.Fatal("configured password reset notifier was not invoked")
	}

	req = httptest.NewRequest(http.MethodPost, "/v1/oauth/mobile/request-code",
		strings.NewReader(`{"phone":"`+flowPhone+`"}`))
	req.Header.Set("Content-Type", "application/json")
	rec = serve(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("wired mobile OTP request = %d body=%s", rec.Code, rec.Body.String())
	}
	if recorder.LastMobileOTP().Code == "" {
		t.Fatal("configured mobile OTP notifier was not invoked")
	}
}
