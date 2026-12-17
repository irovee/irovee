package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authmod "github.com/irovee/irovee/modules/auth"
)

func testServeBaseHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/auth/v1/password-resets/request-for-host", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok","modules":{}}`))
	})
	return mux
}

func serveLookupMap(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func TestBuildServeServingHandlerWiresRateLimit(t *testing.T) {
	handler, cfg, err := buildServeServingHandler(
		testServeBaseHandler(),
		map[string]string{},
		serveLookupMap(map[string]string{}),
	)
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}
	if !cfg.Enabled || cfg.MaxEntries != authmod.DefaultAuthRateLimitMaxEntries ||
		cfg.EntryTTL != authmod.DefaultAuthRateLimitEntryTTL {
		t.Fatalf("resolved config = %+v", cfg)
	}

	do := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = "203.0.113.90:4321"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	for i := 0; i < 2; i++ {
		rec := do(http.MethodPost, "/auth/v1/password-resets/request-for-host")
		if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
			t.Fatalf("request %d = %d %q", i, rec.Code, rec.Body.String())
		}
	}
	rec := do(http.MethodPost, "/auth/v1/password-resets/request-for-host")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third request = %d, want 429 body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") == "" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("429 headers = %v", rec.Header())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("429 content-type = %q", ct)
	}

	statusRec := do(http.MethodGet, "/status")
	if statusRec.Code != http.StatusOK || !strings.Contains(statusRec.Body.String(), `"status":"ok"`) {
		t.Fatalf("/status = %d %q", statusRec.Code, statusRec.Body.String())
	}
}

func TestBuildServeServingHandlerDisabledRateLimitIsNoop(t *testing.T) {
	handler, cfg, err := buildServeServingHandler(
		testServeBaseHandler(),
		map[string]string{},
		serveLookupMap(map[string]string{authmod.EnvAuthRateLimitEnabled: "false"}),
	)
	if err != nil {
		t.Fatalf("build handler: %v", err)
	}
	if cfg.Enabled {
		t.Fatalf("config should be disabled: %+v", cfg)
	}
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
		req.RemoteAddr = "203.0.113.91:1111"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("disabled request %d = %d body=%s", i, rec.Code, rec.Body.String())
		}
		if rec.Header().Get("X-RateLimit-Limit") != "" || rec.Header().Get("Retry-After") != "" {
			t.Fatalf("disabled request %d set rate-limit headers: %v", i, rec.Header())
		}
	}
}

func TestBuildServeServingHandlerMalformedConfigFails(t *testing.T) {
	cases := []map[string]string{
		{authmod.EnvAuthRateLimitEntryTTL: "30m"},
		{authmod.EnvAuthRateLimitMaxEntries: "-1"},
		{authmod.EnvAuthTrustedProxyCIDRs: "not-a-cidr"},
		{authmod.EnvAuthTrustedClientIPHeaders: "X-Forwarded-For"},
		{authmod.EnvAuthRateLimitEnabled: "sometimes"},
	}
	for _, values := range cases {
		if handler, _, err := buildServeServingHandler(
			testServeBaseHandler(),
			map[string]string{},
			serveLookupMap(values),
		); err == nil || handler != nil {
			t.Fatalf("malformed config %v must fail without a handler", values)
		}
	}
	// File keys are honored when env is unset.
	if _, cfg, err := buildServeServingHandler(
		testServeBaseHandler(),
		map[string]string{"auth_rate_limit_max_entries": "1024", "auth_rate_limit_entry_ttl": "3h"},
		serveLookupMap(map[string]string{}),
	); err != nil || cfg.MaxEntries != 1024 || cfg.EntryTTL.Hours() != 3 {
		t.Fatalf("file rate-limit config = cfg=%+v err=%v", cfg, err)
	}
}

func TestBuildServeServerHandlerNilSafety(t *testing.T) {
	if h := buildServeServerHandler(nil, nil); h == nil {
		t.Fatal("nil base/middleware must return NotFound handler")
	} else {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("nil base status = %d", rec.Code)
		}
	}
}
