package notifier_test

import (
	"bufio"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

type fakeSMTPMessage struct {
	from, to, data string
}

type fakeSMTPOptions struct {
	mu            sync.Mutex
	messages      []fakeSMTPMessage
	authUser      string
	authPass      string
	authAttempts  int
	rejectRcpt    bool
	rejectAuth    bool
	revealAuth    bool
	dataRejectMsg func(data string) string
	tlsCert       *tls.Certificate
	implicitTLS   bool
}

func (o *fakeSMTPOptions) snapshot() ([]fakeSMTPMessage, string, string, int) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return append([]fakeSMTPMessage(nil), o.messages...), o.authUser, o.authPass, o.authAttempts
}

func serveFakeSMTP(conn net.Conn, opts *fakeSMTPOptions) {
	defer func() { _ = conn.Close() }()
	var tlsConfig *tls.Config
	if opts.tlsCert != nil {
		tlsConfig = &tls.Config{Certificates: []tls.Certificate{*opts.tlsCert}}
	}
	if opts.implicitTLS && tlsConfig != nil {
		tlsConn := tls.Server(conn, tlsConfig)
		if err := tlsConn.Handshake(); err != nil {
			return
		}
		conn = tlsConn
	}
	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)
	writeLine := func(line string) bool {
		if _, err := writer.WriteString(line + "\r\n"); err != nil {
			return false
		}
		return writer.Flush() == nil
	}
	if !writeLine("220 fake ESMTP ready") {
		return
	}
	var current fakeSMTPMessage
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		upper := strings.ToUpper(line)
		switch {
		case strings.HasPrefix(upper, "EHLO") || strings.HasPrefix(upper, "HELO"):
			if tlsConfig != nil && !opts.implicitTLS {
				_, _ = writer.WriteString("250-fake\r\n250-STARTTLS\r\n250-AUTH PLAIN\r\n250 8BITMIME\r\n")
			} else {
				_, _ = writer.WriteString("250-fake\r\n250-AUTH PLAIN\r\n250 8BITMIME\r\n")
			}
			if writer.Flush() != nil {
				return
			}
		case upper == "STARTTLS":
			if tlsConfig == nil || opts.implicitTLS {
				if !writeLine("454 TLS not available") {
					return
				}
				continue
			}
			if !writeLine("220 ready for TLS") {
				return
			}
			tlsConn := tls.Server(conn, tlsConfig)
			if err := tlsConn.Handshake(); err != nil {
				return
			}
			conn = tlsConn
			reader = bufio.NewReader(conn)
			writer = bufio.NewWriter(conn)
		case strings.HasPrefix(upper, "AUTH PLAIN"):
			fields := strings.Fields(line)
			payload := ""
			if len(fields) >= 3 {
				payload = fields[2]
			} else {
				if !writeLine("334 ") {
					return
				}
				next, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				payload = strings.TrimSpace(next)
			}
			decoded, _ := base64.StdEncoding.DecodeString(payload)
			parts := strings.Split(string(decoded), "\x00")
			opts.mu.Lock()
			opts.authAttempts++
			if len(parts) >= 3 {
				opts.authUser, opts.authPass = parts[1], parts[2]
			}
			password := opts.authPass
			reject := opts.rejectAuth
			reveal := opts.revealAuth
			opts.mu.Unlock()
			if reject {
				if reveal {
					if !writeLine("535 rejected credentials for " + password) {
						return
					}
				} else if !writeLine("535 authentication rejected") {
					return
				}
				continue
			}
			if !writeLine("235 authentication ok") {
				return
			}
		case strings.HasPrefix(upper, "MAIL FROM:"):
			current = fakeSMTPMessage{from: strings.TrimSpace(line[len("MAIL FROM:"):])}
			if !writeLine("250 sender ok") {
				return
			}
		case strings.HasPrefix(upper, "RCPT TO:"):
			opts.mu.Lock()
			reject := opts.rejectRcpt
			opts.mu.Unlock()
			if reject {
				if !writeLine("550 recipient rejected") {
					return
				}
				continue
			}
			current.to = strings.TrimSpace(line[len("RCPT TO:"):])
			if !writeLine("250 recipient ok") {
				return
			}
		case upper == "DATA":
			if !writeLine("354 end with dot") {
				return
			}
			var body strings.Builder
			for {
				raw, err := reader.ReadString('\n')
				if err != nil {
					return
				}
				if raw == ".\r\n" || raw == ".\n" {
					break
				}
				if strings.HasPrefix(raw, "..") {
					raw = raw[1:]
				}
				body.WriteString(raw)
			}
			current.data = body.String()
			opts.mu.Lock()
			rejectMsg := ""
			if opts.dataRejectMsg != nil {
				rejectMsg = opts.dataRejectMsg(current.data)
			}
			if rejectMsg == "" {
				opts.messages = append(opts.messages, current)
			}
			opts.mu.Unlock()
			if rejectMsg != "" {
				if !writeLine(rejectMsg) {
					return
				}
				continue
			}
			if !writeLine("250 queued") {
				return
			}
		case upper == "QUIT":
			writeLine("221 bye")
			return
		case upper == "RSET":
			writeLine("250 reset")
			current = fakeSMTPMessage{}
		default:
			writeLine("250 ok")
		}
	}
}

