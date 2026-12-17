package providers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type recordedRegistryRequest struct {
	method      string
	path        string
	contentType string
	accept      string
	auth        string
	userAgent   string
	body        []byte
}

func TestTenantDomainRegistryReserveVerifyRelease(t *testing.T) {
	var mu sync.Mutex
	var requests []recordedRegistryRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests = append(requests, recordedRegistryRequest{
			method:      r.Method,
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			accept:      r.Header.Get("Accept"),
			auth:        r.Header.Get("Authorization"),
			userAgent:   r.Header.Get("User-Agent"),
			body:        body,
		})
		mu.Unlock()
		var req registryRequest
		decoder := json.NewDecoder(bytes.NewReader(body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		status := map[string]string{
			registryActionReserve: registryStatusReserved,
			registryActionVerify:  registryStatusVerified,
			registryActionRelease: registryStatusReleased,
		}[req.Action]
		if status == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(registryResponse{Action: req.Action, Host: req.Host, Status: status})
	}))
	defer srv.Close()
	registry, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{
		BaseURL: srv.URL + "/registry/",
		Token:   "registry-token",
		Timeout: time.Second,
	})
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}
	ctx := context.Background()
	if err := registry.Reserve(ctx, "tenant-1", "owner-1", "Portal.Example.COM."); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if err := registry.MarkVerified(ctx, "tenant-1", "owner-1", "portal.example.com"); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := registry.Release(ctx, "tenant-1", "owner-1", "portal.example.com"); err != nil {
		t.Fatalf("release: %v", err)
	}
	if len(requests) != 3 {
		t.Fatalf("requests=%d", len(requests))
	}
	wantActions := []string{"reserve", "verify", "release"}
	for i, rec := range requests {
		if rec.method != http.MethodPost || rec.path != "/registry/v1/tenant-domains/actions" {
			t.Fatalf("req %d method=%s path=%s", i, rec.method, rec.path)
		}
		if rec.contentType != "application/json" || rec.accept != "application/json" {
			t.Fatalf("req %d content-type=%q accept=%q", i, rec.contentType, rec.accept)
		}
		if rec.auth != "Bearer registry-token" {
			t.Fatalf("req %d auth=%q", i, rec.auth)
		}
		if rec.userAgent != registryUserAgent {
			t.Fatalf("req %d ua=%q", i, rec.userAgent)
		}
		var decoded map[string]any
		decoder := json.NewDecoder(bytes.NewReader(rec.body))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&decoded); err != nil {
			t.Fatalf("req %d decode: %v", i, err)
		}
		if len(decoded) != 4 {
			t.Fatalf("req %d keys=%v", i, decoded)
		}
		if decoded["action"] != wantActions[i] || decoded["tenant_id"] != "tenant-1" ||
			decoded["owner_id"] != "owner-1" || decoded["host"] != "portal.example.com" {
			t.Fatalf("req %d body=%v", i, decoded)
		}
	}
}

func TestTenantDomainRegistryMalformedResponsesFailClosed(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
	}{
		{name: "empty", status: 200, body: ""},
		{name: "non-json", status: 200, body: "not json"},
		{name: "array", status: 200, body: `["reserved"]`},
		{name: "null", status: 200, body: `null`},
		{name: "unknown field", status: 200, body: `{"action":"reserve","host":"portal.example.com","status":"reserved","extra":true}`},
		{name: "missing status", status: 200, body: `{"action":"reserve","host":"portal.example.com"}`},
		{name: "wrong status", status: 200, body: `{"action":"reserve","host":"portal.example.com","status":"verified"}`},
		{name: "wrong action", status: 200, body: `{"action":"verify","host":"portal.example.com","status":"reserved"}`},
		{name: "wrong host", status: 200, body: `{"action":"reserve","host":"evil.example.com","status":"reserved"}`},
		{name: "trailing json", status: 200, body: `{"action":"reserve","host":"portal.example.com","status":"reserved"}{}`},
		{name: "oversized", status: 200, body: `{"action":"reserve","host":"portal.example.com","status":"reserved"}` + strings.Repeat(" ", maxRegistryResponseBytes)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			var hits atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()
			registry, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{
				BaseURL: srv.URL, Token: "tok", Timeout: time.Second, Logger: bufferLogger(&logBuf),
			})
			if err != nil {
				t.Fatalf("new registry: %v", err)
			}
			err = registry.Reserve(context.Background(), "tenant-1", "owner-1", "portal.example.com")
			if !errors.Is(err, ErrProtocol) {
				t.Fatalf("err=%v want protocol", err)
			}
			if Retryable(err) {
				t.Fatalf("malformed response should not be retryable")
			}
			if hits.Load() != 1 {
				t.Fatalf("hits=%d", hits.Load())
			}
			if logBuf.Len() == 0 {
				t.Fatalf("malformed response was not logged")
			}
		})
	}
}

