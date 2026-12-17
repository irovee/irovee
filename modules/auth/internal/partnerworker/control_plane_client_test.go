package partnerworker_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
	"github.com/irovee/irovee/modules/auth/internal/partnerworker"
)

func TestControlPlaneHTTPClientStrictFixedShape(t *testing.T) {
	runID := testUUID(t)
	partnerID := testUUID(t)
	appID := "0198f1a4-7c0e-7f10-8000-000000000701"
	var mu sync.Mutex
	var requests int
	var seenPath, seenMethod, seenAuth, seenIdem string
	var seenBody map[string]any
	responseBody := `{"onboarding_ref":"` + runID + `","onboarding_digest":"` + testDigest + `","application_id":"` + appID + `","app_id":"` + appID + `","oauth_client_id":"customer-web","erp_hostname":"console.acme.test","admin_hostname":"admin.acme.test","status":"provisioning"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		requests++
		seenPath, seenMethod = r.URL.Path, r.Method
		seenAuth, seenIdem = r.Header.Get("Authorization"), r.Header.Get("Idempotency-Key")
		_ = json.NewDecoder(r.Body).Decode(&seenBody)
		body := responseBody
		mu.Unlock()
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client, err := partnerworker.NewControlPlaneHTTPClient(partnerworker.ControlPlaneHTTPClientConfig{
		BaseURL: server.URL, BearerToken: "control-token", Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	request := ceremony.PartnerControlPlaneProvisionRequest{
		OnboardingRef: runID, OnboardingDigest: testDigest, PartnerRef: partnerID,
		PartnerSlug: "acme-control", PartnerName: "Acme", AdminName: "Admin",
		AdminEmail: "admin@acme.test", BaseDomain: "partners.acme.test",
		Draft: map[string]any{}, IdempotencyKey: "idem-control-plane",
	}
	// Missing expected version context fails closed before any network call.
	if _, err := client.ProvisionPartnerControlPlane(context.Background(), request); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
		t.Fatalf("missing expected version must fail contract, got %v", err)
	}
	if requests != 0 {
		t.Fatalf("contract failure contacted server %d times", requests)
	}
	receipt, err := client.ProvisionPartnerControlPlane(partnerworker.WithExpectedVersion(context.Background(), 7), request)
	if err != nil {
		t.Fatalf("control plane call: %v", err)
	}
	if receipt.OnboardingRef != runID || receipt.OnboardingDigest != testDigest || receipt.ApplicationID != appID ||
		receipt.OAuthClientID != "customer-web" || receipt.ERPHostname != "console.acme.test" ||
		receipt.AdminHostname != "admin.acme.test" || receipt.Status != "provisioning" {
		t.Fatalf("receipt mismatch: %+v", receipt)
	}
	if requests != 1 || seenMethod != http.MethodPost || seenPath != "/v1/internal/partner-onboardings/"+runID+"/control-plane" ||
		seenAuth != "Bearer control-token" || seenIdem != "idem-control-plane" {
		t.Fatalf("request mismatch: calls=%d method=%q path=%q auth=%q idem=%q", requests, seenMethod, seenPath, seenAuth, seenIdem)
	}
	if seenBody["expected_version"] != float64(7) {
		t.Fatalf("expected_version body mismatch: %#v", seenBody)
	}

	// Unknown response fields fail strict decoding.
	mu.Lock()
	responseBody = `{"onboarding_ref":"` + runID + `","onboarding_digest":"` + testDigest + `","application_id":"` + appID + `","app_id":"` + appID + `","oauth_client_id":"customer-web","erp_hostname":"console.acme.test","admin_hostname":"admin.acme.test","status":"provisioning","extra":true}`
	mu.Unlock()
	if _, err := client.ProvisionPartnerControlPlane(partnerworker.WithExpectedVersion(context.Background(), 7), request); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorDecode {
		t.Fatalf("unknown field must fail decode, got %v", err)
	}

	if _, err := partnerworker.NewControlPlaneHTTPClient(partnerworker.ControlPlaneHTTPClientConfig{BaseURL: "ftp://bad"}); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorConfig {
		t.Fatalf("invalid URL must fail config, got %v", err)
	}
}

func TestControlPlaneHTTPClientResponseStatusClassification(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(strings.Repeat("x", 600)))
	}))
	defer server.Close()
	client, err := partnerworker.NewControlPlaneHTTPClient(partnerworker.ControlPlaneHTTPClientConfig{
		BaseURL: server.URL, BearerToken: "tok", Timeout: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	request := ceremony.PartnerControlPlaneProvisionRequest{
		OnboardingRef: testUUID(t), OnboardingDigest: testDigest, PartnerRef: testUUID(t),
		PartnerSlug: "acme", PartnerName: "Acme", AdminName: "Admin",
		AdminEmail: "admin@acme.test", BaseDomain: "partners.acme.test", Draft: map[string]any{},
	}
	_, err = client.ProvisionPartnerControlPlane(partnerworker.WithExpectedVersion(context.Background(), 2), request)
	if partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorHTTPStatus {
		t.Fatalf("unexpected kind for non-2xx: %v", err)
	}
	if !strings.Contains(err.Error(), "status=503") {
		t.Fatalf("status not classified in message: %v", err)
	}
	if strings.Contains(err.Error(), strings.Repeat("x", 513)) {
		t.Fatalf("raw response snippet not bounded: %v", err)
	}
}
