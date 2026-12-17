package auth

// Auth notifier gateway configuration resolution.
//
// Notifier settings resolve env-over-irovee.conf using the same precedence
// as the wave-5 provider adapters: explicit environment variables win and
// irovee.conf fills the rest. Two environment naming families are accepted:
//
//   - Canonical family (see internal/notifier and docs/auth-production-deployment.md):
//     IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL / auth_notifier_webhook_base_url,
//     IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN / auth_notifier_webhook_token,
//     IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL / auth_notifier_sms_webhook_base_url,
//     IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN / auth_notifier_sms_webhook_token,
//     IROVEE_AUTH_SMTP_HOST / auth_smtp_host,
//     IROVEE_AUTH_SMTP_PORT / auth_smtp_port (default 587),
//     IROVEE_AUTH_SMTP_FROM / auth_smtp_from,
//     IROVEE_AUTH_SMTP_USERNAME / auth_smtp_username,
//     IROVEE_AUTH_SMTP_PASSWORD / auth_smtp_password,
//     IROVEE_AUTH_SMTP_TLS_MODE / auth_smtp_tls_mode (default starttls),
//     IROVEE_AUTH_SMTP_TLS_SERVER_NAME / auth_smtp_tls_server_name,
//     IROVEE_AUTH_SMTP_TIMEOUT / auth_smtp_timeout (default 10s),
//     IROVEE_AUTH_PASSWORD_RESET_URL / auth_password_reset_url.
//   - Documented legacy aliases:
//     AUTH_NOTIFICATION_BASE_URL / notification_base_url,
//     AUTH_NOTIFICATION_SERVICE_TOKEN / notification_service_token,
//     AUTH_PASSWORD_RESET_URL / password_reset_url.
//
// Complete absence of every notifier key leaves Notifier disabled and the
// route mounts keep their no-op defaults. Any present notifier key requires a
// complete, valid SMTP + webhook gateway configuration; partial or malformed
// configuration fails closed here and in BuildWave5MountOptions. Errors name
// keys and never include secret values.

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

const (
	legacyEnvNotificationBaseURL = "AUTH_NOTIFICATION_BASE_URL"
	legacyEnvNotificationToken   = "AUTH_NOTIFICATION_SERVICE_TOKEN"
	legacyEnvPasswordResetURL    = "AUTH_PASSWORD_RESET_URL"

	fileAuthNotifierWebhookBaseURL    = "auth_notifier_webhook_base_url"
	fileAuthNotifierWebhookToken      = "auth_notifier_webhook_token"
	fileAuthNotifierSMSWebhookBaseURL = "auth_notifier_sms_webhook_base_url"
	fileAuthNotifierSMSWebhookToken   = "auth_notifier_sms_webhook_token"
	fileAuthSMTPHost                  = "auth_smtp_host"
	fileAuthSMTPPort                  = "auth_smtp_port"
	fileAuthSMTPFrom                  = "auth_smtp_from"
	fileAuthSMTPUsername              = "auth_smtp_username"
	fileAuthSMTPPassword              = "auth_smtp_password"
	fileAuthSMTPTLSMode               = "auth_smtp_tls_mode"
	fileAuthSMTPTLSServerName         = "auth_smtp_tls_server_name"
	fileAuthSMTPTimeout               = "auth_smtp_timeout"
	fileAuthPasswordResetURL          = "auth_password_reset_url"

	fileLegacyNotificationBaseURL = "notification_base_url"
	fileLegacyNotificationToken   = "notification_service_token"
	fileLegacyPasswordResetURL    = "password_reset_url"
)

// RuntimeNotifierConfig is the resolved production notifier gateway
// configuration for Auth email-verification, password-reset, and mobile-OTP
// delivery. Enabled is true when any notifier-related key was configured;
// BuildWave5MountOptions then requires the complete SMTP + webhook gateway.
type RuntimeNotifierConfig struct {
	Enabled bool

	SMTPHost          string
	SMTPPort          int
	SMTPFrom          string
	SMTPUsername      string
	SMTPPassword      string
	SMTPTLSMode       string
	SMTPTLSServerName string
	SMTPTimeout       time.Duration
	PasswordResetURL  string

	WebhookBaseURL    string
	WebhookToken      string
	SMSWebhookBaseURL string
	SMSWebhookToken   string
}

