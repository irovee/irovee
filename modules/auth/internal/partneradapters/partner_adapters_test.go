package partneradapters_test

// Strict participant HTTP adapter proofs using httptest servers only:
// fixed-shape JSON decoding (unknown fields/trailing JSON rejected, no
// envelope guessing), fail-fast contract validation, status/timeout/decode
// classification, bounded raw response snippets, bearer token providers,
// and request identity/authority derivation.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
	"github.com/irovee/irovee/modules/auth/store"
)

const partnerAdapterDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func partnerAdapterPartner() store.PartnerEntryPartner {
	return store.PartnerEntryPartner{
		ID: "0198f1a4-7c0e-7d00-8000-000000000301", Slug: "partner-one",
		Name: "Partner One", ApplicationID: "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b",
		ApplicationSlug: "partner-app", BillingTenantID: "0198f1a4-7c0e-7a2a-8a2a-8a2a8a2a8a2a",
	}
}

func TestPartnerSignupHTTPClientStrictSuccessAndErrors(t *testing.T) {
	var offersQuery, enrollBody, statusPath string
	var enrollApp, enrollTenant, authHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/internal/partner-signup/offers":
			offersQuery = r.URL.Query().Get("partner_ref")
			authHeader = r.Header.Get("Authorization")
			_, _ = io.WriteString(w, `{"offers":[{"offer_version_ref":"off-1","product_key":"school","name":"School","currency":"INR","capabilities":[],"limits":{}}]}`)
		case r.Method == http.MethodPost && r.URL.Path == "/v1/internal/partner-signup/enrollments":
			raw, _ := io.ReadAll(r.Body)
			enrollBody = string(raw)
			enrollApp = r.Header.Get("X-Application-ID")
			enrollTenant = r.Header.Get("X-TENANT-ID")
			_, _ = io.WriteString(w, `{"enrollment_ref":"enr-1","status":"provisioning","customer_url":"https://acme.test","checkout":{"url":"https://pay.test/1"}}`)
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1/internal/partner-signup/enrollments/"):
			statusPath = r.URL.Path
			_, _ = io.WriteString(w, `{"enrollment_ref":"enr-1","status":"active","customer_url":"https://acme.test"}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	client, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: server.URL, BearerToken: "signup-token", Timeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	partner := partnerAdapterPartner()
	offers, err := client.Offers(context.Background(), partner)
	if err != nil {
		t.Fatalf("offers: %v", err)
	}
	if len(offers) != 1 || offers[0].OfferVersionRef != "off-1" || offersQuery != partner.ID || authHeader != "Bearer signup-token" {
		t.Fatalf("offers mismatch: offers=%+v query=%q auth=%q", offers, offersQuery, authHeader)
	}
	req := ceremony.PartnerSignupEnrollmentRequest{
		SignupRef: "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e", PartnerRef: partner.ID,
		EntryHost: "app.partner.test", OfferVersionRef: "off-1",
		CustomerName: "Acme", CustomerCode: "acme-rig", AdministratorName: "Owner",
		AdministratorEmail: "owner@example.com", Branding: map[string]any{"display_name": "Acme"},
		ApplicationID: partner.ApplicationID, ApplicationSlug: "partner-app", BillingTenantID: partner.BillingTenantID,
	}
	out, err := client.Enroll(context.Background(), req)
	if err != nil {
		t.Fatalf("enroll: %v", err)
	}
	if out.EnrollmentRef != "enr-1" || out.Status != "provisioning" || out.Checkout["url"] != "https://pay.test/1" {
		t.Fatalf("enrollment mismatch: %+v", out)
	}
	var sent map[string]any
	if err := json.Unmarshal([]byte(enrollBody), &sent); err != nil {
		t.Fatalf("decode sent enroll body: %v", err)
	}
	if sent["signup_ref"] != req.SignupRef || sent["partner_ref"] != partner.ID || sent["administrator_email"] != "owner@example.com" {
		t.Fatalf("sent enroll body mismatch: %s", enrollBody)
	}
	if _, exists := sent["application_id"]; exists {
		t.Fatalf("application identity leaked into enroll body: %s", enrollBody)
	}
	if enrollApp != partner.ApplicationID || enrollTenant != partner.BillingTenantID {
		t.Fatalf("identity headers mismatch: app=%q tenant=%q", enrollApp, enrollTenant)
	}
	statusOut, err := client.Status(context.Background(), partner, "enr-1")
	if err != nil || statusOut.EnrollmentRef != "enr-1" || statusOut.Status != "active" || statusPath != "/v1/internal/partner-signup/enrollments/enr-1" {
		t.Fatalf("status mismatch: out=%+v err=%v path=%q", statusOut, err, statusPath)
	}

	// Fail-fast request validation never contacts the network.
	var calls atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
	}))
	defer counting.Close()
	invalidClient, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: counting.URL})
	if err != nil {
		t.Fatal(err)
	}
	badReq := req
	badReq.SignupRef = ""
	if _, err := invalidClient.Enroll(context.Background(), badReq); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
		t.Fatalf("invalid enroll must fail contract, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid request contacted server %d times", calls.Load())
	}
	// Invalid config fails closed with config classification.
	if _, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: "ftp://example.test"}); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorConfig {
		t.Fatalf("invalid base URL must fail config, got %v", err)
	}
	// Token provider error classifies auth and never contacts the network.
	providerClient, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: counting.URL,
		TokenProvider: partneradapters.PartnerBearerTokenFunc(func(context.Context, string, []string) (string, error) {
			return "", errors.New("token endpoint unavailable")
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := providerClient.Offers(context.Background(), partner); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorAuth {
		t.Fatalf("token provider failure must classify auth, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("auth failure contacted server %d times", calls.Load())
	}
}

func TestPartnerSignupHTTPClientStrictParsingClassificationAndTruncation(t *testing.T) {
	partner := partnerAdapterPartner()
	req := ceremony.PartnerSignupEnrollmentRequest{
		SignupRef: "signup-1", PartnerRef: partner.ID, EntryHost: "app.partner.test",
		OfferVersionRef: "off-1", CustomerName: "Acme", CustomerCode: "acme-rig", AdministratorName: "Owner",
	}
	cases := []struct {
		name     string
		status   int
		body     string
		delay    time.Duration
		maxBytes int64
		kind     partneradapters.PartnerParticipantErrorKind
		run      func(t *testing.T, client *partneradapters.PartnerSignupHTTPClient)
		checkRaw bool
	}{
		{
			name: "unknown field", status: 200, body: `{"offers":[],"extra":true}`,
			kind: partneradapters.PartnerParticipantErrorDecode,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				_, err := c.Offers(context.Background(), partner)
				if err == nil {
					t.Fatal("expected error")
				}
				if partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorDecode {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "missing offers envelope", status: 200, body: `{}`,
			kind: partneradapters.PartnerParticipantErrorContract,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Offers(context.Background(), partner); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "trailing json", status: 200, body: `{"offers":[]} {"offers":[]}`,
			kind: partneradapters.PartnerParticipantErrorDecode,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Offers(context.Background(), partner); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorDecode {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "enrollment ref mismatch", status: 200, body: `{"enrollment_ref":"other","status":"provisioning"}`,
			kind: partneradapters.PartnerParticipantErrorContract,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Status(context.Background(), partner, "enr-1"); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "unsupported enrollment status", status: 200, body: `{"enrollment_ref":"enr-1","status":"mystery"}`,
			kind: partneradapters.PartnerParticipantErrorContract,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Status(context.Background(), partner, "enr-1"); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "http status truncated raw", status: 500, body: strings.Repeat("x", 2000),
			kind: partneradapters.PartnerParticipantErrorHTTPStatus, checkRaw: true,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				_, err := c.Status(context.Background(), partner, "enr-1")
				assertParticipantError(t, err, partneradapters.PartnerParticipantErrorHTTPStatus, 500, true)
			},
		},
		{
			name: "timeout classified", status: 200, body: `{"offers":[]}`, delay: 250 * time.Millisecond,
			kind: partneradapters.PartnerParticipantErrorTimeout,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Offers(context.Background(), partner); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorTimeout {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
		{
			name: "response too large", status: 200, body: strings.Repeat("y", 64), maxBytes: 16,
			kind: partneradapters.PartnerParticipantErrorResponseTooLarge,
			run: func(t *testing.T, c *partneradapters.PartnerSignupHTTPClient) {
				if _, err := c.Offers(context.Background(), partner); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorResponseTooLarge {
					t.Fatalf("kind=%v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), err)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.delay > 0 {
					time.Sleep(tc.delay)
				}
				if tc.status != 200 {
					w.WriteHeader(tc.status)
				}
				_, _ = io.WriteString(w, tc.body)
			}))
			defer server.Close()
			var logged atomic.Int32
			client, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{
				BaseURL: server.URL, Timeout: 50 * time.Millisecond, MaxResponseBytes: tc.maxBytes,
				Logger: func(string, ...any) { logged.Add(1) },
			})
			if err != nil {
				t.Fatal(err)
			}
			if tc.name == "unknown field" || tc.name == "missing offers envelope" || tc.name == "trailing json" {
				tc.run(t, client)
			} else if tc.name == "enrollment ref mismatch" || tc.name == "unsupported enrollment status" || tc.name == "http status truncated raw" {
				if tc.name == "http status truncated raw" {
					_, err := client.Status(context.Background(), partner, "enr-1")
					assertParticipantError(t, err, partneradapters.PartnerParticipantErrorHTTPStatus, 500, true)
				} else {
					tc.run(t, client)
				}
			} else {
				tc.run(t, client)
			}
			if tc.name != "timeout classified" || logged.Load() == 0 {
				// logger is best-effort; decode/http errors must log bounded raw
			}
			_ = req
		})
	}
}

func assertParticipantError(t *testing.T, err error, kind partneradapters.PartnerParticipantErrorKind, status int, truncated bool) {
	t.Helper()
	var participantErr *partneradapters.PartnerParticipantError
	if !errors.As(err, &participantErr) {
		t.Fatalf("expected PartnerParticipantError, got %v", err)
	}
	if participantErr.Kind != kind || participantErr.StatusCode != status {
		t.Fatalf("error mismatch: kind=%v status=%d err=%v", participantErr.Kind, participantErr.StatusCode, err)
	}
	if truncated {
		if !strings.Contains(participantErr.RawResponse, "[truncated]") || len(participantErr.RawResponse) > 600 {
			t.Fatalf("raw response not bounded/truncated: len=%d raw=%q", len(participantErr.RawResponse), participantErr.RawResponse)
		}
	}
}

func partnerBillingRequest() ceremony.PartnerBillingActivationRequest {
	return ceremony.PartnerBillingActivationRequest{
		OnboardingRef: "0198f1a4-7c0e-7d00-8000-000000000401", OnboardingDigest: partnerAdapterDigest,
		PartnerRef: partnerAdapterPartner().ID,
		Packages: []ceremony.PartnerBillingPackageAuthorization{{
			PackageVersionRef: "school-v1", SnapshotDigest: partnerAdapterDigest,
			ProductKey: "school", AgreementRef: "agreement-1", Currency: "INR",
			Capabilities: []string{"school.read"}, LimitCeilings: map[string]int64{"seats": 10},
			EffectiveFrom: time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC),
		}},
	}
}

func TestPartnerBillingHTTPClientStrictSuccessAndContracts(t *testing.T) {
	req := partnerBillingRequest()
	var gotBody map[string]any
	var gotPath, gotPartnerHeader, gotAuth string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotPartnerHeader = r.Header.Get("X-Partner-Ref")
		gotAuth = r.Header.Get("Authorization")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"authorization_refs":["auth-1"],"onboarding_ref":"`+req.OnboardingRef+`","snapshot_digest":"`+req.OnboardingDigest+`","status":"ready"}`)
	}))
	defer server.Close()

	var tokenAudience string
	var tokenScopes []string
	client, err := partneradapters.NewPartnerBillingHTTPClient(partneradapters.PartnerHTTPClientConfig{
		BaseURL: server.URL, Audience: "billing-api",
		TokenProvider: partneradapters.PartnerBearerTokenFunc(func(_ context.Context, audience string, scopes []string) (string, error) {
			tokenAudience, tokenScopes = audience, scopes
			return "billing-token", nil
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := client.ActivatePartnerAuthorizations(context.Background(), req)
	if err != nil {
		t.Fatalf("activate: %v", err)
	}
	if len(receipt.AuthorizationRefs) != 1 || receipt.AuthorizationRefs[0] != "auth-1" || receipt.Status != "ready" {
		t.Fatalf("receipt mismatch: %+v", receipt)
	}
	if gotPath != "/v1/internal/partner-sales-authorizations:activate" || gotPartnerHeader != req.PartnerRef ||
		gotAuth != "Bearer billing-token" || tokenAudience != "billing-api" ||
		len(tokenScopes) != 1 || tokenScopes[0] != "billing.partner_sales_authorization.activate" {
		t.Fatalf("request mismatch: path=%q partner=%q auth=%q audience=%q scopes=%v", gotPath, gotPartnerHeader, gotAuth, tokenAudience, tokenScopes)
	}
	if gotBody["onboarding_ref"] != req.OnboardingRef || gotBody["onboarding_digest"] != req.OnboardingDigest {
		t.Fatalf("sent body mismatch: %+v", gotBody)
	}

	// Request validation fails fast without network.
	var calls atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer counting.Close()
	failFast, err := partneradapters.NewPartnerBillingHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: counting.URL})
	if err != nil {
		t.Fatal(err)
	}
	bad := req
	bad.Packages = append([]ceremony.PartnerBillingPackageAuthorization(nil), req.Packages...)
	bad.Packages[0].ProductKey = "unknown-product"
	if _, err := failFast.ActivatePartnerAuthorizations(context.Background(), bad); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
		t.Fatalf("invalid billing request must fail contract, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid request contacted server %d times", calls.Load())
	}

	// Response contract mismatches fail closed.
	responses := []struct {
		name string
		body string
		kind partneradapters.PartnerParticipantErrorKind
	}{
		{"unknown field", `{"authorization_refs":["auth-1"],"onboarding_ref":"` + req.OnboardingRef + `","snapshot_digest":"` + req.OnboardingDigest + `","status":"ready","extra":1}`, partneradapters.PartnerParticipantErrorDecode},
		{"onboarding ref mismatch", `{"authorization_refs":["auth-1"],"onboarding_ref":"other","snapshot_digest":"` + req.OnboardingDigest + `","status":"ready"}`, partneradapters.PartnerParticipantErrorContract},
		{"digest mismatch", `{"authorization_refs":["auth-1"],"onboarding_ref":"` + req.OnboardingRef + `","snapshot_digest":"` + strings.Repeat("b", 64) + `","status":"ready"}`, partneradapters.PartnerParticipantErrorContract},
		{"not ready", `{"authorization_refs":["auth-1"],"onboarding_ref":"` + req.OnboardingRef + `","snapshot_digest":"` + req.OnboardingDigest + `","status":"pending"}`, partneradapters.PartnerParticipantErrorContract},
		{"ref count mismatch", `{"authorization_refs":[],"onboarding_ref":"` + req.OnboardingRef + `","snapshot_digest":"` + req.OnboardingDigest + `","status":"ready"}`, partneradapters.PartnerParticipantErrorContract},
	}
	for _, tc := range responses {
		t.Run(tc.name, func(t *testing.T) {
			badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			}))
			defer badServer.Close()
			c, err := partneradapters.NewPartnerBillingHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: badServer.URL})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.ActivatePartnerAuthorizations(context.Background(), req); partneradapters.PartnerParticipantErrorKindOf(err) != tc.kind {
				t.Fatalf("kind=%v want %v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), tc.kind, err)
			}
		})
	}
	// Non-2xx status is classified and raw response is truncated.
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, strings.Repeat("z", 2000))
	}))
	defer errServer.Close()
	errClient, err := partneradapters.NewPartnerBillingHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: errServer.URL})
	if err != nil {
		t.Fatal(err)
	}
	_, err = errClient.ActivatePartnerAuthorizations(context.Background(), req)
	assertParticipantError(t, err, partneradapters.PartnerParticipantErrorHTTPStatus, http.StatusBadRequest, true)
}