func fakeSMTPDialerFor(expectedAddr string, opts *fakeSMTPOptions) notifier.SMTPDialer {
	return notifier.SMTPDialerFunc(func(_ context.Context, network, addr string) (net.Conn, error) {
		if network != "tcp" {
			return nil, fmt.Errorf("unexpected network %q", network)
		}
		if addr != expectedAddr {
			return nil, fmt.Errorf("unexpected addr %q", addr)
		}
		client, server := net.Pipe()
		go serveFakeSMTP(server, opts)
		return client, nil
	})
}

func fakeSMTPDialer(opts *fakeSMTPOptions) notifier.SMTPDialer {
	return fakeSMTPDialerFor("127.0.0.1:2525", opts)
}

func testTLSCertificate(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "smtp.example.test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     []string{"smtp.example.test"},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatalf("create certificate: %v", err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatalf("marshal key: %v", err)
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		t.Fatalf("key pair: %v", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certPEM) {
		t.Fatal("append test cert")
	}
	return cert, pool
}

func TestSMTPConfigFailsClosedWithoutLeakingSecrets(t *testing.T) {
	cases := []struct {
		name string
		cfg  notifier.SMTPConfig
	}{
		{"empty", notifier.SMTPConfig{}},
		{"missing from", notifier.SMTPConfig{Host: "smtp.example.test", Password: "smtp-super-secret"}},
		{"missing host", notifier.SMTPConfig{From: "auth@example.test", Password: "smtp-super-secret"}},
		{"invalid port", notifier.SMTPConfig{Host: "smtp.example.test", Port: 70000, From: "auth@example.test"}},
		{"invalid from", notifier.SMTPConfig{Host: "smtp.example.test", From: "not an address"}},
		{"username without password", notifier.SMTPConfig{Host: "smtp.example.test", From: "auth@example.test", Username: "user"}},
		{"password without username", notifier.SMTPConfig{Host: "smtp.example.test", From: "auth@example.test", Password: "smtp-super-secret"}},
		{"invalid tls mode", notifier.SMTPConfig{Host: "smtp.example.test", From: "auth@example.test", TLSMode: "ssl3"}},
		{"negative timeout", notifier.SMTPConfig{Host: "smtp.example.test", From: "auth@example.test", Timeout: -time.Second}},
		{"invalid reset url", notifier.SMTPConfig{Host: "smtp.example.test", From: "auth@example.test", ResetURL: "ftp://app.example.test/reset"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := notifier.NewSMTP(tc.cfg)
			if err == nil {
				t.Fatal("configuration must fail closed")
			}
			if strings.Contains(err.Error(), "smtp-super-secret") {
				t.Fatalf("error leaked SMTP password: %v", err)
			}
		})
	}

	env := map[string]string{
		notifier.EnvSMTPHost:     "smtp.example.test",
		notifier.EnvSMTPFrom:     "auth@example.test",
		notifier.EnvSMTPUsername: "user",
		notifier.EnvSMTPPassword: "smtp-super-secret",
	}
	lookup := func(key string) (string, bool) { value, ok := env[key]; return value, ok }
	if _, err := notifier.SMTPConfigFromEnv(lookup); err != nil {
		t.Fatalf("valid env config failed: %v", err)
	}
	delete(env, notifier.EnvSMTPUsername)
	if _, err := notifier.SMTPConfigFromEnv(lookup); err == nil {
		t.Fatal("mismatched SMTP auth env must fail closed")
	} else if strings.Contains(err.Error(), "smtp-super-secret") {
		t.Fatalf("env error leaked password: %v", err)
	}
	env[notifier.EnvSMTPUsername] = "user"
	env[notifier.EnvSMTPPort] = "not-a-port"
	if _, err := notifier.SMTPConfigFromEnv(lookup); err == nil || !strings.Contains(err.Error(), notifier.EnvSMTPPort) {
		t.Fatalf("invalid port env error=%v", err)
	}
	env[notifier.EnvSMTPPort] = "587"
	env[notifier.EnvSMTPTimeout] = "-5s"
	if _, err := notifier.SMTPConfigFromEnv(lookup); err == nil || !strings.Contains(err.Error(), notifier.EnvSMTPTimeout) {
		t.Fatalf("invalid timeout env error=%v", err)
	}
	delete(env, notifier.EnvSMTPHost)
	if _, err := notifier.SMTPConfigFromEnv(lookup); err == nil {
		t.Fatal("missing host env must fail closed")
	}
}

