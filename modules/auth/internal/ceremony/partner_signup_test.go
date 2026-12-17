package ceremony_test

// Wave-5 public partner signup proofs: signup session mint/expiry/host
// binding, idempotency digest replay/conflict, duplicate customer-code
// conflict, enrollment state transition, and the 72h verified-signup proof
// chain (challenge -> session -> public signup).

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type countingPartnerSignupGateway struct {
	offers       []ceremony.PartnerSignupOffer
	enrollCalls  int
	offersCalls  int
	statusCalls  int
	enrollStatus string
	customerURL  string
	enrollmentID string
}

func (g *countingPartnerSignupGateway) Offers(context.Context, store.PartnerEntryPartner) ([]ceremony.PartnerSignupOffer, error) {
	g.offersCalls++
	return append([]ceremony.PartnerSignupOffer(nil), g.offers...), nil
}

func (g *countingPartnerSignupGateway) Enroll(_ context.Context, req ceremony.PartnerSignupEnrollmentRequest) (ceremony.PartnerSignupEnrollment, error) {
	g.enrollCalls++
	status := g.enrollStatus
	if status == "" {
		status = "provisioning"
	}
	ref := g.enrollmentID
	if ref == "" {
		ref = "enrollment-test-1"
	}
	return ceremony.PartnerSignupEnrollment{
		EnrollmentRef: ref, Status: status, CustomerURL: g.customerURL,
		Checkout: map[string]any{"url": "https://checkout.test/" + ref},
	}, nil
}

func (g *countingPartnerSignupGateway) Status(_ context.Context, _ store.PartnerEntryPartner, ref string) (ceremony.PartnerSignupEnrollment, error) {
	g.statusCalls++
	status := g.enrollStatus
	if status == "" {
		status = "provisioning"
	}
	return ceremony.PartnerSignupEnrollment{EnrollmentRef: ref, Status: status, CustomerURL: g.customerURL}, nil
}

func signupTestRequest() ceremony.PartnerSignupEnrollmentRequest {
	return ceremony.PartnerSignupEnrollmentRequest{
		OfferVersionRef:   "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e",
		CustomerName:      "  Acme Rig  ",
		CustomerCode:      " ACME-RIG ",
		AdministratorName: "  Owner  ",
		Branding:          map[string]any{"display_name": "Acme"},
	}
}

