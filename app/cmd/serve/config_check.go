package main

import (
	"fmt"
	"io"
	"net/mail"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	iconfig "github.com/irovee/irovee/app/config"
	mod_auth "github.com/irovee/irovee/modules/auth"
)

// check-config validates deployment configuration without opening a database
// connection or listening on a socket. It is triggered by the -check-config
// flag or IROVEE_CHECK_CONFIG=1. Exit codes: 0 = no errors (warnings allowed),
// 1 = configuration error(s).
const (
	checkConfigFlag    = "-check-config"
	checkConfigEnv     = "IROVEE_CHECK_CONFIG"
	checkConfigModeEnv = "IROVEE_CHECK_CONFIG_MODE"
)

type configIssue struct {
	Code    string
	Message string
}

type configReport struct {
	Mode         string
	Errors       []configIssue
	Warnings     []configIssue
	Summary      configSummary
	authIssueSet bool
}

type configSummary struct {
	Mode                     string
	DBConfigured             bool
	ListenAddr               string
	BootstrapAdminConfigured bool
	Auth                     authSummary
	Branding                 brandingSummary
	Partner                  partnerSummary
	Workers                  workerSummary
	Notifier                 notifierSummary
	RateLimit                rateLimitSummary
	StatusMetrics            statusMetricsSummary
}

type rateLimitSummary struct {
	Enabled                bool
	MaxEntries             int
	EntryTTL               string
	TrustedProxies         int
	TrustedClientIPHeaders int
}

type authSummary struct {
	IssuerConfigured       bool
	Issuer                 string
	TokenSecretConfigured  bool
	PepperConfigured       bool
	OAuthEnabled           bool
	MFAEnabled             bool
	WebAuthnEnabled        bool
	HostedLoginEnabled     bool
	WebAuthnRPIDConfigured bool
	WebAuthnOrigins        int
	CORSOrigins            int
}

type brandingSummary struct {
	AssetsMode                     string
	DNSConfigured                  bool
	PublisherConfigured            bool
	TenantDomainRegistryConfigured bool
}

type partnerSummary struct {
	SignupMode        string
	SignupConfigured  bool
	BillingConfigured bool
	SiteConfigured    bool
}

type workerSummary struct {
	ProvisioningEnabled bool
	PartnerEnabled      bool
}

type notifierSummary struct {
	WebhookConfigured      bool
	SMTPConfigured         bool
	BaseURLConfigured      bool
	ServiceTokenConfigured bool
	ResetURLConfigured     bool
}

func configCheckRequested(args []string, lookup func(string) (string, bool)) bool {
	for _, arg := range args {
		if arg == checkConfigFlag || arg == "--check-config" || arg == checkConfigFlag+"=true" || arg == "--check-config=true" {
			return true
		}
	}
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if raw, ok := lookup(checkConfigEnv); ok {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "1", "true", "yes", "on":
			return true
		}
	}
	return false
}

func runConfigCheckProcess(args []string, out io.Writer) int {
	return runConfigCheckWith(args, os.LookupEnv, out, true)
}

func runConfigCheck(args []string, lookup func(string) (string, bool), out io.Writer) int {
	return runConfigCheckWith(args, lookup, out, false)
}

func runConfigCheckWith(args []string, lookup func(string) (string, bool), out io.Writer, processEnv bool) int {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if out == nil {
		out = io.Discard
	}
	path := "./irovee.conf"
	if raw, ok := lookup("IROVEE_CONF"); ok && strings.TrimSpace(raw) != "" {
		path = strings.TrimSpace(raw)
	}
	file, fileErr := iconfig.Load(path)
	report := newConfigReport(lookup)
	if fileErr != nil {
		report.addError("config_file_invalid", fileErr.Error())
		writeConfigReport(out, report)
		return 1
	}
	var loaderErr error
	if processEnv {
		_, loaderErr = mod_auth.LoadRuntimeAuthConfig()
	}
	report = validateConfigInternal(file, lookup, loaderErr)
	writeConfigReport(out, report)
	if report.hasErrors() {
		return 1
	}
	return 0
}

func validateConfig(file map[string]string, lookup func(string) (string, bool)) configReport {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	return validateConfigInternal(file, lookup, nil)
}

func validateConfigInternal(file map[string]string, lookup func(string) (string, bool), loaderErr error) configReport {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	report := newConfigReport(lookup)

	if dsn, addr, err := resolveServerCheck(file, lookup); err != nil {
		report.addError("db_config_invalid", err.Error())
	} else {
		report.Summary.DBConfigured = dsn != ""
		report.Summary.ListenAddr = addr
		if err := validateListenAddr(addr); err != nil {
			report.addError("listen_addr_invalid", err.Error())
		}
	}

	authCfg, authErrs := resolveAuthCheckConfig(file, lookup)
	if loaderErr != nil {
		authErrs = []string{loaderErr.Error()}
	}
	if len(authErrs) > 0 {
		report.authIssueSet = true
		for _, msg := range authErrs {
			report.addError("auth_config_invalid", msg)
		}
	}
	applyAuthSummary(&report, authCfg)

	if !report.Summary.Auth.TokenSecretConfigured {
		report.issueInProduction("auth_token_secret_missing",
			"IROVEE_AUTH_TOKEN_SECRET / auth_token_secret is not set; session, OAuth, MFA, WebAuthn, partner and API-key token digests fail closed")
	}
	if !report.Summary.Auth.PepperConfigured {
		report.issueInProduction("auth_pepper_missing",
			"IROVEE_AUTH_PEPPER / auth_pepper is not set; password hashing and verification fail closed")
	}
	if report.Mode == "production" && report.Summary.Auth.Issuer == "" {
		report.addWarning("auth_issuer_missing",
			"IROVEE_AUTH_ISSUER / auth_issuer is not set; device verification URIs and invite base URLs are incomplete")
	}
	validateWebAuthnAndCORS(&report, authCfg)

	// Public auth HTTP rate limiting (env-over-file, fail closed on malformed
	// bounds, short entry TTL, or invalid trusted proxy/header settings).
	if rateCfg, rateErr := mod_auth.PublicAuthRateLimitConfigFromLookup(file, lookup); rateErr != nil {
		report.addError("auth_rate_limit_config_invalid", rateErr.Error())
	} else {
		report.Summary.RateLimit = rateLimitSummary{
			Enabled:                rateCfg.Enabled,
			MaxEntries:             rateCfg.MaxEntries,
			EntryTTL:               rateCfg.EntryTTL.String(),
			TrustedProxies:         len(rateCfg.TrustedProxyCIDRs),
			TrustedClientIPHeaders: len(rateCfg.TrustedClientIPHeaders),
		}
	}

	// Opt-in status metrics endpoint (env-over-file, fail closed when enabled
	// without a token or when keys are malformed). Never reports the token.
	if statusCfg, statusErr := resolveStatusMetricsConfig(file, lookup); statusErr != nil {
		report.addError("status_metrics_config_invalid", statusErr.Error())
	} else {
		report.Summary.StatusMetrics = statusMetricsSummary{
			Enabled:         statusCfg.Enabled,
			TokenConfigured: statusCfg.Token != "",
		}
	}

	bootstrapEmail := checkSetting(file, lookup, "IROVEE_BOOTSTRAP_ADMIN_EMAIL", "admin_email")
	bootstrapPassword := checkSetting(file, lookup, "IROVEE_BOOTSTRAP_ADMIN_PASSWORD", "admin_password")
	bootstrapPepper := checkSetting(file, lookup, "IROVEE_BOOTSTRAP_PEPPER", "auth_pepper")
	bootstrapAny := bootstrapEmail != "" || bootstrapPassword != "" || bootstrapPepper != ""
	report.Summary.BootstrapAdminConfigured = bootstrapAny
	if bootstrapAny && (bootstrapEmail == "" || bootstrapPassword == "" || bootstrapPepper == "") {
		report.addError("bootstrap_admin_partial",
			"IROVEE_BOOTSTRAP_ADMIN_EMAIL, IROVEE_BOOTSTRAP_ADMIN_PASSWORD, and IROVEE_BOOTSTRAP_PEPPER must be set together")
	} else if bootstrapAny && report.Mode == "production" {
		report.addWarning("bootstrap_admin_enabled",
			"genesis admin bootstrap credentials are configured; remove them from production config after initial bootstrap")
	}

	validateNotifierConfig(&report, file, lookup)

	// Workers are not started by serve; validate partial configuration so
	// misconfiguration is surfaced, and warn that serve does not run them.
	if enabled, err := validateProvisioningEnv(lookup); err != nil {
		report.addError("provisioning_worker_config_invalid", err.Error())
	} else {
		report.Summary.Workers.ProvisioningEnabled = enabled
	}
	if enabled, err := validatePartnerWorkerEnv(lookup); err != nil {
		report.addError("partner_worker_config_invalid", err.Error())
	} else {
		report.Summary.Workers.PartnerEnabled = enabled
	}
	if report.Summary.Workers.ProvisioningEnabled || report.Summary.Workers.PartnerEnabled {
		report.addWarning("workers_not_managed_by_serve",
			"serving binary does not start provisioning/partner workers; run irovee-ee/app/cmd/ee for those workers")
	}
	return report
}

