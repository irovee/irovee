package notifier

// Production SMTP email adapter for Auth email-verification and
// password-reset ceremonies.
//
// Configuration is validated fail-closed at construction and performs no
// network I/O and no authentication. Dialing is injectable for tests through
// SMTPConfig.Dialer. Errors redact configured SMTP credentials and message
// secrets (verification codes, reset tokens) before being returned.
//
// Environment keys (loaded by LoadSMTPConfigFromEnv / GatewayFromEnv):
//   IROVEE_AUTH_SMTP_HOST              required SMTP host
//   IROVEE_AUTH_SMTP_PORT              SMTP port (default 587; 1-65535)
//   IROVEE_AUTH_SMTP_FROM              required RFC 5322 From address
//   IROVEE_AUTH_SMTP_USERNAME          optional SMTP AUTH username
//   IROVEE_AUTH_SMTP_PASSWORD          optional SMTP AUTH password (required with username)
//   IROVEE_AUTH_SMTP_TLS_MODE          none | starttls | implicit (default starttls)
//   IROVEE_AUTH_SMTP_TLS_SERVER_NAME   optional TLS server name override (default host)
//   IROVEE_AUTH_SMTP_TIMEOUT           positive Go duration (default 10s)
//   IROVEE_AUTH_PASSWORD_RESET_URL     optional reset link base URL; placeholders
//                                      {reset_ref} and {token} are replaced, otherwise
//                                      reset_ref/token query parameters are appended

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	EnvSMTPHost          = "IROVEE_AUTH_SMTP_HOST"
	EnvSMTPPort          = "IROVEE_AUTH_SMTP_PORT"
	EnvSMTPFrom          = "IROVEE_AUTH_SMTP_FROM"
	EnvSMTPUsername      = "IROVEE_AUTH_SMTP_USERNAME"
	EnvSMTPPassword      = "IROVEE_AUTH_SMTP_PASSWORD"
	EnvSMTPTLSMode       = "IROVEE_AUTH_SMTP_TLS_MODE"
	EnvSMTPTLSServerName = "IROVEE_AUTH_SMTP_TLS_SERVER_NAME"
	EnvSMTPTimeout       = "IROVEE_AUTH_SMTP_TIMEOUT"
	EnvSMTPResetURL      = "IROVEE_AUTH_PASSWORD_RESET_URL"

	SMTPTLSModeNone     = "none"
	SMTPTLSModeSTARTTLS = "starttls"
	SMTPTLSModeImplicit = "implicit"

	defaultSMTPPort    = 587
	defaultSMTPTimeout = 10 * time.Second
)

// SMTPDialer dials an SMTP connection. Tests inject a fake dialer; production
// defaults to net.Dialer.
type SMTPDialer interface {
	DialContext(ctx context.Context, network, addr string) (net.Conn, error)
}

// SMTPDialerFunc adapts a function to SMTPDialer.
type SMTPDialerFunc func(ctx context.Context, network, addr string) (net.Conn, error)

// DialContext implements SMTPDialer.
func (fn SMTPDialerFunc) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if fn == nil {
		return nil, errors.New("notifier: SMTP dialer is not configured")
	}
	return fn(ctx, network, addr)
}

// SMTPConfig configures the SMTP email sender.
type SMTPConfig struct {
	Host          string
	Port          int
	From          string
	Username      string
	Password      string
	TLSMode       string
	TLSServerName string
	Timeout       time.Duration
	ResetURL      string
	// TLSConfig optionally overrides the TLS configuration (tests/local).
	// When nil a TLS 1.2+ config with ServerName is built.
	TLSConfig *tls.Config
	// Dialer optionally replaces the TCP dialer (tests).
	Dialer SMTPDialer
	// Now optionally overrides the Date header clock (tests).
	Now func() time.Time
}

// SMTP implements EmailVerificationNotifier and PasswordResetNotifier over
// SMTP with strict TLS/auth configuration.
type SMTP struct {
	host        string
	port        int
	fromAddress string
	fromHeader  string
	username    string
	password    string
	tlsMode     string
	tlsConfig   *tls.Config
	timeout     time.Duration
	resetURL    string
	dialer      SMTPDialer
	now         func() time.Time
}