func TestSMTPSendsVerificationAndResetWithHeadersAndContent(t *testing.T) {
	opts := &fakeSMTPOptions{}
	smtp, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525,
		From:     "Auth Team <auth@example.test>",
		Username: "smtp-user", Password: "smtp-secret-pass",
		TLSMode:  notifier.SMTPTLSModeNone,
		Timeout:  2 * time.Second,
		ResetURL: "https://app.example.test/reset-password?ref={reset_ref}&token={token}",
		Dialer:   fakeSMTPDialer(opts),
		Now:      func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	})
	if err != nil {
		t.Fatalf("NewSMTP: %v", err)
	}
	expires := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	if err := smtp.SendEmailVerification(context.Background(), notifier.EmailVerification{
		ApplicationID: "app-1", AppSlug: "acme", AccountID: "acct-1",
		VerificationRef: "vref-1", Email: "person@example.test", Code: "123456",
		Purpose: "signup_admin", ExpiresAt: expires,
	}); err != nil {
		t.Fatalf("SendEmailVerification: %v", err)
	}
	if err := smtp.SendPasswordReset(context.Background(), notifier.PasswordReset{
		ApplicationID: "app-1", AccountID: "acct-1", ResetRef: "rref-1",
		Token: "raw-reset-token", Email: "person@example.test", ExpiresAt: expires,
	}); err != nil {
		t.Fatalf("SendPasswordReset: %v", err)
	}
	messages, authUser, authPass, attempts := opts.snapshot()
	if attempts != 2 || authUser != "smtp-user" || authPass != "smtp-secret-pass" {
		t.Fatalf("SMTP auth mismatch attempts=%d user=%q pass=%q", attempts, authUser, authPass)
	}
	if len(messages) != 2 {
		t.Fatalf("SMTP messages=%d, want 2", len(messages))
	}
	verify := messages[0]
	if !strings.Contains(verify.from, "auth@example.test") || !strings.Contains(verify.to, "person@example.test") {
		t.Fatalf("verification envelope mismatch: from=%q to=%q", verify.from, verify.to)
	}
	for _, header := range []string{
		"From:", "auth@example.test", "To: person@example.test", "Subject: Verify your email",
		"Date: Thu, 17 Dec 2026 12:00:00 +0000", "MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
	} {
		if !strings.Contains(verify.data, header) {
			t.Fatalf("verification message missing header %q:\n%s", header, verify.data)
		}
	}
	for _, bodyPart := range []string{"123456", "vref-1", "signup_admin", expires.Format(time.RFC3339)} {
		if !strings.Contains(verify.data, bodyPart) {
			t.Fatalf("verification body missing %q:\n%s", bodyPart, verify.data)
		}
	}
	reset := messages[1]
	if !strings.Contains(reset.to, "person@example.test") {
		t.Fatalf("reset envelope mismatch: to=%q", reset.to)
	}
	if !strings.Contains(reset.data, "Subject: Reset your password") {
		t.Fatalf("reset subject missing:\n%s", reset.data)
	}
	for _, bodyPart := range []string{
		"https://app.example.test/reset-password?ref=rref-1&token=raw-reset-token",
		"Reset token: raw-reset-token",
		"rref-1",
		expires.Format(time.RFC3339),
	} {
		if !strings.Contains(reset.data, bodyPart) {
			t.Fatalf("reset body missing %q:\n%s", bodyPart, reset.data)
		}
	}
}