func newConfigReport(lookup func(string) (string, bool)) configReport {
	mode := resolveConfigCheckMode(lookup)
	return configReport{Mode: mode, Summary: configSummary{Mode: mode}}
}

func resolveConfigCheckMode(lookup func(string) (string, bool)) string {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	if raw, ok := lookup(checkConfigModeEnv); ok {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "production", "prod":
			return "production"
		case "development", "dev", "local", "test":
			return "development"
		}
	}
	for _, key := range []string{"IROVEE_ENV", "APP_ENV", "DEPLOY_ENV"} {
		if raw, ok := lookup(key); ok {
			switch strings.ToLower(strings.TrimSpace(raw)) {
			case "dev", "development", "local", "test":
				return "development"
			case "prod", "production":
				return "production"
			}
		}
	}
	return "production"
}

func (r *configReport) addError(code, msg string) {
	msg = strings.TrimSpace(msg)
	for _, existing := range r.Errors {
		if existing.Code == code && existing.Message == msg {
			return
		}
	}
	r.Errors = append(r.Errors, configIssue{Code: code, Message: msg})
}

func (r *configReport) addWarning(code, msg string) {
	msg = strings.TrimSpace(msg)
	for _, existing := range r.Warnings {
		if existing.Code == code && existing.Message == msg {
			return
		}
	}
	r.Warnings = append(r.Warnings, configIssue{Code: code, Message: msg})
}

func (r *configReport) issueInProduction(code, msg string) {
	if r.Mode == "production" {
		r.addError(code, msg)
		return
	}
	r.addWarning(code, msg)
}

func (r *configReport) hasErrors() bool { return len(r.Errors) > 0 }