// NewSMTP validates configuration and builds the SMTP sender. It performs no
// network I/O and never includes credentials in validation errors.
func NewSMTP(cfg SMTPConfig) (*SMTP, error) {
	normalized, tlsCfg, err := normalizeSMTPConfig(cfg)
	if err != nil {
		return nil, err
	}
	parsed, err := mail.ParseAddress(normalized.From)
	if err != nil || strings.TrimSpace(parsed.Address) == "" {
		return nil, errors.New("notifier: SMTP from address is invalid")
	}
	now := normalized.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &SMTP{
		host:        normalized.Host,
		port:        normalized.Port,
		fromAddress: parsed.Address,
		fromHeader:  parsed.String(),
		username:    normalized.Username,
		password:    normalized.Password,
		tlsMode:     normalized.TLSMode,
		tlsConfig:   tlsCfg,
		timeout:     normalized.Timeout,
		resetURL:    normalized.ResetURL,
		dialer:      normalized.Dialer,
		now:         now,
	}, nil
}

func normalizeSMTPConfig(cfg SMTPConfig) (SMTPConfig, *tls.Config, error) {
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.From = strings.TrimSpace(cfg.From)
	cfg.Username = strings.TrimSpace(cfg.Username)
	cfg.Password = strings.TrimSpace(cfg.Password)
	cfg.TLSMode = strings.ToLower(strings.TrimSpace(cfg.TLSMode))
	cfg.TLSServerName = strings.TrimSpace(cfg.TLSServerName)
	cfg.ResetURL = strings.TrimSpace(cfg.ResetURL)

	if cfg.Host == "" {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP host is required")
	}
	if strings.ContainsAny(cfg.Host, " \t\r\n/\\") || strings.ContainsAny(cfg.Host, "\x00") {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP host is invalid")
	}
	if cfg.Port == 0 {
		cfg.Port = defaultSMTPPort
	}
	if cfg.Port < 1 || cfg.Port > 65535 {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP port must be between 1 and 65535")
	}
	if cfg.From == "" {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP from address is required")
	}
	if _, err := mail.ParseAddress(cfg.From); err != nil {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP from address is invalid")
	}
	if (cfg.Username == "") != (cfg.Password == "") {
		return SMTPConfig{}, nil, fmt.Errorf("notifier: %s and %s must be configured together", EnvSMTPUsername, EnvSMTPPassword)
	}
	if cfg.TLSMode == "" {
		cfg.TLSMode = SMTPTLSModeSTARTTLS
	}
	switch cfg.TLSMode {
	case SMTPTLSModeNone, SMTPTLSModeSTARTTLS, SMTPTLSModeImplicit:
	default:
		return SMTPConfig{}, nil, fmt.Errorf("notifier: %s must be one of none, starttls, implicit", EnvSMTPTLSMode)
	}
	if cfg.Timeout < 0 {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP timeout must not be negative")
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = defaultSMTPTimeout
	}
	if cfg.TLSServerName == "" {
		cfg.TLSServerName = cfg.Host
	}
	if strings.ContainsAny(cfg.TLSServerName, " \t\r\n\x00") {
		return SMTPConfig{}, nil, errors.New("notifier: SMTP TLS server name is invalid")
	}
	if cfg.ResetURL != "" {
		parsed, err := url.Parse(cfg.ResetURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			return SMTPConfig{}, nil, errors.New("notifier: SMTP reset URL must be an absolute http(s) URL")
		}
	}
	var tlsCfg *tls.Config
	if cfg.TLSConfig != nil {
		tlsCfg = cfg.TLSConfig.Clone()
		if tlsCfg.ServerName == "" {
			tlsCfg.ServerName = cfg.TLSServerName
		}
		if tlsCfg.MinVersion == 0 {
			tlsCfg.MinVersion = tls.VersionTLS12
		}
	} else {
		tlsCfg = &tls.Config{ServerName: cfg.TLSServerName, MinVersion: tls.VersionTLS12}
	}
	return cfg, tlsCfg, nil
}

func envLookupValue(lookup func(string) (string, bool), key string) string {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	value, ok := lookup(key)
	if !ok {
		return ""
	}
	return strings.TrimSpace(value)
}

