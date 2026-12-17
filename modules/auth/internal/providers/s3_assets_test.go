package providers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func bufferLogger(buf *bytes.Buffer) *slog.Logger {
	return slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
}

type recordedS3Request struct {
	method      string
	path        string
	contentType string
	auth        string
	amzDate     string
	amzHash     string
	token       string
	userAgent   string
	body        []byte
}

func newTestS3Config(endpoint string, handler http.HandlerFunc) (*httptest.Server, S3AssetStoreConfig) {
	srv := httptest.NewServer(handler)
	cfg := S3AssetStoreConfig{
		Endpoint:        srv.URL,
		Bucket:          "assets-bucket",
		Region:          "us-east-1",
		AccessKeyID:     "AKIDTEST",
		SecretAccessKey: "secret-test-key",
		SessionToken:    "session-token-123",
		MaxBytes:        64,
		Timeout:         2 * time.Second,
		Now:             func() time.Time { return time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC) },
	}
	return srv, cfg
}

func TestS3AssetStorePutGetSigV4AndPath(t *testing.T) {
	requests := make(chan recordedS3Request, 4)
	var stored []byte
	srv, cfg := newTestS3Config("", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		rec := recordedS3Request{
			method:      r.Method,
			path:        r.URL.Path,
			contentType: r.Header.Get("Content-Type"),
			auth:        r.Header.Get("Authorization"),
			amzDate:     r.Header.Get("X-Amz-Date"),
			amzHash:     r.Header.Get("X-Amz-Content-Sha256"),
			token:       r.Header.Get("X-Amz-Security-Token"),
			userAgent:   r.Header.Get("User-Agent"),
			body:        body,
		}
		requests <- rec
		switch r.Method {
		case http.MethodPut:
			stored = body
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(stored)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})
	defer srv.Close()

	store, err := NewS3AssetStore(cfg)
	if err != nil {
		t.Fatalf("new s3 store: %v", err)
	}
	ctx := context.Background()
	key := "owner-1/branding/logo_light/abcdef.png"
	payload := []byte("png-payload")
	sum := sha256.Sum256(payload)
	wantHash := hex.EncodeToString(sum[:])
	if err := store.Put(ctx, key, bytes.NewReader(payload), "image/png", int64(len(payload)), wantHash); err != nil {
		t.Fatalf("put: %v", err)
	}
	putReq := <-requests
	if putReq.method != http.MethodPut {
		t.Fatalf("method=%s", putReq.method)
	}
	if putReq.path != "/assets-bucket/"+key {
		t.Fatalf("path=%q", putReq.path)
	}
	if putReq.contentType != "image/png" {
		t.Fatalf("content-type=%q", putReq.contentType)
	}
	if putReq.amzDate != "20240102T030405Z" {
		t.Fatalf("amz date=%q", putReq.amzDate)
	}
	if putReq.amzHash != wantHash {
		t.Fatalf("amz hash=%q want %q", putReq.amzHash, wantHash)
	}
	if putReq.token != "session-token-123" {
		t.Fatalf("session token=%q", putReq.token)
	}
	wantAuthPrefix := "AWS4-HMAC-SHA256 Credential=AKIDTEST/20240102/us-east-1/s3/aws4_request, SignedHeaders="
	if !strings.HasPrefix(putReq.auth, wantAuthPrefix) {
		t.Fatalf("auth=%q", putReq.auth)
	}
	if !strings.Contains(putReq.auth, "content-type") || !strings.Contains(putReq.auth, "host") ||
		!strings.Contains(putReq.auth, "x-amz-content-sha256") || !strings.Contains(putReq.auth, "x-amz-date") ||
		!strings.Contains(putReq.auth, "x-amz-security-token") {
		t.Fatalf("auth signed headers missing: %q", putReq.auth)
	}
	if !strings.Contains(putReq.auth, "Signature=") {
		t.Fatalf("auth missing signature: %q", putReq.auth)
	}
	if string(putReq.body) != string(payload) {
		t.Fatalf("body=%q", putReq.body)
	}

	reader, mediaType, size, err := store.Get(ctx, "owner-1", key)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	got, _ := io.ReadAll(reader)
	_ = reader.Close()
	if string(got) != string(payload) || mediaType != "image/png" || size != int64(len(payload)) {
		t.Fatalf("get got=%q media=%q size=%d", got, mediaType, size)
	}
	getReq := <-requests
	if getReq.method != http.MethodGet || getReq.path != "/assets-bucket/"+key {
		t.Fatalf("get req=%+v", getReq)
	}
	if getReq.amzHash != s3EmptyHash {
		t.Fatalf("get hash=%q", getReq.amzHash)
	}
	if !strings.HasPrefix(getReq.auth, wantAuthPrefix) {
		t.Fatalf("get auth=%q", getReq.auth)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestS3AssetStoreCustomSignerAndVirtualHosted(t *testing.T) {
	var signerCalls atomic.Int32
	var seenAuth atomic.Value
	var seenHost atomic.Value
	var seenPath atomic.Value
	var seenPayload atomic.Value
	transport := roundTripFunc(func(r *http.Request) (*http.Response, error) {
		seenAuth.Store(r.Header.Get("Authorization"))
		seenHost.Store(r.URL.Host)
		seenPath.Store(r.URL.Path)
		seenPayload.Store(r.Header.Get("X-Amz-Content-Sha256"))
		resp := &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader("")),
			Header:     make(http.Header),
		}
		if r.Method == http.MethodGet {
			resp.Header.Set("Content-Type", "image/jpeg")
			resp.Body = io.NopCloser(strings.NewReader("ok"))
		}
		return resp, nil
	})
	cfg := S3AssetStoreConfig{
		Endpoint:      "http://example.test:9000",
		Bucket:        "mybucket",
		Region:        "eu-west-1",
		VirtualHosted: true,
		MaxBytes:      10,
		Timeout:       time.Second,
		HTTPClient:    &http.Client{Transport: transport},
		Signer: testSigner{fn: func(req *http.Request, hash string, now time.Time) error {
			signerCalls.Add(1)
			req.Header.Set("Authorization", "CUSTOM "+hash)
			return nil
		}},
	}
	store, err := NewS3AssetStore(cfg)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Put(context.Background(), "owner-1/a", strings.NewReader("abc"), "image/jpeg", 3, ""); err != nil {
		t.Fatalf("put: %v", err)
	}
	if got := seenAuth.Load(); got != "CUSTOM "+sha256HexBytes([]byte("abc")) {
		t.Fatalf("auth=%v", got)
	}
	if got := seenHost.Load(); got != "mybucket.example.test:9000" {
		t.Fatalf("virtual hosted host=%v", got)
	}
	if got := seenPath.Load(); got != "/owner-1/a" {
		t.Fatalf("virtual hosted path=%v", got)
	}
	reader, media, size, err := store.Get(context.Background(), "owner-1", "owner-1/a")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	_, _ = io.ReadAll(reader)
	_ = reader.Close()
	if media != "image/jpeg" || size != 2 {
		t.Fatalf("media=%q size=%d", media, size)
	}
	if signerCalls.Load() != 2 {
		t.Fatalf("signer calls=%d", signerCalls.Load())
	}
	if seenPayload.Load() != s3EmptyHash {
		t.Fatalf("get payload hash=%v", seenPayload.Load())
	}
}