func writeConfigReport(out io.Writer, r configReport) {
	status := "ok"
	if r.hasErrors() {
		status = "error"
	} else if len(r.Warnings) > 0 {
		status = "warnings"
	}
	fmt.Fprintf(out, "config-check: status=%s mode=%s errors=%d warnings=%d\n",
		status, r.Mode, len(r.Errors), len(r.Warnings))
	s := r.Summary
	fmt.Fprintln(out, "summary:")
	fmt.Fprintf(out, "  mode: %s\n", s.Mode)
	fmt.Fprintf(out, "  db_configured: %t\n", s.DBConfigured)
	fmt.Fprintf(out, "  listen_addr: %q\n", s.ListenAddr)
	fmt.Fprintf(out, "  bootstrap_admin_configured: %t\n", s.BootstrapAdminConfigured)
	fmt.Fprintln(out, "  auth:")
	fmt.Fprintf(out, "    issuer_configured: %t\n", s.Auth.IssuerConfigured)
	if s.Auth.Issuer != "" {
		fmt.Fprintf(out, "    issuer: %s\n", s.Auth.Issuer)
	}
	fmt.Fprintf(out, "    token_secret_configured: %t\n", s.Auth.TokenSecretConfigured)
	fmt.Fprintf(out, "    pepper_configured: %t\n", s.Auth.PepperConfigured)
	fmt.Fprintf(out, "    oauth_enabled: %t\n", s.Auth.OAuthEnabled)
	fmt.Fprintf(out, "    mfa_enabled: %t\n", s.Auth.MFAEnabled)
	fmt.Fprintf(out, "    webauthn_enabled: %t\n", s.Auth.WebAuthnEnabled)
	fmt.Fprintf(out, "    hosted_login_enabled: %t\n", s.Auth.HostedLoginEnabled)
	fmt.Fprintf(out, "    webauthn_rp_id_configured: %t\n", s.Auth.WebAuthnRPIDConfigured)
	fmt.Fprintf(out, "    webauthn_origins: %d\n", s.Auth.WebAuthnOrigins)
	fmt.Fprintf(out, "    cors_origins: %d\n", s.Auth.CORSOrigins)
	fmt.Fprintln(out, "  branding:")
	fmt.Fprintf(out, "    assets_mode: %q\n", s.Branding.AssetsMode)
	fmt.Fprintf(out, "    dns_configured: %t\n", s.Branding.DNSConfigured)
	fmt.Fprintf(out, "    publisher_configured: %t\n", s.Branding.PublisherConfigured)
	fmt.Fprintf(out, "    tenant_domain_registry_configured: %t\n", s.Branding.TenantDomainRegistryConfigured)
	fmt.Fprintln(out, "  partner:")
	fmt.Fprintf(out, "    signup_mode: %q\n", s.Partner.SignupMode)
	fmt.Fprintf(out, "    signup_configured: %t\n", s.Partner.SignupConfigured)
	fmt.Fprintf(out, "    billing_configured: %t\n", s.Partner.BillingConfigured)
	fmt.Fprintf(out, "    site_configured: %t\n", s.Partner.SiteConfigured)
	fmt.Fprintln(out, "  workers:")
	fmt.Fprintf(out, "    provisioning_enabled: %t\n", s.Workers.ProvisioningEnabled)
	fmt.Fprintf(out, "    partner_enabled: %t\n", s.Workers.PartnerEnabled)
	fmt.Fprintln(out, "  notifier:")
	fmt.Fprintf(out, "    webhook_configured: %t\n", s.Notifier.WebhookConfigured)
	fmt.Fprintf(out, "    smtp_configured: %t\n", s.Notifier.SMTPConfigured)
	fmt.Fprintf(out, "    base_url_configured: %t\n", s.Notifier.BaseURLConfigured)
	fmt.Fprintf(out, "    service_token_configured: %t\n", s.Notifier.ServiceTokenConfigured)
	fmt.Fprintf(out, "    reset_url_configured: %t\n", s.Notifier.ResetURLConfigured)
	fmt.Fprintln(out, "  rate_limit:")
	fmt.Fprintf(out, "    enabled: %t\n", s.RateLimit.Enabled)
	fmt.Fprintf(out, "    max_entries: %d\n", s.RateLimit.MaxEntries)
	fmt.Fprintf(out, "    entry_ttl: %s\n", s.RateLimit.EntryTTL)
	fmt.Fprintf(out, "    trusted_proxies: %d\n", s.RateLimit.TrustedProxies)
	fmt.Fprintf(out, "    trusted_client_ip_headers: %d\n", s.RateLimit.TrustedClientIPHeaders)
	fmt.Fprintln(out, "  status_metrics:")
	fmt.Fprintf(out, "    enabled: %t\n", s.StatusMetrics.Enabled)
	fmt.Fprintf(out, "    token_configured: %t\n", s.StatusMetrics.TokenConfigured)
	if len(r.Warnings) > 0 {
		fmt.Fprintln(out, "warnings:")
		for _, issue := range r.Warnings {
			fmt.Fprintf(out, "  - [%s] %s\n", issue.Code, issue.Message)
		}
	}
	if len(r.Errors) > 0 {
		fmt.Fprintln(out, "errors:")
		for _, issue := range r.Errors {
			fmt.Fprintf(out, "  - [%s] %s\n", issue.Code, issue.Message)
		}
	}
}

func checkSetting(file map[string]string, lookup func(string) (string, bool), envKey, fileKey string) string {
	if lookup != nil && envKey != "" {
		if raw, ok := lookup(envKey); ok {
			if value := strings.TrimSpace(raw); value != "" {
				return value
			}
		}
	}
	if file != nil && fileKey != "" {
		return strings.TrimSpace(file[fileKey])
	}
	return ""
}

func resolveServerCheck(file map[string]string, lookup func(string) (string, bool)) (string, string, error) {
	dsn := checkSetting(file, lookup, "IROVEE_PG_DSN", "db_dsn")
	if dsn == "" {
		return "", "", fmt.Errorf("config: IROVEE_PG_DSN or irovee.conf db_dsn is required")
	}
	if addr := checkSetting(file, lookup, "IROVEE_ADDR", ""); addr != "" {
		return dsn, addr, nil
	}
	port := strings.TrimSpace(file["http_port"])
	if port == "" {
		port = "8080"
	}
	return dsn, ":" + port, nil
}

func validateListenAddr(addr string) error {
	addr = strings.TrimSpace(addr)
	idx := strings.LastIndex(addr, ":")
	if idx < 0 {
		return fmt.Errorf("listen address %q must be host:port (e.g. :8080)", addr)
	}
	port := addr[idx+1:]
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("listen address port %q must be between 1 and 65535", port)
	}
	return nil
}

