package api_test

// HTTP hardening regression coverage for the public/authenticated auth
// surface. Every fixture uses the existing isolated scratch-DB helpers and
// skips cleanly when IROVEE_TEST_PG_DSN is unset.

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func zzServe(mux *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func zzAssertStatusIn(t *testing.T, label string, rec *httptest.ResponseRecorder, allowed ...int) {
	t.Helper()
	for _, want := range allowed {
		if rec.Code == want {
			return
		}
	}
	t.Fatalf("%s: status = %d body=%s (want one of %v)", label, rec.Code, rec.Body.String(), allowed)
}

func zzAssertNoMarkers(t *testing.T, label string, rec *httptest.ResponseRecorder, markers ...string) {
	t.Helper()
	body := rec.Body.String()
	for _, marker := range markers {
		if marker != "" && strings.Contains(body, marker) {
			t.Fatalf("%s: response body leaked marker %q: %s", label, marker, body)
		}
	}
}

func zzJSONRequest(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

func TestZZOAuthHTTPSecurityMalformedOversizedAuthorityAndMethods(t *testing.T) {
	_, st, clientID, cfg := oauthAPISetup(t)
	h := api.NewOAuth(st, cfg, "https://auth.example.com")
	mux := http.NewServeMux()
	h.MountOAuth(mux)

	secretMarkers := []string{
		"oauth-secret-marker-9f3a", "oauth-code-verifier-marker",
		"oauth-refresh-marker", "oauth-code-marker", cfg.TokenSecret,
	}

	// Malformed JSON token request.
	req := zzJSONRequest(http.MethodPost, "/oauth/token",
		`{"client_secret":"oauth-secret-marker-9f3a",`)
	rec := zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token malformed json", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "oauth token malformed json", rec, secretMarkers...)

	// Oversized JSON token request (above the handler's 1MiB bound).
	big := `{"client_secret":"oauth-secret-marker-9f3a","padding":"` + strings.Repeat("a", (1<<20)+8192) + `"}`
	req = zzJSONRequest(http.MethodPost, "/oauth/token", big)
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token oversized json", rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
	zzAssertNoMarkers(t, "oauth token oversized json", rec, secretMarkers...)

	// Malformed urlencoded form.
	req = httptest.NewRequest(http.MethodPost, "/oauth/token",
		strings.NewReader("grant_type=authorization_code&client_id=%ZZ&client_secret=oauth-secret-marker-9f3a"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token malformed form", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "oauth token malformed form", rec, secretMarkers...)

	// Large urlencoded form remains bounded (no 5xx/panic, no secret echo).
	largeForm := "grant_type=password&client_id=unknown-client&client_secret=oauth-secret-marker-9f3a&padding=" +
		strings.Repeat("b", 2<<20)
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(largeForm))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token large form", rec, http.StatusBadRequest, http.StatusUnauthorized, http.StatusRequestEntityTooLarge)
	if rec.Code >= 500 {
		t.Fatalf("oauth token large form returned server error: %d %s", rec.Code, rec.Body.String())
	}
	zzAssertNoMarkers(t, "oauth token large form", rec, secretMarkers...)

	// Malformed Basic client authentication.
	req = httptest.NewRequest(http.MethodPost, "/oauth/token",
		strings.NewReader("grant_type=password&client_id="+clientID))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Authorization", "Basic !!!oauth-secret-marker-9f3a")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token malformed basic", rec, http.StatusBadRequest, http.StatusUnauthorized)
	zzAssertNoMarkers(t, "oauth token malformed basic", rec, secretMarkers...)

	// Token error envelope never echoes client secrets/codes/refresh tokens.
	unknownClientID := "0198f1a4-7c0e-7e99-8e99-8e998e998e99"
	form := "grant_type=refresh_token&client_id=" + unknownClientID + "&client_secret=oauth-secret-marker-9f3a" +
		"&refresh_token=oauth-refresh-marker&code_verifier=oauth-code-verifier-marker&code=oauth-code-marker"
	req = httptest.NewRequest(http.MethodPost, "/oauth/token", strings.NewReader(form))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth token secret envelope", rec, http.StatusBadRequest, http.StatusUnauthorized)
	zzAssertNoMarkers(t, "oauth token secret envelope", rec, secretMarkers...)

	// Authority selectors in authorize JSON bodies and query are rejected.
	for _, field := range []string{"user_id", "tenant_id", "tenant_slug", "app_id", "realm_id"} {
		payload := map[string]any{
			"response_type": "code", "client_id": clientID,
			"redirect_uri": "https://app.example.com/callback",
			"scope":        "openid", "nonce": "n", "audience": "api",
			"code_challenge": pkceChallengeAPI("verifier"), "code_challenge_method": "S256",
			field: "oauth-forged-authority-marker",
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatal(err)
		}
		req = zzJSONRequest(http.MethodPost, "/oauth/authorize", string(raw))
		req = withClaims(req, "", aoAcct)
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "oauth authorize authority body "+field, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "oauth authorize authority body "+field, rec,
			append(secretMarkers, "oauth-forged-authority-marker")...)
		if !strings.Contains(rec.Body.String(), field+" is not accepted") {
			t.Fatalf("oauth authorize authority body %s: body=%s", field, rec.Body.String())
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/oauth/authorize?response_type=code&client_id="+clientID+
		"&redirect_uri=https%3A%2F%2Fapp.example.com%2Fcallback&tenant_id=oauth-forged-authority-marker", nil)
	req = withClaims(req, "", aoAcct)
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth authorize authority query", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "oauth authorize authority query", rec,
		append(secretMarkers, "oauth-forged-authority-marker")...)

	// Malformed / oversized authorize JSON.
	req = withClaims(zzJSONRequest(http.MethodPost, "/oauth/authorize",
		`{"response_type":"code","client_secret":"oauth-secret-marker-9f3a",`), "", aoAcct)
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth authorize malformed json", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "oauth authorize malformed json", rec, secretMarkers...)

	bigAuthorize := `{"response_type":"code","client_secret":"oauth-secret-marker-9f3a","padding":"` +
		strings.Repeat("c", (1<<20)+8192) + `"}`
	req = withClaims(zzJSONRequest(http.MethodPost, "/oauth/authorize", bigAuthorize), "", aoAcct)
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth authorize oversized json", rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
	zzAssertNoMarkers(t, "oauth authorize oversized json", rec, secretMarkers...)

	// Device authorization malformed input.
	req = zzJSONRequest(http.MethodPost, "/oauth/device/code",
		`{"client_id":"unknown-client","client_secret":"oauth-secret-marker-9f3a",`)
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "oauth device code malformed json", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "oauth device code malformed json", rec, secretMarkers...)

	// Method handling on OAuth routes.
	methodCases := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/oauth/token"},
		{http.MethodGet, "/oauth/device/code"},
		{http.MethodDelete, "/oauth/consent"},
		{http.MethodPost, "/oauth/consents"},
		{http.MethodPost, "/csrf"},
	}
	for _, tc := range methodCases {
		req = httptest.NewRequest(tc.method, tc.path, nil)
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "oauth method "+tc.method+" "+tc.path, rec, http.StatusMethodNotAllowed)
		zzAssertNoMarkers(t, "oauth method "+tc.method+" "+tc.path, rec, secretMarkers...)
	}
}