// SMTPConfigFromEnv parses SMTP configuration from lookup using the documented
// IROVEE_AUTH_SMTP_* / IROVEE_AUTH_PASSWORD_RESET_URL keys. Missing or
// malformed configuration fails closed; errors name keys, never secret values.
func SMTPConfigFromEnv(lookup func(string) (string, bool)) (SMTPConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	cfg := SMTPConfig{
		Host:          envLookupValue(lookup, EnvSMTPHost),
		From:          envLookupValue(lookup, EnvSMTPFrom),
		Username:      envLookupValue(lookup, EnvSMTPUsername),
		Password:      envLookupValue(lookup, EnvSMTPPassword),
		TLSMode:       envLookupValue(lookup, EnvSMTPTLSMode),
		TLSServerName: envLookupValue(lookup, EnvSMTPTLSServerName),
		ResetURL:      envLookupValue(lookup, EnvSMTPResetURL),
	}
	if raw := envLookupValue(lookup, EnvSMTPPort); raw != "" {
		port, err := strconv.Atoi(raw)
		if err != nil {
			return SMTPConfig{}, fmt.Errorf("notifier: %s must be an integer port", EnvSMTPPort)
		}
		cfg.Port = port
	}
	if raw := envLookupValue(lookup, EnvSMTPTimeout); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil || timeout <= 0 {
			return SMTPConfig{}, fmt.Errorf("notifier: %s must be a positive Go duration", EnvSMTPTimeout)
		}
		cfg.Timeout = timeout
	}
	normalized, _, err := normalizeSMTPConfig(cfg)
	if err != nil {
		return SMTPConfig{}, err
	}
	return normalized, nil
}

// LoadSMTPConfigFromEnv reads SMTP configuration from the process environment.
func LoadSMTPConfigFromEnv() (SMTPConfig, error) {
	return SMTPConfigFromEnv(os.LookupEnv)
}

// SendEmailVerification renders and sends the verification code email.
func (s *SMTP) SendEmailVerification(ctx context.Context, event EmailVerification) error {
	if s == nil {
		return errors.New("notifier: SMTP notifier is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("notifier: email verification cancelled: %w", err)
	}
	recipient, err := mail.ParseAddress(strings.TrimSpace(event.Email))
	if err != nil || strings.TrimSpace(recipient.Address) == "" {
		return errors.New("notifier: email verification recipient email is invalid")
	}
	body := renderEmailVerification(event)
	if err := s.send(ctx, recipient.Address, "Verify your email", body, event.Code, event.VerificationRef); err != nil {
		return fmt.Errorf("notifier: send email verification: %w", err)
	}
	return nil
}

// SendPasswordReset renders and sends the password-reset link/token email.
func (s *SMTP) SendPasswordReset(ctx context.Context, event PasswordReset) error {
	if s == nil {
		return errors.New("notifier: SMTP notifier is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("notifier: password reset cancelled: %w", err)
	}
	recipient, err := mail.ParseAddress(strings.TrimSpace(event.Email))
	if err != nil || strings.TrimSpace(recipient.Address) == "" {
		return errors.New("notifier: password reset recipient email is invalid")
	}
	link, err := buildResetLink(s.resetURL, event)
	if err != nil {
		return err
	}
	body := renderPasswordReset(event, link)
	if err := s.send(ctx, recipient.Address, "Reset your password", body, event.Token, event.ResetRef); err != nil {
		return fmt.Errorf("notifier: send password reset: %w", err)
	}
	return nil
}

func renderEmailVerification(event EmailVerification) string {
	var b strings.Builder
	b.WriteString("Your email verification code is: ")
	b.WriteString(strings.TrimSpace(event.Code))
	b.WriteString("\n\n")
	if ref := strings.TrimSpace(event.VerificationRef); ref != "" {
		b.WriteString("Verification reference: ")
		b.WriteString(ref)
		b.WriteString("\n")
	}
	if purpose := strings.TrimSpace(event.Purpose); purpose != "" {
		b.WriteString("Purpose: ")
		b.WriteString(purpose)
		b.WriteString("\n")
	}
	b.WriteString("Expires at: ")
	b.WriteString(formatNotificationTime(event.ExpiresAt))
	b.WriteString("\n")
	return b.String()
}

func renderPasswordReset(event PasswordReset, link string) string {
	var b strings.Builder
	b.WriteString("A password reset was requested for your account.\n\n")
	b.WriteString("Reset link: ")
	b.WriteString(link)
	b.WriteString("\n")
	b.WriteString("Reset token: ")
	b.WriteString(event.Token)
	b.WriteString("\n")
	if ref := strings.TrimSpace(event.ResetRef); ref != "" {
		b.WriteString("Reset reference: ")
		b.WriteString(ref)
		b.WriteString("\n")
	}
	b.WriteString("Expires at: ")
	b.WriteString(formatNotificationTime(event.ExpiresAt))
	b.WriteString("\n")
	return b.String()
}

func formatNotificationTime(t time.Time) string {
	if t.IsZero() {
		return "unspecified"
	}
	return t.UTC().Format(time.RFC3339)
}

func (s *SMTP) send(ctx context.Context, to, subject, body string, secrets ...string) error {
	if strings.ContainsAny(to, "\r\n") {
		return errors.New("notifier: SMTP recipient address is invalid")
	}
	addr := net.JoinHostPort(s.host, strconv.Itoa(s.port))
	dialCtx := ctx
	var cancel context.CancelFunc
	if s.timeout > 0 {
		dialCtx, cancel = context.WithTimeout(ctx, s.timeout)
		defer cancel()
	}
	dialer := s.dialer
	if dialer == nil {
		dialer = &net.Dialer{Timeout: s.timeout}
	}
	conn, err := dialer.DialContext(dialCtx, "tcp", addr)
	if err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP dial failed: %w", err), secrets...)
	}
	if conn == nil {
		return errors.New("notifier: SMTP dialer returned no connection")
	}
	defer conn.Close()
	if deadline, ok := dialCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else if s.timeout > 0 {
		_ = conn.SetDeadline(time.Now().Add(s.timeout))
	}
	if s.tlsMode == SMTPTLSModeImplicit {
		tlsConn := tls.Client(conn, s.tlsConfig)
		if err := tlsConn.HandshakeContext(dialCtx); err != nil {
			return redactSecrets(fmt.Errorf("notifier: SMTP TLS handshake failed: %w", err), secrets...)
		}
		conn = tlsConn
	}
	client, err := smtp.NewClient(conn, s.host)
	if err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP client failed: %w", err), secrets...)
	}
	defer client.Close()
	if err := client.Hello("localhost"); err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP greeting failed: %w", err), secrets...)
	}
	if s.tlsMode == SMTPTLSModeSTARTTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errors.New("notifier: SMTP server does not support STARTTLS")
		}
		if err := client.StartTLS(s.tlsConfig); err != nil {
			return redactSecrets(fmt.Errorf("notifier: SMTP STARTTLS failed: %w", err), secrets...)
		}
	}
	if s.username != "" {
		auth := smtp.PlainAuth("", s.username, s.password, s.host)
		if err := client.Auth(auth); err != nil {
			return redactSecrets(fmt.Errorf("notifier: SMTP authentication failed: %w", err), s.password, s.username)
		}
	}
	if err := client.Mail(s.fromAddress); err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP MAIL FROM failed: %w", err), secrets...)
	}
	if err := client.Rcpt(to); err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP RCPT TO failed: %w", err), secrets...)
	}
	writer, err := client.Data()
	if err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP DATA failed: %w", err), secrets...)
	}
	message := buildSMTPMessage(s.fromHeader, to, subject, s.now(), body)
	if _, err := writer.Write([]byte(message)); err != nil {
		_ = writer.Close()
		return redactSecrets(fmt.Errorf("notifier: SMTP write failed: %w", err), secrets...)
	}
	if err := writer.Close(); err != nil {
		return redactSecrets(fmt.Errorf("notifier: SMTP message close failed: %w", err), secrets...)
	}
	_ = client.Quit()
	return nil
}

