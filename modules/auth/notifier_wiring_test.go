package auth_test

import (
	"strings"
	"testing"
	"time"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

var notifierConfigEnvKeys = []string{
	"IROVEE_AUTH_SMTP_HOST",
	"IROVEE_AUTH_SMTP_PORT",
	"IROVEE_AUTH_SMTP_FROM",
	"IROVEE_AUTH_SMTP_USERNAME",
	"IROVEE_AUTH_SMTP_PASSWORD",
	"IROVEE_AUTH_SMTP_TLS_MODE",
	"IROVEE_AUTH_SMTP_TLS_SERVER_NAME",
	"IROVEE_AUTH_SMTP_TIMEOUT",
	"IROVEE_AUTH_PASSWORD_RESET_URL",
	"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL",
	"IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN",
	"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL",
	"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN",
	"AUTH_NOTIFICATION_BASE_URL",
	"AUTH_NOTIFICATION_SERVICE_TOKEN",
	"AUTH_PASSWORD_RESET_URL",
}

func clearNotifierConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range notifierConfigEnvKeys {
		t.Setenv(key, "")
	}
}

func setNotifierEnv(t *testing.T, values map[string]string) {
	t.Helper()
	for key, value := range values {
		t.Setenv(key, value)
	}
}

func completeNotifierFile() map[string]string {
	return map[string]string{
		"auth_smtp_host":                     "smtp.file.example.test",
		"auth_smtp_port":                     "2525",
		"auth_smtp_from":                     "File Auth <auth@file.example.test>",
		"auth_smtp_username":                 "file-smtp-user",
		"auth_smtp_password":                 "file-smtp-secret-value",
		"auth_smtp_tls_mode":                 "starttls",
		"auth_smtp_tls_server_name":          "smtp.file.example.test",
		"auth_smtp_timeout":                  "5s",
		"auth_password_reset_url":            "https://app.file.example.test/reset-password",
		"auth_notifier_webhook_base_url":     "https://notify.file.example.test",
		"auth_notifier_webhook_token":        "file-webhook-secret-value",
		"auth_notifier_sms_webhook_base_url": "https://sms.file.example.test",
		"auth_notifier_sms_webhook_token":    "file-sms-secret-value",
	}
}

func completeNotifierEnv() map[string]string {
	return map[string]string{
		"IROVEE_AUTH_SMTP_HOST":                     "smtp.env.example.test",
		"IROVEE_AUTH_SMTP_PORT":                     "587",
		"IROVEE_AUTH_SMTP_FROM":                     "Env Auth <auth@env.example.test>",
		"IROVEE_AUTH_SMTP_USERNAME":                 "env-smtp-user",
		"IROVEE_AUTH_SMTP_PASSWORD":                 "env-smtp-secret-value",
		"IROVEE_AUTH_SMTP_TLS_MODE":                 "starttls",
		"IROVEE_AUTH_SMTP_TLS_SERVER_NAME":          "smtp.env.example.test",
		"IROVEE_AUTH_SMTP_TIMEOUT":                  "3s",
		"IROVEE_AUTH_PASSWORD_RESET_URL":            "https://app.env.example.test/reset-password",
		"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL":     "https://notify.env.example.test",
		"IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN":        "env-webhook-secret-value",
		"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL": "https://sms.env.example.test",
		"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN":    "env-sms-secret-value",
	}
}