func TestZZMFAAndWebAuthnHTTPSecurityMalformedOversizedTenantAndMethods(t *testing.T) {
	_, st := mfaAPISetup(t)
	h := api.New(st)

	mfaMux := http.NewServeMux()
	h.MountMFA(mfaMux, api.MFAHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: mfaAPISecret},
	})
	webauthnMux := http.NewServeMux()
	h.MountWebAuthn(webauthnMux, api.WebAuthnHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: mfaAPISecret},
		WebAuthn: ceremony.WebAuthnConfig{
			RPID: "auth.irovee.test", RPDisplayName: "Irovee",
			RPOrigins: []string{"https://auth.irovee.test"},
		},
	})
	binding := strings.Repeat("d", 32)

	// --- MFA ---
	mfaMarkers := []string{"mfa-secret-marker-4c2b", "mfa-tenant-forged-marker"}
	mfaMalformed := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/v1/mfa/enroll", `{"display_name":"mfa-secret-marker-4c2b"`},
		{http.MethodPost, "/v1/mfa/challenge", `{"factor_id":"mfa-secret-marker-4c2b"`},
		{http.MethodPost, "/v1/mfa/verify", `{"code":"mfa-secret-marker-4c2b"`},
		{http.MethodPut, "/v1/mfa/policy", `{"required":true,"marker":"mfa-secret-marker-4c2b"`},
		{http.MethodPatch, "/v1/mfa/factors/0198f1a4-7c0e-7f1f-8f1f-8f1f8f1f8f1f", `{"nickname":"mfa-secret-marker-4c2b"`},
		{http.MethodDelete, "/v1/mfa/factors/0198f1a4-7c0e-7f1f-8f1f-8f1f8f1f8f1f", `{"reason":"mfa-secret-marker-4c2b"`},
	}
	for _, tc := range mfaMalformed {
		req := mfaAPIClaimsContext(httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		req.Header.Set("Content-Type", "application/json")
		rec := zzServe(mfaMux, req)
		zzAssertStatusIn(t, "mfa malformed "+tc.method+" "+tc.path, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "mfa malformed "+tc.method+" "+tc.path, rec, mfaMarkers...)
	}

	// Strict decoder: unknown field, trailing JSON, authority payload, oversized body.
	for _, tc := range []struct {
		name string
		body string
	}{
		{"unknown field", `{"display_name":"phone","unexpected":true}`},
		{"trailing json", `{"display_name":"phone"}{}`},
		{"authority tenant_id", `{"display_name":"phone","tenant_id":"mfa-tenant-forged-marker"}`},
		{"authority app_id", `{"display_name":"phone","app_id":"mfa-tenant-forged-marker"}`},
	} {
		req := mfaAPIClaimsContext(zzJSONRequest(http.MethodPost, "/v1/mfa/enroll", tc.body))
		rec := zzServe(mfaMux, req)
		zzAssertStatusIn(t, "mfa enroll "+tc.name, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "mfa enroll "+tc.name, rec, mfaMarkers...)
	}
	oversizedMFA := `{"display_name":"mfa-secret-marker-4c2b` + strings.Repeat("a", (1<<20)+4096) + `"}`
	req := mfaAPIClaimsContext(zzJSONRequest(http.MethodPost, "/v1/mfa/enroll", oversizedMFA))
	rec := zzServe(mfaMux, req)
	zzAssertStatusIn(t, "mfa enroll oversized", rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
	zzAssertNoMarkers(t, "mfa enroll oversized", rec, mfaMarkers...)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/mfa/enroll"},
		{http.MethodPost, "/v1/mfa/factors"},
		{http.MethodDelete, "/v1/mfa/policy"},
	} {
		rec = zzServe(mfaMux, httptest.NewRequest(tc.method, tc.path, nil))
		zzAssertStatusIn(t, "mfa method "+tc.method+" "+tc.path, rec, http.StatusMethodNotAllowed)
		zzAssertNoMarkers(t, "mfa method "+tc.method+" "+tc.path, rec, mfaMarkers...)
	}

	// --- WebAuthn ---
	webauthnMarkers := []string{"webauthn-secret-marker-7d9e", "webauthn-tenant-forged-marker"}
	webauthnMalformed := []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodPost, "/v1/webauthn/register/finish", `{"id":"webauthn-secret-marker-7d9e"`},
		{http.MethodPost, "/v1/webauthn/authenticate/finish", `{"id":"webauthn-secret-marker-7d9e"`},
		{http.MethodPatch, "/v1/webauthn/credentials/0198f1a4-7c0e-7f1f-8f1f-8f1f8f1f8f1f", `{"nickname":"webauthn-secret-marker-7d9e"`},
	}
	for _, tc := range webauthnMalformed {
		req := mfaAPIClaimsContext(httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-WebAuthn-Binding", binding)
		rec := zzServe(webauthnMux, req)
		zzAssertStatusIn(t, "webauthn malformed "+tc.method+" "+tc.path, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "webauthn malformed "+tc.method+" "+tc.path, rec, webauthnMarkers...)
	}
	for _, tc := range []struct {
		name string
		body string
	}{
		{"tenant_id", `{"tenant_id":"webauthn-tenant-forged-marker","id":"x"}`},
		{"nested tenant_id", `{"response":{"tenant_id":"webauthn-tenant-forged-marker"},"id":"x"}`},
		{"empty body", ``},
	} {
		req := mfaAPIClaimsContext(zzJSONRequest(http.MethodPost, "/v1/webauthn/register/finish", tc.body))
		req.Header.Set("X-WebAuthn-Binding", binding)
		rec := zzServe(webauthnMux, req)
		zzAssertStatusIn(t, "webauthn finish "+tc.name, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "webauthn finish "+tc.name, rec, webauthnMarkers...)
	}
	oversizedWebAuthn := `{"id":"webauthn-secret-marker-7d9e` + strings.Repeat("a", (1<<20)+4096) + `"}`
	req = mfaAPIClaimsContext(zzJSONRequest(http.MethodPost, "/v1/webauthn/register/finish", oversizedWebAuthn))
	req.Header.Set("X-WebAuthn-Binding", binding)
	rec = zzServe(webauthnMux, req)
	zzAssertStatusIn(t, "webauthn finish oversized", rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
	zzAssertNoMarkers(t, "webauthn finish oversized", rec, webauthnMarkers...)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/webauthn/register/begin"},
		{http.MethodPost, "/v1/webauthn/credentials"},
		{http.MethodGet, "/v1/webauthn/authenticate/finish"},
	} {
		rec = zzServe(webauthnMux, httptest.NewRequest(tc.method, tc.path, nil))
		zzAssertStatusIn(t, "webauthn method "+tc.method+" "+tc.path, rec, http.StatusMethodNotAllowed)
		zzAssertNoMarkers(t, "webauthn method "+tc.method+" "+tc.path, rec, webauthnMarkers...)
	}
}

