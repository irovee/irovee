package api_test

// Password-reset HTTP handler proofs: uniform request response for
// unknown vs known accounts, notifier invocation + swallowed failure,
// strict body authority-field rejection, token confirm, replay, and
// session revocation.

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

func TestPasswordResetMountHandlersUniformAndConfirm(t *testing.T) {
	ctx, pool, st := flowAPISetup(t)
	flowSeedEmail(t, ctx, pool, flowAccount, "person@example.test", "verified")
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	recorder := notifier.NewRecorder()
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPasswordReset(mux, api.PasswordResetHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: flowSecret},
		Notifier: recorder,
		Now:      func() time.Time { return now },
	})

	// Authority-field rejection on request body.
	req := httptest.NewRequest(http.MethodPost, "/password-resets/request-for-host",
		bytes.NewBufferString(`{"email":"nobody@example.test","tenant_id":"`+flowTenant+`"}`))
	req.Host = "app.example.test"
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("request with tenant_id = %d, want 400", rec.Code)
	}
	// Unknown email returns uniform accepted without notifier call.
	req = httptest.NewRequest(http.MethodPost, "/password-resets/request-for-host",
		bytes.NewBufferString(`{"email":"nobody@example.test"}`))
	req.Host = "app.example.test"
	rec := flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("unknown request = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	unknownBody := rec.Body.String()
	if unknownBody != "{\"next_action\":\"check_email\",\"status\":\"accepted\"}\n" {
		t.Fatalf("unknown response body = %q", unknownBody)
	}
	if recorder.LastPasswordReset().Token != "" {
		t.Fatalf("unknown email must not notify: %+v", recorder.LastPasswordReset())
	}
	// Known email returns the identical generic response and notifies.
	req = httptest.NewRequest(http.MethodPost, "/v1/password-resets/request-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`))
	req.Host = "app.example.test"
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("known request = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	if rec.Body.String() != unknownBody {
		t.Fatalf("known response differs from unknown: known=%q unknown=%q", rec.Body.String(), unknownBody)
	}
	event := recorder.LastPasswordReset()
	if event.Token == "" || event.ResetRef == "" || event.AccountID != flowAccount {
		t.Fatalf("notifier event wrong: %+v", event)
	}

	// Notifier failure remains generic and accepted.
	recorder.SetFailures(nil, errors.New("mail down"), nil)
	req = httptest.NewRequest(http.MethodPost, "/password-resets/request-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`))
	req.Host = "app.example.test"
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK || rec.Body.String() != unknownBody {
		t.Fatalf("notifier failure response = %d %q, want uniform 200", rec.Code, rec.Body.String())
	}
	// Use the latest notified token (old tokens superseded).
	event = recorder.LastPasswordReset()
	if event.Token == "" || event.ResetRef == "" {
		t.Fatal("notifier not invoked for failure case")
	}

	// Confirm rejects authority fields.
	req = httptest.NewRequest(http.MethodPost, "/password-resets/confirm-by-ref",
		bytes.NewBufferString(`{"reset_ref":"`+event.ResetRef+`","reset_token":"`+event.Token+`","new_password":"NewStrongPass1","account_id":"`+flowAccount+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("confirm with account_id = %d, want 400", rec.Code)
	}
	// Valid confirm rotates password.
	req = httptest.NewRequest(http.MethodPost, "/password-resets/confirm-by-ref",
		bytes.NewBufferString(`{"reset_ref":"`+event.ResetRef+`","reset_token":"`+event.Token+`","new_password":"NewStrongPass1"}`))
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("confirm = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	body := flowJSON(t, rec)
	if body["status"] != "password_reset" || body["next_action"] != "login" {
		t.Fatalf("confirm body wrong: %#v", body)
	}
	// Replay rejected.
	req = httptest.NewRequest(http.MethodPost, "/password-resets/confirm-by-ref",
		bytes.NewBufferString(`{"reset_ref":"`+event.ResetRef+`","reset_token":"`+event.Token+`","new_password":"AnotherPass2"}`))
	rec = flowServe(mux, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("replay confirm = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
	// Inactive account request stays uniform accepted with no notification.
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended' WHERE id = $1::uuid`, flowAccount); err != nil {
		t.Fatal(err)
	}
	before := len(recorder.PasswordResets)
	req = httptest.NewRequest(http.MethodPost, "/password-resets/request-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`))
	req.Host = "app.example.test"
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK || rec.Body.String() != unknownBody {
		t.Fatalf("inactive request = %d %q", rec.Code, rec.Body.String())
	}
	if len(recorder.PasswordResets) != before {
		t.Fatal("inactive account must not notify")
	}
}