func TestRuntimeAuthConfigNotifierUnconfiguredAndCompleteGateway(t *testing.T) {
	clearNotifierConfigEnv(t)

	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty config must load: %v", err)
	}
	if cfg.Notifier.Enabled {
		t.Fatalf("absent notifier config must stay disabled: %+v", cfg.Notifier)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build empty wave5 options: %v", err)
	}
	if opts.EmailVerificationNotifier != nil || opts.PasswordResetNotifier != nil || opts.MobileOTPNotifier != nil {
		t.Fatalf("unconfigured notifier options must stay nil: %+v", opts)
	}

	setNotifierEnv(t, completeNotifierEnv())
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("complete canonical notifier env must load: %v", err)
	}
	if !cfg.Notifier.Enabled || cfg.Notifier.SMTPHost != "smtp.env.example.test" ||
		cfg.Notifier.SMTPPort != 587 || cfg.Notifier.SMTPFrom != "Env Auth <auth@env.example.test>" ||
		cfg.Notifier.SMTPUsername != "env-smtp-user" || cfg.Notifier.SMTPPassword != "env-smtp-secret-value" ||
		cfg.Notifier.SMTPTLSMode != "starttls" || cfg.Notifier.SMTPTLSServerName != "smtp.env.example.test" ||
		cfg.Notifier.SMTPTimeout != 3*time.Second ||
		cfg.Notifier.PasswordResetURL != "https://app.env.example.test/reset-password" ||
		cfg.Notifier.WebhookBaseURL != "https://notify.env.example.test" ||
		cfg.Notifier.WebhookToken != "env-webhook-secret-value" ||
		cfg.Notifier.SMSWebhookBaseURL != "https://sms.env.example.test" ||
		cfg.Notifier.SMSWebhookToken != "env-sms-secret-value" {
		t.Fatalf("notifier config mismatch: %+v", cfg.Notifier)
	}
	opts, err = authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build configured wave5 options: %v", err)
	}
	gateway, ok := opts.EmailVerificationNotifier.(*notifier.Gateway)
	if !ok || gateway == nil {
		t.Fatalf("email verification notifier = %T, want configured *notifier.Gateway", opts.EmailVerificationNotifier)
	}
	passwordGateway, ok := opts.PasswordResetNotifier.(*notifier.Gateway)
	if !ok || passwordGateway != gateway {
		t.Fatalf("password reset notifier = %T, want shared gateway", opts.PasswordResetNotifier)
	}
	mobileGateway, ok := opts.MobileOTPNotifier.(*notifier.Gateway)
	if !ok || mobileGateway != gateway {
		t.Fatalf("mobile OTP notifier = %T, want shared gateway", opts.MobileOTPNotifier)
	}
}

