package notifier

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// WebhookConfig configures the internal notification gateway client.
// BaseURL and ServiceToken are required; an empty ResetURL derives the
// reset link from the event recovery host.
type WebhookConfig struct {
	BaseURL      string
	ServiceToken string
	ResetURL     string
	HTTPClient   *http.Client
}

// Webhook posts Auth notification payloads to an internal notification
// gateway endpoint (POST {BaseURL}/v1/internal/notifications/send).
type Webhook struct {
	baseURL      string
	serviceToken string
	resetURL     string
	client       *http.Client
}

// NewWebhook validates configuration and builds the webhook notifier.
func NewWebhook(cfg WebhookConfig) (*Webhook, error) {
	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	token := strings.TrimSpace(cfg.ServiceToken)
	if base == "" || token == "" {
		return nil, errors.New("notifier: webhook base URL and service token are required")
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("notifier: webhook base URL must be an absolute http(s) URL")
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &Webhook{
		baseURL: base, serviceToken: token,
		resetURL: strings.TrimSpace(cfg.ResetURL), client: client,
	}, nil
}

func (w *Webhook) post(ctx context.Context, applicationID string, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("notifier: encode payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.baseURL+"/v1/internal/notifications/send", bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("notifier: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Application-ID", applicationID)
	req.Header.Set("X-Internal-Service-Token", w.serviceToken)
	resp, err := w.client.Do(req)
	if err != nil {
		return fmt.Errorf("notifier: webhook request failed: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 8<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("notifier: webhook rejected notification with HTTP %d", resp.StatusCode)
	}
	return nil
}

// SendEmailVerification posts the email verification code payload.
func (w *Webhook) SendEmailVerification(ctx context.Context, event EmailVerification) error {
	payload := map[string]any{
		"idempotency_key": "auth-email-verification-" + event.ApplicationID + "-" + event.AccountID + "-" + event.VerificationRef,
		"channel":         "email",
		"class":           "transactional",
		"topic":           "auth.email_verification",
		"recipient":       map[string]any{"email": event.Email},
		"metadata": map[string]any{
			"source":           "auth",
			"event_type":       "auth.email_verification.resend",
			"app_slug":         event.AppSlug,
			"account_id":       event.AccountID,
			"verification_ref": event.VerificationRef,
			"purpose":          event.Purpose,
		},
		"template_id": "auth.email_verification",
		"template_variables": map[string]any{
			"verification_code": event.Code,
			"verification_ref":  event.VerificationRef,
			"expires_at":        event.ExpiresAt.UTC().Format(time.RFC3339),
		},
	}
	return w.post(ctx, event.ApplicationID, payload)
}

// SendPasswordReset posts the reset link payload.
func (w *Webhook) SendPasswordReset(ctx context.Context, event PasswordReset) error {
	link, err := w.buildResetLink(event)
	if err != nil {
		return err
	}
	payload := map[string]any{
		"idempotency_key": passwordResetKey(event),
		"channel":         "email",
		"class":           "transactional",
		"topic":           "auth.password_reset",
		"recipient":       map[string]any{"email": event.Email},
		"metadata": map[string]any{
			"source":           "auth",
			"event_type":       "auth.password_reset.requested",
			"application_slug": event.ApplicationSlug,
			"user_id":          event.AccountID,
		},
		"template_id": "auth.password_reset",
		"template_variables": map[string]any{
			"reset_link": link,
			"expires_at": event.ExpiresAt.UTC().Format(time.RFC3339),
		},
	}
	return w.post(ctx, event.ApplicationID, payload)
}

// SendMobileOTP posts the mobile one-time code payload.
func (w *Webhook) SendMobileOTP(ctx context.Context, event MobileOTP) error {
	payload := map[string]any{
		"idempotency_key": "auth-mobile-otp-" + event.TenantID + "-" + event.ClientID + "-" + event.Phone + "-" + event.ExpiresAt.UTC().Format("20060102150405"),
		"channel":         "sms",
		"class":           "transactional",
		"topic":           "auth.mobile_otp",
		"recipient":       map[string]any{"phone": event.Phone},
		"metadata": map[string]any{
			"source":         "auth",
			"event_type":     "auth.mobile.otp",
			"application_id": event.ApplicationID,
			"client_id":      event.ClientID,
		},
		"template_id": "auth.mobile_otp",
		"template_variables": map[string]any{
			"otp_code":   event.Code,
			"expires_at": event.ExpiresAt.UTC().Format(time.RFC3339),
		},
	}
	return w.post(ctx, event.ApplicationID, payload)
}

func passwordResetKey(event PasswordReset) string {
	sum := sha256.Sum256([]byte(event.Token))
	return "auth-password-reset-" + event.ApplicationID + "-" + event.AccountID + "-" +
		event.ExpiresAt.UTC().Format("20060102150405") + "-" + hex.EncodeToString(sum[:])[:16]
}

func (w *Webhook) buildResetLink(event PasswordReset) (string, error) {
	return buildResetLink(w.resetURL, event)
}

func buildResetLink(configuredURL string, event PasswordReset) (string, error) {
	base := configuredURL
	if event.RecoveryHost != "" {
		if strings.ContainsAny(event.RecoveryHost, "/:@?#\\") {
			return "", errors.New("notifier: invalid recovery host")
		}
		base = "https://" + event.RecoveryHost + "/reset-password"
	}
	if base == "" {
		return "", errors.New("notifier: password reset URL is not configured")
	}
	replacements := map[string]string{
		"{reset_ref}": url.QueryEscape(event.ResetRef),
		"{token}":     url.QueryEscape(event.Token),
	}
	replaced := base
	for key, value := range replacements {
		replaced = strings.ReplaceAll(replaced, key, value)
	}
	if replaced != base {
		return replaced, nil
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return "", errors.New("notifier: invalid reset URL")
	}
	query := parsed.Query()
	query.Set("reset_ref", event.ResetRef)
	query.Set("token", event.Token)
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}
