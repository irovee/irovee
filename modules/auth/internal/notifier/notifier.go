// Package notifier defines the outbound notification port for Auth
// email-verification, password-reset, and mobile-OTP ceremonies.
//
// It exposes a no-op implementation, an in-memory recorder for tests, a
// production SMTP sender for verification/reset email (smtp.go), a strict
// webhook client that posts a documented JSON payload to an internal
// notification gateway (webhook.go), and a routing gateway (gateway.go) that
// fans verification/reset out to SMTP email plus the email webhook and routes
// mobile OTP to the SMS webhook. Constructors perform no network I/O; empty or
// malformed configuration fails closed.
//
// Production environment keys (see smtp.go and gateway.go for full docs):
//
//	IROVEE_AUTH_SMTP_HOST              required SMTP host
//	IROVEE_AUTH_SMTP_PORT              SMTP port (default 587)
//	IROVEE_AUTH_SMTP_FROM              required RFC 5322 From address
//	IROVEE_AUTH_SMTP_USERNAME          optional SMTP AUTH username
//	IROVEE_AUTH_SMTP_PASSWORD          optional SMTP AUTH password (paired with username)
//	IROVEE_AUTH_SMTP_TLS_MODE          none | starttls | implicit (default starttls)
//	IROVEE_AUTH_SMTP_TLS_SERVER_NAME   optional TLS server name override
//	IROVEE_AUTH_SMTP_TIMEOUT           positive duration (default 10s)
//	IROVEE_AUTH_PASSWORD_RESET_URL     optional reset link base URL
//	IROVEE_AUTH_NOTIFIER_WEBHOOK_BASE_URL   required notification webhook base URL
//	IROVEE_AUTH_NOTIFIER_WEBHOOK_TOKEN      required notification webhook service token
//	IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_BASE_URL optional dedicated SMS webhook base URL
//	IROVEE_AUTH_NOTIFIER_SMS_WEBHOOK_TOKEN    optional dedicated SMS webhook token
package notifier

import (
	"context"
	"sync"
	"time"
)

// EmailVerification is the outbound email-verification message.
type EmailVerification struct {
	ApplicationID   string
	AppSlug         string
	RealmID         string
	AccountID       string
	VerificationRef string
	Email           string
	Code            string
	Purpose         string
	ExpiresAt       time.Time
}

// PasswordReset is the outbound password-reset message. Token is the
// single-use raw secret handed to the delivery channel; it is never
// logged by clients.
type PasswordReset struct {
	ApplicationID   string
	ApplicationSlug string
	RealmID         string
	TenantID        string
	AccountID       string
	Email           string
	ResetRef        string
	Token           string
	RecoveryHost    string
	ExpiresAt       time.Time
}

// MobileOTP is the outbound phone one-time-code message.
type MobileOTP struct {
	TenantID      string
	ApplicationID string
	ClientID      string
	Phone         string
	Code          string
	ExpiresAt     time.Time
}

// EmailVerificationNotifier delivers verification codes.
type EmailVerificationNotifier interface {
	SendEmailVerification(context.Context, EmailVerification) error
}

// PasswordResetNotifier delivers password-reset links/tokens.
type PasswordResetNotifier interface {
	SendPasswordReset(context.Context, PasswordReset) error
}

// MobileOTPNotifier delivers phone OTPs.
type MobileOTPNotifier interface {
	SendMobileOTP(context.Context, MobileOTP) error
}

// Noop implements every notifier interface without side effects. It is
// the safe default when no delivery provider is configured.
type Noop struct{}

// NewNoop returns a Noop notifier.
func NewNoop() Noop { return Noop{} }

func (Noop) SendEmailVerification(context.Context, EmailVerification) error { return nil }
func (Noop) SendPasswordReset(context.Context, PasswordReset) error         { return nil }
func (Noop) SendMobileOTP(context.Context, MobileOTP) error                 { return nil }

// Recorder is a concurrency-safe in-memory notifier for tests. It
// captures every event and can be configured to fail each channel with
// a fixed error so failure handling is provable.
type Recorder struct {
	mu             sync.Mutex
	EmailVerified  []EmailVerification
	PasswordResets []PasswordReset
	MobileOTPs     []MobileOTP
	FailEmail      error
	FailPassword   error
	FailMobile     error
}

// NewRecorder returns an empty Recorder.
func NewRecorder() *Recorder { return &Recorder{} }

// LastEmailVerification returns the most recently captured email
// verification event (zero value when none).
func (r *Recorder) LastEmailVerification() EmailVerification {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.EmailVerified) == 0 {
		return EmailVerification{}
	}
	return r.EmailVerified[len(r.EmailVerified)-1]
}

// LastPasswordReset returns the most recently captured reset event.
func (r *Recorder) LastPasswordReset() PasswordReset {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.PasswordResets) == 0 {
		return PasswordReset{}
	}
	return r.PasswordResets[len(r.PasswordResets)-1]
}

// LastMobileOTP returns the most recently captured mobile OTP event.
func (r *Recorder) LastMobileOTP() MobileOTP {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.MobileOTPs) == 0 {
		return MobileOTP{}
	}
	return r.MobileOTPs[len(r.MobileOTPs)-1]
}

// SetFailures configures per-channel delivery failures.
func (r *Recorder) SetFailures(emailErr, passwordErr, mobileErr error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.FailEmail = emailErr
	r.FailPassword = passwordErr
	r.FailMobile = mobileErr
}

func (r *Recorder) SendEmailVerification(_ context.Context, event EmailVerification) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.EmailVerified = append(r.EmailVerified, event)
	return r.FailEmail
}

func (r *Recorder) SendPasswordReset(_ context.Context, event PasswordReset) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.PasswordResets = append(r.PasswordResets, event)
	return r.FailPassword
}

func (r *Recorder) SendMobileOTP(_ context.Context, event MobileOTP) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.MobileOTPs = append(r.MobileOTPs, event)
	return r.FailMobile
}