func resolveAuthCheckConfig(file map[string]string, lookup func(string) (string, bool)) (mod_auth.RuntimeAuthConfig, []string) {
	var cfg mod_auth.RuntimeAuthConfig
	var errs []string
	get := func(envKey, fileKey string) string {
		return checkSetting(file, lookup, envKey, fileKey)
	}
	parseDuration := func(key, raw string) (time.Duration, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return 0, true
		}
		d, err := time.ParseDuration(raw)
		if err != nil || d < 0 {
			errs = append(errs, fmt.Sprintf("auth config: %s must be a non-negative duration (got %q)", key, raw))
			return 0, false
		}
		return d, true
	}
	parseInt := func(key, raw string) (int, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return 0, true
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			errs = append(errs, fmt.Sprintf("auth config: %s must be a non-negative integer (got %q)", key, raw))
			return 0, false
		}
		return n, true
	}
	parseProviderDuration := func(key, raw string, fallback time.Duration) (time.Duration, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return fallback, true
		}
		d, err := time.ParseDuration(raw)
		if err != nil {
			errs = append(errs, fmt.Sprintf("auth config: %s must be a duration (got %q)", key, raw))
			return 0, false
		}
		if d < 0 {
			errs = append(errs, fmt.Sprintf("auth config: %s must not be negative", key))
			return 0, false
		}
		if d == 0 {
			return fallback, true
		}
		return d, true
	}
	parseProviderInt64 := func(key, raw string, fallback int64) (int64, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return fallback, true
		}
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			errs = append(errs, fmt.Sprintf("auth config: %s must be an integer (got %q)", key, raw))
			return 0, false
		}
		if n < 0 {
			errs = append(errs, fmt.Sprintf("auth config: %s must not be negative", key))
			return 0, false
		}
		if n == 0 {
			return fallback, true
		}
		return n, true
	}
	parseProviderBool := func(key, raw string, fallback bool) (bool, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return fallback, true
		}
		b, err := strconv.ParseBool(raw)
		if err != nil {
			errs = append(errs, fmt.Sprintf("auth config: %s must be a boolean (got %q)", key, raw))
			return false, false
		}
		return b, true
	}
	validProviderToken := func(raw string) bool {
		for _, r := range raw {
			if r < 0x20 || r == 0x7f {
				errs = append(errs, "auth config: provider token is invalid")
				return false
			}
		}
		return true
	}

	pepper := get("IROVEE_AUTH_PEPPER", "auth_pepper")
	if pepper == "" {
		pepper = get("IROVEE_BOOTSTRAP_PEPPER", "auth_pepper")
	}
	cfg.Ceremony.PasswordPepper = pepper
	cfg.Ceremony.TokenSecret = get("IROVEE_AUTH_TOKEN_SECRET", "auth_token_secret")
	if d, ok := parseDuration("auth_code_ttl", get("IROVEE_AUTH_CODE_TTL", "auth_code_ttl")); ok {
		cfg.Ceremony.AuthCodeTTL = d
	}
	if d, ok := parseDuration("device_code_ttl", get("IROVEE_DEVICE_CODE_TTL", "device_code_ttl")); ok {
		cfg.Ceremony.DeviceTTL = d
	}
	if d, ok := parseDuration("device_poll_interval", get("IROVEE_DEVICE_POLL_INTERVAL", "device_poll_interval")); ok {
		cfg.Ceremony.DeviceInterval = d
	}
	if d, ok := parseDuration("csrf_ttl", get("IROVEE_CSRF_TTL", "csrf_ttl")); ok {
		cfg.Ceremony.CSRFTTL = d
	}
	var webauthnTTL time.Duration
	if d, ok := parseDuration("webauthn_challenge_ttl", get("IROVEE_WEBAUTHN_CHALLENGE_TTL", "webauthn_challenge_ttl")); ok {
		webauthnTTL = d
	}
	var webauthnTimeoutMs int
	if n, ok := parseInt("webauthn_timeout_ms", get("IROVEE_WEBAUTHN_TIMEOUT_MS", "webauthn_timeout_ms")); ok {
		webauthnTimeoutMs = n
	}
	origins := splitCSV(get("IROVEE_WEBAUTHN_ORIGINS", "webauthn_origins"))
	corsOrigins := splitCSV(get("IROVEE_AUTH_CORS_ORIGINS", "auth_cors_origins"))
	if len(corsOrigins) == 0 {
		corsOrigins = append([]string(nil), origins...)
	}
	cfg.WebAuthn.RPID = get("IROVEE_WEBAUTHN_RP_ID", "webauthn_rp_id")
	cfg.WebAuthn.RPDisplayName = get("IROVEE_WEBAUTHN_RP_NAME", "webauthn_rp_name")
	cfg.WebAuthn.RPOrigins = origins
	cfg.WebAuthn.TTL = webauthnTTL
	cfg.WebAuthn.TimeoutMs = webauthnTimeoutMs
	cfg.Issuer = strings.TrimRight(strings.TrimSpace(get("IROVEE_AUTH_ISSUER", "auth_issuer")), "/")
	cfg.CORSOrigins = corsOrigins

	pget := func(envKey, fileKey string) string { return checkSetting(file, lookup, envKey, fileKey) }
	type pkey struct{ env, file string }
	anySet := func(keys []pkey) bool {
		for _, k := range keys {
			if pget(k.env, k.file) != "" {
				return true
			}
		}
		return false
	}
	modeKey := pkey{"IROVEE_BRANDING_ASSETS_MODE", "branding_assets_mode"}
	fsKeys := []pkey{
		{"IROVEE_BRANDING_FS_ROOT", "branding_fs_root"},
		{"IROVEE_BRANDING_FS_MAX_BYTES", "branding_fs_max_bytes"},
	}
	s3Keys := []pkey{
		{"IROVEE_BRANDING_S3_ENDPOINT", "branding_s3_endpoint"},
		{"IROVEE_BRANDING_S3_BUCKET", "branding_s3_bucket"},
		{"IROVEE_BRANDING_S3_REGION", "branding_s3_region"},
		{"IROVEE_BRANDING_S3_ACCESS_KEY_ID", "branding_s3_access_key_id"},
		{"IROVEE_BRANDING_S3_SECRET_ACCESS_KEY", "branding_s3_secret_access_key"},
		{"IROVEE_BRANDING_S3_SESSION_TOKEN", "branding_s3_session_token"},
		{"IROVEE_BRANDING_S3_VIRTUAL_HOSTED", "branding_s3_virtual_hosted"},
		{"IROVEE_BRANDING_S3_TIMEOUT", "branding_s3_timeout"},
		{"IROVEE_BRANDING_S3_MAX_BYTES", "branding_s3_max_bytes"},
	}
	allAssetKeys := append([]pkey{modeKey}, fsKeys...)
	allAssetKeys = append(allAssetKeys, s3Keys...)
	if anySet(allAssetKeys) {
		mode := strings.ToLower(strings.TrimSpace(pget(modeKey.env, modeKey.file)))
		switch mode {
		case "":
			errs = append(errs, `auth config: branding_assets_mode must be set to "fs" or "s3" when branding asset store settings are present`)
		case "fs":
			if anySet(s3Keys) {
				errs = append(errs, "auth config: branding_assets_mode=fs conflicts with configured branding_s3_* settings")
			}
			root := pget(fsKeys[0].env, fsKeys[0].file)
			if root == "" {
				errs = append(errs, "auth config: branding_fs_root is required when branding_assets_mode=fs")
			}
			maxBytes, _ := parseProviderInt64("branding_fs_max_bytes", pget(fsKeys[1].env, fsKeys[1].file), 2<<20)
			cfg.BrandingAssets = mod_auth.RuntimeBrandingAssetStoreConfig{
				Mode: "fs",
				FS:   mod_auth.RuntimeFSAssetStoreConfig{Root: root, MaxBytes: maxBytes},
			}
		case "s3":
			if anySet(fsKeys) {
				errs = append(errs, "auth config: branding_assets_mode=s3 conflicts with configured branding_fs_* settings")
			}
			endpoint := pget(s3Keys[0].env, s3Keys[0].file)
			if endpoint == "" {
				errs = append(errs, "auth config: branding_s3_endpoint is required when branding_assets_mode=s3")
			}
			bucket := pget(s3Keys[1].env, s3Keys[1].file)
			if bucket == "" {
				errs = append(errs, "auth config: branding_s3_bucket is required when branding_assets_mode=s3")
			}
			accessKeyID := pget(s3Keys[3].env, s3Keys[3].file)
			if accessKeyID == "" {
				errs = append(errs, "auth config: branding_s3_access_key_id is required when branding_assets_mode=s3")
			}
			secretAccessKey := pget(s3Keys[4].env, s3Keys[4].file)
			if secretAccessKey == "" {
				errs = append(errs, "auth config: branding_s3_secret_access_key is required when branding_assets_mode=s3")
			}
			region := pget(s3Keys[2].env, s3Keys[2].file)
			if region == "" {
				region = "us-east-1"
			}
			virtualHosted, _ := parseProviderBool("branding_s3_virtual_hosted", pget(s3Keys[6].env, s3Keys[6].file), false)
			timeout, _ := parseProviderDuration("branding_s3_timeout", pget(s3Keys[7].env, s3Keys[7].file), 15*time.Second)
			maxBytes, _ := parseProviderInt64("branding_s3_max_bytes", pget(s3Keys[8].env, s3Keys[8].file), 2<<20)
			sessionToken := pget(s3Keys[5].env, s3Keys[5].file)
			validProviderToken(sessionToken)
			cfg.BrandingAssets = mod_auth.RuntimeBrandingAssetStoreConfig{
				Mode: "s3",
				S3: mod_auth.RuntimeS3AssetStoreConfig{
					Endpoint: endpoint, Bucket: bucket, Region: region,
					AccessKeyID: accessKeyID, SecretAccessKey: secretAccessKey,
					SessionToken: sessionToken, VirtualHosted: virtualHosted,
					Timeout: timeout, MaxBytes: maxBytes,
				},
			}
		default:
			errs = append(errs, fmt.Sprintf("auth config: branding_assets_mode must be \"fs\" or \"s3\" (got %q)", mode))
		}
	}

	dnsKeys := []pkey{
		{"IROVEE_BRANDING_DNS_TIMEOUT", "branding_dns_timeout"},
		{"IROVEE_BRANDING_DNS_SERVERS", "branding_dns_servers"},
		{"IROVEE_BRANDING_DNS_MAX_HOPS", "branding_dns_max_hops"},
	}
	if anySet(dnsKeys) {
		timeout, _ := parseProviderDuration("branding_dns_timeout", pget(dnsKeys[0].env, dnsKeys[0].file), 5*time.Second)
		maxHops, _ := parseProviderInt64("branding_dns_max_hops", pget(dnsKeys[2].env, dnsKeys[2].file), 8)
		cfg.BrandingDNS = mod_auth.RuntimeBrandingDNSConfig{
			Enabled:      true,
			Timeout:      timeout,
			Servers:      splitCSV(pget(dnsKeys[1].env, dnsKeys[1].file)),
			MaxCNAMEHops: int(maxHops),
		}
	}

	publisherKeys := []pkey{
		{"IROVEE_BRANDING_PUBLISHER_ENDPOINT", "branding_publisher_endpoint"},
		{"IROVEE_BRANDING_PUBLISHER_TOKEN", "branding_publisher_token"},
		{"IROVEE_BRANDING_PUBLISHER_TIMEOUT", "branding_publisher_timeout"},
	}
	if anySet(publisherKeys) {
		endpoint := pget(publisherKeys[0].env, publisherKeys[0].file)
		if endpoint == "" {
			errs = append(errs, "auth config: branding_publisher_endpoint is required when branding publisher settings are configured")
		}
		token := pget(publisherKeys[1].env, publisherKeys[1].file)
		validProviderToken(token)
		timeout, _ := parseProviderDuration("branding_publisher_timeout", pget(publisherKeys[2].env, publisherKeys[2].file), 10*time.Second)
		cfg.BrandingPublisher = mod_auth.RuntimeBrandingPublisherConfig{Enabled: true, Endpoint: endpoint, Token: token, Timeout: timeout}
	}

	registryKeys := []pkey{
		{"IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL", "tenant_domain_registry_base_url"},
		{"IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN", "tenant_domain_registry_token"},
		{"IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT", "tenant_domain_registry_timeout"},
	}
	if anySet(registryKeys) {
		baseURL := pget(registryKeys[0].env, registryKeys[0].file)
		if baseURL == "" {
			errs = append(errs, "auth config: tenant_domain_registry_base_url is required when tenant domain registry settings are configured")
		}
		token := pget(registryKeys[1].env, registryKeys[1].file)
		validProviderToken(token)
		timeout, _ := parseProviderDuration("tenant_domain_registry_timeout", pget(registryKeys[2].env, registryKeys[2].file), 10*time.Second)
		cfg.TenantDomainRegistry = mod_auth.RuntimeTenantDomainRegistryConfig{Enabled: true, BaseURL: baseURL, Token: token, Timeout: timeout}
	}

	loadPartnerParticipant := func(label string, keys []pkey) mod_auth.RuntimePartnerParticipantConfig {
		if !anySet(keys) {
			return mod_auth.RuntimePartnerParticipantConfig{}
		}
		baseURL := pget(keys[0].env, keys[0].file)
		if baseURL == "" {
			errs = append(errs, fmt.Sprintf("auth config: %s is required when partner %s settings are configured", keys[0].file, label))
		}
		token := pget(keys[1].env, keys[1].file)
		validProviderToken(token)
		timeout, _ := parseProviderDuration(keys[2].file, pget(keys[2].env, keys[2].file), 10*time.Second)
		return mod_auth.RuntimePartnerParticipantConfig{BaseURL: baseURL, Token: token, Timeout: timeout}
	}
	cfg.PartnerParticipants = mod_auth.RuntimePartnerParticipantsConfig{
		Signup: loadPartnerParticipant("signup", []pkey{
			{"IROVEE_PARTNER_SIGNUP_BASE_URL", "partner_signup_base_url"},
			{"IROVEE_PARTNER_SIGNUP_TOKEN", "partner_signup_token"},
			{"IROVEE_PARTNER_SIGNUP_TIMEOUT", "partner_signup_timeout"},
		}),
		Billing: loadPartnerParticipant("billing", []pkey{
			{"IROVEE_PARTNER_BILLING_BASE_URL", "partner_billing_base_url"},
			{"IROVEE_PARTNER_BILLING_TOKEN", "partner_billing_token"},
			{"IROVEE_PARTNER_BILLING_TIMEOUT", "partner_billing_timeout"},
		}),
		Site: loadPartnerParticipant("site", []pkey{
			{"IROVEE_PARTNER_SITE_BASE_URL", "partner_site_base_url"},
			{"IROVEE_PARTNER_SITE_TOKEN", "partner_site_token"},
			{"IROVEE_PARTNER_SITE_TIMEOUT", "partner_site_timeout"},
		}),
	}

	if len(errs) == 0 {
		if _, err := mod_auth.BuildWave5MountOptions(cfg); err != nil {
			errs = append(errs, "auth config: "+err.Error())
		}
	}
	return cfg, errs
}