func (c RuntimeNotifierConfig) hasAny() bool {
	return strings.TrimSpace(c.SMTPHost) != "" ||
		c.SMTPPort != 0 ||
		strings.TrimSpace(c.SMTPFrom) != "" ||
		strings.TrimSpace(c.SMTPUsername) != "" ||
		strings.TrimSpace(c.SMTPPassword) != "" ||
		strings.TrimSpace(c.SMTPTLSMode) != "" ||
		strings.TrimSpace(c.SMTPTLSServerName) != "" ||
		c.SMTPTimeout != 0 ||
		strings.TrimSpace(c.PasswordResetURL) != "" ||
		strings.TrimSpace(c.WebhookBaseURL) != "" ||
		strings.TrimSpace(c.WebhookToken) != "" ||
		strings.TrimSpace(c.SMSWebhookBaseURL) != "" ||
		strings.TrimSpace(c.SMSWebhookToken) != ""
}

// resolveNotifierSetting resolves one notifier setting with env-over-file
// precedence across canonical and legacy aliases: canonical env, alias env,
// canonical file, alias file.
func resolveNotifierSetting(file map[string]string, envKeys, fileKeys []string) string {
	for _, envKey := range envKeys {
		if envKey == "" {
			continue
		}
		if raw := os.Getenv(envKey); raw != "" {
			return strings.TrimSpace(raw)
		}
	}
	for _, fileKey := range fileKeys {
		if fileKey == "" {
			continue
		}
		if raw := file[fileKey]; raw != "" {
			return strings.TrimSpace(raw)
		}
	}
	return ""
}

func loadRuntimeNotifierConfig(file map[string]string) (RuntimeNotifierConfig, error) {
	var cfg RuntimeNotifierConfig
	cfg.SMTPHost = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPHost}, []string{fileAuthSMTPHost})
	portRaw := resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPPort}, []string{fileAuthSMTPPort})
	cfg.SMTPFrom = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPFrom}, []string{fileAuthSMTPFrom})
	cfg.SMTPUsername = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPUsername}, []string{fileAuthSMTPUsername})
	cfg.SMTPPassword = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPPassword}, []string{fileAuthSMTPPassword})
	cfg.SMTPTLSMode = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPTLSMode}, []string{fileAuthSMTPTLSMode})
	cfg.SMTPTLSServerName = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPTLSServerName}, []string{fileAuthSMTPTLSServerName})
	timeoutRaw := resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPTimeout}, []string{fileAuthSMTPTimeout})
	cfg.PasswordResetURL = resolveNotifierSetting(file,
		[]string{notifier.EnvSMTPResetURL, legacyEnvPasswordResetURL},
		[]string{fileAuthPasswordResetURL, fileLegacyPasswordResetURL})
	cfg.WebhookBaseURL = resolveNotifierSetting(file,
		[]string{notifier.EnvNotifierWebhookBaseURL, legacyEnvNotificationBaseURL},
		[]string{fileAuthNotifierWebhookBaseURL, fileLegacyNotificationBaseURL})
	cfg.WebhookToken = resolveNotifierSetting(file,
		[]string{notifier.EnvNotifierWebhookToken, legacyEnvNotificationToken},
		[]string{fileAuthNotifierWebhookToken, fileLegacyNotificationToken})
	cfg.SMSWebhookBaseURL = resolveNotifierSetting(file,
		[]string{notifier.EnvNotifierSMSWebhookBaseURL}, []string{fileAuthNotifierSMSWebhookBaseURL})
	cfg.SMSWebhookToken = resolveNotifierSetting(file,
		[]string{notifier.EnvNotifierSMSWebhookToken}, []string{fileAuthNotifierSMSWebhookToken})

	if !cfg.hasAny() && strings.TrimSpace(portRaw) == "" && strings.TrimSpace(timeoutRaw) == "" {
		return RuntimeNotifierConfig{}, nil
	}
	cfg.Enabled = true

	if raw := strings.TrimSpace(portRaw); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil || port < 1 || port > 65535 {
			return RuntimeNotifierConfig{}, fmt.Errorf(
				"auth config: %s (%s) must be an integer port between 1 and 65535",
				fileAuthSMTPPort, notifier.EnvSMTPPort)
		}
		cfg.SMTPPort = port
	}
	if raw := strings.TrimSpace(timeoutRaw); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil || timeout <= 0 {
			return RuntimeNotifierConfig{}, fmt.Errorf(
				"auth config: %s (%s) must be a positive Go duration",
				fileAuthSMTPTimeout, notifier.EnvSMTPTimeout)
		}
		cfg.SMTPTimeout = timeout
	}
	return cfg, nil
}

