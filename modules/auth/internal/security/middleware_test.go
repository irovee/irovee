package security

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func mustLimiter(t *testing.T, clock *fakeClock, maxEntries int, ttl time.Duration) *Limiter {
	t.Helper()
	cfg := LimiterConfig{MaxEntries: maxEntries, EntryTTL: ttl, Clock: clock.Now}
	limiter, err := NewLimiter(cfg)
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	return limiter
}

func okHandler(calls *int) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls != nil {
			*calls++
		}
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
}

func TestRateLimitAllowsThen429WithRetryAfterAndNestedEnvelope(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	rules := []RouteRule{{
		Route:  "test.route",
		Method: http.MethodPost,
		Path:   "/test",
		Policy: Policy{Name: "test.route", Limit: 2, Window: time.Minute, Burst: 2},
	}}
	mw, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: rules, Metrics: NewMetrics()})
	if err != nil {
		t.Fatalf("NewRateLimit: %v", err)
	}
	calls := 0
	handler := mw.Wrap(okHandler(&calls))

	do := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(`{"email":"alice@example.com"}`))
		req.RemoteAddr = "203.0.113.44:4321"
		req.Header.Set("Authorization", "Bearer super-secret-token")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	rec := do()
	if rec.Code != http.StatusOK || rec.Body.String() != "ok" {
		t.Fatalf("first = %d %q", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("X-RateLimit-Limit") != "2" || rec.Header().Get("X-RateLimit-Remaining") != "1" {
		t.Fatalf("allowed headers = %v", rec.Header())
	}
	if rec := do(); rec.Code != http.StatusOK {
		t.Fatalf("second = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = do()
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("third = %d, want 429 body=%s", rec.Code, rec.Body.String())
	}
	if calls != 2 {
		t.Fatalf("next called %d times, want 2", calls)
	}
	if got := rec.Header().Get("Retry-After"); got != "30" {
		t.Fatalf("Retry-After = %q, want 30 (60s/2 tokens)", got)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control = %q", rec.Header().Get("Cache-Control"))
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("Content-Type = %q", ct)
	}
	if rec.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("denied remaining = %q", rec.Header().Get("X-RateLimit-Remaining"))
	}
	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v body=%s", err, rec.Body.String())
	}
	if body["error"]["code"] != "rate_limit_exceeded" || body["error"]["message"] != "Too many requests" {
		t.Fatalf("error envelope = %+v", body)
	}
	for _, secret := range []string{"203.0.113.44", "alice@example.com", "super-secret-token"} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Fatalf("response leaked %q: %s", secret, rec.Body.String())
		}
	}

	// Injectable clock advances one token refill window (30s).
	clock.Advance(30 * time.Second)
	if rec := do(); rec.Code != http.StatusOK {
		t.Fatalf("after refill = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestRateLimitErrorEnvelopes(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	rules := []RouteRule{
		{
			Route: "oauth.token", Method: http.MethodPost, Path: "/oauth/token",
			Policy:     Policy{Name: "oauth.token", Limit: 1, Window: time.Hour, Burst: 1},
			ErrorStyle: ErrorStyleOAuth,
		},
		{
			Route: "hosted.session", Method: http.MethodPost, Path: "/hosted",
			Policy:     Policy{Name: "hosted.session", Limit: 1, Window: time.Hour, Burst: 1},
			ErrorStyle: ErrorStyleCode,
		},
	}
	mw, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: rules})
	if err != nil {
		t.Fatal(err)
	}
	handler := mw.Wrap(okHandler(nil))

	for _, path := range []string{"/oauth/token", "/hosted"} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.RemoteAddr = "203.0.113.1:1000"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("first %s = %d", path, rec.Code)
		}
		rec = httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusTooManyRequests {
			t.Fatalf("second %s = %d", path, rec.Code)
		}
		switch path {
		case "/oauth/token":
			var oauthBody map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &oauthBody); err != nil {
				t.Fatalf("oauth body: %v", err)
			}
			if oauthBody["error"] != "rate_limit_exceeded" || oauthBody["error_description"] != "Too many requests" {
				t.Fatalf("oauth envelope = %+v", oauthBody)
			}
		case "/hosted":
			var codeBody map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &codeBody); err != nil {
				t.Fatalf("code body: %v", err)
			}
			if codeBody["error"] != "rate_limit_exceeded" {
				t.Fatalf("code envelope = %+v", codeBody)
			}
			if len(codeBody) != 1 {
				t.Fatalf("code envelope has extra fields: %+v", codeBody)
			}
		}
	}
}

