package auth_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	authmod "github.com/irovee/irovee/modules/auth"
)

func rateLimitLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func TestPublicAuthRateLimitConfigDefaultsAndEnvOverFile(t *testing.T) {
	cfg, err := authmod.PublicAuthRateLimitConfigFromLookup(map[string]string{}, rateLimitLookup(nil))
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if !cfg.Enabled || cfg.MaxEntries != authmod.DefaultAuthRateLimitMaxEntries ||
		cfg.EntryTTL != authmod.DefaultAuthRateLimitEntryTTL ||
		len(cfg.TrustedProxyCIDRs) != 0 || len(cfg.TrustedClientIPHeaders) != 0 {
		t.Fatalf("default config = %+v", cfg)
	}
	if cfg.MaxEntries != 20000 || cfg.EntryTTL != 2*time.Hour {
		t.Fatalf("default constants changed: %+v", cfg)
	}

	// File values apply when env is absent.
	file := map[string]string{
		"auth_rate_limit_enabled":           "false",
		"auth_rate_limit_max_entries":       "1234",
		"auth_rate_limit_entry_ttl":         "3h",
		"auth_trusted_proxy_cidrs":          "10.0.0.0/8, 192.168.0.0/16",
		"auth_trusted_client_ip_headers":    "X-Forwarded-For",
		"auth_rate_limit_enabled_extra_key": "ignored",
	}
	cfg, err = authmod.PublicAuthRateLimitConfigFromLookup(file, rateLimitLookup(nil))
	if err != nil {
		t.Fatalf("file config: %v", err)
	}
	if cfg.Enabled || cfg.MaxEntries != 1234 || cfg.EntryTTL != 3*time.Hour {
		t.Fatalf("file config = %+v", cfg)
	}
	if len(cfg.TrustedProxyCIDRs) != 2 || cfg.TrustedProxyCIDRs[0] != "10.0.0.0/8" || cfg.TrustedProxyCIDRs[1] != "192.168.0.0/16" {
		t.Fatalf("file proxies = %+v", cfg.TrustedProxyCIDRs)
	}
	if len(cfg.TrustedClientIPHeaders) != 1 || cfg.TrustedClientIPHeaders[0] != "X-Forwarded-For" {
		t.Fatalf("file headers = %+v", cfg.TrustedClientIPHeaders)
	}

	// Explicit environment wins over file per key.
	env := map[string]string{
		authmod.EnvAuthRateLimitEnabled:       "1",
		authmod.EnvAuthRateLimitMaxEntries:    "4096",
		authmod.EnvAuthRateLimitEntryTTL:      "90m",
		authmod.EnvAuthTrustedProxyCIDRs:      "127.0.0.1/32",
		authmod.EnvAuthTrustedClientIPHeaders: "X-Real-IP, X-Forwarded-For",
	}
	cfg, err = authmod.PublicAuthRateLimitConfigFromLookup(file, rateLimitLookup(env))
	if err != nil {
		t.Fatalf("env-over-file config: %v", err)
	}
	if !cfg.Enabled || cfg.MaxEntries != 4096 || cfg.EntryTTL != 90*time.Minute {
		t.Fatalf("env config = %+v", cfg)
	}
	if len(cfg.TrustedProxyCIDRs) != 1 || cfg.TrustedProxyCIDRs[0] != "127.0.0.1/32" {
		t.Fatalf("env proxies = %+v", cfg.TrustedProxyCIDRs)
	}
	if len(cfg.TrustedClientIPHeaders) != 2 || cfg.TrustedClientIPHeaders[0] != "X-Real-IP" || cfg.TrustedClientIPHeaders[1] != "X-Forwarded-For" {
		t.Fatalf("env headers = %+v", cfg.TrustedClientIPHeaders)
	}

	// Env-only resolver exposes the same defaults.
	if _, err := authmod.ResolvePublicAuthRateLimitConfig(rateLimitLookup(nil)); err != nil {
		t.Fatalf("env-only defaults: %v", err)
	}
}

