package api_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/api"
)

func TestCORSHTTPPreflightAndMiddleware(t *testing.T) {
	ctx, pool, st := wave5APIPool(t)
	realmID, appID := wave5APIV7(t), wave5APIV7(t)
	seedWave5APIRealmAppTenant(t, ctx, pool, realmID, appID, "", "cors-api", "CORS API")
	clientID, disabledID := wave5APIV7(t), wave5APIV7(t)
	actor := wave5APIV7(t)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, disabled)
		VALUES ($1::uuid, $2::uuid, 'CORS Client', 'x', 'https://app.example.com/callback', false)`, clientID, appID)
	exec(`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, disabled)
		VALUES ($1::uuid, $2::uuid, 'Disabled CORS', 'x', 'https://disabled.example.com/cb', true)`, disabledID, appID)
	exec(`INSERT INTO auth.client_settings (id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '{"allowed_origins":["https://tenant.example.com","*"]}'::jsonb, $4, $4)`,
		wave5APIV7(t), appID, clientID, time.Now().UTC().Truncate(time.Second))
	exec(`INSERT INTO auth.client_web_origins (id, application_id, client_id, origin, created_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'https://web.example.com', $3)`, appID, clientID, actor)

	h := api.New(st)
	mux := http.NewServeMux()
	h.MountCORS(mux, api.CORSHTTPOptions{
		StaticOrigins: []string{"https://static.example.com"}, AllowCredentials: true,
	})

	preflight := func(origin string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodOptions, "http://auth.example.test/oauth/authorize", nil)
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	rec := preflight("https://app.example.com")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("preflight status = %d", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
		t.Fatalf("allow-origin = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("allow-credentials = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Methods"); !strings.Contains(got, "GET") {
		t.Fatalf("allow-methods = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Allow-Headers"); !strings.Contains(got, "Authorization") {
		t.Fatalf("allow-headers = %q", got)
	}
	if got := rec.Header().Get("Access-Control-Max-Age"); got != "600" {
		t.Fatalf("max-age = %q", got)
	}

	for _, origin := range []string{
		"https://unknown.example.com",
		"https://sub.tenant.example.com",
		"https://disabled.example.com",
		"*",
	} {
		rec = preflight(origin)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("denied preflight origin %q status = %d", origin, rec.Code)
		}
		if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("denied origin %q allow-origin = %q", origin, got)
		}
	}
	if got := preflight("https://static.example.com").Header().Get("Access-Control-Allow-Origin"); got != "https://static.example.com" {
		t.Fatalf("static allow-origin = %q", got)
	}
	if got := preflight("https://tenant.example.com").Header().Get("Access-Control-Allow-Origin"); got != "https://tenant.example.com" {
		t.Fatalf("settings allow-origin = %q", got)
	}
	if got := preflight("https://web.example.com").Header().Get("Access-Control-Allow-Origin"); got != "https://web.example.com" {
		t.Fatalf("web origin allow-origin = %q", got)
	}

	// Per-client mode requires a client header; missing/unknown/disabled
	// clients fail closed with no allow headers.
	muxClient := http.NewServeMux()
	h.MountCORS(muxClient, api.CORSHTTPOptions{
		AllowCredentials: true, ClientIDHeader: "X-OAuth-Client-ID",
	})
	clientPreflight := func(clientHeader, origin string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodOptions, "http://auth.example.test/oauth/authorize", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		if clientHeader != "" {
			req.Header.Set("X-OAuth-Client-ID", clientHeader)
		}
		rec := httptest.NewRecorder()
		muxClient.ServeHTTP(rec, req)
		return rec
	}
	if got := clientPreflight(clientID, "https://tenant.example.com").Header().Get("Access-Control-Allow-Origin"); got != "https://tenant.example.com" {
		t.Fatalf("per-client allow-origin = %q", got)
	}
	for _, tc := range []struct{ client, origin string }{
		{"", "https://tenant.example.com"},
		{wave5APIV7(t), "https://tenant.example.com"},
		{disabledID, "https://disabled.example.com"},
		{clientID, "https://old.example.com"},
		{clientID, "https://sub.tenant.example.com"},
	} {
		rec := clientPreflight(tc.client, tc.origin)
		if rec.Code != http.StatusNoContent || rec.Header().Get("Access-Control-Allow-Origin") != "" {
			t.Fatalf("client preflight (%q,%q) status=%d allow=%q", tc.client, tc.origin,
				rec.Code, rec.Header().Get("Access-Control-Allow-Origin"))
		}
	}

	// Middleware emits headers only for exact allowed origins and still
	// invokes the wrapped handler.
	nextCalled := false
	wrapped := h.CORSMiddleware(api.CORSHTTPOptions{StaticOrigins: []string{"https://static.example.com"}})(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "http://auth.example.test/v1/branding", nil)
	req.Header.Set("Origin", "https://static.example.com")
	rec = httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !nextCalled || rec.Header().Get("Access-Control-Allow-Origin") != "https://static.example.com" {
		t.Fatalf("middleware allowed status=%d next=%v allow=%q", rec.Code, nextCalled, rec.Header().Get("Access-Control-Allow-Origin"))
	}
	nextCalled = false
	req = httptest.NewRequest(http.MethodGet, "http://auth.example.test/v1/branding", nil)
	req.Header.Set("Origin", "https://evil.example.com")
	rec = httptest.NewRecorder()
	wrapped.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !nextCalled || rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("middleware denied status=%d next=%v allow=%q", rec.Code, nextCalled, rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