func TestZZHostedLoginHTTPSecurityMalformedOversizedTenantAndMethods(t *testing.T) {
	_, st, sessionToken := hlAPISetup(t)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountHostedLogin(mux, api.HostedLoginHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: hlAPISecret},
	})
	markers := []string{
		"hosted-secret-marker-3a7c", "hosted-bearer-marker-5b8d",
		"hosted-tenant-forged-marker", sessionToken,
	}

	for _, path := range []string{
		"/v1/public/hosted-login/context",
		"/v1/public/hosted-login/session",
	} {
		// Malformed JSON.
		req := httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+path,
			strings.NewReader(`{"context_type":"app","client_id":"hosted-secret-marker-3a7c"`))
		req.Header.Set("Authorization", "Bearer "+sessionToken)
		req.Header.Set("Content-Type", "application/json")
		rec := zzServe(mux, req)
		zzAssertStatusIn(t, "hosted login malformed "+path, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "hosted login malformed "+path, rec, markers...)

		// Oversized JSON (beyond the 64KiB body cap).
		big := `{"context_type":"app","client_id":"hosted-secret-marker-3a7c` + strings.Repeat("a", (128<<10)) + `"}`
		req = httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+path, strings.NewReader(big))
		req.Header.Set("Authorization", "Bearer "+sessionToken)
		req.Header.Set("Content-Type", "application/json")
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "hosted login oversized "+path, rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
		zzAssertNoMarkers(t, "hosted login oversized "+path, rec, markers...)

		// Unknown fields and authority payload fields are rejected.
		for _, field := range []string{"tenant_id", "tenant_key", "app_id", "partner_id", "unexpected_field"} {
			body := `{"context_type":"app","client_id":"` + hlAPIClient + `","` + field + `":"hosted-tenant-forged-marker"}`
			req = httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+path, strings.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+sessionToken)
			req.Header.Set("Content-Type", "application/json")
			rec = zzServe(mux, req)
			zzAssertStatusIn(t, "hosted login field "+field+" "+path, rec, http.StatusBadRequest)
			zzAssertNoMarkers(t, "hosted login field "+field+" "+path, rec, markers...)
		}

		// Invalid/missing bearer never leaks the supplied bearer value.
		req = httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+path,
			strings.NewReader(`{"context_type":"app","client_id":"`+hlAPIClient+`"}`))
		req.Header.Set("Content-Type", "application/json")
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "hosted login missing bearer "+path, rec, http.StatusUnauthorized)
		zzAssertNoMarkers(t, "hosted login missing bearer "+path, rec, markers...)

		req = httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+path,
			strings.NewReader(`{"context_type":"app","client_id":"`+hlAPIClient+`"}`))
		req.Header.Set("Authorization", "Bearer hosted-bearer-marker-5b8d")
		req.Header.Set("Content-Type", "application/json")
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "hosted login invalid bearer "+path, rec, http.StatusUnauthorized)
		zzAssertNoMarkers(t, "hosted login invalid bearer "+path, rec, markers...)

		// Method handling.
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			req = httptest.NewRequest(method, "http://"+hlAPIAppHost+path, nil)
			rec = zzServe(mux, req)
			zzAssertStatusIn(t, "hosted login method "+method+" "+path, rec, http.StatusMethodNotAllowed)
			zzAssertNoMarkers(t, "hosted login method "+method+" "+path, rec, markers...)
		}
	}
}