func TestPublicAuthRateLimitConfigMalformedAndPartialFailClosed(t *testing.T) {
	cases := map[string]map[string]string{
		"malformed enabled": {
			authmod.EnvAuthRateLimitEnabled: "sometimes",
		},
		"malformed max entries": {
			authmod.EnvAuthRateLimitMaxEntries: "many",
		},
		"zero max entries": {
			authmod.EnvAuthRateLimitMaxEntries: "0",
		},
		"negative max entries": {
			authmod.EnvAuthRateLimitMaxEntries: "-10",
		},
		"malformed entry ttl": {
			authmod.EnvAuthRateLimitEntryTTL: "eventually",
		},
		"non-positive entry ttl": {
			authmod.EnvAuthRateLimitEntryTTL: "0s",
		},
		"entry ttl below largest preset window": {
			authmod.EnvAuthRateLimitEntryTTL: "30m",
		},
		"invalid trusted proxy cidr": {
			authmod.EnvAuthTrustedProxyCIDRs: "10.0.0.0/8,not-a-cidr",
		},
		"trusted headers without proxies": {
			authmod.EnvAuthTrustedClientIPHeaders: "X-Forwarded-For",
		},
		"invalid trusted header name": {
			authmod.EnvAuthTrustedProxyCIDRs:      "10.0.0.0/8",
			authmod.EnvAuthTrustedClientIPHeaders: "X Forwarded For",
		},
	}
	for name, values := range cases {
		t.Run(name, func(t *testing.T) {
			if cfg, err := authmod.PublicAuthRateLimitConfigFromLookup(nil, rateLimitLookup(values)); err == nil {
				t.Fatalf("expected fail-closed error, got cfg=%+v", cfg)
			}
			if _, err := authmod.PublicRateLimitMiddleware(rateLimitLookup(values)); err == nil {
				t.Fatalf("middleware must propagate config error")
			}
		})
	}

	// Disabled still rejects malformed settings instead of silently accepting
	// a broken configuration.
	if _, err := authmod.PublicAuthRateLimitConfigFromLookup(nil, rateLimitLookup(map[string]string{
		authmod.EnvAuthRateLimitEnabled:  "false",
		authmod.EnvAuthRateLimitEntryTTL: "15m",
	})); err == nil {
		t.Fatal("disabled config must still validate entry TTL")
	}

	// Manually constructed enabled config is validated fail-closed by New.
	cfg := authmod.DefaultPublicAuthRateLimitConfig()
	cfg.EntryTTL = 10 * time.Minute
	if _, err := authmod.NewPublicRateLimitMiddleware(cfg); err == nil ||
		!strings.Contains(err.Error(), "largest public auth route policy window") {
		t.Fatalf("short TTL error = %v", err)
	}
	cfg = authmod.DefaultPublicAuthRateLimitConfig()
	cfg.TrustedClientIPHeaders = []string{"X-Forwarded-For"}
	if _, err := authmod.NewPublicRateLimitMiddleware(cfg); err == nil {
		t.Fatal("trusted headers without proxies must fail")
	}
	cfg = authmod.DefaultPublicAuthRateLimitConfig()
	cfg.TrustedProxyCIDRs = []string{"bad-cidr"}
	if _, err := authmod.NewPublicRateLimitMiddleware(cfg); err == nil {
		t.Fatal("invalid proxy CIDR must fail")
	}
}

func TestPublicRateLimitMiddlewareDisabledIsNoop(t *testing.T) {
	mw, err := authmod.PublicRateLimitMiddleware(rateLimitLookup(map[string]string{
		authmod.EnvAuthRateLimitEnabled: "false",
	}))
	if err != nil {
		t.Fatalf("disabled middleware: %v", err)
	}
	calls := 0
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = "203.0.113.9:1234"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("request %d = %d %q", i, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-RateLimit-Limit") != "" || rec.Header().Get("Retry-After") != "" {
			t.Fatalf("disabled middleware set rate-limit headers: %v", rec.Header())
		}
	}
	if calls != 10 {
		t.Fatalf("handler calls = %d, want 10", calls)
	}
}

func TestPublicRateLimitMiddlewareWithMetricsTracksAllowedAndLimited(t *testing.T) {
	mw, metrics, err := authmod.NewPublicRateLimitMiddlewareWithMetrics(authmod.DefaultPublicAuthRateLimitConfig())
	if err != nil {
		t.Fatalf("middleware: %v", err)
	}
	if metrics == nil {
		t.Fatal("metrics recorder must be non-nil")
	}
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	do := func() int {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = "203.0.113.60:4321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec.Code
	}
	for i := 0; i < 2; i++ {
		if code := do(); code != http.StatusOK {
			t.Fatalf("allowed request %d = %d", i, code)
		}
	}
	if code := do(); code != http.StatusTooManyRequests {
		t.Fatalf("limited request = %d, want 429", code)
	}

	snap := metrics.Snapshot()
	if snap.TotalRequests != 3 || snap.TotalLimited != 1 || snap.TotalErrors != 0 {
		t.Fatalf("metrics totals = %+v", snap)
	}
	route := snap.Routes["password_reset.request"]
	if route.Requests != 3 || route.Limited != 1 || route.Errors != 0 {
		t.Fatalf("route counters = %+v all=%+v", route, snap.Routes)
	}
	var text strings.Builder
	if err := metrics.ExportText(&text); err != nil {
		t.Fatalf("export text: %v", err)
	}
	for _, needle := range []string{
		`auth_rate_limit_requests_total{route="password_reset.request"} 3`,
		`auth_rate_limit_limited_total{route="password_reset.request"} 1`,
		`auth_rate_limit_requests_total 3`,
		`auth_rate_limit_limited_total 1`,
	} {
		if !strings.Contains(text.String(), needle) {
			t.Fatalf("export missing %q:\n%s", needle, text.String())
		}
	}
	if strings.Contains(text.String(), "203.0.113.60") {
		t.Fatalf("export leaked client IP:\n%s", text.String())
	}
}