type testSigner struct {
	fn func(req *http.Request, payloadHash string, now time.Time) error
}

func (s testSigner) Sign(req *http.Request, payloadHash string, now time.Time) error {
	return s.fn(req, payloadHash, now)
}

func TestS3AssetStoreRejectsUnsafeInputsWithoutRequests(t *testing.T) {
	var hits atomic.Int32
	srv, cfg := newTestS3Config("", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	})
	defer srv.Close()
	cfg.MaxBytes = 4
	store, err := NewS3AssetStore(cfg)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx := context.Background()
	badKeys := []string{"../escape", "owner/../escape", "/absolute", "owner//x", "owner\\x"}
	for _, key := range badKeys {
		if err := store.Put(ctx, key, strings.NewReader("x"), "image/png", 1, ""); !errors.Is(err, ErrValidation) {
			t.Fatalf("put key=%q err=%v", key, err)
		}
	}
	if err := store.Put(ctx, "owner-1/a", strings.NewReader("1234567890"), "image/png", 10, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("oversize put err=%v", err)
	}
	if err := store.Put(ctx, "owner-1/a", strings.NewReader("abc"), "image/png\r\nX: y", 3, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("media type err=%v", err)
	}
	if err := store.Put(ctx, "owner-1/a", strings.NewReader("abc"), "image/png", 2, ""); !errors.Is(err, ErrValidation) {
		t.Fatalf("size mismatch err=%v", err)
	}
	if _, _, _, err := store.Get(ctx, "owner-2", "owner-1/a"); !errors.Is(err, ErrValidation) {
		t.Fatalf("wrong owner err=%v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("unexpected requests: %d", hits.Load())
	}
}