func TestRateLimitRouteMatchingNormalizationAndUnmatched(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	rules := []RouteRule{
		{
			Route: "shared", Method: http.MethodPost, Path: "/a",
			Policy: Policy{Name: "shared", Limit: 1, Window: time.Hour, Burst: 1},
		},
		{
			Route: "shared", Method: http.MethodPost, Path: "/b",
			Policy: Policy{Name: "shared", Limit: 1, Window: time.Hour, Burst: 1},
		},
		{
			Route: "status", Method: http.MethodGet, Path: "/things/", Match: MatchPrefix,
			Policy: Policy{Name: "status", Limit: 10, Window: time.Hour, Burst: 10},
		},
	}
	metrics := NewMetrics()
	mw, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: rules, Metrics: metrics})
	if err != nil {
		t.Fatal(err)
	}
	handler := mw.Wrap(okHandler(nil))
	serve := func(method, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		req.RemoteAddr = "203.0.113.2:1000"
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	// Both paths share the route key bucket.
	if rec := serve(http.MethodPost, "/a"); rec.Code != http.StatusOK {
		t.Fatalf("/a = %d", rec.Code)
	}
	if rec := serve(http.MethodPost, "//b"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("cleaned //b should share route bucket, got %d", rec.Code)
	}
	// Prefix rule matches dynamic status path.
	if rec := serve(http.MethodGet, "/things/abc"); rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if route, ok := mw.RouteFor(httptest.NewRequest(http.MethodGet, "/things/abc", nil)); !ok || route != "status" {
		t.Fatalf("RouteFor prefix = (%q,%v)", route, ok)
	}
	// Unmatched requests pass through untouched and are not counted.
	if rec := serve(http.MethodGet, "/unlisted"); rec.Code != http.StatusOK {
		t.Fatalf("unlisted = %d", rec.Code)
	}
	snap := metrics.Snapshot()
	if snap.TotalRequests != 3 {
		t.Fatalf("total requests = %d, want 3 (unmatched excluded)", snap.TotalRequests)
	}
	if _, ok := snap.Routes["status"]; !ok {
		t.Fatalf("missing status metrics: %+v", snap)
	}
}

func TestRateLimitKeyDimensionsAndAccountHash(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 64, time.Hour)
	metrics := NewMetrics()
	rules := []RouteRule{
		{
			Route: "ip-client", Method: http.MethodPost, Path: "/ip-client",
			Policy:     Policy{Name: "ip-client", Limit: 1, Window: time.Hour, Burst: 1},
			Dimensions: []Dimension{DimensionIP, DimensionClientID},
		},
		{
			Route: "account", Method: http.MethodPost, Path: "/account",
			Policy:     Policy{Name: "account", Limit: 1, Window: time.Hour, Burst: 1},
			Dimensions: []Dimension{DimensionAccountHash},
		},
	}
	mw, err := NewRateLimit(RateLimitConfig{
		Limiter:    limiter,
		Rules:      rules,
		Metrics:    metrics,
		HashSecret: []byte("test-secret"),
		AccountIdentifierExtractor: func(r *http.Request) string {
			return r.Header.Get("X-Test-Email")
		},
	})
	if err != nil {
		t.Fatalf("NewRateLimit: %v", err)
	}
	handler := mw.Wrap(okHandler(nil))
	serve := func(path, ip, clientID, email string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.RemoteAddr = ip + ":1234"
		if clientID != "" {
			req.URL.RawQuery = "client_id=" + clientID
		}
		if email != "" {
			req.Header.Set("X-Test-Email", email)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Different IP or client_id gets an independent bucket.
	if rec := serve("/ip-client", "203.0.113.1", "client-a", ""); rec.Code != http.StatusOK {
		t.Fatalf("first = %d", rec.Code)
	}
	if rec := serve("/ip-client", "203.0.113.2", "client-a", ""); rec.Code != http.StatusOK {
		t.Fatalf("different IP should be independent: %d", rec.Code)
	}
	if rec := serve("/ip-client", "203.0.113.1", "client-b", ""); rec.Code != http.StatusOK {
		t.Fatalf("different client_id should be independent: %d", rec.Code)
	}
	if rec := serve("/ip-client", "203.0.113.1", "client-a", ""); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("same IP+client should be limited: %d", rec.Code)
	}

	// Account hash normalizes email case/whitespace.
	if rec := serve("/account", "203.0.113.9", "", " Alice@Example.com "); rec.Code != http.StatusOK {
		t.Fatalf("first account = %d", rec.Code)
	}
	if rec := serve("/account", "203.0.113.9", "", "alice@example.com"); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("same normalized email should be limited: %d", rec.Code)
	}
	if rec := serve("/account", "203.0.113.9", "", "bob@example.com"); rec.Code != http.StatusOK {
		t.Fatalf("different email should be independent: %d", rec.Code)
	}
	// Account hash key must never contain raw email.
	snap := metrics.Snapshot()
	raw, _ := json.Marshal(snap)
	if strings.Contains(strings.ToLower(string(raw)), "alice@example.com") {
		t.Fatalf("metrics leaked raw email: %s", raw)
	}
}

