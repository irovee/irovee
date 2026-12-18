package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func serveConfigCheckLookup(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		value, ok := values[key]
		return value, ok
	}
}

func serveConfigCheckValidEnv() map[string]string {
	return map[string]string{
		"APP_ENV":                                "production",
		"IROVEE_PG_DSN":                          "postgres://user:supersecretpass@127.0.0.1:5432/irovee?sslmode=disable",
		"IROVEE_AUTH_PEPPER":                     "pepper-secret-value-0123456789",
		"IROVEE_AUTH_TOKEN_SECRET":               "token-secret-value-0123456789",
		"IROVEE_AUTH_ISSUER":                     "https://auth.example.test/",
		"IROVEE_WEBAUTHN_RP_ID":                  "auth.example.test",
		"IROVEE_WEBAUTHN_RP_NAME":                "Irovee Test",
		"IROVEE_WEBAUTHN_ORIGINS":                "https://auth.example.test",
		"IROVEE_AUTH_CORS_ORIGINS":               "https://auth.example.test",
		"IROVEE_BRANDING_ASSETS_MODE":            "s3",
		"IROVEE_BRANDING_S3_ENDPOINT":            "https://s3.example.test",
		"IROVEE_BRANDING_S3_BUCKET":              "branding",
		"IROVEE_BRANDING_S3_ACCESS_KEY_ID":       "s3-access-id-secret",
		"IROVEE_BRANDING_S3_SECRET_ACCESS_KEY":   "s3-secret-access-secret",
		"IROVEE_BRANDING_DNS_TIMEOUT":            "5s",
		"IROVEE_BRANDING_PUBLISHER_ENDPOINT":     "https://site.internal.example/v1/branding",
		"IROVEE_BRANDING_PUBLISHER_TOKEN":        "publisher-token-secret",
		"IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL": "https://site.internal.example",
		"IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN":    "registry-token-secret",
		"IROVEE_PARTNER_SIGNUP_BASE_URL":         "https://billing.internal.example",
		"IROVEE_PARTNER_SIGNUP_TOKEN":            "signup-token-secret",
		"IROVEE_PARTNER_BILLING_BASE_URL":        "https://billing.internal.example",
		"IROVEE_PARTNER_BILLING_TOKEN":           "billing-token-secret",
		"IROVEE_PARTNER_SITE_BASE_URL":           "https://site.internal.example",
		"IROVEE_PARTNER_SITE_TOKEN":              "site-token-secret",
		"IROVEE_AUTH_SMTP_HOST":                  "smtp.example.test",
		"IROVEE_AUTH_SMTP_FROM":                  "no-reply@auth.example.test",
		"AUTH_NOTIFICATION_BASE_URL":             "http://notification.internal.example:8082",
		"AUTH_NOTIFICATION_SERVICE_TOKEN":        "notifier-service-token-secret",
		"AUTH_PASSWORD_RESET_URL":                "https://auth.example.test/reset-password",
	}
}

func TestServeValidateConfigProductionValidSummaryAndRedaction(t *testing.T) {
	env := serveConfigCheckValidEnv()
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
	if len(report.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %+v", report.Warnings)
	}
	s := report.Summary
	if !s.DBConfigured || s.ListenAddr != ":8080" {
		t.Fatalf("db/addr summary = %+v", s)
	}
	if !s.Auth.TokenSecretConfigured || !s.Auth.PepperConfigured || !s.Auth.OAuthEnabled ||
		!s.Auth.MFAEnabled || !s.Auth.WebAuthnEnabled || !s.Auth.HostedLoginEnabled {
		t.Fatalf("auth summary = %+v", s.Auth)
	}
	if s.Auth.Issuer != "https://auth.example.test" || s.Auth.WebAuthnOrigins != 1 || s.Auth.CORSOrigins != 1 {
		t.Fatalf("auth origin summary = %+v", s.Auth)
	}
	if s.Branding.AssetsMode != "s3" || !s.Branding.DNSConfigured || !s.Branding.PublisherConfigured || !s.Branding.TenantDomainRegistryConfigured {
		t.Fatalf("branding summary = %+v", s.Branding)
	}
	if s.Partner.SignupMode != "http" || !s.Partner.SignupConfigured || !s.Partner.BillingConfigured || !s.Partner.SiteConfigured {
		t.Fatalf("partner summary = %+v", s.Partner)
	}
	if !s.Notifier.WebhookConfigured || !s.Notifier.BaseURLConfigured || !s.Notifier.ServiceTokenConfigured || !s.Notifier.ResetURLConfigured {
		t.Fatalf("notifier summary = %+v", s.Notifier)
	}

	var out bytes.Buffer
	writeConfigReport(&out, report)
	text := out.String()
	for _, needle := range []string{
		"token-secret-value", "pepper-secret-value", "supersecretpass",
		"s3-access-id-secret", "s3-secret-access-secret", "publisher-token-secret",
		"registry-token-secret", "signup-token-secret", "billing-token-secret", "site-token-secret",
		"notifier-service-token-secret",
	} {
		if strings.Contains(text, needle) {
			t.Fatalf("report leaked secret %q:\n%s", needle, text)
		}
	}
	if !strings.Contains(text, "oauth_enabled: true") || !strings.Contains(text, "webauthn_enabled: true") {
		t.Fatalf("missing feature summary:\n%s", text)
	}
}

