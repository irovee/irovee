package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestBrandingPublisherFixedRequestShapeAndHeaders(t *testing.T) {
	var gotMethod, gotPath, gotContentType, gotAccept, gotAuth, gotUA string
	var rawBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotContentType = r.Header.Get("Content-Type")
		gotAccept = r.Header.Get("Accept")
		gotAuth = r.Header.Get("Authorization")
		gotUA = r.Header.Get("User-Agent")
		rawBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Deliberately arbitrary envelope; publisher must not parse it.
		_, _ = w.Write([]byte(`{"anything":"ignored","ok":true}`))
	}))
	defer srv.Close()
	publisher, err := NewBrandingPublisher(BrandingPublisherConfig{
		Endpoint: srv.URL + "/hooks/branding",
		Token:    "publisher-token",
		Timeout:  time.Second,
	})
	if err != nil {
		t.Fatalf("new publisher: %v", err)
	}
	profile := ceremony.BrandingProfile{
		ScopeType:      "tenant",
		ScopeRef:       "tenant-123",
		SourceScope:    "partner",
		Version:        7,
		CompanyName:    "Acme",
		PrimaryColor:   "#112233",
		SecondaryColor: "#445566",
		AccentColor:    "#778899",
		LogoLightURL:   "https://auth.example.test/logo-light.png",
		LogoDarkURL:    "https://auth.example.test/logo-dark.png",
		FaviconURL:     "https://auth.example.test/favicon.ico",
	}
	if err := publisher.PublishVisual(context.Background(), profile); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/hooks/branding" {
		t.Fatalf("method=%s path=%s", gotMethod, gotPath)
	}
	if gotContentType != "application/json" || gotAccept != "application/json" {
		t.Fatalf("content-type=%q accept=%q", gotContentType, gotAccept)
	}
	if gotAuth != "Bearer publisher-token" {
		t.Fatalf("auth=%q", gotAuth)
	}
	if gotUA != publisherUserAgent {
		t.Fatalf("ua=%q", gotUA)
	}
	var decoded map[string]any
	decoder := json.NewDecoder(bytes.NewReader(rawBody))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&decoded); err != nil {
		t.Fatalf("strict decode request: %v body=%s", err, rawBody)
	}
	wantKeys := []string{
		"event", "tenant_id", "scope_type", "source_scope", "version",
		"company_name", "primary_color", "secondary_color", "accent_color",
		"logo_light_url", "logo_dark_url", "favicon_url",
	}
	if len(decoded) != len(wantKeys) {
		t.Fatalf("keys=%d body=%s", len(decoded), rawBody)
	}
	for _, key := range wantKeys {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("missing key %q in %s", key, rawBody)
		}
	}
	if decoded["event"] != "branding.visual.updated" || decoded["tenant_id"] != "tenant-123" ||
		decoded["scope_type"] != "tenant" || decoded["source_scope"] != "partner" ||
		decoded["company_name"] != "Acme" || decoded["primary_color"] != "#112233" ||
		decoded["logo_light_url"] != "https://auth.example.test/logo-light.png" {
		t.Fatalf("decoded=%v", decoded)
	}
	if decoded["version"] != float64(7) {
		t.Fatalf("version=%v", decoded["version"])
	}
}

func TestBrandingPublisherNoTokenAndValidation(t *testing.T) {
	hits := atomic.Int32{}
	var authHeader atomic.Value
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		authHeader.Store(r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	publisher, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: srv.URL, Timeout: time.Second})
	if err != nil {
		t.Fatalf("new publisher: %v", err)
	}
	if err := publisher.PublishVisual(context.Background(), ceremony.BrandingProfile{ScopeType: "tenant", ScopeRef: "t1"}); err != nil {
		t.Fatalf("publish no token: %v", err)
	}
	if authHeader.Load() != "" {
		t.Fatalf("unexpected auth header %v", authHeader.Load())
	}
	if hits.Load() != 1 {
		t.Fatalf("hits=%d", hits.Load())
	}
	if err := publisher.PublishVisual(context.Background(), ceremony.BrandingProfile{}); !errors.Is(err, ErrValidation) {
		t.Fatalf("missing scope ref err=%v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("validation failure made request")
	}
}

