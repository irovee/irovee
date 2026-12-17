package api_test

// Mobile-auth HTTP handler proofs: strict body authority-field
// rejection, send/verify session issuance, wrong-code failure, replay
// rejection, lockout, notifier invocation, and inactive/blocked/unknown
// rejection.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

func TestMobileAuthMountHandlers(t *testing.T) {
	ctx, pool, st := flowAPISetup(t)
	flowSeedPhone(t, ctx, pool, flowAccount, flowPhone, "verified")
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	recorder := notifier.NewRecorder()
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountMobileAuth(mux, api.MobileAuthHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: flowSecret},
		Notifier: recorder,
		Now:      func() time.Time { return now },
	})

	// Authority selectors forbidden in body, even with no claims.
	req := httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","tenant_id":"`+flowTenant+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("send with tenant_id = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","account_id":"`+flowAccount+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("send with account_id = %d, want 400", rec.Code)
	}
	// Unknown phone rejected.
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"+15559999999"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unknown phone = %d body=%s, want 401", rec.Code, rec.Body.String())
	}
	// Valid send; raw code only through notifier.
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`"}`))
	rec := flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("send = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	body := flowJSON(t, rec)
	if body["status"] != "sent" {
		t.Fatalf("send body wrong: %#v", body)
	}
	if _, leaked := body["code"]; leaked {
		t.Fatalf("raw otp leaked: %#v", body)
	}
	event := recorder.LastMobileOTP()
	if event.Code == "" || event.Phone != flowPhone || event.TenantID != flowTenant {
		t.Fatalf("notifier event wrong: %+v", event)
	}

	// Verify rejects authority field.
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/verify-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+event.Code+`","tenant_id":"`+flowTenant+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("verify with tenant_id = %d, want 400", rec.Code)
	}
	// Wrong code fails and persists attempt.
	wrong := "000000"
	if event.Code == wrong {
		wrong = "111111"
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/verify-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+wrong+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong code = %d body=%s, want 401", rec.Code, rec.Body.String())
	}
	// Correct code issues session via /v1 prefix too.
	req = httptest.NewRequest(http.MethodPost, "/v1/oauth/mobile/verify-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+event.Code+`"}`))
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	body = flowJSON(t, rec)
	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)
	if access == "" || refresh == "" || body["token_type"] != "Bearer" {
		t.Fatalf("verify body wrong: %#v", body)
	}
	// Replay rejected.
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/verify-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+event.Code+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("replay = %d body=%s, want 401", rec.Code, rec.Body.String())
	}

	// Lockout after attempt budget: send fresh code, guess wrong 5 times.
	recorder.SetFailures(nil, nil, nil)
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`"}`))
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second send = %d body=%s", rec.Code, rec.Body.String())
	}
	// Note: send rate limiter default is 8/15m; second send allowed.
	event2 := recorder.LastMobileOTP()
	wrong2 := "000000"
	if event2.Code == wrong2 {
		wrong2 = "111111"
	}
	for i := 0; i < 5; i++ {
		req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/verify-code",
			bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+wrong2+`"}`))
		rec = flowServe(mux, req)
		if i < 4 && rec.Code != http.StatusUnauthorized {
			t.Fatalf("guess %d = %d body=%s, want 401", i+1, rec.Code, rec.Body.String())
		}
		if i == 4 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("final guess = %d body=%s, want 429", rec.Code, rec.Body.String())
		}
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/verify-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`","code":"`+event2.Code+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("post-lockout correct code = %d body=%s, want 429", rec.Code, rec.Body.String())
	}

	// Inactive account rejected.
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended' WHERE id = $1::uuid`, flowAccount); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("inactive send = %d body=%s, want 403", rec.Code, rec.Body.String())
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'active' WHERE id = $1::uuid`, flowAccount); err != nil {
		t.Fatal(err)
	}
	// Blocked identifier rejected.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.blocked_identifiers
		(id, tenant_id, identifier_type, identifier_hash, reason, source)
		VALUES (gen_random_uuid(), $1::uuid, 'phone', $2, 'abuse', 'risk')`,
		flowTenant, ceremony.HashAccountIdentifier(flowSecret, flowPhone)); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/oauth/mobile/request-code",
		bytes.NewBufferString(`{"phone":"`+flowPhone+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("blocked send = %d body=%s, want 403", rec.Code, rec.Body.String())
	}
}