func TestSMTPFailurePropagationAndTokenRedaction(t *testing.T) {
	// SMTP AUTH failure response echoes the password; the returned error must
	// redact the configured credential.
	authOpts := &fakeSMTPOptions{rejectAuth: true, revealAuth: true}
	smtpAuth, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525, From: "auth@example.test",
		Username: "smtp-user", Password: "smtp-secret-pass",
		TLSMode: notifier.SMTPTLSModeNone, Timeout: time.Second,
		Dialer: fakeSMTPDialer(authOpts),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = smtpAuth.SendEmailVerification(context.Background(), notifier.EmailVerification{
		Email: "person@example.test", Code: "654321",
	})
	if err == nil {
		t.Fatal("SMTP auth failure must propagate")
	}
	if strings.Contains(err.Error(), "smtp-secret-pass") || !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("SMTP auth error did not redact password: %v", err)
	}

	// DATA rejection echoes the reset token; the returned error must redact it.
	dataOpts := &fakeSMTPOptions{
		dataRejectMsg: func(data string) string {
			if strings.Contains(data, "raw-reset-token") {
				return "550 rejected token raw-reset-token"
			}
			return ""
		},
	}
	smtpReset, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525, From: "auth@example.test",
		TLSMode: notifier.SMTPTLSModeNone, Timeout: time.Second,
		ResetURL: "https://app.example.test/reset-password",
		Dialer:   fakeSMTPDialer(dataOpts),
	})
	if err != nil {
		t.Fatal(err)
	}
	err = smtpReset.SendPasswordReset(context.Background(), notifier.PasswordReset{
		Email: "person@example.test", Token: "raw-reset-token", ResetRef: "rref-1",
	})
	if err == nil {
		t.Fatal("SMTP DATA rejection must propagate")
	}
	if strings.Contains(err.Error(), "raw-reset-token") || !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("SMTP DATA error did not redact reset token: %v", err)
	}

	// Recipient rejection propagates as an error.
	rejectOpts := &fakeSMTPOptions{rejectRcpt: true}
	smtpReject, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525, From: "auth@example.test",
		TLSMode: notifier.SMTPTLSModeNone, Timeout: time.Second,
		Dialer: fakeSMTPDialer(rejectOpts),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := smtpReject.SendEmailVerification(context.Background(), notifier.EmailVerification{Email: "person@example.test", Code: "123456"}); err == nil {
		t.Fatal("SMTP RCPT rejection must propagate")
	}

	// Missing reset URL and cancelled context fail without dialing.
	var dials atomic.Int32
	noDial := notifier.SMTPDialerFunc(func(context.Context, string, string) (net.Conn, error) {
		dials.Add(1)
		return nil, errors.New("dial must not be called")
	})
	smtpNoURL, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525, From: "auth@example.test",
		TLSMode: notifier.SMTPTLSModeNone, Dialer: noDial,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := smtpNoURL.SendPasswordReset(context.Background(), notifier.PasswordReset{Email: "person@example.test", Token: "tok"}); err == nil {
		t.Fatal("missing reset URL must fail")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := smtpNoURL.SendEmailVerification(ctx, notifier.EmailVerification{Email: "person@example.test", Code: "123456"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled send error=%v", err)
	}
	if dials.Load() != 0 {
		t.Fatalf("failure paths dialed %d times", dials.Load())
	}
}

func TestSMTPTLSModesSTARTTLSAndImplicit(t *testing.T) {
	cert, roots := testTLSCertificate(t)
	cases := []struct {
		name     string
		mode     string
		implicit bool
	}{
		{name: "starttls", mode: notifier.SMTPTLSModeSTARTTLS, implicit: false},
		{name: "implicit", mode: notifier.SMTPTLSModeImplicit, implicit: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opts := &fakeSMTPOptions{tlsCert: &cert, implicitTLS: tc.implicit}
			smtp, err := notifier.NewSMTP(notifier.SMTPConfig{
				Host: "smtp.example.test", Port: 2525, From: "auth@example.test",
				TLSMode: tc.mode, Timeout: 2 * time.Second,
				TLSConfig: &tls.Config{RootCAs: roots, ServerName: "smtp.example.test"},
				Dialer:    fakeSMTPDialerFor("smtp.example.test:2525", opts),
			})
			if err != nil {
				t.Fatalf("NewSMTP: %v", err)
			}
			if err := smtp.SendEmailVerification(context.Background(), notifier.EmailVerification{
				Email: "person@example.test", Code: "123456", VerificationRef: "vref-tls",
			}); err != nil {
				t.Fatalf("TLS send: %v", err)
			}
			messages, _, _, _ := opts.snapshot()
			if len(messages) != 1 || !strings.Contains(messages[0].data, "123456") {
				t.Fatalf("TLS message mismatch: %+v", messages)
			}
		})
	}
}