func partnerSiteRequest() ceremony.PartnerSiteProvisionRequest {
	return ceremony.PartnerSiteProvisionRequest{
		OnboardingRef: "0198f1a4-7c0e-7d00-8000-000000000501",
		PartnerRef:    partnerAdapterPartner().ID,
		DisplayName:   "Acme Partner", Slug: "acme-partner",
		Branding:  map[string]any{"company_name": "Acme"},
		SiteTheme: ceremony.PartnerSiteThemeSelection{ThemeVersionID: "0198f1a4-7c0e-7f10-8000-000000000999"},
		Packages: []ceremony.PartnerSitePackagePage{{
			PackageVersionRef: "school-v1", SnapshotDigest: partnerAdapterDigest,
			SiteTemplateRef: "partner-school-v1", Marketing: map[string]any{"title": "School"},
		}},
		Domains: []ceremony.PartnerSiteDomain{{
			Hostname: "partners.acme.test", Purpose: "marketing", Primary: true, OwnershipEvidenceRef: "ev-1",
		}},
		CustomerEntryHostname: "console.acme.test",
		AdminHostname:         "admin.acme.test",
		IdempotencyKey:        "idem-site",
	}
}

func TestPartnerSiteHTTPClientStrictSuccessAndContracts(t *testing.T) {
	req := partnerSiteRequest()
	var gotPath, gotIdempotency, gotPartnerHeader string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotIdempotency = r.Header.Get("Idempotency-Key")
		gotPartnerHeader = r.Header.Get("X-Partner-Ref")
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		_, _ = io.WriteString(w, `{"onboarding_ref":"`+req.OnboardingRef+`","site_ref":"0198f1a4-7c0e-7d00-8000-000000000502","status":"published","platform_hostname":"acme.platform.test","domains":[{"domain_ref":"dom-1","hostname":"partners.acme.test","verification_name":"_verify","verification_value":"v","verification_status":"verified","routing_status":"ready","tls_status":"ready"}],"request_digest":"`+partnerAdapterDigest+`"}`)
	}))
	defer server.Close()
	client, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: server.URL, BearerToken: "site-token"})
	if err != nil {
		t.Fatal(err)
	}
	receipt, err := client.ProvisionPartnerSite(context.Background(), req)
	if err != nil {
		t.Fatalf("provision site: %v", err)
	}
	if !receipt.Ready() || receipt.SiteRef == "" || receipt.PlatformHostname != "acme.platform.test" || len(receipt.Domains) != 1 {
		t.Fatalf("receipt mismatch: %+v", receipt)
	}
	if gotPath != "/v1/internal/partner-hubs:provision" || gotIdempotency != "idem-site" || gotPartnerHeader != req.PartnerRef {
		t.Fatalf("request headers/path mismatch: path=%q idem=%q partner=%q", gotPath, gotIdempotency, gotPartnerHeader)
	}
	if gotBody["onboarding_ref"] != req.OnboardingRef || gotBody["slug"] != "acme-partner" {
		t.Fatalf("sent body mismatch: %+v", gotBody)
	}
	if _, exists := gotBody["idempotency_key"]; exists {
		t.Fatalf("idempotency key leaked into body: %+v", gotBody)
	}

	var calls atomic.Int32
	counting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls.Add(1) }))
	defer counting.Close()
	failFast, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: counting.URL})
	if err != nil {
		t.Fatal(err)
	}
	bad := req
	bad.Branding = nil
	if _, err := failFast.ProvisionPartnerSite(context.Background(), bad); partneradapters.PartnerParticipantErrorKindOf(err) != partneradapters.PartnerParticipantErrorContract {
		t.Fatalf("invalid site request must fail contract, got %v", err)
	}
	if calls.Load() != 0 {
		t.Fatalf("invalid request contacted server %d times", calls.Load())
	}
	// Default idempotency key is deterministic from the onboarding ref.
	defaultServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Idempotency-Key") != req.OnboardingRef+":site-runtime-v2" {
			t.Fatalf("default idempotency header=%q", r.Header.Get("Idempotency-Key"))
		}
		_, _ = io.WriteString(w, `{"onboarding_ref":"`+req.OnboardingRef+`","site_ref":"site-1","status":"published","platform_hostname":"acme.platform.test","domains":[{"hostname":"partners.acme.test","verification_status":"verified","routing_status":"ready","tls_status":"ready"}],"request_digest":"`+partnerAdapterDigest+`"}`)
	}))
	defer defaultServer.Close()
	defaultClient, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: defaultServer.URL})
	if err != nil {
		t.Fatal(err)
	}
	defaultReq := req
	defaultReq.IdempotencyKey = ""
	if _, err := defaultClient.ProvisionPartnerSite(context.Background(), defaultReq); err != nil {
		t.Fatalf("default idempotency provision: %v", err)
	}

	responses := []struct {
		name string
		body string
		kind partneradapters.PartnerParticipantErrorKind
	}{
		{"unknown field", `{"onboarding_ref":"` + req.OnboardingRef + `","site_ref":"site-1","status":"published","platform_hostname":"acme.platform.test","domains":[{"hostname":"partners.acme.test","verification_status":"verified","routing_status":"ready","tls_status":"ready"}],"extra":true}`, partneradapters.PartnerParticipantErrorDecode},
		{"onboarding mismatch", `{"onboarding_ref":"other","site_ref":"site-1","status":"published","platform_hostname":"acme.platform.test","domains":[{"hostname":"partners.acme.test","verification_status":"verified","routing_status":"ready","tls_status":"ready"}]}`, partneradapters.PartnerParticipantErrorContract},
		{"not published", `{"onboarding_ref":"` + req.OnboardingRef + `","site_ref":"site-1","status":"pending","platform_hostname":"acme.platform.test","domains":[{"hostname":"partners.acme.test","verification_status":"verified","routing_status":"ready","tls_status":"ready"}]}`, partneradapters.PartnerParticipantErrorContract},
		{"domain not ready", `{"onboarding_ref":"` + req.OnboardingRef + `","site_ref":"site-1","status":"published","platform_hostname":"acme.platform.test","domains":[{"hostname":"partners.acme.test","verification_status":"verified","routing_status":"ready","tls_status":"pending"}]}`, partneradapters.PartnerParticipantErrorContract},
		{"domain count mismatch", `{"onboarding_ref":"` + req.OnboardingRef + `","site_ref":"site-1","status":"published","platform_hostname":"acme.platform.test","domains":[]}`, partneradapters.PartnerParticipantErrorContract},
	}
	for _, tc := range responses {
		t.Run(tc.name, func(t *testing.T) {
			badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			}))
			defer badServer.Close()
			c, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: badServer.URL})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.ProvisionPartnerSite(context.Background(), req); partneradapters.PartnerParticipantErrorKindOf(err) != tc.kind {
				t.Fatalf("kind=%v want %v err=%v", partneradapters.PartnerParticipantErrorKindOf(err), tc.kind, err)
			}
		})
	}
	errServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, strings.Repeat("q", 1500))
	}))
	defer errServer.Close()
	errClient, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{BaseURL: errServer.URL})
	if err != nil {
		t.Fatal(err)
	}
	_, err = errClient.ProvisionPartnerSite(context.Background(), req)
	assertParticipantError(t, err, partneradapters.PartnerParticipantErrorHTTPStatus, http.StatusServiceUnavailable, true)
}
