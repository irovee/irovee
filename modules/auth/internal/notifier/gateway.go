package notifier

// Routing gateway that combines the production SMTP sender with the internal
// notification webhook:
//   - email verification and password reset fan out to SMTP email AND the
//     email webhook;
//   - mobile OTP goes only to the SMS webhook (a dedicated SMS webhook when
//     configured, otherwise the shared webhook, whose payload uses channel=sms).
//
// Both destinations are attempted for fan-out; failures are propagated as a
// joined error with secret/token values redacted. Configuration fails closed
// and constructors perform no network I/O.
//
// Environment keys (loaded by LoadGatewayFromEnv / GatewayFromEnv):
//   IROVEE_AUTH_SMTP_*                          see smtp.go
//   IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL       required notification webhook base URL
//   IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN          required notification webhook service token
//   IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL   optional dedicated SMS webhook base URL
//   IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN      optional dedicated SMS webhook token
//                                               (must be configured with its base URL)

import (
	"context"
	"errors"
	"fmt"
	"os"
)

const (
	EnvNotifierWebhookBaseURL    = "IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL"
	EnvNotifierWebhookToken      = "IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN"
	EnvNotifierSMSWebhookBaseURL = "IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL"
	EnvNotifierSMSWebhookToken   = "IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN"
)

// GatewayConfig configures the routing gateway. Email and Password are
// normally the same *SMTP instance. Webhook is required; SMSWebhook is
// optional and defaults to Webhook.
type GatewayConfig struct {
	Email      EmailVerificationNotifier
	Password   PasswordResetNotifier
	Webhook    *Webhook
	SMSWebhook *Webhook
}

// Gateway routes Auth notifications to email and webhook channels.
type Gateway struct {
	email      EmailVerificationNotifier
	password   PasswordResetNotifier
	webhook    *Webhook
	smsWebhook *Webhook
}

// NewGateway validates configuration and builds the routing gateway.
func NewGateway(cfg GatewayConfig) (*Gateway, error) {
	if cfg.Email == nil {
		return nil, errors.New("notifier: gateway email notifier is required")
	}
	if cfg.Password == nil {
		return nil, errors.New("notifier: gateway password reset notifier is required")
	}
	if cfg.Webhook == nil {
		return nil, errors.New("notifier: gateway webhook is required")
	}
	sms := cfg.SMSWebhook
	if sms == nil {
		sms = cfg.Webhook
	}
	return &Gateway{
		email:      cfg.Email,
		password:   cfg.Password,
		webhook:    cfg.Webhook,
		smsWebhook: sms,
	}, nil
}

// SendEmailVerification fans out to SMTP email and the email webhook.
func (g *Gateway) SendEmailVerification(ctx context.Context, event EmailVerification) error {
	if g == nil {
		return errors.New("notifier: gateway is not configured")
	}
	var errs []error
	if err := g.email.SendEmailVerification(ctx, event); err != nil {
		errs = append(errs, redactSecrets(fmt.Errorf("notifier: gateway email verification email: %w", err), event.Code, event.VerificationRef))
	}
	if err := g.webhook.SendEmailVerification(ctx, event); err != nil {
		errs = append(errs, redactSecrets(fmt.Errorf("notifier: gateway email verification webhook: %w", err), event.Code, event.VerificationRef))
	}
	return errors.Join(errs...)
}

// SendPasswordReset fans out to SMTP email and the email webhook.
func (g *Gateway) SendPasswordReset(ctx context.Context, event PasswordReset) error {
	if g == nil {
		return errors.New("notifier: gateway is not configured")
	}
	var errs []error
	if err := g.password.SendPasswordReset(ctx, event); err != nil {
		errs = append(errs, redactSecrets(fmt.Errorf("notifier: gateway password reset email: %w", err), event.Token, event.ResetRef))
	}
	if err := g.webhook.SendPasswordReset(ctx, event); err != nil {
		errs = append(errs, redactSecrets(fmt.Errorf("notifier: gateway password reset webhook: %w", err), event.Token, event.ResetRef))
	}
	return errors.Join(errs...)
}

// SendMobileOTP routes only to the SMS webhook (never SMTP email).
func (g *Gateway) SendMobileOTP(ctx context.Context, event MobileOTP) error {
	if g == nil {
		return errors.New("notifier: gateway is not configured")
	}
	if err := g.smsWebhook.SendMobileOTP(ctx, event); err != nil {
		return redactSecrets(fmt.Errorf("notifier: gateway mobile OTP webhook: %w", err), event.Code)
	}
	return nil
}

// GatewayFromEnv parses SMTP and webhook configuration from lookup using the
// documented env keys and builds the routing gateway. Partial or invalid
// configuration fails closed; errors name keys and never include secret values.
func GatewayFromEnv(lookup func(string) (string, bool)) (*Gateway, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	smtpCfg, err := SMTPConfigFromEnv(lookup)
	if err != nil {
		return nil, err
	}
	smtp, err := NewSMTP(smtpCfg)
	if err != nil {
		return nil, err
	}
	baseURL := envLookupValue(lookup, EnvNotifierWebhookBaseURL)
	token := envLookupValue(lookup, EnvNotifierWebhookToken)
	if baseURL == "" || token == "" {
		missing := EnvNotifierWebhookBaseURL
		if baseURL != "" {
			missing = EnvNotifierWebhookToken
		}
		return nil, fmt.Errorf("notifier: %s is required", missing)
	}
	webhook, err := NewWebhook(WebhookConfig{
		BaseURL: baseURL, ServiceToken: token, ResetURL: smtpCfg.ResetURL,
	})
	if err != nil {
		return nil, err
	}
	var smsWebhook *Webhook
	smsBase := envLookupValue(lookup, EnvNotifierSMSWebhookBaseURL)
	smsToken := envLookupValue(lookup, EnvNotifierSMSWebhookToken)
	if smsBase != "" || smsToken != "" {
		if smsBase == "" {
			return nil, fmt.Errorf("notifier: %s is required", EnvNotifierSMSWebhookBaseURL)
		}
		if smsToken == "" {
			return nil, fmt.Errorf("notifier: %s is required", EnvNotifierSMSWebhookToken)
		}
		smsWebhook, err = NewWebhook(WebhookConfig{
			BaseURL: smsBase, ServiceToken: smsToken, ResetURL: smtpCfg.ResetURL,
		})
		if err != nil {
			return nil, err
		}
	}
	return NewGateway(GatewayConfig{
		Email: smtp, Password: smtp, Webhook: webhook, SMSWebhook: smsWebhook,
	})
}

// LoadGatewayFromEnv reads gateway configuration from the process environment.
func LoadGatewayFromEnv() (*Gateway, error) {
	return GatewayFromEnv(os.LookupEnv)
}

var (
	_ EmailVerificationNotifier = (*Gateway)(nil)
	_ PasswordResetNotifier     = (*Gateway)(nil)
	_ MobileOTPNotifier         = (*Gateway)(nil)
)