func TestPublicRateLimitMiddlewareWithMetricsDisabledReturnsZeroRecorder(t *testing.T) {
	cfg := authmod.DefaultPublicAuthRateLimitConfig()
	cfg.Enabled = false
	mw, metrics, err := authmod.NewPublicRateLimitMiddlewareWithMetrics(cfg)
	if err != nil {
		t.Fatalf("disabled middleware: %v", err)
	}
	if metrics == nil {
		t.Fatal("disabled metrics recorder must be non-nil")
	}
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = "203.0.113.61:1234"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("disabled request %d = %d", i, rec.Code)
		}
	}
	snap := metrics.Snapshot()
	if snap.TotalRequests != 0 || snap.TotalLimited != 0 || snap.TotalErrors != 0 || len(snap.Routes) != 0 {
		t.Fatalf("disabled metrics snapshot = %+v", snap)
	}
}

func TestPublicRateLimitMiddlewareIntegrationHarnessPathsAndEnvelope(t *testing.T) {
	mw, err := authmod.PublicRateLimitMiddleware(rateLimitLookup(nil))
	if err != nil {
		t.Fatalf("middleware: %v", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/v1/password-resets/request-for-host", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/auth/v1/oauth/token", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	handler := mw(mux)

	do := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = "203.0.113.55:4321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Password-reset request burst is 2; third request gets 429 with nested
	// auth error envelope, Retry-After, and no-store.
	for i := 0; i < 2; i++ {
		rec := do(http.MethodPost, "/auth/v1/password-resets/request-for-host")
		if rec.Code != http.StatusOK {
			t.Fatalf("password reset request %d = %d body=%s", i, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-RateLimit-Limit") == "" {
			t.Fatalf("allowed response missing rate-limit headers: %v", rec.Header())
		}
	}
	rec := do(http.MethodPost, "/auth/v1/password-resets/request-for-host")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third password reset = %d, want 429 body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" || rec.Header().Get("Cache-Control") != "no-store" ||
		rec.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("429 headers = %v", rec.Header())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	var nested map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &nested); err != nil {
		t.Fatalf("decode nested 429: %v body=%s", err, rec.Body.String())
	}
	if nested["error"]["code"] != "rate_limit_exceeded" || nested["error"]["message"] != "Too many requests" {
		t.Fatalf("nested envelope = %+v", nested)
	}
	for _, leak := range []string{"203.0.113.55"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Fatalf("429 body leaked %q: %s", leak, rec.Body.String())
		}
	}

	// OAuth token burst is 20; 21st returns the OAuth error envelope.
	for i := 0; i < 20; i++ {
		if rec := do(http.MethodPost, "/auth/v1/oauth/token"); rec.Code != http.StatusOK {
			t.Fatalf("oauth token %d = %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	rec = do(http.MethodPost, "/auth/v1/oauth/token")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("oauth token 21 = %d, want 429", rec.Code)
	}
	var oauth map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &oauth); err != nil {
		t.Fatalf("decode oauth 429: %v body=%s", err, rec.Body.String())
	}
	if oauth["error"] != "rate_limit_exceeded" || oauth["error_description"] != "Too many requests" {
		t.Fatalf("oauth envelope = %+v", oauth)
	}
}

func TestPublicRateLimitMiddlewareModuleLocalPathsAndWrap(t *testing.T) {
	mw, err := authmod.PublicRateLimitMiddleware(rateLimitLookup(nil))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/public/hosted-login/session", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler, err := authmod.WrapPublicRateLimit(mux, rateLimitLookup(nil))
	if err != nil {
		t.Fatal(err)
	}
	// Also verify constructor middleware is usable directly.
	_ = mw
	do := func(h http.Handler) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/public/hosted-login/session", nil)
		req.RemoteAddr = "203.0.113.77:5555"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}
	// Hosted-login session burst is 5, error style is flat {"error":code}.
	for i := 0; i < 5; i++ {
		if rec := do(handler); rec.Code != http.StatusOK {
			t.Fatalf("session %d = %d", i, rec.Code)
		}
	}
	rec := do(handler)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("session 6 = %d, want 429", rec.Code)
	}
	var flat map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &flat); err != nil {
		t.Fatalf("decode flat 429: %v body=%s", err, rec.Body.String())
	}
	if flat["error"] != "rate_limit_exceeded" || len(flat) != 1 {
		t.Fatalf("flat envelope = %+v", flat)
	}
}