func applyAuthSummary(report *configReport, cfg mod_auth.RuntimeAuthConfig) {
	tokenSecret := strings.TrimSpace(cfg.Ceremony.TokenSecret) != ""
	pepper := strings.TrimSpace(cfg.Ceremony.PasswordPepper) != ""
	webauthnRPID := strings.TrimSpace(cfg.WebAuthn.RPID) != ""
	webauthnOrigins := len(cfg.WebAuthn.RPOrigins)
	report.Summary.Auth = authSummary{
		IssuerConfigured:       cfg.Issuer != "",
		Issuer:                 cfg.Issuer,
		TokenSecretConfigured:  tokenSecret,
		PepperConfigured:       pepper,
		OAuthEnabled:           tokenSecret,
		MFAEnabled:             tokenSecret,
		WebAuthnEnabled:        tokenSecret && webauthnRPID && webauthnOrigins > 0,
		HostedLoginEnabled:     tokenSecret && pepper,
		WebAuthnRPIDConfigured: webauthnRPID,
		WebAuthnOrigins:        webauthnOrigins,
		CORSOrigins:            len(cfg.CORSOrigins),
	}
	report.Summary.Branding = brandingSummary{
		AssetsMode:                     strings.ToLower(strings.TrimSpace(cfg.BrandingAssets.Mode)),
		DNSConfigured:                  cfg.BrandingDNS.Enabled,
		PublisherConfigured:            cfg.BrandingPublisher.Enabled,
		TenantDomainRegistryConfigured: cfg.TenantDomainRegistry.Enabled,
	}
	signupConfigured := cfg.PartnerParticipants.Signup.BaseURL != ""
	signupMode := "in-process"
	if signupConfigured {
		signupMode = "http"
	}
	report.Summary.Partner = partnerSummary{
		SignupMode:        signupMode,
		SignupConfigured:  signupConfigured,
		BillingConfigured: cfg.PartnerParticipants.Billing.BaseURL != "",
		SiteConfigured:    cfg.PartnerParticipants.Site.BaseURL != "",
	}
}