type capturedWebhook struct {
	mu    sync.Mutex
	calls []struct {
		path, app, token string
		body             map[string]any
	}
}

func (c *capturedWebhook) handler(failStatus int) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		c.mu.Lock()
		c.calls = append(c.calls, struct {
			path, app, token string
			body             map[string]any
		}{r.URL.Path, r.Header.Get("X-Application-ID"), r.Header.Get("X-Internal-Service-Token"), body})
		c.mu.Unlock()
		if failStatus != 0 {
			w.WriteHeader(failStatus)
			return
		}
		w.WriteHeader(http.StatusAccepted)
	}
}

func (c *capturedWebhook) snapshot() []struct {
	path, app, token string
	body             map[string]any
} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]struct {
		path, app, token string
		body             map[string]any
	}(nil), c.calls...)
}

func TestGatewayRoutesEmailAndSMSAndPropagatesFailures(t *testing.T) {
	smtpOpts := &fakeSMTPOptions{}
	smtp, err := notifier.NewSMTP(notifier.SMTPConfig{
		Host: "127.0.0.1", Port: 2525, From: "auth@example.test",
		TLSMode: notifier.SMTPTLSModeNone, Timeout: time.Second,
		ResetURL: "https://app.example.test/reset-password",
		Dialer:   fakeSMTPDialer(smtpOpts),
	})
	if err != nil {
		t.Fatal(err)
	}
	emailCapture := &capturedWebhook{}
	emailServer := httptest.NewServer(emailCapture.handler(0))
	defer emailServer.Close()
	smsCapture := &capturedWebhook{}
	smsServer := httptest.NewServer(smsCapture.handler(0))
	defer smsServer.Close()
	emailWebhook, err := notifier.NewWebhook(notifier.WebhookConfig{BaseURL: emailServer.URL, ServiceToken: "email-svc-token", ResetURL: "https://app.example.test/reset-password"})
	if err != nil {
		t.Fatal(err)
	}
	smsWebhook, err := notifier.NewWebhook(notifier.WebhookConfig{BaseURL: smsServer.URL, ServiceToken: "sms-svc-token"})
	if err != nil {
		t.Fatal(err)
	}
	gateway, err := notifier.NewGateway(notifier.GatewayConfig{
		Email: smtp, Password: smtp, Webhook: emailWebhook, SMSWebhook: smsWebhook,
	})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	if err := gateway.SendEmailVerification(context.Background(), notifier.EmailVerification{
		ApplicationID: "app-1", Email: "person@example.test", Code: "123456", VerificationRef: "vref-1", ExpiresAt: now,
	}); err != nil {
		t.Fatalf("gateway verify: %v", err)
	}
	if err := gateway.SendPasswordReset(context.Background(), notifier.PasswordReset{
		ApplicationID: "app-1", Email: "person@example.test", Token: "raw-token", ResetRef: "rref-1", ExpiresAt: now,
	}); err != nil {
		t.Fatalf("gateway reset: %v", err)
	}
	if err := gateway.SendMobileOTP(context.Background(), notifier.MobileOTP{
		TenantID: "tenant-1", ApplicationID: "app-1", ClientID: "client-1",
		Phone: "+15550001111", Code: "654321", ExpiresAt: now,
	}); err != nil {
		t.Fatalf("gateway mobile: %v", err)
	}
	smtpMessages, _, _, _ := smtpOpts.snapshot()
	if len(smtpMessages) != 2 {
		t.Fatalf("SMTP must receive only email verification/reset, got %d messages", len(smtpMessages))
	}
	emailCalls := emailCapture.snapshot()
	if len(emailCalls) != 2 || emailCalls[0].path != "/v1/internal/notifications/send" ||
		emailCalls[0].token != "email-svc-token" || emailCalls[0].body["topic"] != "auth.email_verification" ||
		emailCalls[1].body["topic"] != "auth.password_reset" {
		t.Fatalf("email webhook calls mismatch: %+v", emailCalls)
	}
	smsCalls := smsCapture.snapshot()
	if len(smsCalls) != 1 || smsCalls[0].token != "sms-svc-token" ||
		smsCalls[0].body["channel"] != "sms" || smsCalls[0].body["topic"] != "auth.mobile_otp" {
		t.Fatalf("SMS webhook calls mismatch: %+v", smsCalls)
	}
	// Shared webhook fallback handles mobile OTP when no dedicated SMS webhook.
	sharedGateway, err := notifier.NewGateway(notifier.GatewayConfig{Email: smtp, Password: smtp, Webhook: emailWebhook})
	if err != nil {
		t.Fatal(err)
	}
	if err := sharedGateway.SendMobileOTP(context.Background(), notifier.MobileOTP{
		ApplicationID: "app-1", Phone: "+15550001111", Code: "654321", ExpiresAt: now,
	}); err != nil {
		t.Fatalf("shared gateway mobile: %v", err)
	}
	if got := len(emailCapture.snapshot()); got != 3 {
		t.Fatalf("shared webhook fallback calls=%d want 3", got)
	}

	// Failure propagation: email webhook failure surfaces after SMTP delivery.
	failCapture := &capturedWebhook{}
	failServer := httptest.NewServer(failCapture.handler(http.StatusInternalServerError))
	defer failServer.Close()
	failingWebhook, err := notifier.NewWebhook(notifier.WebhookConfig{BaseURL: failServer.URL, ServiceToken: "email-svc-token"})
	if err != nil {
		t.Fatal(err)
	}
	failingGateway, err := notifier.NewGateway(notifier.GatewayConfig{Email: smtp, Password: smtp, Webhook: failingWebhook})
	if err != nil {
		t.Fatal(err)
	}
	err = failingGateway.SendEmailVerification(context.Background(), notifier.EmailVerification{
		ApplicationID: "app-1", Email: "person@example.test", Code: "123456", ExpiresAt: now,
	})
	if err == nil || !strings.Contains(err.Error(), "webhook") {
		t.Fatalf("webhook failure must propagate: %v", err)
	}
	if len(failCapture.snapshot()) != 1 {
		t.Fatal("failing webhook must still be called")
	}
	if got := len(emailCapture.snapshot()); got != 3 {
		t.Fatalf("SMTP failure join must not skip email; email webhook calls=%d", got)
	}

	if _, err := notifier.NewGateway(notifier.GatewayConfig{}); err == nil {
		t.Fatal("empty gateway config must fail closed")
	}
	if _, err := notifier.NewGateway(notifier.GatewayConfig{Email: smtp, Password: smtp}); err == nil {
		t.Fatal("gateway without webhook must fail closed")
	}
}

