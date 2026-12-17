package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPublicAuthRoutePolicies(t *testing.T) {
	rules := PublicAuthRoutePolicies()
	if len(rules) == 0 {
		t.Fatal("expected preset rules")
	}
	seenRoutes := make(map[string]bool)
	for i, rule := range rules {
		if _, err := validateRule(rule); err != nil {
			t.Fatalf("preset rule[%d] route=%q invalid: %v", i, rule.Route, err)
		}
		if rule.Policy.Window > time.Hour {
			t.Fatalf("preset route %q window %s exceeds 1h", rule.Route, rule.Policy.Window)
		}
		seenRoutes[rule.Route] = true
	}
	wantRoutes := []string{
		"oauth.authorize", "oauth.token", "oauth.device.code", "oauth.device.activate",
		"oauth.mobile.request_code", "oauth.mobile.verify_code",
		"partner.entry.challenges.request", "partner.entry.challenges.verify",
		"partner.entry.signup.challenges.request", "partner.entry.signup.challenges.verify",
		"partner.entry.signups.create", "partner.entry.signups.status",
		"partner.entry.handoffs.create", "partner.entry.handoffs.consume",
		"password_reset.request", "password_reset.confirm",
		"email_verification.verify", "email_verification.resend",
		"hosted_login.context", "hosted_login.session",
	}
	for _, route := range wantRoutes {
		if !seenRoutes[route] {
			t.Fatalf("preset missing route %q", route)
		}
	}

	limiter, err := NewLimiter(LimiterConfig{MaxEntries: 100, EntryTTL: 2 * time.Hour})
	if err != nil {
		t.Fatal(err)
	}
	mw, err := NewRateLimit(RateLimitConfig{Limiter: limiter, Rules: rules})
	if err != nil {
		t.Fatalf("NewRateLimit(presets): %v", err)
	}

	cases := []struct {
		method string
		path   string
		want   string
	}{
		{http.MethodGet, "/oauth/authorize", "oauth.authorize"},
		{http.MethodPost, "/oauth/authorize", "oauth.authorize"},
		{http.MethodPost, "/oauth/token", "oauth.token"},
		{http.MethodPost, "/v1/oauth/token", "oauth.token"},
		{http.MethodPost, "/oauth/device/code", "oauth.device.code"},
		{http.MethodGet, "/oauth/device/activate", "oauth.device.activate"},
		{http.MethodPost, "/v1/oauth/device/activate", "oauth.device.activate"},
		{http.MethodPost, "/v1/oauth/mobile/request-code", "oauth.mobile.request_code"},
		{http.MethodPost, "/oauth/mobile/verify-code", "oauth.mobile.verify_code"},
		{http.MethodPost, "/v1/public/partner-entry/challenges", "partner.entry.challenges.request"},
		{http.MethodPost, "/v1/public/partner-entry/challenges/verify", "partner.entry.challenges.verify"},
		{http.MethodPost, "/v1/public/partner-entry/signup/challenges", "partner.entry.signup.challenges.request"},
		{http.MethodPost, "/v1/public/partner-entry/signup/challenges/verify", "partner.entry.signup.challenges.verify"},
		{http.MethodPost, "/v1/public/partner-entry/signups", "partner.entry.signups.create"},
		{http.MethodGet, "/v1/public/partner-entry/signups/abc123", "partner.entry.signups.status"},
		{http.MethodPost, "/v1/public/partner-entry/handoffs", "partner.entry.handoffs.create"},
		{http.MethodPost, "/v1/public/partner-entry/handoffs/consume", "partner.entry.handoffs.consume"},
		{http.MethodPost, "/password-resets/request-for-host", "password_reset.request"},
		{http.MethodPost, "/v1/password-resets/confirm-by-ref", "password_reset.confirm"},
		{http.MethodPost, "/email-verifications/verify-by-ref", "email_verification.verify"},
		{http.MethodPost, "/v1/email-verifications/resend-for-host", "email_verification.resend"},
		{http.MethodPost, "/v1/public/hosted-login/context", "hosted_login.context"},
		{http.MethodPost, "/v1/public/hosted-login/session", "hosted_login.session"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		got, ok := mw.RouteFor(req)
		if !ok || got != tc.want {
			t.Fatalf("%s %s => (%q, %v), want %q", tc.method, tc.path, got, ok, tc.want)
		}
	}
	// Unmatched path/method passes through policy matching.
	if route, ok := mw.RouteFor(httptest.NewRequest(http.MethodGet, "/oauth/token", nil)); ok {
		t.Fatalf("GET /oauth/token unexpectedly matched %q", route)
	}
	if route, ok := mw.RouteFor(httptest.NewRequest(http.MethodGet, "/v1/accounts", nil)); ok {
		t.Fatalf("unlisted route unexpectedly matched %q", route)
	}
	// Legacy and /v1 mounts share the same route bucket key.
	if routeA, _ := mw.RouteFor(httptest.NewRequest(http.MethodPost, "/oauth/token", nil)); routeA != "oauth.token" {
		t.Fatalf("legacy route = %q", routeA)
	}
}

func TestPublicAuthRoutePoliciesFreshCopy(t *testing.T) {
	first := PublicAuthRoutePolicies()
	first[0].Policy.Limit = 99999
	first[0].Dimensions[0] = DimensionAccountHash
	second := PublicAuthRoutePolicies()
	if second[0].Policy.Limit == 99999 {
		t.Fatal("policy slice mutation leaked between calls")
	}
	if second[0].Dimensions[0] != DimensionIP {
		t.Fatal("dimensions slice mutation leaked between calls")
	}
}