func validateWebAuthnAndCORS(report *configReport, cfg mod_auth.RuntimeAuthConfig) {
	rpID := strings.TrimSpace(cfg.WebAuthn.RPID)
	origins := cfg.WebAuthn.RPOrigins
	if rpID == "" && len(origins) == 0 {
		if report.Mode == "production" {
			report.addWarning("webauthn_not_configured",
				"WebAuthn relying party is not configured (webauthn_rp_id + webauthn_origins); passkey ceremonies fail closed")
		}
	} else if rpID == "" || len(origins) == 0 {
		report.addError("webauthn_partial",
			"webauthn_rp_id and webauthn_origins must be configured together for passkey ceremonies")
	}
	for _, origin := range origins {
		if !validExactOrigin(origin) {
			report.addError("webauthn_origin_invalid",
				fmt.Sprintf("webauthn origin %q must be an absolute http(s) origin without credentials, query, fragment, or path", origin))
		}
	}
	for _, origin := range cfg.CORSOrigins {
		if !validExactOrigin(origin) {
			report.addError("cors_origin_invalid",
				fmt.Sprintf("auth CORS origin %q must be an absolute http(s) origin without wildcard, credentials, query, fragment, or path", origin))
		}
	}
	if len(cfg.CORSOrigins) == 0 && report.Mode == "production" {
		report.addWarning("cors_origins_missing",
			"no static auth CORS origins configured (auth_cors_origins / webauthn_origins); browser auth requests rely only on per-client origins")
	}
}

func validExactOrigin(origin string) bool {
	origin = strings.TrimSpace(origin)
	if origin == "" || strings.Contains(origin, "*") {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return false
	}
	return u.Path == "" || u.Path == "/"
}

func resolveNotifierCheckSetting(file map[string]string, lookup func(string) (string, bool), envKeys, fileKeys []string) string {
	for _, key := range envKeys {
		if key == "" || lookup == nil {
			continue
		}
		if raw, ok := lookup(key); ok && raw != "" {
			return strings.TrimSpace(raw)
		}
	}
	for _, key := range fileKeys {
		if key == "" || file == nil {
			continue
		}
		if raw := file[key]; raw != "" {
			return strings.TrimSpace(raw)
		}
	}
	return ""
}