func TestGatewayFromEnvValidationAndSecrets(t *testing.T) {
	base := map[string]string{
		notifier.EnvSMTPHost:               "smtp.example.test",
		notifier.EnvSMTPFrom:               "auth@example.test",
		notifier.EnvSMTPUsername:           "smtp-user",
		notifier.EnvSMTPPassword:           "smtp-super-secret",
		notifier.EnvSMTPTLSMode:            "none",
		notifier.EnvNotifierWebhookBaseURL: "https://notify.example.test",
		notifier.EnvNotifierWebhookToken:   "webhook-super-secret",
	}
	lookupFor := func(values map[string]string) func(string) (string, bool) {
		return func(key string) (string, bool) { value, ok := values[key]; return value, ok }
	}
	gateway, err := notifier.GatewayFromEnv(lookupFor(base))
	if err != nil || gateway == nil {
		t.Fatalf("valid gateway env failed: %v", err)
	}
	missingToken := map[string]string{}
	for k, v := range base {
		missingToken[k] = v
	}
	delete(missingToken, notifier.EnvNotifierWebhookToken)
	if _, err := notifier.GatewayFromEnv(lookupFor(missingToken)); err == nil || !strings.Contains(err.Error(), notifier.EnvNotifierWebhookToken) {
		t.Fatalf("missing webhook token error=%v", err)
	}
	smsPartial := map[string]string{}
	for k, v := range base {
		smsPartial[k] = v
	}
	smsPartial[notifier.EnvNotifierSMSWebhookBaseURL] = "https://sms.example.test"
	if _, err := notifier.GatewayFromEnv(lookupFor(smsPartial)); err == nil || !strings.Contains(err.Error(), notifier.EnvNotifierSMSWebhookToken) {
		t.Fatalf("partial SMS webhook error=%v", err)
	}
	smsPartial[notifier.EnvNotifierSMSWebhookToken] = "sms-super-secret"
	if _, err := notifier.GatewayFromEnv(lookupFor(smsPartial)); err != nil {
		t.Fatalf("complete dedicated SMS webhook env failed: %v", err)
	}
	missingHost := map[string]string{}
	for k, v := range base {
		missingHost[k] = v
	}
	delete(missingHost, notifier.EnvSMTPHost)
	_, err = notifier.GatewayFromEnv(lookupFor(missingHost))
	if err == nil {
		t.Fatal("missing SMTP host must fail closed")
	}
	for _, secret := range []string{"smtp-super-secret", "webhook-super-secret", "sms-super-secret"} {
		if strings.Contains(err.Error(), secret) {
			t.Fatalf("gateway env error leaked %q: %v", secret, err)
		}
	}
}
