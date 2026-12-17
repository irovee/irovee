package partneradapters_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
)

const controlPlaneTestDigest = "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc"

func controlPlaneTestRequest() ceremony.PartnerControlPlaneProvisionRequest {
	return ceremony.PartnerControlPlaneProvisionRequest{
		OnboardingRef:    "0198f1a4-7c0e-7d00-8000-000000000701",
		OnboardingDigest: controlPlaneTestDigest,
		PartnerRef:       "0198f1a4-7c0e-7d00-8000-000000000301",
		PartnerSlug:      "acme-control",
		PartnerName:      "Acme",
		AdminName:        "Admin",
		AdminEmail:       "admin@acme.test",
		BaseDomain:       "partners.acme.test",
		Draft:            map[string]any{},
		IdempotencyKey:   "idem-control-plane",
	}
}

func TestPartnerControlPlaneHTTPClientStrictSuccess(t *testing.T) {
	req := controlPlaneTestRequest()
	appID := "0198f1a4-7c0e-7f10-8000-000000000702"
	var mu sync.Mutex
	var requests int
	var seenMethod, seenPath, seenAuth, seenIdem string
	var seenBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		requests++
		seenMethod, seenPath = r.Method, r.URL.Path
		seenAuth, seenIdem = r.Header.Get("Authorization"), r.Header.Get("Idempotency-Key")
		_ = json.Unmarshal(raw, &seenBody)
		mu.Unlock()
		_, _ = io.WriteString(w, `{"onboarding_ref":"`+req.OnboardingRef+`","onboarding_digest":"`+req.OnboardingDigest+`","application_id":"`+appID+`","app_id":"`+appID+`","oauth_client_id":"customer-web","erp_hostname":"console.acme.test","admin_hostname":"admin.acme.test","status":"provisioning"}`)
	}))
	defer server.Close()

	var audience string
	var scopes []string
	client, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL:  server.URL,
		Audience: "",
		Timeout:  2 * time.Second,
		TokenProvider: partneradapters.PartnerBearerTokenFunc(func(_ context.Context, aud string, requested []string) (string, error) {
			audience, scopes = aud, requested
			return "control-token", nil
		}),
	})
	if err != nil {
		t.Fatalf("constructor: %v", err)
	}

	// Missing expected-version context fails closed before any network call.
	if _, err := client.ProvisionPartnerControlPlane(context.Background(), req); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
		t.Fatalf("missing expected version must fail contract, got %v", err)
	}
	mu.Lock()
	if requests != 0 {
		t.Fatalf("contract failure contacted server %d times", requests)
	}
	mu.Unlock()

	receipt, err := client.ProvisionPartnerControlPlane(partneradapters.WithExpectedVersion(context.Background(), 7), req)
	if err != nil {
		t.Fatalf("provision: %v", err)
	}
	if receipt.OnboardingRef != req.OnboardingRef || receipt.OnboardingDigest != req.OnboardingDigest ||
		receipt.ApplicationID != appID || receipt.OAuthClientID != "customer-web" ||
		receipt.ERPHostname != "console.acme.test" || receipt.AdminHostname != "admin.acme.test" ||
		receipt.Status != "provisioning" {
		t.Fatalf("receipt mismatch: %+v", receipt)
	}
	mu.Lock()
	defer mu.Unlock()
	if requests != 1 || seenMethod != http.MethodPost ||
		seenPath != "/v1/internal/partner-onboardings/"+req.OnboardingRef+"/control-plane" ||
		seenAuth != "Bearer control-token" || seenIdem != "idem-control-plane" {
		t.Fatalf("request mismatch calls=%d method=%q path=%q auth=%q idem=%q",
			requests, seenMethod, seenPath, seenAuth, seenIdem)
	}
	if seenBody["expected_version"] != float64(7) {
		t.Fatalf("expected_version body mismatch: %#v", seenBody)
	}
	if audience != "auth-api" || len(scopes) != 1 || scopes[0] != "auth.partner_onboarding.execute" {
		t.Fatalf("token provider audience=%q scopes=%v", audience, scopes)
	}

	// Empty idempotency key derives the deterministic key from onboarding ref/digest.
	defaultReq := req
	defaultReq.IdempotencyKey = ""
	var defaultIdem string
	defaultServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defaultIdem = r.Header.Get("Idempotency-Key")
		_, _ = io.WriteString(w, `{"onboarding_ref":"`+req.OnboardingRef+`","onboarding_digest":"`+req.OnboardingDigest+`","application_id":"`+appID+`","oauth_client_id":"customer-web","erp_hostname":"console.acme.test","admin_hostname":"admin.acme.test","status":"provisioning"}`)
	}))
	defer defaultServer.Close()
	defaultClient, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: defaultServer.URL, BearerToken: "control-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := defaultClient.ProvisionPartnerControlPlane(partneradapters.WithExpectedVersion(context.Background(), 2), defaultReq); err != nil {
		t.Fatalf("default idempotency provision: %v", err)
	}
	wantIdem := "partner-control-plane:" + req.OnboardingRef + ":" + req.OnboardingDigest
	if defaultIdem != wantIdem {
		t.Fatalf("default idempotency header=%q want %q", defaultIdem, wantIdem)
	}
}