func TestS3AssetStoreGetSizeLimit(t *testing.T) {
	var mode atomic.Int32
	srv, cfg := newTestS3Config("", func(w http.ResponseWriter, r *http.Request) {
		if mode.Load() == 1 {
			// Chunked/unknown-length oversized response.
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("12345678901"))
			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("12345678901"))
	})
	defer srv.Close()
	cfg.MaxBytes = 4
	store, err := NewS3AssetStore(cfg)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if _, _, _, err := store.Get(context.Background(), "owner-1", "owner-1/a"); !errors.Is(err, ErrValidation) {
		t.Fatalf("oversize get err=%v", err)
	}
	mode.Store(1)
	if _, _, _, err := store.Get(context.Background(), "owner-1", "owner-1/a"); !errors.Is(err, ErrValidation) {
		t.Fatalf("oversize chunked get err=%v", err)
	}
}

func TestS3AssetStoreStatusClassificationAndTruncatedLog(t *testing.T) {
	longBody := strings.Repeat("A", 2000) + "TAIL-SECRET"
	cases := []struct {
		name      string
		status    int
		body      string
		wantErr   error
		wantRetry bool
	}{
		{name: "bad request", status: 400, body: "bad", wantErr: ErrValidation, wantRetry: false},
		{name: "forbidden", status: 403, body: longBody, wantErr: ErrAuth, wantRetry: false},
		{name: "not found", status: 404, body: "missing", wantErr: ErrNotFound, wantRetry: false},
		{name: "conflict", status: 409, body: "conflict", wantErr: ErrConflict, wantRetry: false},
		{name: "request timeout", status: 408, body: "timeout", wantErr: ErrTimeout, wantRetry: true},
		{name: "rate limited", status: 429, body: "slow", wantErr: ErrRateLimited, wantRetry: true},
		{name: "teapot", status: 418, body: "teapot", wantErr: ErrClient, wantRetry: false},
		{name: "server error", status: 500, body: "boom", wantErr: ErrServer, wantRetry: true},
		{name: "redirect", status: 302, body: "", wantErr: ErrProtocol, wantRetry: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var logBuf bytes.Buffer
			var redirectHits atomic.Int32
			srv, cfg := newTestS3Config("", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/redirect" {
					redirectHits.Add(1)
					w.WriteHeader(http.StatusOK)
					return
				}
				if tc.status == http.StatusFound {
					w.Header().Set("Location", "/redirect")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			defer srv.Close()
			cfg.Logger = bufferLogger(&logBuf)
			store, err := NewS3AssetStore(cfg)
			if err != nil {
				t.Fatalf("new store: %v", err)
			}
			err = store.Put(context.Background(), "owner-1/a", strings.NewReader("abc"), "image/png", 3, "")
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
				t.Fatalf("redirect was followed")
			}
			if tc.name == "forbidden" {
				var pe *ProviderError
				if !errors.As(err, &pe) {
					t.Fatalf("not provider error")
				}
				if !strings.Contains(pe.Body, "<truncated>") {
					t.Fatalf("body not truncated: %q", pe.Body)
				}
				if len(pe.Body) > maxErrorBodyStored+len("...<truncated>")+8 {
					t.Fatalf("body too long: %d", len(pe.Body))
				}
				if strings.Contains(pe.Body, "TAIL-SECRET") {
					t.Fatalf("body leaked tail")
				}
				if !strings.Contains(logBuf.String(), "<truncated>") || strings.Contains(logBuf.String(), "TAIL-SECRET") {
					t.Fatalf("log not safely truncated: %q", logBuf.String())
				}
			}
		})
	}
}