func validateNotifierConfig(report *configReport, file map[string]string, lookup func(string) (string, bool)) {
	webhookBase := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL", "AUTH_NOTIFICATION_BASE_URL"},
		[]string{"auth_notifier_webhook_base_url", "notification_base_url"})
	webhookToken := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN", "AUTH_NOTIFICATION_SERVICE_TOKEN"},
		[]string{"auth_notifier_webhook_token", "notification_service_token"})
	resetURL := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_PASSWORD_RESET_URL", "AUTH_PASSWORD_RESET_URL"},
		[]string{"auth_password_reset_url", "password_reset_url"})
	smsBase := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL"},
		[]string{"auth_notifier_sms_webhook_base_url"})
	smsToken := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN"},
		[]string{"auth_notifier_sms_webhook_token"})

	smtpHost := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_HOST"}, []string{"auth_smtp_host"})
	smtpFromRaw := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_FROM"}, []string{"auth_smtp_from"})
	smtpUsername := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_USERNAME"}, []string{"auth_smtp_username"})
	smtpPassword := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_PASSWORD"}, []string{"auth_smtp_password"})
	smtpPortRaw := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_PORT"}, []string{"auth_smtp_port"})
	smtpTLSMode := strings.ToLower(resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_TLS_MODE"}, []string{"auth_smtp_tls_mode"}))
	smtpTLSServerName := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_TLS_SERVER_NAME"}, []string{"auth_smtp_tls_server_name"})
	smtpTimeoutRaw := resolveNotifierCheckSetting(file, lookup,
		[]string{"IROVEE_AUTH_SMTP_TIMEOUT"}, []string{"auth_smtp_timeout"})

	webhookConfigured := webhookBase != "" && webhookToken != ""
	smtpConfigured := smtpHost != "" && smtpFromRaw != ""
	report.Summary.Notifier = notifierSummary{
		WebhookConfigured:      webhookConfigured,
		SMTPConfigured:         smtpConfigured,
		BaseURLConfigured:      webhookBase != "",
		ServiceTokenConfigured: webhookToken != "",
		ResetURLConfigured:     resetURL != "",
	}

	anyNotifier := webhookBase != "" || webhookToken != "" ||
		smsBase != "" || smsToken != "" || resetURL != "" ||
		smtpHost != "" || smtpFromRaw != "" || smtpUsername != "" || smtpPassword != "" ||
		smtpPortRaw != "" || smtpTLSMode != "" || smtpTLSServerName != "" || smtpTimeoutRaw != ""
	if !anyNotifier {
		if report.Mode == "production" {
			report.addWarning("notifier_missing",
				"auth notifier gateway is not configured (IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL + IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN or legacy AUTH_NOTIFICATION_BASE_URL + AUTH_NOTIFICATION_SERVICE_TOKEN, with SMTP IROVEE_AUTH_SMTP_HOST + IROVEE_AUTH_SMTP_FROM); email verification, password reset, and mobile OTP notifications are unavailable")
		}
		return
	}

	// Mirror the Auth runtime notifier gateway contract: any configured
	// notifier key requires the complete webhook pair and SMTP sender. Both
	// env-over-file canonical keys and legacy aliases resolve to the same
	// effective values, so mixed canonical/legacy/file configs are evaluated
	// consistently.
	if !webhookConfigured {
		report.addError("auth_notifier_webhook_incomplete",
			"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL + IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN (legacy AUTH_NOTIFICATION_BASE_URL + AUTH_NOTIFICATION_SERVICE_TOKEN; file keys auth_notifier_webhook_base_url/auth_notifier_webhook_token or notification_base_url/notification_service_token) are required when any notifier key is configured")
	}
	if !smtpConfigured {
		report.addError("auth_notifier_smtp_incomplete",
			"IROVEE_AUTH_SMTP_HOST and IROVEE_AUTH_SMTP_FROM (file keys auth_smtp_host and auth_smtp_from) are required when any notifier key is configured")
	}
	if webhookBase != "" && !validAbsoluteHTTPURL(webhookBase, true) {
		report.addError("auth_notifier_webhook_base_url_invalid",
			"IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL / auth_notifier_webhook_base_url (or legacy AUTH_NOTIFICATION_BASE_URL / notification_base_url) must be an absolute http(s) URL without credentials or fragment")
	}
	if (smsBase != "") != (smsToken != "") {
		report.addError("auth_notifier_sms_webhook_partial",
			"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL and IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN (or file keys auth_notifier_sms_webhook_base_url/auth_notifier_sms_webhook_token) must be set together")
	}
	if smsBase != "" && !validAbsoluteHTTPURL(smsBase, true) {
		report.addError("auth_notifier_sms_webhook_base_url_invalid",
			"IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL / auth_notifier_sms_webhook_base_url must be an absolute http(s) URL without credentials or fragment")
	}
	if resetURL != "" && !validAbsoluteHTTPURL(resetURL, false) {
		report.addError("notifier_reset_url_invalid",
			"IROVEE_AUTH_PASSWORD_RESET_URL / auth_password_reset_url (or legacy AUTH_PASSWORD_RESET_URL / password_reset_url) must be an absolute http(s) URL")
	}
	if smtpPortRaw != "" {
		port, err := strconv.Atoi(smtpPortRaw)
		if err != nil || port < 1 || port > 65535 {
			report.addError("auth_smtp_port_invalid", "IROVEE_AUTH_SMTP_PORT must be an integer between 1 and 65535")
		}
	}
	if (smtpUsername != "") != (smtpPassword != "") {
		report.addError("auth_smtp_auth_partial",
			"IROVEE_AUTH_SMTP_USERNAME and IROVEE_AUTH_SMTP_PASSWORD must be configured together")
	}
	if smtpTLSMode != "" && smtpTLSMode != "none" && smtpTLSMode != "starttls" && smtpTLSMode != "implicit" {
		report.addError("auth_smtp_tls_mode_invalid",
			"IROVEE_AUTH_SMTP_TLS_MODE must be one of none, starttls, or implicit")
	}
	if smtpTimeoutRaw != "" {
		d, err := time.ParseDuration(smtpTimeoutRaw)
		if err != nil || d <= 0 {
			report.addError("auth_smtp_timeout_invalid", "IROVEE_AUTH_SMTP_TIMEOUT must be a positive Go duration")
		}
	}
	if smtpTLSServerName != "" && strings.ContainsAny(smtpTLSServerName, " \t\r\n/") {
		report.addError("auth_smtp_tls_server_name_invalid", "IROVEE_AUTH_SMTP_TLS_SERVER_NAME is invalid")
	}
	if smtpFromRaw != "" {
		if parsed, err := mail.ParseAddress(smtpFromRaw); err != nil || strings.TrimSpace(parsed.Address) == "" {
			report.addError("auth_smtp_from_invalid", "IROVEE_AUTH_SMTP_FROM must be a valid RFC 5322 From address")
		}
	}
	if webhookConfigured && resetURL == "" && report.Mode == "production" {
		report.addWarning("notifier_reset_url_missing",
			"IROVEE_AUTH_PASSWORD_RESET_URL / auth_password_reset_url is not set; password reset links rely on the event recovery host")
	}
}

func validAbsoluteHTTPURL(raw string, forbidQuery bool) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if forbidQuery && u.RawQuery != "" {
		return false
	}
	return true
}

// validateProvisioningEnv mirrors the env gate used by cmd/ee without
// importing the EE provisioning package or starting a worker.
func validateProvisioningEnv(lookup func(string) (string, bool)) (bool, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	urlKeys := []string{
		"AUTH_PROVISIONING_MASTERDATA_URL",
		"AUTH_PROVISIONING_TRANSLATION_URL",
		"AUTH_PROVISIONING_WORKFLOW_URL",
		"AUTH_PROVISIONING_DOCUMENT_URL",
		"AUTH_PROVISIONING_NOTIFICATION_URL",
		"AUTH_PROVISIONING_AUDIT_URL",
		"AUTH_PROVISIONING_AI_URL",
	}
	timeoutKey := "AUTH_PROVISIONING_HTTP_TIMEOUT"
	jwtKey := "AUTH_PROVISIONING_SERVICE_JWT"
	read := func(key string) string {
		if v, ok := lookup(key); ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	configured := false
	for _, key := range append(append([]string(nil), urlKeys...), timeoutKey, jwtKey) {
		if read(key) != "" {
			configured = true
			break
		}
	}
	if !configured {
		return false, nil
	}
	if raw := read(timeoutKey); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return false, fmt.Errorf("provisioning env: %s must be a positive Go duration", timeoutKey)
		}
	}
	for _, key := range urlKeys {
		raw := read(key)
		if raw == "" {
			return false, fmt.Errorf("provisioning env: %s is required", key)
		}
		u, err := url.Parse(strings.TrimRight(raw, "/"))
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return false, fmt.Errorf("provisioning env: %s must be an absolute http(s) URL", key)
		}
	}
	if read(jwtKey) == "" {
		return false, fmt.Errorf("provisioning env: %s is required", jwtKey)
	}
	return true, nil
}