func TestPartnerControlPlaneHTTPClientStrictParsingAndContractMismatches(t *testing.T) {
	req := controlPlaneTestRequest()
	appID := "0198f1a4-7c0e-7f10-8000-000000000702"
	validBody := func() map[string]any {
		return map[string]any{
			"onboarding_ref": req.OnboardingRef, "onboarding_digest": req.OnboardingDigest,
			"application_id": appID, "oauth_client_id": "customer-web",
			"erp_hostname": "console.acme.test", "admin_hostname": "admin.acme.test",
			"status": "provisioning",
		}
	}
	marshalBody := func(body map[string]any) string {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	cases := []struct {
		name string
		body string
		kind partneradapters.PartnerParticipantErrorKind
	}{
		{
			name: "unknown field",
			body: func() string {
				body := validBody()
				body["extra"] = true
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorDecode,
		},
		{
			name: "trailing json",
			body: marshalBody(validBody()) + ` {"again":true}`,
			kind: partneradapters.PartnerParticipantErrorDecode,
		},
		{
			name: "onboarding ref mismatch",
			body: func() string {
				body := validBody()
				body["onboarding_ref"] = "other-ref"
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorContract,
		},
		{
			name: "digest mismatch",
			body: func() string {
				body := validBody()
				body["onboarding_digest"] = strings.Repeat("b", 64)
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorContract,
		},
		{
			name: "application aliases disagree",
			body: func() string {
				body := validBody()
				body["app_id"] = "0198f1a4-7c0e-7f10-8000-000000000799"
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorContract,
		},
		{
			name: "missing application id",
			body: func() string {
				body := validBody()
				delete(body, "application_id")
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorContract,
		},
		{
			name: "missing status",
			body: func() string {
				body := validBody()
				body["status"] = ""
				return marshalBody(body)
			}(),
			kind: partneradapters.PartnerParticipantErrorContract,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			client, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: server.URL})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.ProvisionPartnerControlPlane(partneradapters.WithExpectedVersion(context.Background(), 3), req)
			if partneradapters.PartnerParticipantErrorKindOf(err) != tc.kind {
				t.Fatalf("kind=%v want %v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), tc.kind, err)
			}
		})
	}

	// Fail-fast request validation never contacts the network.
	var calls atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer counting.Close()
	failFast, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: counting.URL})
	if err != nil {
		t.Fatal(err)
	}
	invalidRequests := []func(*ceremony.PartnerControlPlaneProvisionRequest){
		func(r *ceremony.PartnerControlPlaneProvisionRequest) { r.PartnerName = "" },
		func(r *ceremony.PartnerControlPlaneProvisionRequest) { r.AdminEmail = "" },
		func(r *ceremony.PartnerControlPlaneProvisionRequest) { r.OnboardingDigest = "short" },
		func(r *ceremony.PartnerControlPlaneProvisionRequest) { r.BaseDomain = "" },
	}
	for i, mutate := range invalidRequests {
		bad := req
		mutate(&bad)
		if _, err := failFast.ProvisionPartnerControlPlane(partneradapters.WithExpectedVersion(context.Background(), 1), bad); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
			t.Fatalf("invalid request %d must fail contract, got %v", i, err)
		}
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid requests contacted server %d times", calls.Load())
	}
}

func TestPartnerControlPlaneHTTPClientErrorStatusTimeoutAndTruncation(t *testing.T) {
	req := controlPlaneTestRequest()
	ctxFor := func() context.Context { return partneradapters.WithExpectedVersion(context.Background(), 2) }

	// Non-2xx status classification with truncated raw snippet and bounded logs.
	var logMu sync.Mutex
	var logged []string
	logger := func(format string, args ...any) {
		logMu.Lock()
		defer logMu.Unlock()
		logged = append(logged, fmt.Sprintf(format, args...))
	}
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, strings.Repeat("x", 2000))
	}))
	defer errServer.Close()
	errClient, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: errServer.URL, BearerToken: "control-token", Timeout: time.Second, Logger: logger,
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = errClient.ProvisionPartnerControlPlane(ctxFor(), req)
	assertParticipantError(t, err, partneradapters.PartnerParticipantErrorHTTPStatus, http.StatusServiceUnavailable, true)
	if len(logged) == 0 {
		t.Fatal("HTTP status failure must be logged with bounded raw snippet")
	}
	logMu.Lock()
	foundTruncatedLog := false
	for _, entry := range logged {
		if strings.Contains(entry, "[truncated]") {
			foundTruncatedLog = true
		}
		if strings.Contains(entry, strings.Repeat("x", 600)) {
			logMu.Unlock()
			t.Fatalf("logged raw response is not bounded: len=%d", len(entry))
		}
	}
	logMu.Unlock()
	if !foundTruncatedLog {
		t.Fatalf("logger must receive truncated raw snippet, got %v", logged)
	}

	// Response too large classification.
	largeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, strings.Repeat("y", 128))
	}))
	defer largeServer.Close()
	largeClient, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: largeServer.URL, Timeout: time.Second, MaxResponseBytes: 32,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := largeClient.ProvisionPartnerControlPlane(ctxFor(), req); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorResponseTooLarge {
		t.Fatalf("response too large kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
	}

	// Timeout classification.
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(250 * time.Millisecond)
		_, _ = io.WriteString(w, `{}`)
	}))
	defer slowServer.Close()
	timeoutClient, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: slowServer.URL, Timeout: 40 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := timeoutClient.ProvisionPartnerControlPlane(ctxFor(), req); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorTimeout {
		t.Fatalf("timeout kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
	}

	// Context cancellation classification.
	cancelCtx, cancel := context.WithCancel(partneradapters.WithExpectedVersion(context.Background(), 2))
	cancel()
	if _, err := timeoutClient.ProvisionPartnerControlPlane(cancelCtx, req); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorCanceled {
		t.Fatalf("canceled kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
	}
}

func TestPartnerControlPlaneHTTPClientMissingConfigAndAuthFailure(t *testing.T) {
	if _, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{}); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorConfig {
		t.Fatalf("empty base URL must fail config, got %v", err)
	}
	if _, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: "ftp://example.test"}); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorConfig {
		t.Fatalf("non-http base URL must fail config, got %v", err)
	}
	var calls atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer counting.Close()
	client, err := partneradapters.NewPartnerControlPlaneHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: counting.URL,
		TokenProvider: partneradapters.PartnerBearerTokenFunc(func(context.Context, string, []string) (string, error) {
			return "", errors.New("token endpoint unavailable")
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.ProvisionPartnerControlPlane(partneradapters.WithExpectedVersion(context.Background(), 1), controlPlaneTestRequest())
	if partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorAuth {
		t.Fatalf("token provider failure must classify auth, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("auth failure contacted server %d times", calls.Load())
	}
}
