package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	authmod "github.com/irovee/irovee/modules/auth"
)

const testServeMetricsToken = "serve-metrics-secret-token-0123456789"

func buildServeMetricsTestHandler(t *testing.T, file, env map[string]string) http.Handler {
	t.Helper()
	handler, _, err := buildServeServingHandler(testServeBaseHandler(), file, serveLookupMap(env))
	if err != nil {
		t.Fatalf("build serving handler: %v", err)
	}
	return handler
}

func doServeMetricsRequest(handler http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = "203.0.113.90:4321"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func exerciseServePublicAuthRateLimit(handler http.Handler, t *testing.T) {
	t.Helper()
	for i := 0; i < 2; i++ {
		rec := doServeMetricsRequest(handler, http.MethodPost, "/auth/v1/password-resets/request-for-host?token=query-secret", map[string]string{
			"Authorization": "Bearer header-secret",
		})
		if rec.Code != http.StatusOK {
			t.Fatalf("allowed request %d = %d body=%s", i, rec.Code, rec.Body.String())
		}
	}
	rec := doServeMetricsRequest(handler, http.MethodPost, "/auth/v1/password-resets/request-for-host", nil)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("limited request = %d, want 429 body=%s", rec.Code, rec.Body.String())
	}
}

func TestServeStatusMetricsEndpointDisabledByDefault(t *testing.T) {
	handler := buildServeMetricsTestHandler(t, map[string]string{}, map[string]string{})
	rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("disabled endpoint = %d, want 404 body=%s", rec.Code, rec.Body.String())
	}
	statusRec := doServeMetricsRequest(handler, http.MethodGet, "/status", nil)
	if statusRec.Code != http.StatusOK || !strings.Contains(statusRec.Body.String(), `"status":"ok"`) {
		t.Fatalf("/status = %d %q", statusRec.Code, statusRec.Body.String())
	}
}

func TestServeStatusMetricsEndpointEnabledByTokenReturnsJSON(t *testing.T) {
	handler := buildServeMetricsTestHandler(t, map[string]string{}, map[string]string{
		envStatusMetricsToken: testServeMetricsToken,
	})
	exerciseServePublicAuthRateLimit(handler, t)

	for name, headers := range map[string]map[string]string{
		"missing":      nil,
		"wrong bearer": {"Authorization": "Bearer wrong-token"},
		"wrong header": {"X-Metrics-Token": "wrong-token"},
	} {
		rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", headers)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("%s token = %d, want 404 body=%s", name, rec.Code, rec.Body.String())
		}
	}
	queryRec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics?token="+testServeMetricsToken+"&metrics_token="+testServeMetricsToken, nil)
	if queryRec.Code != http.StatusNotFound {
		t.Fatalf("query token = %d, want 404", queryRec.Code)
	}

	rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer " + testServeMetricsToken,
		"Accept":        "application/json",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics endpoint = %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Fatalf("content-type = %q", ct)
	}
	if rec.Header().Get("Cache-Control") != "no-store" || rec.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("security headers = %v", rec.Header())
	}
	var snap statusMetricsSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("decode snapshot: %v body=%s", err, rec.Body.String())
	}
	if snap.RateLimit.TotalRequests != 3 || snap.RateLimit.TotalLimited != 1 || snap.RateLimit.TotalErrors != 0 {
		t.Fatalf("rate_limit totals = %+v", snap.RateLimit)
	}
	route := snap.RateLimit.Routes["password_reset.request"]
	if route.Requests != 3 || route.Limited != 1 {
		t.Fatalf("rate_limit route = %+v all=%+v", route, snap.RateLimit.Routes)
	}
	if snap.HTTP.TotalRequests != 0 || snap.HTTP.TotalErrors != 0 || snap.HTTP.Routes == nil || len(snap.HTTP.Routes) != 0 {
		t.Fatalf("serve http snapshot = %+v, want zero-shape", snap.HTTP)
	}
	body := rec.Body.String()
	for _, leak := range []string{testServeMetricsToken, "header-secret", "query-secret", "203.0.113.90"} {
		if strings.Contains(body, leak) {
			t.Fatalf("metrics body leaked %q: %s", leak, body)
		}
	}

	alt := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"X-Metrics-Token": testServeMetricsToken,
	})
	if alt.Code != http.StatusOK || strings.Contains(alt.Body.String(), testServeMetricsToken) {
		t.Fatalf("X-Metrics-Token request = %d body=%s", alt.Code, alt.Body.String())
	}
	postRec := doServeMetricsRequest(handler, http.MethodPost, "/status/metrics", map[string]string{
		"Authorization": "Bearer " + testServeMetricsToken,
	})
	if postRec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /status/metrics = %d, want 405", postRec.Code)
	}
}