func TestPartnerSignupSessionIdempotencyAndConflict(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	notifier := &partnerCaptureNotifier{}
	gateway := &countingPartnerSignupGateway{
		offers: []ceremony.PartnerSignupOffer{{
			OfferVersionRef: "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e",
			ProductKey:      "school", Name: "School", Currency: "INR",
		}},
		customerURL: "https://acme-rig.partner.test",
	}
	svc := partnerEntryService(t, st, clock, notifier, gateway)

	offers, err := svc.SignupOffers(ctx, base.EntryHost)
	if err != nil || len(offers) != 1 || gateway.offersCalls != 1 {
		t.Fatalf("offers=%+v err=%v calls=%d", offers, err, gateway.offersCalls)
	}

	challengeID, err := svc.RequestSignupCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := svc.VerifySignup(ctx, base.EntryHost, challengeID, notifier.code)
	if err != nil {
		t.Fatalf("verify signup: %v", err)
	}
	if raw == "" {
		t.Fatal("empty signup session token")
	}
	var sessionHash, sessionStatus string
	var sessionExpires time.Time
	if err := pool.QueryRow(ctx, `SELECT token_hash, status, expires_at FROM auth.partner_signup_sessions LIMIT 1`).Scan(&sessionHash, &sessionStatus, &sessionExpires); err != nil {
		t.Fatal(err)
	}
	if sessionHash == raw || len(sessionHash) != 64 {
		t.Fatal("raw signup session token persisted")
	}
	if sessionStatus != "active" || !sessionExpires.Equal(now.Add(15*time.Minute)) {
		t.Fatalf("signup session state: status=%q expires=%v", sessionStatus, sessionExpires)
	}
	var challengeStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_entry_challenges WHERE id = $1::uuid`, challengeID).Scan(&challengeStatus); err != nil || challengeStatus != "consumed" {
		t.Fatalf("signup challenge must be consumed: status=%q err=%v", challengeStatus, err)
	}

	req := signupTestRequest()
	signup, out, err := svc.CreateSignup(ctx, base.EntryHost, raw, "idem-1", req)
	if err != nil {
		t.Fatalf("create signup: %v", err)
	}
	if signup.ID == "" || signup.Status != "provisioning" || signup.BillingEnrollmentRef != "enrollment-test-1" ||
		signup.CustomerCode != "acme-rig" || signup.CustomerName != "Acme Rig" || signup.AdministratorName != "Owner" {
		t.Fatalf("created signup mismatch: %+v", signup)
	}
	if out.EnrollmentRef != "enrollment-test-1" || out.Status != "provisioning" ||
		out.CustomerURL != "https://acme-rig.partner.test" || out.Checkout["url"] != "https://checkout.test/enrollment-test-1" {
		t.Fatalf("enrollment mismatch: %+v", out)
	}
	if gateway.enrollCalls != 1 {
		t.Fatalf("enroll calls = %d, want 1", gateway.enrollCalls)
	}
	if len(signup.RequestDigest) != 64 {
		t.Fatalf("request digest must be 64 hex chars, got %q", signup.RequestDigest)
	}
	var persistedStatus, persistedDigest, persistedRef string
	var sessionStatus2 string
	if err := pool.QueryRow(ctx, `SELECT status, request_digest, billing_enrollment_ref FROM auth.partner_public_signups WHERE id = $1::uuid`, signup.ID).
		Scan(&persistedStatus, &persistedDigest, &persistedRef); err != nil {
		t.Fatal(err)
	}
	if persistedStatus != "provisioning" || persistedRef != "enrollment-test-1" || len(persistedDigest) != 64 {
		t.Fatalf("persisted signup mismatch: status=%q ref=%q digest=%q", persistedStatus, persistedRef, persistedDigest)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_signup_sessions LIMIT 1`).Scan(&sessionStatus2); err != nil || sessionStatus2 != "consumed" {
		t.Fatalf("signup session must be consumed: status=%q err=%v", sessionStatus2, err)
	}
	if !svc.VerifiedSignupEmail(ctx, base.PartnerID, "acme-rig", " Owner@Example.com ") {
		t.Fatal("verified signup proof must bind exact partner/code/email")
	}
	if svc.VerifiedSignupEmail(ctx, base.PartnerID, "other-code", "owner@example.com") ||
		svc.VerifiedSignupEmail(ctx, base.PartnerID, "acme-rig", "stranger@example.com") ||
		svc.VerifiedSignupEmail(ctx, base.OtherPartnerID, "acme-rig", "owner@example.com") {
		t.Fatal("verified signup proof must fail closed on any mismatch")
	}

	// Idempotent replay with the consumed session token and same payload
	// returns the stored enrollment and never calls the gateway again.
	replayed, replayOut, err := svc.CreateSignup(ctx, base.EntryHost, raw, "idem-1", req)
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if replayed.ID != signup.ID || replayed.BillingEnrollmentRef != "enrollment-test-1" ||
		replayOut.EnrollmentRef != "enrollment-test-1" || replayOut.Status != "provisioning" ||
		gateway.enrollCalls != 1 {
		t.Fatalf("replay mismatch: signup=%+v out=%+v calls=%d", replayed, replayOut, gateway.enrollCalls)
	}
	if replayOut.Checkout["url"] != "https://checkout.test/enrollment-test-1" {
		t.Fatalf("replay checkout not restored: %+v", replayOut)
	}

	// Same key + different payload conflicts.
	changed := req
	changed.CustomerName = "Changed Customer"
	if _, _, err := svc.CreateSignup(ctx, base.EntryHost, raw, "idem-1", changed); err != ceremony.ErrPartnerSignupIdempotencyConflict {
		t.Fatalf("idempotency digest mismatch must conflict, got %v", err)
	}

	// Duplicate customer code under a new session + new idempotency key
	// conflicts with a stable customer-code error.
	challenge2, err := svc.RequestSignupCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	raw2, err := svc.VerifySignup(ctx, base.EntryHost, challenge2, notifier.code)
	if err != nil {
		t.Fatalf("verify signup 2: %v", err)
	}
	duplicate := signupTestRequest()
	if _, _, err := svc.CreateSignup(ctx, base.EntryHost, raw2, "idem-2", duplicate); err != ceremony.ErrPartnerSignupCustomerCodeConflict {
		t.Fatalf("duplicate customer code must conflict, got %v", err)
	}

	// Wrong-host session binding: an extra customer_web host on the same app
	// resolves the same partner, but the session is bound to the exact entry
	// host and must not be accepted there.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
		SELECT gen_random_uuid(), application_id, app_identity_id, 'prod2', 'customer_web', 'app.partner2.test', 'https://app.partner2.test', 'active'
		FROM auth.app_identity_domains WHERE hostname = $1 AND surface_key = 'customer_web' LIMIT 1`, base.EntryHost); err != nil {
		t.Fatalf("seed alternate host: %v", err)
	}
	req3 := signupTestRequest()
	req3.CustomerCode = "acme-rig-2"
	if _, _, err := svc.CreateSignup(ctx, "app.partner2.test", raw2, "idem-3", req3); err != ceremony.ErrPartnerSignupSessionInvalid {
		t.Fatalf("wrong host session must fail invalid, got %v", err)
	}

	// Expired session fails closed.
	now = now.Add(16 * time.Minute)
	req4 := signupTestRequest()
	req4.CustomerCode = "acme-rig-4"
	if _, _, err := svc.CreateSignup(ctx, base.EntryHost, raw2, "idem-4", req4); err != ceremony.ErrPartnerSignupSessionInvalid {
		t.Fatalf("expired session must fail invalid, got %v", err)
	}

	// Status lookup is scoped to the exact partner + host and refreshes from
	// the gateway when configured.
	got, statusOut, err := svc.SignupStatus(ctx, base.EntryHost, signup.ID)
	if err != nil || got.ID != signup.ID || statusOut.EnrollmentRef != "enrollment-test-1" || gateway.statusCalls != 1 {
		t.Fatalf("status lookup=%+v out=%+v err=%v calls=%d", got, statusOut, err, gateway.statusCalls)
	}
	if _, _, err := svc.SignupStatus(ctx, "app.partner2.test", signup.ID); err != ceremony.ErrPartnerSignupNotFound {
		t.Fatalf("cross-host signup status must fail not found, got %v", err)
	}

	// Verified proof expires outside the 72h horizon.
	now = now.Add(73 * time.Hour)
	if svc.VerifiedSignupEmail(ctx, base.PartnerID, "acme-rig", "owner@example.com") {
		t.Fatal("stale verified signup proof must not bind")
	}
}

func TestPartnerSignupSellerWorkspaceGuardAndInProcessGateway(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	notifier := &partnerCaptureNotifier{}
	svc := partnerEntryService(t, st, nil, notifier, ceremony.NewInProcessPartnerSignupGateway(ceremony.PartnerSignupOffer{
		OfferVersionRef: "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e", ProductKey: "school", Name: "School",
	}))

	// Unbound seller workspace fails closed for offers/bootstrap/create.
	if _, err := pool.Exec(ctx, `UPDATE auth.partners SET signup_billing_tenant_id = NULL WHERE id = $1::uuid`, base.PartnerID); err != nil {
		t.Fatal(err)
	}
	boot, err := svc.Bootstrap(ctx, base.EntryHost)
	if err != nil {
		t.Fatal(err)
	}
	if boot.SignupEnabled || boot.SignupDisabledReason != "partner_signup.seller_workspace_not_configured" {
		t.Fatalf("unbound bootstrap=%+v", boot)
	}
	if _, err := svc.SignupOffers(ctx, base.EntryHost); err != ceremony.ErrPartnerSignupSellerWorkspaceUnavailable {
		t.Fatalf("unbound offers must fail closed, got %v", err)
	}
	if _, _, err := svc.CreateSignup(ctx, base.EntryHost, "token", "idem", signupTestRequest()); err != ceremony.ErrPartnerSignupSellerWorkspaceUnavailable {
		t.Fatalf("unbound create must fail closed, got %v", err)
	}

	// Rebind to the governed seller tenant and prove the in-process gateway
	// completes a signup without contacting any HTTP participant.
	if _, err := pool.Exec(ctx, `UPDATE auth.partners SET signup_billing_tenant_id = $2::uuid WHERE id = $1::uuid`, base.PartnerID, base.SellerTenant); err != nil {
		t.Fatal(err)
	}
	offers, err := svc.SignupOffers(ctx, base.EntryHost)
	if err != nil || len(offers) != 1 || !strings.EqualFold(offers[0].Name, "School") {
		t.Fatalf("offers=%+v err=%v", offers, err)
	}
	challenge, err := svc.RequestSignupCode(ctx, base.EntryHost, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := svc.VerifySignup(ctx, base.EntryHost, challenge, notifier.code)
	if err != nil {
		t.Fatal(err)
	}
	signup, out, err := svc.CreateSignup(ctx, base.EntryHost, raw, "idem-inproc", signupTestRequest())
	if err != nil {
		t.Fatalf("in-process signup: %v", err)
	}
	if !strings.HasPrefix(out.EnrollmentRef, "inproc-") || out.Status != "provisioning" || signup.BillingEnrollmentRef != out.EnrollmentRef {
		t.Fatalf("in-process enrollment mismatch: signup=%+v out=%+v", signup, out)
	}
}