func TestRateLimitKeyHookAllowDenyAndErrorFailClosed(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	metrics := NewMetrics()
	var captured HookRequest
	hook := KeyHookFunc(func(_ context.Context, req HookRequest) (HookResult, error) {
		captured = req
		switch req.Path {
		case "/hook/allow":
			return HookResult{Decision: HookAllow}, nil
		case "/hook/deny":
			return HookResult{Decision: HookDeny, RetryAfter: 7 * time.Second}, nil
		case "/hook/error":
			return HookResult{}, errors.New("backend secret detail")
		case "/hook/unknown":
			return HookResult{Decision: HookDecision(42)}, nil
		default:
			return HookResult{Decision: HookPass}, nil
		}
	})
	rules := []RouteRule{{
		Route: "hook", Method: http.MethodPost, Path: "/hook/", Match: MatchPrefix,
		Policy:     Policy{Name: "hook", Limit: 1, Window: time.Hour, Burst: 1},
		Dimensions: []Dimension{DimensionAccountHash},
	}}
	mw, err := NewRateLimit(RateLimitConfig{
		Limiter: limiter,
		Rules:   rules,
		Metrics: metrics,
		KeyHook: hook,
		AccountIdentifierExtractor: func(r *http.Request) string {
			return r.Header.Get("X-Test-Email")
		},
		HashSecret: []byte("hook-secret"),
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := mw.Wrap(okHandler(nil))
	serve := func(path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.RemoteAddr = "203.0.113.5:1111"
		req.Header.Set("X-Test-Email", "user@example.com")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if rec := serve("/hook/pass"); rec.Code != http.StatusOK {
		t.Fatalf("pass = %d", rec.Code)
	}
	if captured.Dimensions[DimensionAccountHash] == "user@example.com" || len(captured.Dimensions[DimensionAccountHash]) != 64 {
		t.Fatalf("hook received unhashed account dimension: %q", captured.Dimensions[DimensionAccountHash])
	}
	// Limiter bucket for the route is exhausted; hook allow bypasses it.
	if rec := serve("/hook/allow"); rec.Code != http.StatusOK {
		t.Fatalf("hook allow = %d", rec.Code)
	}
	rec := serve("/hook/deny")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("hook deny = %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") != "7" {
		t.Fatalf("hook deny Retry-After = %q", rec.Header().Get("Retry-After"))
	}
	rec = serve("/hook/error")
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("hook error = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "backend secret detail") {
		t.Fatalf("hook error leaked internal error: %s", rec.Body.String())
	}
	var body map[string]map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("error body: %v", err)
	}
	if body["error"]["code"] != "rate_limit_unavailable" {
		t.Fatalf("error body = %+v", body)
	}
	if rec := serve("/hook/unknown"); rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("unknown hook decision should fail closed, got %d", rec.Code)
	}
	snap := metrics.Snapshot()
	got := snap.Routes["hook"]
	if snap.TotalRequests != 5 || got.Limited != 1 || got.Errors != 2 {
		t.Fatalf("hook metrics unexpected: %+v", snap)
	}
}

func TestRateLimitMetricsSnapshotAndExport(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	metrics := NewMetrics()
	rules := []RouteRule{{
		Route: "metrics.route", Method: http.MethodPost, Path: "/metrics-route",
		Policy: Policy{Name: "metrics.route", Limit: 1, Window: time.Hour, Burst: 1},
	}}
	mw, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: rules, Metrics: metrics})
	if err != nil {
		t.Fatal(err)
	}
	handler := mw.Wrap(okHandler(nil))
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/metrics-route", nil)
		req.RemoteAddr = "203.0.113.10:1234"
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	snap := metrics.Snapshot()
	if snap.TotalRequests != 2 || snap.TotalLimited != 1 || snap.TotalErrors != 0 {
		t.Fatalf("totals = %+v", snap)
	}
	route := snap.Routes["metrics.route"]
	if route.Requests != 2 || route.Limited != 1 || route.Errors != 0 {
		t.Fatalf("route counters = %+v", route)
	}
	// Snapshot maps are copies.
	snap.Routes["metrics.route"] = RouteCounters{}
	if metrics.Snapshot().Routes["metrics.route"].Requests != 2 {
		t.Fatal("snapshot mutation affected live metrics")
	}
	var buf bytes.Buffer
	if err := metrics.ExportText(&buf); err != nil {
		t.Fatalf("ExportText: %v", err)
	}
	out := buf.String()
	for _, want := range []string{
		`auth_rate_limit_requests_total{route="metrics.route"} 2`,
		`auth_rate_limit_limited_total{route="metrics.route"} 1`,
		`auth_rate_limit_errors_total{route="metrics.route"} 0`,
		`auth_rate_limit_requests_total 2`,
		`auth_rate_limit_limited_total 1`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("export missing %q:\n%s", want, out)
		}
	}
	if err := metrics.ExportText(nil); err == nil {
		t.Fatal("expected nil writer error")
	}
	var nilMetrics *Metrics
	if nilMetrics.Snapshot().TotalRequests != 0 {
		t.Fatal("nil metrics snapshot should be empty")
	}
	nilMetrics.RecordRequest("ignored")
}

