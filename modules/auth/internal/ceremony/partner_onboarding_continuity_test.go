package ceremony_test

// Wave-5 partner onboarding-row creation and customer continuity proofs:
// canonical draft digest + linked partner/onboarding rows, duplicate slug
// conflict, idempotent continuity apply/replay, partner-scoped tenant
// locking, transfer/terminate/reactivate transitions, and canonical
// evidence digest verification.

import (
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestPartnerOnboardingDraftCreatesLinkedRows(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	actorID := partnerUUID(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	input := ceremony.PartnerOnboardingDraft{
		PartnerName:  "Acme Partner",
		PartnerSlug:  "acme-partner",
		ERPModuleKey: "school",
		AdminName:    "Partner Admin",
		AdminEmail:   " Admin@Example.com ",
		PackageVersions: []ceremony.PartnerOnboardingPackageSelection{{
			PackageVersionRef: "school-v1",
			PackageKey:        "school",
			SnapshotDigest:    strings.Repeat("a", 64),
			ModuleKeys:        []string{"school"},
			Currency:          "inr",
		}},
		SiteThemeVersionID: "0198f1a4-7c0e-7f10-8000-000000000999",
		Branding:           map[string]any{"company_name": "Acme"},
		Domains: []ceremony.PartnerOnboardingDomainSelection{{
			Hostname: "Partners.Acme.Test", Purpose: "marketing", Primary: true,
			OwnershipEvidenceRef: "evidence-1",
		}},
	}
	run, err := ceremony.CreatePartnerOnboardingDraft(ctx, st, actorID, input, now)
	if err != nil {
		t.Fatalf("create onboarding draft: %v", err)
	}
	if run.ID == "" || run.PartnerID == "" || run.Status != "draft" || run.Version != 1 || len(run.RequestDigest) != 64 {
		t.Fatalf("run projection mismatch: %+v", run)
	}
	var partnerStatus, partnerSlug string
	if err := pool.QueryRow(ctx, `SELECT status, slug FROM auth.partners WHERE id = $1::uuid`, run.PartnerID).Scan(&partnerStatus, &partnerSlug); err != nil {
		t.Fatal(err)
	}
	if partnerStatus != "onboarding" || partnerSlug != "acme-partner" {
		t.Fatalf("partner row mismatch: status=%q slug=%q", partnerStatus, partnerSlug)
	}
	var linkedPartner, runStatus, digest, draftEmail, createdBy string
	var version int
	if err := pool.QueryRow(ctx, `SELECT partner_id::text, status, request_digest, draft_json->>'admin_email', version, created_by
		FROM auth.partner_onboarding_runs WHERE id = $1::uuid`, run.ID).Scan(&linkedPartner, &runStatus, &digest, &draftEmail, &version, &createdBy); err != nil {
		t.Fatal(err)
	}
	if linkedPartner != run.PartnerID || runStatus != "draft" || strings.TrimSpace(digest) != run.RequestDigest ||
		draftEmail != "admin@example.com" || version != 1 || createdBy != actorID {
		t.Fatalf("onboarding row mismatch: partner=%q status=%q digest=%q email=%q version=%d by=%q",
			linkedPartner, runStatus, digest, draftEmail, version, createdBy)
	}
	// Duplicate slug fails closed and leaves only one partner row.
	dup := input
	dup.PartnerName = "Acme Duplicate"
	if _, err := ceremony.CreatePartnerOnboardingDraft(ctx, st, actorID, dup, now); err != ceremony.ErrPartnerOnboardingSlugConflict {
		t.Fatalf("duplicate partner slug must conflict, got %v", err)
	}
	var partners int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partners`).Scan(&partners); err != nil || partners != 1 {
		t.Fatalf("duplicate create leaked partner row: count=%d err=%v", partners, err)
	}
	// Invalid draft data fails before any write.
	bad := input
	bad.PartnerSlug = "Bad Slug"
	if _, err := ceremony.CreatePartnerOnboardingDraft(ctx, st, actorID, bad, now); err == nil {
		t.Fatal("invalid partner draft must fail")
	}
	bad = input
	bad.Branding = nil
	if _, err := ceremony.CreatePartnerOnboardingDraft(ctx, st, actorID, bad, now); err == nil {
		t.Fatal("missing branding must fail")
	}
	if _, err := ceremony.CreatePartnerOnboardingDraft(ctx, st, "", input, now); err == nil {
		t.Fatal("missing platform actor must fail")
	}
}

func TestPartnerCustomerContinuityIdempotentAndPartnerScoped(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	p1, p2, customer := partnerUUID(t), partnerUUID(t), partnerUUID(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed continuity: %v", err)
		}
	}
	exec(`INSERT INTO auth.partners (id, name, slug, status) VALUES ($1::uuid, 'P1', 'p1', 'active'), ($2::uuid, 'P2', 'p2', 'active')`, p1, p2)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active, access_state, sales_blocked)
		VALUES ($1::uuid, 'Customer', 'customer', $2::uuid, $3::uuid, true, 'active', false)`, customer, partnerUUID(t), p1)

	actor := "billing-service"
	cmdSuspend := partnerUUID(t)
	suspend, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p1, ceremony.PartnerContinuityRequest{
		CommandID: cmdSuspend, CustomerRef: customer, Action: ceremony.PartnerContinuitySuspend,
		EvidenceRef: "evidence:1", Reason: "past due",
	}, cmdSuspend, now)
	if err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if suspend.Status != "suspended" || suspend.PartnerRef != p1 || suspend.SalesBlocked || suspend.Replay || len(suspend.Digest) != 64 {
		t.Fatalf("suspend receipt mismatch: %+v", suspend)
	}
	var tenantPartner, accessState string
	var salesBlocked bool
	if err := pool.QueryRow(ctx, `SELECT partner_id::text, access_state, sales_blocked FROM auth.tenants WHERE id = $1::uuid`, customer).
		Scan(&tenantPartner, &accessState, &salesBlocked); err != nil {
		t.Fatal(err)
	}
	if tenantPartner != p1 || accessState != "suspended" || salesBlocked {
		t.Fatalf("tenant after suspend: partner=%q state=%q blocked=%v", tenantPartner, accessState, salesBlocked)
	}

	// Idempotent replay returns the stored receipt with Replay=true and does
	// not duplicate rows.
	replay, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p1, ceremony.PartnerContinuityRequest{
		CommandID: cmdSuspend, CustomerRef: customer, Action: ceremony.PartnerContinuitySuspend,
		EvidenceRef: "evidence:1", Reason: "past due",
	}, cmdSuspend, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !replay.Replay || replay.Digest != suspend.Digest || replay.Status != "suspended" {
		t.Fatalf("replay mismatch: %+v vs %+v", replay, suspend)
	}
	var opCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_customer_continuity_operations`).Scan(&opCount); err != nil || opCount != 1 {
		t.Fatalf("replay duplicated continuity rows: count=%d err=%v", opCount, err)
	}

	// Cross-partner command fails closed and leaves the tenant unchanged.
	cmdCross := partnerUUID(t)
	if _, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p2, ceremony.PartnerContinuityRequest{
		CommandID: cmdCross, CustomerRef: customer, Action: ceremony.PartnerContinuityReactivate,
		EvidenceRef: "evidence:2", Reason: "wrong partner",
	}, cmdCross, now); err != ceremony.ErrPartnerContinuityNotFound {
		t.Fatalf("cross-partner continuity must fail not found, got %v", err)
	}

	// Transfer moves the tenant to p2; terminate/reactivate run from p2.
	cmdTransfer := partnerUUID(t)
	transfer, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p1, ceremony.PartnerContinuityRequest{
		CommandID: cmdTransfer, CustomerRef: customer, Action: ceremony.PartnerContinuityTransfer,
		TargetPartnerRef: p2, EvidenceRef: "evidence:3", Reason: "commercial transfer",
	}, cmdTransfer, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	if transfer.Status != "active" || transfer.PartnerRef != p2 || transfer.SalesBlocked {
		t.Fatalf("transfer receipt mismatch: %+v", transfer)
	}
	evidence, err := ceremony.VerifyPartnerCustomerContinuity(ctx, st, customer, p1, cmdTransfer)
	if err != nil {
		t.Fatalf("verify transfer evidence: %v", err)
	}
	if evidence.Action != "transfer" || evidence.SourcePartnerRef != p1 || evidence.TargetPartnerRef != p2 ||
		evidence.Status != "active" || evidence.Digest != transfer.Digest || evidence.CommittedAt == "" {
		t.Fatalf("evidence mismatch: %+v", evidence)
	}
	if _, err := ceremony.VerifyPartnerCustomerContinuity(ctx, st, customer, p2, cmdTransfer); err != ceremony.ErrPartnerContinuityNotFound {
		t.Fatalf("evidence must be bound to source partner p1, got %v", err)
	}
	if _, err := ceremony.VerifyPartnerCustomerContinuity(ctx, st, partnerUUID(t), p1, cmdTransfer); err != ceremony.ErrPartnerContinuityNotFound {
		t.Fatalf("evidence must be bound to exact tenant, got %v", err)
	}

	cmdTerminate := partnerUUID(t)
	terminated, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p2, ceremony.PartnerContinuityRequest{
		CommandID: cmdTerminate, CustomerRef: customer, Action: ceremony.PartnerContinuityTerminate,
		EvidenceRef: "evidence:4", Reason: "terminated",
	}, cmdTerminate, now.Add(3*time.Minute))
	if err != nil || terminated.Status != "terminated" || !terminated.SalesBlocked || terminated.PartnerRef != p2 {
		t.Fatalf("terminate receipt=%+v err=%v", terminated, err)
	}
	if err := pool.QueryRow(ctx, `SELECT partner_id::text, access_state, sales_blocked FROM auth.tenants WHERE id = $1::uuid`, customer).
		Scan(&tenantPartner, &accessState, &salesBlocked); err != nil {
		t.Fatal(err)
	}
	if tenantPartner != p2 || accessState != "terminated" || !salesBlocked {
		t.Fatalf("tenant after terminate: partner=%q state=%q blocked=%v", tenantPartner, accessState, salesBlocked)
	}
	cmdReactivate := partnerUUID(t)
	reactivated, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p2, ceremony.PartnerContinuityRequest{
		CommandID: cmdReactivate, CustomerRef: customer, Action: ceremony.PartnerContinuityReactivate,
		EvidenceRef: "evidence:5", Reason: "reactivated",
	}, cmdReactivate, now.Add(4*time.Minute))
	if err != nil || reactivated.Status != "active" || reactivated.SalesBlocked || reactivated.PartnerRef != p2 {
		t.Fatalf("reactivate receipt=%+v err=%v", reactivated, err)
	}

	// Validation: Idempotency-Key must equal command_id; malformed refs fail.
	if _, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p2, ceremony.PartnerContinuityRequest{
		CommandID: partnerUUID(t), CustomerRef: customer, Action: ceremony.PartnerContinuitySuspend,
		EvidenceRef: "e", Reason: "r",
	}, "different-key", now); err == nil {
		t.Fatal("Idempotency-Key mismatch must fail")
	}
	if _, err := ceremony.ApplyPartnerCustomerContinuity(ctx, st, actor, p2, ceremony.PartnerContinuityRequest{
		CommandID: "not-a-uuid", CustomerRef: customer, Action: ceremony.PartnerContinuitySuspend,
		EvidenceRef: "e", Reason: "r",
	}, "not-a-uuid", now); err == nil {
		t.Fatal("malformed command id must fail")
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_customer_continuity_operations`).Scan(&opCount); err != nil || opCount != 4 {
		t.Fatalf("continuity operations count=%d err=%v, want 4", opCount, err)
	}
}