func TestServeValidateConfigProductionMissingSecretsFails(t *testing.T) {
	env := serveConfigCheckValidEnv()
	delete(env, "IROVEE_AUTH_TOKEN_SECRET")
	delete(env, "IROVEE_AUTH_PEPPER")
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if !report.hasErrors() {
		t.Fatal("missing production secrets must fail config check")
	}
	codes := map[string]bool{}
	for _, issue := range report.Errors {
		codes[issue.Code] = true
	}
	if !codes["auth_token_secret_missing"] || !codes["auth_pepper_missing"] {
		t.Fatalf("expected secret errors, got %+v", report.Errors)
	}
}

func TestServeValidateConfigDevelopmentMissingSecretsWarnsOnly(t *testing.T) {
	env := serveConfigCheckValidEnv()
	env["APP_ENV"] = "development"
	delete(env, "IROVEE_AUTH_TOKEN_SECRET")
	delete(env, "IROVEE_AUTH_PEPPER")
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() {
		t.Fatalf("development missing secrets should warn, got errors: %+v", report.Errors)
	}
	codes := map[string]bool{}
	for _, issue := range report.Warnings {
		codes[issue.Code] = true
	}
	if !codes["auth_token_secret_missing"] || !codes["auth_pepper_missing"] {
		t.Fatalf("expected secret warnings, got %+v", report.Warnings)
	}
}

func TestServeValidateConfigPartialsAndMalformedFail(t *testing.T) {
	base := serveConfigCheckValidEnv()
	cases := map[string]map[string]string{
		"assets mode missing": {
			"IROVEE_BRANDING_ASSETS_MODE": "",
			"IROVEE_BRANDING_S3_BUCKET":   "bucket-only-secret",
		},
		"publisher endpoint missing": {
			"IROVEE_BRANDING_PUBLISHER_ENDPOINT": "",
			"IROVEE_BRANDING_PUBLISHER_TIMEOUT":  "5s",
		},
		"partner site base missing": {
			"IROVEE_PARTNER_SITE_BASE_URL": "",
			"IROVEE_PARTNER_SITE_TOKEN":    "site-token-secret",
		},
		"malformed auth duration": {
			"IROVEE_CSRF_TTL": "not-a-duration",
		},
		"partial webauthn": {
			"IROVEE_WEBAUTHN_RP_ID": "",
		},
		"notifier partial": {
			"AUTH_NOTIFICATION_BASE_URL": "",
		},
		"provisioning partial": {
			"AUTH_PROVISIONING_MASTERDATA_URL": "http://127.0.0.1:1",
		},
		"partner worker partial": {
			"AUTH_PARTNER_WORKER_BILLING_BASE_URL": "http://127.0.0.1:10",
		},
	}
	for name, override := range cases {
		env := make(map[string]string, len(base)+len(override))
		for k, v := range base {
			env[k] = v
		}
		for k, v := range override {
			if v == "" {
				delete(env, k)
			} else {
				env[k] = v
			}
		}
		report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
		if !report.hasErrors() {
			t.Fatalf("%s: expected config error", name)
		}
	}
}