func TestRuntimeAuthConfigNotifierEnvOverFileAndAliases(t *testing.T) {
	clearNotifierConfigEnv(t)

	file := completeNotifierFile()
	cfg, err := authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("complete file notifier config must load: %v", err)
	}
	if !cfg.Notifier.Enabled || cfg.Notifier.SMTPHost != "smtp.file.example.test" ||
		cfg.Notifier.SMTPPort != 2525 || cfg.Notifier.SMTPTimeout.String() != "5s" ||
		cfg.Notifier.WebhookBaseURL != "https://notify.file.example.test" ||
		cfg.Notifier.WebhookToken != "file-webhook-secret-value" ||
		cfg.Notifier.SMSWebhookBaseURL != "https://sms.file.example.test" ||
		cfg.Notifier.SMSWebhookToken != "file-sms-secret-value" ||
		cfg.Notifier.PasswordResetURL != "https://app.file.example.test/reset-password" {
		t.Fatalf("file notifier config mismatch: %+v", cfg.Notifier)
	}
	if _, err := authmod.BuildWave5MountOptions(cfg); err != nil {
		t.Fatalf("build file notifier options: %v", err)
	}

	// Environment wins over file per key; alias env wins over file, canonical
	// env wins over alias env, and a malformed file value is bypassed by env.
	file["auth_smtp_port"] = "not-a-port"
	file["auth_password_reset_url"] = "ftp://bad-file-reset"
	setNotifierEnv(t, map[string]string{
		"IROVEE_AUTH_SMTP_HOST":                 "smtp.env-wins.example.test",
		"IROVEE_AUTH_SMTP_PORT":                 "587",
		"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL": "https://notify.env-wins.example.test",
		"AUTH_PASSWORD_RESET_URL":               "https://app.alias.example.test/reset-password",
	})
	cfg, err = authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("env-over-file notifier config must load: %v", err)
	}
	if cfg.Notifier.SMTPHost != "smtp.env-wins.example.test" || cfg.Notifier.SMTPPort != 587 ||
		cfg.Notifier.WebhookBaseURL != "https://notify.env-wins.example.test" ||
		cfg.Notifier.WebhookToken != "file-webhook-secret-value" ||
		cfg.Notifier.PasswordResetURL != "https://app.alias.example.test/reset-password" {
		t.Fatalf("env-over-file notifier mismatch: %+v", cfg.Notifier)
	}
	setNotifierEnv(t, map[string]string{
		"IROVEE_AUTH_PASSWORD_RESET_URL": "https://app.canonical.example.test/reset-password",
	})
	cfg, err = authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("canonical env reset URL must load: %v", err)
	}
	if cfg.Notifier.PasswordResetURL != "https://app.canonical.example.test/reset-password" {
		t.Fatalf("canonical env reset URL must beat alias env: %+v", cfg.Notifier)
	}

	// Documented legacy env aliases map to webhook base/token and reset URL.
	clearNotifierConfigEnv(t)
	setNotifierEnv(t, map[string]string{
		"IROVEE_AUTH_SMTP_HOST":           "smtp.legacy.example.test",
		"IROVEE_AUTH_SMTP_FROM":           "auth@legacy.example.test",
		"AUTH_NOTIFICATION_BASE_URL":      "https://notify.legacy.example.test",
		"AUTH_NOTIFICATION_SERVICE_TOKEN": "legacy-webhook-secret-value",
		"AUTH_PASSWORD_RESET_URL":         "https://app.legacy.example.test/reset-password",
	})
	cfg, err = authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("legacy alias notifier env must load: %v", err)
	}
	if cfg.Notifier.WebhookBaseURL != "https://notify.legacy.example.test" ||
		cfg.Notifier.WebhookToken != "legacy-webhook-secret-value" ||
		cfg.Notifier.PasswordResetURL != "https://app.legacy.example.test/reset-password" {
		t.Fatalf("legacy alias notifier mismatch: %+v", cfg.Notifier)
	}

	// Legacy file aliases are accepted too.
	clearNotifierConfigEnv(t)
	legacyFile := map[string]string{
		"auth_smtp_host":             "smtp.file-legacy.example.test",
		"auth_smtp_from":             "auth@file-legacy.example.test",
		"notification_base_url":      "https://notify.file-legacy.example.test",
		"notification_service_token": "file-legacy-webhook-secret-value",
		"password_reset_url":         "https://app.file-legacy.example.test/reset-password",
	}
	cfg, err = authmod.RuntimeAuthConfigFrom(legacyFile)
	if err != nil {
		t.Fatalf("legacy file alias notifier config must load: %v", err)
	}
	if cfg.Notifier.WebhookBaseURL != "https://notify.file-legacy.example.test" ||
		cfg.Notifier.WebhookToken != "file-legacy-webhook-secret-value" ||
		cfg.Notifier.PasswordResetURL != "https://app.file-legacy.example.test/reset-password" {
		t.Fatalf("legacy file alias notifier mismatch: %+v", cfg.Notifier)
	}
}