// validatePartnerWorkerEnv mirrors irovee/modules/auth/internal/partnerworker
// RuntimeConfigFromEnv validation without starting a worker or touching a DB.
func validatePartnerWorkerEnv(lookup func(string) (string, bool)) (bool, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	const (
		envEnabled         = "AUTH_PARTNER_WORKER_ENABLED"
		envBillingURL      = "AUTH_PARTNER_WORKER_BILLING_BASE_URL"
		envBillingToken    = "AUTH_PARTNER_WORKER_BILLING_TOKEN"
		envSiteURL         = "AUTH_PARTNER_WORKER_SITE_BASE_URL"
		envSiteToken       = "AUTH_PARTNER_WORKER_SITE_TOKEN"
		envControlURL      = "AUTH_PARTNER_WORKER_CONTROL_PLANE_BASE_URL"
		envControlToken    = "AUTH_PARTNER_WORKER_CONTROL_PLANE_TOKEN"
		envHTTPTimeout     = "AUTH_PARTNER_WORKER_HTTP_TIMEOUT"
		envPollInterval    = "AUTH_PARTNER_WORKER_POLL_INTERVAL"
		envBatchSize       = "AUTH_PARTNER_WORKER_BATCH_SIZE"
		envLeaseDuration   = "AUTH_PARTNER_WORKER_LEASE_DURATION"
		envAttemptTimeout  = "AUTH_PARTNER_WORKER_ATTEMPT_TIMEOUT"
		envMaxAttempts     = "AUTH_PARTNER_WORKER_MAX_ATTEMPTS"
		envRetryBaseDelay  = "AUTH_PARTNER_WORKER_RETRY_BASE_DELAY"
		envRetryMaxDelay   = "AUTH_PARTNER_WORKER_RETRY_MAX_DELAY"
		envErrorBackoff    = "AUTH_PARTNER_WORKER_ERROR_BACKOFF"
		envProbeEnabled    = "AUTH_PARTNER_WORKER_ERP_DOMAIN_PROBE_ENABLED"
		legacyEnabled      = "AUTH_PARTNER_ONBOARDING_WORKER_ENABLED"
		legacyBillingURL   = "AUTH_PROVISIONING_BILLING_URL"
		legacySiteURL      = "AUTH_PARTNER_ONBOARDING_SITE_BASE_URL"
		legacyControlURL   = "AUTH_PARTNER_ONBOARDING_AUTH_BASE_URL"
		legacyHTTPTimeout  = "AUTH_PARTNER_ONBOARDING_HTTP_TIMEOUT"
		legacyPollInterval = "AUTH_PARTNER_ONBOARDING_POLL_INTERVAL"
		legacyBatchSize    = "AUTH_PARTNER_ONBOARDING_BATCH_SIZE"
	)
	envValue := func(keys ...string) string {
		for _, key := range keys {
			if v, ok := lookup(key); ok {
				if trimmed := strings.TrimSpace(v); trimmed != "" {
					return trimmed
				}
			}
		}
		return ""
	}
	envPresent := func(keys ...string) bool {
		for _, key := range keys {
			if _, ok := lookup(key); ok {
				return true
			}
		}
		return false
	}
	parsePositiveDuration := func(key, legacyKey string, fallback time.Duration) (time.Duration, error) {
		raw := envValue(key, legacyKey)
		if raw == "" {
			return fallback, nil
		}
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return 0, fmt.Errorf("partnerworker: %s must be a positive Go duration", key)
		}
		return d, nil
	}
	parsePositiveInt := func(key, legacyKey string, fallback int) (int, error) {
		raw := envValue(key, legacyKey)
		if raw == "" {
			return fallback, nil
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return 0, fmt.Errorf("partnerworker: %s must be a positive integer", key)
		}
		return n, nil
	}
	validateBaseURL := func(key, raw string) error {
		base := strings.TrimRight(strings.TrimSpace(raw), "/")
		if base == "" {
			return fmt.Errorf("partnerworker: %s is required", key)
		}
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return fmt.Errorf("partnerworker: %s must be an absolute http(s) URL", key)
		}
		return nil
	}

	billingURL := envValue(envBillingURL, legacyBillingURL)
	billingToken := envValue(envBillingToken)
	siteURL := envValue(envSiteURL, legacySiteURL)
	siteToken := envValue(envSiteToken)
	controlURL := envValue(envControlURL, legacyControlURL)
	controlToken := envValue(envControlToken)

	enabled := false
	enabledSet := false
	if raw := envValue(envEnabled, legacyEnabled); raw != "" {
		b, err := strconv.ParseBool(strings.ToLower(raw))
		if err != nil {
			return false, fmt.Errorf("partnerworker: %s must be a boolean", envEnabled)
		}
		enabled = b
		enabledSet = true
	}
	participantSet := envPresent(
		envBillingURL, envBillingToken,
		envSiteURL, envSiteToken,
		envControlURL, envControlToken,
		legacyBillingURL, legacySiteURL, legacyControlURL,
	)
	if !enabled && !participantSet {
		return false, nil
	}
	leaseDuration, err := parsePositiveDuration(envLeaseDuration, "", 30*time.Second)
	if err != nil {
		return false, err
	}
	if _, err := parsePositiveDuration(envHTTPTimeout, legacyHTTPTimeout, 15*time.Second); err != nil {
		return false, err
	}
	pollInterval, err := parsePositiveDuration(envPollInterval, legacyPollInterval, 10*time.Second)
	if err != nil {
		return false, err
	}
	attemptFallback := 15 * time.Second
	if leaseDuration < attemptFallback {
		attemptFallback = leaseDuration
	}
	if _, err := parsePositiveDuration(envAttemptTimeout, "", attemptFallback); err != nil {
		return false, err
	}
	retryBase, err := parsePositiveDuration(envRetryBaseDelay, "", 5*time.Second)
	if err != nil {
		return false, err
	}
	retryMax, err := parsePositiveDuration(envRetryMaxDelay, "", 5*time.Minute)
	if err != nil {
		return false, err
	}
	if _, err := parsePositiveDuration(envErrorBackoff, "", pollInterval); err != nil {
		return false, err
	}
	if _, err := parsePositiveInt(envBatchSize, legacyBatchSize, 50); err != nil {
		return false, err
	}
	if _, err := parsePositiveInt(envMaxAttempts, "", 5); err != nil {
		return false, err
	}
	if raw := envValue(envProbeEnabled); raw != "" {
		if _, err := strconv.ParseBool(strings.ToLower(raw)); err != nil {
			return false, fmt.Errorf("partnerworker: %s must be a boolean", envProbeEnabled)
		}
	}
	if billingURL == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envBillingURL)
	}
	if billingToken == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envBillingToken)
	}
	if siteURL == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envSiteURL)
	}
	if siteToken == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envSiteToken)
	}
	if controlURL == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envControlURL)
	}
	if controlToken == "" {
		return false, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", envControlToken)
	}
	if retryBase > retryMax {
		return false, fmt.Errorf("partnerworker: retry base delay must not exceed max delay")
	}
	if err := validateBaseURL(envBillingURL, billingURL); err != nil {
		return false, err
	}
	if err := validateBaseURL(envSiteURL, siteURL); err != nil {
		return false, err
	}
	if err := validateBaseURL(envControlURL, controlURL); err != nil {
		return false, err
	}
	if !enabledSet {
		enabled = true
	}
	return enabled, nil
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			out = append(out, value)
		}
	}
	return out
}