func buildSMTPMessage(fromHeader, to, subject string, date time.Time, body string) string {
	normalizedBody := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\r", "\n")
	normalizedBody = strings.ReplaceAll(normalizedBody, "\n", "\r\n")
	if !strings.HasSuffix(normalizedBody, "\r\n") {
		normalizedBody += "\r\n"
	}
	var b strings.Builder
	b.WriteString("From: " + fromHeader + "\r\n")
	b.WriteString("To: " + to + "\r\n")
	b.WriteString("Subject: " + subject + "\r\n")
	b.WriteString("Date: " + date.UTC().Format(time.RFC1123Z) + "\r\n")
	b.WriteString("MIME-Version: 1.0\r\n")
	b.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
	b.WriteString("Content-Transfer-Encoding: 8bit\r\n")
	b.WriteString("\r\n")
	b.WriteString(normalizedBody)
	return b.String()
}

type redactedError struct {
	message string
	err     error
}

func (e *redactedError) Error() string { return e.message }
func (e *redactedError) Unwrap() error { return e.err }

func redactSecrets(err error, secrets ...string) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	redacted := message
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret == "" {
			continue
		}
		redacted = strings.ReplaceAll(redacted, secret, "[redacted]")
	}
	if redacted == message {
		return err
	}
	return &redactedError{message: redacted, err: err}
}

var (
	_ EmailVerificationNotifier = (*SMTP)(nil)
	_ PasswordResetNotifier     = (*SMTP)(nil)
)