func TestPublicRateLimitMiddlewareTrustedProxyExtraction(t *testing.T) {
	newHandler := func(cfg authmod.PublicAuthRateLimitConfig) http.Handler {
		t.Helper()
		mw, err := authmod.NewPublicRateLimitMiddleware(cfg)
		if err != nil {
			t.Fatalf("middleware: %v", err)
		}
		return mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		}))
	}
	do := func(h http.Handler, remoteAddr, xff string) int {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = remoteAddr
		if xff != "" {
			req.Header.Set("X-Forwarded-For", xff)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// Default trust-none: forwarding headers are ignored even when the
	// configured client changes, so all requests share the peer bucket.
	defaultHandler := newHandler(authmod.DefaultPublicAuthRateLimitConfig())
	if code := do(defaultHandler, "203.0.113.1:1000", "198.51.100.1"); code != http.StatusOK {
		t.Fatalf("default 1 = %d", code)
	}
	if code := do(defaultHandler, "203.0.113.1:1000", "198.51.100.2"); code != http.StatusOK {
		t.Fatalf("default 2 = %d", code)
	}
	if code := do(defaultHandler, "203.0.113.1:1000", "198.51.100.3"); code != http.StatusTooManyRequests {
		t.Fatalf("default 3 = %d, want 429 (headers ignored)", code)
	}

	// Explicit trusted proxy + header: distinct forwarded clients get
	// independent buckets, and the same forwarded client stays limited.
	cfg := authmod.DefaultPublicAuthRateLimitConfig()
	cfg.TrustedProxyCIDRs = []string{"10.0.0.0/8"}
	cfg.TrustedClientIPHeaders = []string{"X-Forwarded-For"}
	trustedHandler := newHandler(cfg)
	if code := do(trustedHandler, "10.1.2.3:9000", "203.0.113.10"); code != http.StatusOK {
		t.Fatalf("trusted client A 1 = %d", code)
	}
	if code := do(trustedHandler, "10.1.2.3:9000", "203.0.113.10"); code != http.StatusOK {
		t.Fatalf("trusted client A 2 = %d", code)
	}
	if code := do(trustedHandler, "10.1.2.3:9000", "203.0.113.10"); code != http.StatusTooManyRequests {
		t.Fatalf("trusted client A 3 = %d, want 429", code)
	}
	if code := do(trustedHandler, "10.1.2.3:9000", "203.0.113.11"); code != http.StatusOK {
		t.Fatalf("trusted client B 1 = %d, want allowed distinct bucket", code)
	}
	// Direct untrusted peer ignores the header (falls back to RemoteAddr).
	if code := do(trustedHandler, "198.51.100.9:9000", "203.0.113.12"); code != http.StatusOK {
		t.Fatalf("untrusted peer 1 = %d", code)
	}
	if code := do(trustedHandler, "198.51.100.9:9000", "203.0.113.13"); code != http.StatusOK {
		t.Fatalf("untrusted peer 2 = %d", code)
	}
	if code := do(trustedHandler, "198.51.100.9:9000", "203.0.113.14"); code != http.StatusTooManyRequests {
		t.Fatalf("untrusted peer 3 = %d, want 429", code)
	}
}

func TestPublicAuthRateLimitBackendConfig(t *testing.T) {
	cfg, err := authmod.PublicAuthRateLimitConfigFromLookup(nil, rateLimitLookup(nil))
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	if cfg.Backend != authmod.RateLimitBackendMemory || cfg.PostgresDSN != "" {
		t.Fatalf("default backend config=%+v", cfg)
	}

	// Explicit postgres backend uses explicit DSN env when present.
	pgCfg, err := authmod.PublicAuthRateLimitConfigFromLookup(nil, rateLimitLookup(map[string]string{
		authmod.EnvAuthRateLimitBackend:     "postgres",
		authmod.EnvAuthRateLimitPostgresDSN: "postgres://user:pass@127.0.0.1:5432/irovee?sslmode=disable",
	}))
	if err != nil {
		t.Fatalf("postgres backend config: %v", err)
	}
	if pgCfg.Backend != authmod.RateLimitBackendPostgres || pgCfg.PostgresDSN == "" {
		t.Fatalf("postgres backend config=%+v", pgCfg)
	}

	// Postgres backend falls back to IROVEE_PG_DSN when no dedicated DSN.
	fallback, err := authmod.PublicAuthRateLimitConfigFromLookup(map[string]string{
		"db_dsn": "postgres://user:pass@127.0.0.1:5432/fallback?sslmode=disable",
	}, rateLimitLookup(map[string]string{
		authmod.EnvAuthRateLimitBackend: "postgres",
	}))
	if err != nil || fallback.Backend != authmod.RateLimitBackendPostgres || fallback.PostgresDSN == "" {
		t.Fatalf("postgres backend fallback config=%+v err=%v", fallback, err)
	}

	// File keys resolve env-over-file.
	fileCfg, err := authmod.PublicAuthRateLimitConfigFromLookup(map[string]string{
		"auth_rate_limit_backend": "memory",
	}, rateLimitLookup(map[string]string{
		authmod.EnvAuthRateLimitBackend: "postgres",
		"IROVEE_PG_DSN":                 "postgres://user:pass@127.0.0.1:5432/db?sslmode=disable",
	}))
	if err != nil || fileCfg.Backend != authmod.RateLimitBackendPostgres {
		t.Fatalf("env-over-file backend config=%+v err=%v", fileCfg, err)
	}

	cases := map[string]map[string]string{
		"invalid backend": {
			authmod.EnvAuthRateLimitBackend: "redis",
		},
		"postgres without dsn": {
			authmod.EnvAuthRateLimitBackend: "postgres",
		},
		"postgres dsn with memory backend": {
			authmod.EnvAuthRateLimitPostgresDSN: "postgres://user:pass@127.0.0.1:5432/db?sslmode=disable",
		},
	}
	for name, values := range cases {
		t.Run(name, func(t *testing.T) {
			if cfg, err := authmod.PublicAuthRateLimitConfigFromLookup(nil, rateLimitLookup(values)); err == nil {
				t.Fatalf("expected fail-closed error, got cfg=%+v", cfg)
			}
		})
	}
}

func TestPublicRateLimitPostgresBackendRuntimeIntegration(t *testing.T) {
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ddl, err := os.ReadFile("db/migrations/0004_runtime_durable_guards.up.sql")
	if err != nil {
		t.Fatalf("read migration: %v", err)
	}
	if _, err := pool.Exec(context.Background(), string(ddl)); err != nil {
		t.Fatalf("apply migration: %v", err)
	}
	mw, metrics, err := authmod.NewPublicRateLimitMiddlewareWithMetrics(authmod.PublicAuthRateLimitConfig{
		Enabled:     true,
		MaxEntries:  authmod.DefaultAuthRateLimitMaxEntries,
		EntryTTL:    authmod.DefaultAuthRateLimitEntryTTL,
		Backend:     authmod.RateLimitBackendPostgres,
		PostgresDSN: dsn,
	})
	if err != nil {
		t.Fatalf("postgres middleware: %v", err)
	}
	_ = metrics
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = "203.0.113.90:4321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("allowed %d = %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
	req.RemoteAddr = "203.0.113.90:4321"
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third request = %d want 429 body=%s", rec.Code, rec.Body.String())
	}
	var bucketRows int
	if err := pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM auth.rate_limit_buckets`).Scan(&bucketRows); err != nil || bucketRows == 0 {
		t.Fatalf("postgres backend wrote bucket rows=%d err=%v", bucketRows, err)
	}
	// Invalid DSN with postgres backend fails construction and never leaks the
	// secret in the error.
	_, err = authmod.NewPublicRateLimitMiddleware(authmod.PublicAuthRateLimitConfig{
		Enabled:     true,
		MaxEntries:  authmod.DefaultAuthRateLimitMaxEntries,
		EntryTTL:    authmod.DefaultAuthRateLimitEntryTTL,
		Backend:     authmod.RateLimitBackendPostgres,
		PostgresDSN: "postgres://user:supersecretpass@[bad",
	})
	if err == nil {
		t.Fatal("malformed postgres DSN must fail middleware construction")
	}
	if strings.Contains(err.Error(), "supersecretpass") {
		t.Fatalf("middleware error leaked DSN password: %v", err)
	}
}