func TestServeStatusMetricsEndpointPrometheusText(t *testing.T) {
	handler := buildServeMetricsTestHandler(t, map[string]string{}, map[string]string{
		envStatusMetricsToken: testServeMetricsToken,
	})
	exerciseServePublicAuthRateLimit(handler, t)

	rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer " + testServeMetricsToken,
		"Accept":        "text/plain",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("text metrics = %d body=%s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/plain") {
		t.Fatalf("text content-type = %q", ct)
	}
	body := rec.Body.String()
	for _, needle := range []string{
		`auth_rate_limit_requests_total{route="password_reset.request"} 3`,
		`auth_rate_limit_limited_total{route="password_reset.request"} 1`,
		"auth_rate_limit_requests_total 3",
		"http_requests_total 0",
		"http_errors_total 0",
	} {
		if !strings.Contains(body, needle) {
			t.Fatalf("text metrics missing %q:\n%s", needle, body)
		}
	}
	for _, leak := range []string{testServeMetricsToken, "header-secret", "query-secret", "203.0.113.90"} {
		if strings.Contains(body, leak) {
			t.Fatalf("text metrics leaked %q:\n%s", leak, body)
		}
	}
}

func TestServeStatusMetricsEndpointDisabledRateLimitReturnsZeroSnapshot(t *testing.T) {
	handler := buildServeMetricsTestHandler(t, map[string]string{}, map[string]string{
		authmod.EnvAuthRateLimitEnabled: "false",
		envStatusMetricsToken:           testServeMetricsToken,
	})
	rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer " + testServeMetricsToken,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("metrics endpoint = %d body=%s", rec.Code, rec.Body.String())
	}
	var snap statusMetricsSnapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatalf("decode snapshot: %v body=%s", err, rec.Body.String())
	}
	if snap.RateLimit.TotalRequests != 0 || snap.RateLimit.TotalLimited != 0 || snap.RateLimit.TotalErrors != 0 {
		t.Fatalf("disabled rate_limit totals = %+v", snap.RateLimit)
	}
	if snap.RateLimit.Routes == nil || len(snap.RateLimit.Routes) != 0 {
		t.Fatalf("disabled rate_limit routes = %#v, want empty map", snap.RateLimit.Routes)
	}
	if !strings.Contains(rec.Body.String(), `"routes":{}`) {
		t.Fatalf("disabled rate_limit routes must encode as {}: %s", rec.Body.String())
	}
}

func TestServeStatusMetricsEndpointExplicitFalseAndFileToken(t *testing.T) {
	handler := buildServeMetricsTestHandler(t, map[string]string{}, map[string]string{
		envStatusMetricsEnabled: "false",
		envStatusMetricsToken:   testServeMetricsToken,
	})
	rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer " + testServeMetricsToken,
	})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("explicit false endpoint = %d, want 404", rec.Code)
	}

	handler = buildServeMetricsTestHandler(t, map[string]string{
		"status_metrics_token": "file-metrics-token-0123456789",
	}, map[string]string{})
	rec = doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer file-metrics-token-0123456789",
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("file token endpoint = %d body=%s", rec.Code, rec.Body.String())
	}
	handler = buildServeMetricsTestHandler(t, map[string]string{
		"status_metrics_token": "file-metrics-token-0123456789",
	}, map[string]string{envStatusMetricsToken: "env-metrics-token-0123456789"})
	if rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer file-metrics-token-0123456789",
	}); rec.Code != http.StatusNotFound {
		t.Fatalf("file token should be overridden by env, got %d", rec.Code)
	}
	if rec := doServeMetricsRequest(handler, http.MethodGet, "/status/metrics", map[string]string{
		"Authorization": "Bearer env-metrics-token-0123456789",
	}); rec.Code != http.StatusOK {
		t.Fatalf("env token endpoint = %d body=%s", rec.Code, rec.Body.String())
	}
}

func TestServeStatusMetricsWiringFailsClosedOnInvalidConfig(t *testing.T) {
	cases := []struct {
		file map[string]string
		env  map[string]string
	}{
		{env: map[string]string{envStatusMetricsEnabled: "true"}},
		{env: map[string]string{envStatusMetricsEnabled: "sometimes", envStatusMetricsToken: testServeMetricsToken}},
		{env: map[string]string{envStatusMetricsToken: "bad token with space"}},
		{file: map[string]string{"status_metrics_enabled": "true"}},
	}
	for _, tc := range cases {
		if handler, _, err := buildServeServingHandler(
			testServeBaseHandler(),
			tc.file,
			serveLookupMap(tc.env),
		); err == nil || handler != nil {
			t.Fatalf("invalid status metrics config file=%v env=%v must fail closed", tc.file, tc.env)
		}
	}
}