func buildNotifierGateway(cfg RuntimeNotifierConfig) (*notifier.Gateway, error) {
	if strings.TrimSpace(cfg.SMTPHost) == "" {
		return nil, fmt.Errorf("notifier: SMTP host is required (%s)", notifier.EnvSMTPHost)
	}
	if strings.TrimSpace(cfg.SMTPFrom) == "" {
		return nil, fmt.Errorf("notifier: SMTP from address is required (%s)", notifier.EnvSMTPFrom)
	}
	if strings.TrimSpace(cfg.WebhookBaseURL) == "" {
		return nil, fmt.Errorf("notifier: %s is required", notifier.EnvNotifierWebhookBaseURL)
	}
	if strings.TrimSpace(cfg.WebhookToken) == "" {
		return nil, fmt.Errorf("notifier: %s is required", notifier.EnvNotifierWebhookToken)
	}
	if cfg.SMTPPort < 0 || cfg.SMTPPort > 65535 {
		return nil, fmt.Errorf("notifier: %s must be between 1 and 65535", notifier.EnvSMTPPort)
	}
	if cfg.SMTPTimeout < 0 {
		return nil, fmt.Errorf("notifier: %s must not be negative", notifier.EnvSMTPTimeout)
	}
	lookup := func(key string) (string, bool) {
		var value string
		switch key {
		case notifier.EnvSMTPHost:
			value = cfg.SMTPHost
		case notifier.EnvSMTPPort:
			if cfg.SMTPPort > 0 {
				value = strconv.Itoa(cfg.SMTPPort)
			}
		case notifier.EnvSMTPFrom:
			value = cfg.SMTPFrom
		case notifier.EnvSMTPUsername:
			value = cfg.SMTPUsername
		case notifier.EnvSMTPPassword:
			value = cfg.SMTPPassword
		case notifier.EnvSMTPTLSMode:
			value = cfg.SMTPTLSMode
		case notifier.EnvSMTPTLSServerName:
			value = cfg.SMTPTLSServerName
		case notifier.EnvSMTPTimeout:
			if cfg.SMTPTimeout > 0 {
				value = cfg.SMTPTimeout.String()
			}
		case notifier.EnvSMTPResetURL:
			value = cfg.PasswordResetURL
		case notifier.EnvNotifierWebhookBaseURL:
			value = cfg.WebhookBaseURL
		case notifier.EnvNotifierWebhookToken:
			value = cfg.WebhookToken
		case notifier.EnvNotifierSMSWebhookBaseURL:
			value = cfg.SMSWebhookBaseURL
		case notifier.EnvNotifierSMSWebhookToken:
			value = cfg.SMSWebhookToken
		default:
			return "", false
		}
		return value, value != ""
	}
	gateway, err := notifier.GatewayFromEnv(lookup)
	if err != nil {
		return nil, err
	}
	return gateway, nil
}