func TestBrandingPublisherStatusClassificationAndTruncatedLog(t *testing.T) {
	longBody := strings.Repeat("B", 2000) + "TAIL-SECRET"
	cases := []struct {
		name      string
		status    int
		body      string
		wantErr   error
		wantRetry bool
	}{
		{name: "validation", status: 400, body: "bad", wantErr: ErrValidation, wantRetry: false},
		{name: "unauthorized", status: 401, body: "no", wantErr: ErrAuth, wantRetry: false},
		{name: "forbidden", status: 403, body: longBody, wantErr: ErrAuth, wantRetry: false},
		{name: "not found", status: 404, body: "missing", wantErr: ErrNotFound, wantRetry: false},
		{name: "conflict", status: 409, body: "conflict", wantErr: ErrConflict, wantRetry: false},
		{name: "timeout", status: 408, body: "timeout", wantErr: ErrTimeout, wantRetry: true},
		{name: "rate limited", status: 429, body: "slow", wantErr: ErrRateLimited, wantRetry: true},
		{name: "client", status: 418, body: "teapot", wantErr: ErrClient, wantRetry: false},
		{name: "server", status: 500, body: "boom", wantErr: ErrServer, wantRetry: true},
		{name: "redirect", status: 301, body: "", wantErr: ErrProtocol, wantRetry: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			var redirectHits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect" {
					redirectHits.Add(1)
					w.WriteHeader(http.StatusOK)
					return
				}
				if tc.status == http.StatusMovedPermanently {
					w.Header().Set("Location", "/redirect")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			publisher, err := NewBrandingPublisher(BrandingPublisherConfig{
				Endpoint: srv.URL, Token: "tok", Timeout: time.Second, Logger: bufferLogger(&logBuf),
			})
			if err != nil {
				t.Fatalf("new publisher: %v", err)
			}
			err = publisher.PublishVisual(context.Background(), ceremony.BrandingProfile{ScopeType: "tenant", ScopeRef: "t1"})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v want=%v", err, tc.wantErr)
			}
			if Retryable(err) != tc.wantRetry {
				t.Fatalf("retryable=%v want=%v", Retryable(err), tc.wantRetry)
			}
			if StatusCodeOf(err) != tc.status {
				t.Fatalf("status=%d want=%d", StatusCodeOf(err), tc.status)
			}
			if redirectHits.Load() != 0 {
				t.Fatalf("redirect followed")
			}
			if tc.name == "forbidden" {
				var pe *ProviderError
				if !errors.As(err, &pe) {
					t.Fatalf("not ProviderError")
				}
				if !strings.Contains(pe.Body, "<truncated>") || strings.Contains(pe.Body, "TAIL-SECRET") {
					t.Fatalf("bad body snippet %q", pe.Body)
				}
				if len(pe.Body) > maxErrorBodyStored+len("...<truncated>")+8 {
					t.Fatalf("body not bounded: %d", len(pe.Body))
				}
				logText := logBuf.String()
				if !strings.Contains(logText, "<truncated>") || strings.Contains(logText, "TAIL-SECRET") {
					t.Fatalf("bad log output %q", logText)
				}
				if strings.Contains(logText, "publisher-token") {
					t.Fatalf("token leaked into log")
				}
			}
		})
	}
}

func TestBrandingPublisherTimeoutAndCancellation(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
	}))
	defer srv.Close()
	defer close(release)
	publisher, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: srv.URL, Timeout: 25 * time.Millisecond})
	if err != nil {
		t.Fatalf("new publisher: %v", err)
	}
	err = publisher.PublishVisual(context.Background(), ceremony.BrandingProfile{ScopeType: "tenant", ScopeRef: "t1"})
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("timeout err=%v", err)
	}
	<-started

	longPublisher, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: srv.URL, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("new long publisher: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- longPublisher.PublishVisual(ctx, ceremony.BrandingProfile{ScopeType: "tenant", ScopeRef: "t1"})
	}()
	<-started
	cancel()
	if err := <-done; !errors.Is(err, ErrCanceled) {
		t.Fatalf("cancel err=%v", err)
	}

	var hits atomic.Int32
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv2.Close()
	publisher2, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: srv2.URL, Timeout: time.Second})
	if err != nil {
		t.Fatalf("new publisher2: %v", err)
	}
	preCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	if err := publisher2.PublishVisual(preCtx, ceremony.BrandingProfile{ScopeType: "tenant", ScopeRef: "t1"}); !errors.Is(err, ErrCanceled) {
		t.Fatalf("pre-cancel err=%v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("pre-canceled publish hit server")
	}
}

func TestBrandingPublisherConfigValidationAndEnv(t *testing.T) {
	if _, err := NewBrandingPublisher(BrandingPublisherConfig{}); !errors.Is(err, ErrConfig) {
		t.Fatalf("missing endpoint err=%v", err)
	}
	if _, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: "ftp://x"}); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad scheme err=%v", err)
	}
	if _, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: "http://x", Token: "bad\r\ntoken"}); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad token err=%v", err)
	}
	// Constructor must not make a network call.
	if _, err := NewBrandingPublisher(BrandingPublisherConfig{Endpoint: "http://127.0.0.1:9/hook", Token: "t"}); err != nil {
		t.Fatalf("constructor err=%v", err)
	}
	t.Setenv(EnvPublisherEndpoint, "https://site.example.test/project")
	t.Setenv(EnvPublisherToken, "secret")
	t.Setenv(EnvPublisherTimeout, "3s")
	cfg, err := LoadBrandingPublisherConfigFromEnv()
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if cfg.Endpoint != "https://site.example.test/project" || cfg.Token != "secret" || cfg.Timeout != 3*time.Second {
		t.Fatalf("cfg=%+v", cfg)
	}
	var buf bytes.Buffer
	t.Setenv(EnvPublisherTimeout, "not-a-duration")
	if _, err := LoadBrandingPublisherConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad duration err=%v", err)
	}
	_ = buf
	_ = slog.Default()
}
