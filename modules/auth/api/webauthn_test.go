package api_test

// Wave-3b WebAuthn handler proofs: token-context tenant discipline,
// ceremony binding validation, and discoverable authentication begin
// through the plain http.Handler API.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestWebAuthnHandlersTenantContextAndBegin(t *testing.T) {
	_, st := mfaAPISetup(t)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountWebAuthn(mux, api.WebAuthnHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: mfaAPISecret},
		WebAuthn: ceremony.WebAuthnConfig{
			RPID: "auth.irovee.test", RPDisplayName: "Irovee",
			RPOrigins: []string{"https://auth.irovee.test"},
		},
	})
	binding := strings.Repeat("c", 32)

	// Missing token context fails closed.
	req := httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/begin", nil)
	req.Header.Set("X-WebAuthn-Binding", binding)
	rec := mfaAPIServe(mux, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("register begin without claims = %d, want 401", rec.Code)
	}

	// Weak binding rejected.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/begin", nil))
	req.Header.Set("X-WebAuthn-Binding", "short")
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("weak binding = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}

	// Valid begin registration.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/begin", nil))
	req.Header.Set("X-WebAuthn-Binding", binding)
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("register begin = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"challenge_id"`) || !strings.Contains(rec.Body.String(), `"public_key"`) {
		t.Fatalf("register begin response missing options: %s", rec.Body.String())
	}

	// Body with tenant_id rejected on finish route.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/webauthn/register/finish",
		bytes.NewBufferString(`{"tenant_id":"`+mfaAPITenant+`"}`)))
	req.Header.Set("X-WebAuthn-Binding", binding)
	req.Header.Set("X-WebAuthn-Challenge-ID", "0198f1a4-7c0e-7f1f-8f1f-8f1f8f1f8f1f")
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("finish with tenant_id = %d, want 400 body=%s", rec.Code, rec.Body.String())
	}

	// Discoverable authentication begin requires tenant token context
	// and X-OAuth-Client-ID, then succeeds.
	req = httptest.NewRequest(http.MethodPost, "/v1/webauthn/authenticate/begin", nil)
	req.Header.Set("X-WebAuthn-Binding", binding)
	req.Header.Set("X-OAuth-Client-ID", "customer-web")
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("authenticate begin without claims = %d, want 401", rec.Code)
	}
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/webauthn/authenticate/begin", nil))
	req.Header.Set("X-WebAuthn-Binding", binding)
	req.Header.Set("X-OAuth-Client-ID", "customer-web")
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("authenticate begin = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"challenge_id"`) {
		t.Fatalf("authenticate begin response missing challenge: %s", rec.Body.String())
	}
}