func TestRateLimitConfigFailClosed(t *testing.T) {
	clock := newFakeClock(time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC))
	limiter := mustLimiter(t, clock, 16, time.Hour)
	baseRule := RouteRule{
		Route: "r", Method: http.MethodPost, Path: "/r",
		Policy: Policy{Name: "r", Limit: 1, Window: time.Minute, Burst: 1},
	}
	cases := []struct {
		name string
		cfg  RateLimitConfig
	}{
		{"nil limiter", RateLimitConfig{Rules: []RouteRule{baseRule}}},
		{"no rules", RateLimitConfig{Limiter: limiter}},
		{"missing path", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Method: "POST", Policy: baseRule.Policy}}}},
		{"path without slash", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "r", Policy: baseRule.Policy}}}},
		{"unknown dimension", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Policy: baseRule.Policy, Dimensions: []Dimension{"bogus"}}}}},
		{"duplicate dimension", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Policy: baseRule.Policy, Dimensions: []Dimension{DimensionIP, DimensionIP}}}}},
		{"account dimension without extractor", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Policy: baseRule.Policy, Dimensions: []Dimension{DimensionAccountHash}}}}},
		{"invalid error style", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Policy: baseRule.Policy, ErrorStyle: "bogus"}}}},
		{"policy name mismatch", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Policy: Policy{Name: "other", Limit: 1, Window: time.Minute}}}}},
		{"prefix without slash", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Path: "/r", Match: MatchPrefix, Policy: baseRule.Policy}}}},
		{"invalid method", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{{Route: "r", Method: "P0ST", Path: "/r", Policy: baseRule.Policy}}}},
		{"duplicate exact path across routes", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{
			baseRule,
			{Route: "other", Method: http.MethodPost, Path: "/r", Policy: Policy{Name: "other", Limit: 1, Window: time.Minute}},
		}}},
		{"inconsistent same route", RateLimitConfig{Limiter: limiter, Rules: []RouteRule{
			baseRule,
			{Route: "r", Method: http.MethodGet, Path: "/r2", Policy: Policy{Name: "r", Limit: 2, Window: time.Minute}},
		}}},
	}
	for _, tc := range cases {
		if _, err := NewRateLimit(tc.cfg); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		}
	}
	// EntryTTL smaller than the largest policy window must fail closed.
	shortLimiter := mustLimiter(t, clock, 16, time.Minute)
	longWindowRule := RouteRule{
		Route: "long", Path: "/long",
		Policy: Policy{Name: "long", Limit: 1, Window: 2 * time.Minute, Burst: 1},
	}
	if _, err := NewRateLimit(RateLimitConfig{Limiter: shortLimiter, Rules: []RouteRule{longWindowRule}}); err == nil {
		t.Fatal("expected error when limiter EntryTTL < policy window")
	}
	// Valid config with default IP dimension succeeds.
	if _, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: []RouteRule{baseRule}}); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
}