func TestZZFederationHTTPSecurityMalformedOversizedAuthorityAndMethods(t *testing.T) {
	_, st := fedAPIPool(t)
	h := api.NewWithConfig(st, ceremony.Config{TokenSecret: fedAPISecret}, ceremony.WebAuthnConfig{})
	mux := http.NewServeMux()
	h.MountFederation(mux, api.FederationHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: fedAPISecret},
	})
	markers := []string{
		"fed-secret-marker-8e1a", "fed-state-marker-2f4c", "fed-code-marker-6b7d",
		"fed-tenant-forged-marker", "fed-redirect-marker-1a2b",
	}

	// Start routes: malformed/oversized/strict JSON and authority rejects.
	for _, path := range []string{"/v1/federation/login", "/v1/federation/start"} {
		req := zzJSONRequest(http.MethodPost, path, `{"connection_id":"fed-secret-marker-8e1a"`)
		rec := zzServe(mux, req)
		zzAssertStatusIn(t, "federation malformed "+path, rec, http.StatusBadRequest)
		zzAssertNoMarkers(t, "federation malformed "+path, rec, markers...)

		big := `{"connection_id":"fed-secret-marker-8e1a` + strings.Repeat("a", 70<<10) + `"}`
		req = zzJSONRequest(http.MethodPost, path, big)
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "federation oversized "+path, rec, http.StatusBadRequest, http.StatusRequestEntityTooLarge)
		if rec.Code >= 500 {
			t.Fatalf("federation oversized %s returned server error: %d %s", path, rec.Code, rec.Body.String())
		}
		zzAssertNoMarkers(t, "federation oversized "+path, rec, markers...)

		for _, tc := range []struct {
			name string
			body string
		}{
			{"unknown field", `{"connection_id":"x","unexpected":true}`},
			{"trailing json", `{"connection_id":"x"}{}`},
		} {
			req = zzJSONRequest(http.MethodPost, path, tc.body)
			rec = zzServe(mux, req)
			zzAssertStatusIn(t, "federation "+tc.name+" "+path, rec, http.StatusBadRequest)
			zzAssertNoMarkers(t, "federation "+tc.name+" "+path, rec, markers...)
		}

		for _, field := range []string{
			"tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id",
			"application_id", "app_id", "user_id", "tenant_key", "app_key",
		} {
			body := `{"connection_id":"x","` + field + `":"fed-tenant-forged-marker"}`
			req = zzJSONRequest(http.MethodPost, path, body)
			rec = zzServe(mux, req)
			zzAssertStatusIn(t, "federation authority body "+field+" "+path, rec, http.StatusBadRequest)
			zzAssertNoMarkers(t, "federation authority body "+field+" "+path, rec, markers...)
			if !strings.Contains(rec.Body.String(), field+" is not accepted") {
				t.Fatalf("federation authority body %s %s: body=%s", field, path, rec.Body.String())
			}

			req = httptest.NewRequest(http.MethodPost, path+"?"+field+"=fed-tenant-forged-marker",
				strings.NewReader(`{"connection_id":"x"}`))
			req.Header.Set("Content-Type", "application/json")
			rec = zzServe(mux, req)
			zzAssertStatusIn(t, "federation authority query "+field+" "+path, rec, http.StatusBadRequest)
			zzAssertNoMarkers(t, "federation authority query "+field+" "+path, rec, markers...)
		}
	}

	// Callback GET authority query rejection.
	req := httptest.NewRequest(http.MethodGet, "/v1/federation/callback?tenant_id=fed-tenant-forged-marker&state=fed-state-marker-2f4c&code=fed-code-marker-6b7d", nil)
	rec := zzServe(mux, req)
	zzAssertStatusIn(t, "federation callback authority query", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "federation callback authority query", rec, markers...)

	// Callback POST JSON malformed/oversized/strict/authority.
	for _, tc := range []struct {
		name    string
		body    string
		allowed []int
	}{
		{"malformed json", `{"state":"fed-state-marker-2f4c"`, []int{http.StatusBadRequest}},
		{"oversized json", `{"state":"fed-state-marker-2f4c","padding":"` + strings.Repeat("a", 70<<10) + `"}`, []int{http.StatusBadRequest, http.StatusRequestEntityTooLarge}},
		{"unknown field", `{"state":"fed-state-marker-2f4c","unexpected":true}`, []int{http.StatusBadRequest}},
		{"trailing json", `{"state":"fed-state-marker-2f4c"}{}`, []int{http.StatusBadRequest}},
		{"authority tenant_id", `{"state":"fed-state-marker-2f4c","tenant_id":"fed-tenant-forged-marker"}`, []int{http.StatusBadRequest}},
		{"invalid state", `{"state":"fed-state-marker-2f4c","code":"fed-code-marker-6b7d"}`, []int{http.StatusBadRequest, http.StatusUnauthorized}},
	} {
		req = zzJSONRequest(http.MethodPost, "/v1/federation/callback", tc.body)
		rec = zzServe(mux, req)
		zzAssertStatusIn(t, "federation callback "+tc.name, rec, tc.allowed...)
		zzAssertNoMarkers(t, "federation callback "+tc.name, rec, markers...)
	}

	// Callback POST form paths.
	formAuthority := "state=fed-state-marker-2f4c&code=fed-code-marker-6b7d&tenant_id=fed-tenant-forged-marker"
	req = httptest.NewRequest(http.MethodPost, "/v1/federation/callback", strings.NewReader(formAuthority))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "federation callback form authority", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "federation callback form authority", rec, markers...)

	req = httptest.NewRequest(http.MethodPost, "/v1/federation/callback",
		strings.NewReader("state=%ZZ&code=fed-code-marker-6b7d"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "federation callback malformed form", rec, http.StatusBadRequest)
	zzAssertNoMarkers(t, "federation callback malformed form", rec, markers...)

	req = httptest.NewRequest(http.MethodPost, "/v1/federation/callback",
		strings.NewReader("state=fed-state-marker-2f4c&code=fed-code-marker-6b7d"))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec = zzServe(mux, req)
	zzAssertStatusIn(t, "federation callback invalid form state", rec, http.StatusBadRequest, http.StatusUnauthorized)
	zzAssertNoMarkers(t, "federation callback invalid form state", rec, markers...)

	// Method handling.
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/v1/federation/login"},
		{http.MethodGet, "/v1/federation/start"},
		{http.MethodDelete, "/v1/federation/callback"},
		{http.MethodPut, "/v1/federation/callback"},
	} {
		rec = zzServe(mux, httptest.NewRequest(tc.method, tc.path, nil))
		zzAssertStatusIn(t, "federation method "+tc.method+" "+tc.path, rec, http.StatusMethodNotAllowed)
		zzAssertNoMarkers(t, "federation method "+tc.method+" "+tc.path, rec, markers...)
	}
}