func TestServeValidateConfigWorkersConfiguredWarnNotManaged(t *testing.T) {
	env := serveConfigCheckValidEnv()
	for k, v := range map[string]string{
		"AUTH_PROVISIONING_MASTERDATA_URL":           "http://127.0.0.1:1",
		"AUTH_PROVISIONING_TRANSLATION_URL":          "http://127.0.0.1:2",
		"AUTH_PROVISIONING_WORKFLOW_URL":             "http://127.0.0.1:3",
		"AUTH_PROVISIONING_DOCUMENT_URL":             "http://127.0.0.1:4",
		"AUTH_PROVISIONING_NOTIFICATION_URL":         "http://127.0.0.1:5",
		"AUTH_PROVISIONING_AUDIT_URL":                "http://127.0.0.1:6",
		"AUTH_PROVISIONING_AI_URL":                   "http://127.0.0.1:7",
		"AUTH_PROVISIONING_SERVICE_JWT":              "provisioning-jwt-secret",
		"AUTH_PARTNER_WORKER_BILLING_BASE_URL":       "http://127.0.0.1:10",
		"AUTH_PARTNER_WORKER_BILLING_TOKEN":          "partner-billing-secret",
		"AUTH_PARTNER_WORKER_SITE_BASE_URL":          "http://127.0.0.1:11",
		"AUTH_PARTNER_WORKER_SITE_TOKEN":             "partner-site-secret",
		"AUTH_PARTNER_WORKER_CONTROL_PLANE_BASE_URL": "http://127.0.0.1:12",
		"AUTH_PARTNER_WORKER_CONTROL_PLANE_TOKEN":    "partner-control-secret",
	} {
		env[k] = v
	}
	report := validateConfig(map[string]string{}, serveConfigCheckLookup(env))
	if report.hasErrors() {
		t.Fatalf("unexpected errors: %+v", report.Errors)
	}
	if !report.Summary.Workers.ProvisioningEnabled || !report.Summary.Workers.PartnerEnabled {
		t.Fatalf("worker summary = %+v", report.Summary.Workers)
	}
	found := false
	for _, issue := range report.Warnings {
		if issue.Code == "workers_not_managed_by_serve" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected workers_not_managed_by_serve warning, got %+v", report.Warnings)
	}
}

func TestServeRunConfigCheckExitCodesAndFileLoading(t *testing.T) {
	badConf := filepath.Join(t.TempDir(), "irovee.conf")
	if err := os.WriteFile(badConf, []byte("[options]\nnot a key value line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	code := runConfigCheck([]string{"-check-config"}, serveConfigCheckLookup(map[string]string{"IROVEE_CONF": badConf}), &out)
	if code != 1 || !strings.Contains(out.String(), "config_file_invalid") {
		t.Fatalf("malformed conf exit=%d out=%s", code, out.String())
	}

	conf := filepath.Join(t.TempDir(), "irovee.conf")
	body := strings.Join([]string{
		"[options]",
		"db_dsn = postgres://user:supersecretpass@127.0.0.1:5432/irovee?sslmode=disable",
		"http_port = 8090",
		"auth_pepper = file-pepper-secret",
		"auth_token_secret = file-token-secret",
		"auth_issuer = https://auth.example.test",
		"webauthn_rp_id = auth.example.test",
		"webauthn_origins = https://auth.example.test",
		"auth_cors_origins = https://auth.example.test",
		"admin_email = admin@example.test",
		"admin_password = admin-password-secret",
		"",
	}, "\n")
	if err := os.WriteFile(conf, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		"APP_ENV":                         "production",
		"IROVEE_CONF":                     conf,
		"IROVEE_AUTH_SMTP_HOST":           "smtp.example.test",
		"IROVEE_AUTH_SMTP_FROM":           "no-reply@auth.example.test",
		"AUTH_NOTIFICATION_BASE_URL":      "http://notification.internal.example:8082",
		"AUTH_NOTIFICATION_SERVICE_TOKEN": "notifier-service-token-secret",
		"AUTH_PASSWORD_RESET_URL":         "https://auth.example.test/reset-password",
	}
	out.Reset()
	code = runConfigCheck([]string{"-check-config"}, serveConfigCheckLookup(env), &out)
	if code != 0 {
		t.Fatalf("valid conf exit=%d out=%s", code, out.String())
	}
	text := out.String()
	for _, needle := range []string{"file-pepper-secret", "file-token-secret", "supersecretpass", "notifier-service-token-secret"} {
		if strings.Contains(text, needle) {
			t.Fatalf("report leaked secret %q:\n%s", needle, text)
		}
	}
	if !strings.Contains(text, "oauth_enabled: true") || !strings.Contains(text, "hosted_login_enabled: true") {
		t.Fatalf("missing feature summary:\n%s", text)
	}
}

func TestServeConfigCheckRequested(t *testing.T) {
	if !configCheckRequested([]string{"-check-config"}, serveConfigCheckLookup(nil)) {
		t.Fatal("-check-config flag must enable check")
	}
	if !configCheckRequested(nil, serveConfigCheckLookup(map[string]string{checkConfigEnv: "1"})) {
		t.Fatal("IROVEE_CHECK_CONFIG=1 must enable check")
	}
	if configCheckRequested(nil, serveConfigCheckLookup(map[string]string{checkConfigEnv: "0"})) {
		t.Fatal("IROVEE_CHECK_CONFIG=0 must not enable check")
	}
}