func TestRuntimeAuthConfigNotifierPartialAndMalformedFailClosed(t *testing.T) {
	clearNotifierConfigEnv(t)
	base := completeNotifierFile()
	secrets := []string{
		"file-webhook-secret-value",
		"file-smtp-secret-value",
		"file-sms-secret-value",
	}
	with := func(overrides map[string]string) map[string]string {
		out := make(map[string]string, len(base)+len(overrides))
		for key, value := range base {
			out[key] = value
		}
		for key, value := range overrides {
			if value == "" {
				delete(out, key)
			} else {
				out[key] = value
			}
		}
		return out
	}
	cases := []struct {
		name       string
		file       map[string]string
		wantSubstr string
	}{
		{"reset url only", map[string]string{"auth_password_reset_url": "https://app.example.test/reset"}, "SMTP host is required"},
		{"smtp host only", map[string]string{"auth_smtp_host": "smtp.example.test"}, "SMTP from"},
		{"webhook base only", map[string]string{"auth_notifier_webhook_base_url": "https://notify.example.test"}, "SMTP host"},
		{"missing webhook base", with(map[string]string{"auth_notifier_webhook_base_url": ""}), "IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL"},
		{"missing webhook token", with(map[string]string{"auth_notifier_webhook_token": ""}), "IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN"},
		{"missing smtp host", with(map[string]string{"auth_smtp_host": ""}), "IROVEE_AUTH_SMTP_HOST"},
		{"missing smtp from", with(map[string]string{"auth_smtp_from": ""}), "IROVEE_AUTH_SMTP_FROM"},
		{"invalid port", with(map[string]string{"auth_smtp_port": "not-a-port"}), "IROVEE_AUTH_SMTP_PORT"},
		{"zero port", with(map[string]string{"auth_smtp_port": "0"}), "IROVEE_AUTH_SMTP_PORT"},
		{"out of range port", with(map[string]string{"auth_smtp_port": "70000"}), "IROVEE_AUTH_SMTP_PORT"},
		{"invalid timeout", with(map[string]string{"auth_smtp_timeout": "soon"}), "IROVEE_AUTH_SMTP_TIMEOUT"},
		{"non-positive timeout", with(map[string]string{"auth_smtp_timeout": "-1s"}), "IROVEE_AUTH_SMTP_TIMEOUT"},
		{"username without password", with(map[string]string{"auth_smtp_password": ""}), "IROVEE_AUTH_SMTP_USERNAME"},
		{"invalid tls mode", with(map[string]string{"auth_smtp_tls_mode": "ssl3"}), "IROVEE_AUTH_SMTP_TLS_MODE"},
		{"invalid webhook base url", with(map[string]string{"auth_notifier_webhook_base_url": "ftp://notify.example.test"}), "webhook base URL"},
		{"invalid reset url", with(map[string]string{"auth_password_reset_url": "ftp://app.example.test/reset"}), "reset URL"},
		{"partial sms base", with(map[string]string{"auth_notifier_sms_webhook_token": ""}), "IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN"},
		{"partial sms token", with(map[string]string{"auth_notifier_sms_webhook_base_url": ""}), "IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL"},
		{"legacy base without token", map[string]string{
			"auth_smtp_host":        "smtp.example.test",
			"auth_smtp_from":        "auth@example.test",
			"notification_base_url": "https://notify.legacy.example.test",
		}, "IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authmod.RuntimeAuthConfigFrom(tc.file)
			if err == nil {
				t.Fatalf("notifier config %+v must fail load", tc.file)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			for _, secret := range secrets {
				if strings.Contains(err.Error(), secret) {
					t.Fatalf("error %q leaked secret %q", err.Error(), secret)
				}
			}
		})
	}

	// Manually constructed RuntimeAuthConfig with a partial notifier group also
	// fails BuildWave5MountOptions closed (and never leaks configured secrets).
	for _, cfg := range []authmod.RuntimeAuthConfig{
		{Notifier: authmod.RuntimeNotifierConfig{Enabled: true, SMTPHost: "smtp.example.test"}},
		{Notifier: authmod.RuntimeNotifierConfig{SMTPHost: "smtp.example.test", WebhookToken: "manual-webhook-secret"}},
	} {
		_, err := authmod.BuildWave5MountOptions(cfg)
		if err == nil {
			t.Fatalf("partial manual notifier config must fail build: %+v", cfg.Notifier)
		}
		if strings.Contains(err.Error(), "manual-webhook-secret") {
			t.Fatalf("manual build error leaked secret: %v", err)
		}
	}

	if _, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{
		Notifier: authmod.RuntimeNotifierConfig{Enabled: true},
	}); err == nil {
		t.Fatal("enabled empty notifier config must fail build")
	}
}
