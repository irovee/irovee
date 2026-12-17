package notifier_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

func TestNoopAndRecorder(t *testing.T) {
	noop := notifier.NewNoop()
	if err := noop.SendEmailVerification(context.Background(), notifier.EmailVerification{}); err != nil {
		t.Fatal(err)
	}
	if err := noop.SendPasswordReset(context.Background(), notifier.PasswordReset{}); err != nil {
		t.Fatal(err)
	}
	if err := noop.SendMobileOTP(context.Background(), notifier.MobileOTP{}); err != nil {
		t.Fatal(err)
	}

	rec := notifier.NewRecorder()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	if err := rec.SendEmailVerification(context.Background(), notifier.EmailVerification{VerificationRef: "ref", Code: "123456", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := rec.SendPasswordReset(context.Background(), notifier.PasswordReset{ResetRef: "ref", Token: "tok", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := rec.SendMobileOTP(context.Background(), notifier.MobileOTP{Phone: "+15550001111", Code: "654321", ExpiresAt: now}); err != nil {
		t.Fatal(err)
	}
	if rec.LastEmailVerification().Code != "123456" || rec.LastPasswordReset().Token != "tok" || rec.LastMobileOTP().Code != "654321" {
		t.Fatalf("recorder captures wrong: %+v %+v %+v", rec.LastEmailVerification(), rec.LastPasswordReset(), rec.LastMobileOTP())
	}
	boom := errors.New("boom")
	rec.SetFailures(boom, boom, boom)
	if err := rec.SendEmailVerification(context.Background(), notifier.EmailVerification{}); !errors.Is(err, boom) {
		t.Fatalf("email failure not returned: %v", err)
	}
	if err := rec.SendPasswordReset(context.Background(), notifier.PasswordReset{}); !errors.Is(err, boom) {
		t.Fatalf("password failure not returned: %v", err)
	}
	if err := rec.SendMobileOTP(context.Background(), notifier.MobileOTP{}); !errors.Is(err, boom) {
		t.Fatalf("mobile failure not returned: %v", err)
	}
}

func TestWebhookConfigFailsClosed(t *testing.T) {
	if _, err := notifier.NewWebhook(notifier.WebhookConfig{}); err == nil {
		t.Fatal("empty webhook config must fail closed")
	}
	if _, err := notifier.NewWebhook(notifier.WebhookConfig{BaseURL: "ftp://x", ServiceToken: "tok"}); err == nil {
		t.Fatal("non-http webhook URL must fail closed")
	}
	if _, err := notifier.NewWebhook(notifier.WebhookConfig{BaseURL: "http://127.0.0.1:1", ServiceToken: ""}); err == nil {
		t.Fatal("missing service token must fail closed")
	}
}

func TestWebhookPayloadsAndStrictStatus(t *testing.T) {
	var got []struct {
		path, app, token string
		body             map[string]any
	}
	failStatus := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		got = append(got, struct {
			path, app, token string
			body             map[string]any
		}{r.URL.Path, r.Header.Get("X-Application-ID"), r.Header.Get("X-Internal-Service-Token"), body})
		if failStatus != 0 {
			w.WriteHeader(failStatus)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	wh, err := notifier.NewWebhook(notifier.WebhookConfig{
		BaseURL: srv.URL, ServiceToken: "svc-token",
		ResetURL: "https://app.example.test/reset-password?ref={reset_ref}&token={token}",
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	if err := wh.SendEmailVerification(context.Background(), notifier.EmailVerification{
		ApplicationID: "app-1", AccountID: "acct-1", VerificationRef: "vref-1",
		Email: "person@example.test", Code: "123456", Purpose: "signup_admin", ExpiresAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wh.SendPasswordReset(context.Background(), notifier.PasswordReset{
		ApplicationID: "app-1", AccountID: "acct-1", ResetRef: "rref-1", Token: "raw-token",
		Email: "person@example.test", ExpiresAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := wh.SendMobileOTP(context.Background(), notifier.MobileOTP{
		TenantID: "tenant-1", ApplicationID: "app-1", ClientID: "client-1",
		Phone: "+15550001111", Code: "654321", ExpiresAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("webhook calls = %d, want 3", len(got))
	}
	for _, call := range got {
		if call.path != "/v1/internal/notifications/send" || call.app != "app-1" || call.token != "svc-token" {
			t.Fatalf("webhook call wrong: %+v", call)
		}
	}
	verifyVars := got[0].body["template_variables"].(map[string]any)
	if verifyVars["verification_code"] != "123456" || verifyVars["verification_ref"] != "vref-1" {
		t.Fatalf("verification payload wrong: %+v", got[0].body)
	}
	resetVars := got[1].body["template_variables"].(map[string]any)
	link, _ := resetVars["reset_link"].(string)
	if !strings.Contains(link, "ref=rref-1") || !strings.Contains(link, "token=raw-token") {
		t.Fatalf("reset link wrong: %q", link)
	}
	mobileVars := got[2].body["template_variables"].(map[string]any)
	if mobileVars["otp_code"] != "654321" || got[2].body["channel"] != "sms" {
		t.Fatalf("mobile payload wrong: %+v", got[2].body)
	}

	failStatus = http.StatusInternalServerError
	if err := wh.SendEmailVerification(context.Background(), notifier.EmailVerification{ApplicationID: "app-1"}); err == nil {
		t.Fatal("non-2xx webhook response must be an explicit error")
	}
}