func TestTenantDomainRegistryValidationAndStatusErrors(t *testing.T) {
	var hits atomic.Int32
	var status atomic.Int32
	var body atomic.Value
	body.Store("error-body")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(int(status.Load()))
		_, _ = w.Write([]byte(body.Load().(string)))
	}))
	defer srv.Close()
	status.Store(200)
	registry, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: srv.URL, Timeout: time.Second, Logger: bufferLogger(&bytes.Buffer{})})
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}
	invalid := []struct {
		tenant, owner, host string
	}{
		{"", "owner-1", "portal.example.com"},
		{"tenant-1", "", "portal.example.com"},
		{"tenant-1", "owner-1", ""},
		{"tenant-1", "owner-1", "bad host"},
		{"tenant-1", "owner-1", "../evil"},
		{"tenant-1", "owner-1", "portal..example.com"},
		{"tenant-1", "owner-1", "portal.example.com:443"},
		{"tenant-1", "owner-1", "-bad.example.com"},
		{"tenant\r\n-1", "owner-1", "portal.example.com"},
	}
	for _, tc := range invalid {
		err := registry.Reserve(context.Background(), tc.tenant, tc.owner, tc.host)
		if !errors.Is(err, ErrValidation) {
			t.Fatalf("input %+v err=%v want validation", tc, err)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("invalid inputs made requests: %d", hits.Load())
	}
	cases := []struct {
		status    int
		body      string
		wantErr   error
		wantRetry bool
	}{
		{400, "bad", ErrValidation, false},
		{401, "unauth", ErrAuth, false},
		{403, "forbidden", ErrAuth, false},
		{404, "missing", ErrNotFound, false},
		{409, "conflict", ErrConflict, false},
		{408, "timeout", ErrTimeout, true},
		{429, "slow", ErrRateLimited, true},
		{500, "boom", ErrServer, true},
	}
	for _, tc := range cases {
		status.Store(int32(tc.status))
		body.Store(tc.body)
		err := registry.Reserve(context.Background(), "tenant-1", "owner-1", "portal.example.com")
		if !errors.Is(err, tc.wantErr) {
			t.Fatalf("status %d err=%v want=%v", tc.status, err, tc.wantErr)
		}
		if Retryable(err) != tc.wantRetry {
			t.Fatalf("status %d retryable=%v want=%v", tc.status, Retryable(err), tc.wantRetry)
		}
	}
}

func TestTenantDomainRegistryTimeoutAndCancellation(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
	}))
	defer srv.Close()
	defer close(release)
	registry, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: srv.URL, Timeout: 25 * time.Millisecond})
	if err != nil {
		t.Fatalf("new registry: %v", err)
	}
	err = registry.Reserve(context.Background(), "tenant-1", "owner-1", "portal.example.com")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("timeout err=%v", err)
	}
	<-started

	longRegistry, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: srv.URL, Timeout: 2 * time.Second})
	if err != nil {
		t.Fatalf("new long registry: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- longRegistry.Release(ctx, "tenant-1", "owner-1", "portal.example.com")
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
	registry2, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: srv2.URL, Timeout: time.Second})
	if err != nil {
		t.Fatalf("new registry2: %v", err)
	}
	preCtx, preCancel := context.WithCancel(context.Background())
	preCancel()
	if err := registry2.MarkVerified(preCtx, "tenant-1", "owner-1", "portal.example.com"); !errors.Is(err, ErrCanceled) {
		t.Fatalf("pre-cancel err=%v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("pre-canceled registry request reached server")
	}
}

func TestTenantDomainRegistryConfigAndEnv(t *testing.T) {
	if _, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{}); !errors.Is(err, ErrConfig) {
		t.Fatalf("missing base url err=%v", err)
	}
	if _, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: "ftp://x"}); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad scheme err=%v", err)
	}
	if _, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: "http://x?token=1"}); !errors.Is(err, ErrConfig) {
		t.Fatalf("query base url err=%v", err)
	}
	if _, err := NewTenantDomainRegistry(TenantDomainRegistryConfig{BaseURL: "http://x", Token: "bad\r\n"}); !errors.Is(err, ErrConfig) {
		t.Fatalf("bad token err=%v", err)
	}
	t.Setenv(EnvRegistryBaseURL, "https://registry.example.test")
	t.Setenv(EnvRegistryToken, "secret-token")
	t.Setenv(EnvRegistryTimeout, "4s")
	cfg, err := LoadTenantDomainRegistryConfigFromEnv()
	if err != nil {
		t.Fatalf("load env: %v", err)
	}
	if cfg.BaseURL != "https://registry.example.test" || cfg.Token != "secret-token" || cfg.Timeout != 4*time.Second {
		t.Fatalf("cfg=%+v", cfg)
	}
	t.Setenv(EnvRegistryTimeout, "-1s")
	if _, err := LoadTenantDomainRegistryConfigFromEnv(); !errors.Is(err, ErrConfig) {
		t.Fatalf("negative timeout err=%v", err)
	}
}