func TestS3AssetStoreTimeoutAndCancellation(t *testing.T) {
	started := make(chan struct{}, 4)
	release := make(chan struct{})
	srv, cfg := newTestS3Config("", func(w http.ResponseWriter, r *http.Request) {
		started <- struct{}{}
		<-release
	})
	defer srv.Close()
	defer close(release)
	cfg.Timeout = 30 * time.Millisecond
	store, err := NewS3AssetStore(cfg)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	err = store.Put(context.Background(), "owner-1/a", strings.NewReader("abc"), "image/png", 3, "")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("timeout err=%v", err)
	}
	<-started

	// Pre-canceled context fails before any request.
	var hits atomic.Int32
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
	}))
	defer srv2.Close()
	cfg2 := cfg
	cfg2.Endpoint = srv2.URL
	cfg2.Timeout = time.Second
	store2, err := NewS3AssetStore(cfg2)
	if err != nil {
		t.Fatalf("new store2: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := store2.Put(ctx, "owner-1/a", strings.NewReader("abc"), "image/png", 3, ""); !errors.Is(err, ErrCanceled) {
		t.Fatalf("pre-cancel err=%v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("pre-canceled request reached server")
	}

	// Mid-flight cancellation.
	ctx2, cancel2 := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- store.Put(ctx2, "owner-1/a", strings.NewReader("abc"), "image/png", 3, "")
	}()
	<-started
	cancel2()
	if err := <-done; !errors.Is(err, ErrCanceled) {
		t.Fatalf("mid-cancel err=%v", err)
	}
}

func TestS3AssetStoreConfigValidation(t *testing.T) {
	base := S3AssetStoreConfig{
		Endpoint: "http://127.0.0.1:9", Bucket: "bucket", Region: "us-east-1",
		AccessKeyID: "ak", SecretAccessKey: "sk",
	}
	if _, err := NewS3AssetStore(base); err != nil {
		t.Fatalf("valid constructor should not require network: %v", err)
	}
	bad := []S3AssetStoreConfig{
		{},
		{Endpoint: "ftp://host", Bucket: "b", AccessKeyID: "a", SecretAccessKey: "s"},
		{Endpoint: "http://user:pass@host", Bucket: "b", AccessKeyID: "a", SecretAccessKey: "s"},
		{Endpoint: "http://host", Bucket: "../bad", AccessKeyID: "a", SecretAccessKey: "s"},
		{Endpoint: "http://host", Bucket: "b", Region: "r"},
	}
	for i, cfg := range bad {
		if _, err := NewS3AssetStore(cfg); !errors.Is(err, ErrConfig) {
			t.Fatalf("case %d err=%v, want config", i, err)
		}
	}
	if _, err := NewSigV4Signer("", "a", "s", ""); !errors.Is(err, ErrConfig) {
		t.Fatalf("signer missing region err=%v", err)
	}
}

func TestSigV4SignerDeterminismAndSensitivity(t *testing.T) {
	signer, err := NewSigV4Signer("us-east-1", "AKID", "SECRET", "")
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	now := time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)
	makeReq := func() *http.Request {
		req := httptest.NewRequest(http.MethodPut, "http://example.test/bucket/owner/a.png", nil)
		req.Header.Set("Content-Type", "image/png")
		return req
	}
	req1 := makeReq()
	req2 := makeReq()
	if err := signer.Sign(req1, sha256HexBytes([]byte("a")), now); err != nil {
		t.Fatalf("sign1: %v", err)
	}
	if err := signer.Sign(req2, sha256HexBytes([]byte("a")), now); err != nil {
		t.Fatalf("sign2: %v", err)
	}
	if req1.Header.Get("Authorization") != req2.Header.Get("Authorization") {
		t.Fatalf("signature not deterministic")
	}
	if strings.Contains(req1.Header.Get("Authorization"), "x-amz-security-token") {
		t.Fatalf("unexpected token signed header")
	}
	if sig := req1.Header.Get("Authorization"); !strings.Contains(sig, "Signature=") || len(strings.Split(sig, "Signature=")[1]) != 64 {
		t.Fatalf("bad signature shape: %q", sig)
	}
	req3 := makeReq()
	if err := signer.Sign(req3, sha256HexBytes([]byte("b")), now); err != nil {
		t.Fatalf("sign3: %v", err)
	}
	if req1.Header.Get("Authorization") == req3.Header.Get("Authorization") {
		t.Fatalf("signature did not change with payload")
	}
}
