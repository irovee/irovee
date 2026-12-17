package ceremony_test

// Wave-5 partner onboarding lifecycle proofs: draft update+versioning,
// submit, workflow approval/rejection, readiness receipt gating (issuer,
// digest, domain/package predicates, ordering), failure/retry, cancel with
// partner archive, completion activation, audit hook atomicity, and
// control-plane provisioning success/failure/replay.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type partnerAuditRecorder struct {
	events     []ceremony.PartnerLifecycleEvent
	failAction string
}

func (r *partnerAuditRecorder) RecordPartnerLifecycleEvent(_ context.Context, _ store.Querier, event ceremony.PartnerLifecycleEvent) error {
	if r.failAction != "" && r.failAction == event.Action {
		return errors.New("audit sink unavailable")
	}
	r.events = append(r.events, event)
	return nil
}

func (r *partnerAuditRecorder) actions() []string {
	out := make([]string, 0, len(r.events))
	for _, event := range r.events {
		out = append(out, event.Action)
	}
	return out
}

type partnerStubControlPlane struct {
	calls    int
	lastReq  ceremony.PartnerControlPlaneProvisionRequest
	receipt  ceremony.PartnerControlPlaneReceipt
	failure  error
	override func(req ceremony.PartnerControlPlaneProvisionRequest) ceremony.PartnerControlPlaneReceipt
}

func (p *partnerStubControlPlane) ProvisionPartnerControlPlane(_ context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
	p.calls++
	p.lastReq = req
	if p.failure != nil {
		return ceremony.PartnerControlPlaneReceipt{}, p.failure
	}
	if p.override != nil {
		return p.override(req), nil
	}
	return p.receipt, nil
}

func partnerLifecycleDraft(t *testing.T, slug string) ceremony.PartnerOnboardingDraft {
	t.Helper()
	return ceremony.PartnerOnboardingDraft{
		PartnerName:  "Acme Partner",
		PartnerSlug:  slug,
		ERPModuleKey: "school",
		AdminName:    "Partner Admin",
		AdminEmail:   "admin@acme.test",
		PackageVersions: []ceremony.PartnerOnboardingPackageSelection{{
			PackageVersionRef: "school-v1",
			PackageKey:        "school",
			SnapshotDigest:    strings.Repeat("a", 64),
			ModuleKeys:        []string{"school"},
			Currency:          "inr",
		}},
		SiteThemeVersionID: "0198f1a4-7c0e-7f10-8000-000000000999",
		Branding:           map[string]any{"company_name": "Acme"},
		Domains: []ceremony.PartnerOnboardingDomainSelection{
			{Hostname: "partners.acme.test", Purpose: "marketing", Primary: true, OwnershipEvidenceRef: "ev-marketing"},
			{Hostname: "console.acme.test", Purpose: "erp", OwnershipEvidenceRef: "ev-erp"},
		},
	}
}

func partnerLifecycleReceipt(run *ceremony.PartnerOnboardingRun, issuer string, extra map[string]any) map[string]any {
	receipt := map[string]any{
		"issuer": issuer, "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
	}
	for key, value := range extra {
		receipt[key] = value
	}
	return receipt
}

func TestPartnerOnboardingLifecycleHappyFailureCancelRetryAndAudit(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	hook := &partnerAuditRecorder{}
	svc, err := ceremony.NewPartnerOnboardingService(st,
		ceremony.WithPartnerOnboardingClock(func() time.Time { return now }),
		ceremony.WithPartnerOnboardingAuditHook(hook))
	if err != nil {
		t.Fatal(err)
	}
	actor := partnerUUID(t)
	run, err := svc.CreateDraft(ctx, actor, partnerLifecycleDraft(t, "acme-lifecycle"))
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if run.Status != "draft" || run.Version != 1 || len(hook.events) != 1 || hook.events[0].Action != "auth.partner_onboarding.draft_created" || hook.events[0].TenantID != "" {
		t.Fatalf("created run/hook mismatch: run=%+v events=%+v", run, hook.events)
	}

	// Update advances version and digest; stale version and locked status fail closed.
	updatedDraft := partnerLifecycleDraft(t, "acme-lifecycle")
	updatedDraft.PartnerName = "Acme Partner Renamed"
	run, err = svc.Update(ctx, run.ID, actor, ceremony.PartnerOnboardingUpdateRequest{ExpectedVersion: 1, Draft: updatedDraft})
	if err != nil {
		t.Fatalf("update draft: %v", err)
	}
	if run.Version != 2 || run.Draft["partner_name"] != "Acme Partner Renamed" || run.RequestDigest == "" {
		t.Fatalf("updated run mismatch: %+v", run)
	}
	if _, err := svc.Update(ctx, run.ID, actor, ceremony.PartnerOnboardingUpdateRequest{ExpectedVersion: 1, Draft: updatedDraft}); !errors.Is(err, ceremony.ErrPartnerOnboardingVersionStale) {
		t.Fatalf("stale update must fail stale, got %v", err)
	}

	// Audit hook failure rolls the transition back atomically.
	hook.failAction = "auth.partner_onboarding.submitted"
	if _, err := svc.Submit(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: 2}); err == nil {
		t.Fatal("submit must fail when audit hook fails")
	}
	hook.failAction = ""
	afterRollback, err := svc.Get(ctx, run.ID)
	if err != nil || afterRollback.Status != "draft" || afterRollback.Version != 2 {
		t.Fatalf("failed audit did not roll back: run=%+v err=%v", afterRollback, err)
	}

	run, err = svc.Submit(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: 2})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if run.Status != "pending_approval" || run.Version != 3 {
		t.Fatalf("submitted run mismatch: %+v", run)
	}
	if _, err := svc.Update(ctx, run.ID, actor, ceremony.PartnerOnboardingUpdateRequest{ExpectedVersion: 3, Draft: updatedDraft}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) {
		t.Fatalf("update after submit must fail locked, got %v", err)
	}

	// Readiness ordering, issuer, digest, and receipt shape fail closed.
	if _, err := svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{"package_snapshot_refs": []any{map[string]any{"package_version_ref": "school-v1", "snapshot_digest": strings.Repeat("a", 64), "status": "published"}}}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("catalog before workflow must conflict, got %v", err)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{"workflow_instance_id": partnerUUID(t), "outcome": "approved"}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptForbidden) {
		t.Fatalf("wrong issuer must fail forbidden, got %v", err)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: map[string]any{"issuer": "workflow", "onboarding_ref": run.ID, "onboarding_digest": strings.Repeat("b", 64), "workflow_instance_id": partnerUUID(t), "outcome": "approved"},
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("wrong digest must conflict, got %v", err)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "workflow", map[string]any{"workflow_instance_id": partnerUUID(t), "outcome": "rejected"}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("approved readiness with non-approved outcome must conflict, got %v", err)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "unknown_gate", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "workflow", nil),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalid) {
		t.Fatalf("unknown gate must be invalid, got %v", err)
	}

	workflowID := partnerUUID(t)
	run, err = svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "workflow", map[string]any{"workflow_instance_id": workflowID, "outcome": "approved"}),
	})
	if err != nil {
		t.Fatalf("workflow approval: %v", err)
	}
	if run.Status != "provisioning" || run.Version != 4 || run.WorkflowInstanceID != workflowID {
		t.Fatalf("approved run mismatch: %+v", run)
	}

	// Catalog receipt must match the pinned snapshot exactly.
	if _, err := svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{"package_snapshot_refs": []any{map[string]any{"package_version_ref": "school-v1", "snapshot_digest": strings.Repeat("b", 64), "status": "published"}}}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("changed package digest must conflict, got %v", err)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptInvalid) {
		t.Fatalf("incomplete catalog receipt must be invalid, got %v", err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{"package_snapshot_refs": []any{map[string]any{"package_version_ref": "school-v1", "snapshot_digest": strings.Repeat("a", 64), "status": "published"}}}),
	})
	if err != nil {
		t.Fatalf("catalog readiness: %v", err)
	}
	if run.Status != "waiting_readiness" || run.Version != 5 {
		t.Fatalf("catalog-ready run mismatch: %+v", run)
	}

	applicationID := partnerUUID(t)
	run, err = svc.RecordReadiness(ctx, run.ID, "auth-svc", "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "auth_control_plane", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "auth", map[string]any{
			"application_id": applicationID, "oauth_client_id": "customer-web", "erp_hostname": "console.acme.test",
		}),
	})
	if err != nil || run.ApplicationID != applicationID || run.Version != 6 || run.Status != "waiting_readiness" {
		t.Fatalf("control plane readiness: run=%+v err=%v", run, err)
	}

	// Non-ready participant fails the run; retry returns to provisioning.
	failedRun, err := svc.RecordReadiness(ctx, run.ID, "billing-svc", "billing", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "billing_authorizations", Ready: false,
		Receipt: partnerLifecycleReceipt(run, "billing", map[string]any{"reason": "authorization declined"}),
	})
	if err != nil {
		t.Fatalf("billing failure readiness: %v", err)
	}
	if failedRun.Status != "failed" || failedRun.FailureCode != "participant_not_ready" ||
		failedRun.FailureMessage != "authorization declined" || failedRun.Version != 7 {
		t.Fatalf("failed run mismatch: %+v", failedRun)
	}
	if _, err := svc.Retry(ctx, failedRun.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: 6}); !errors.Is(err, ceremony.ErrPartnerOnboardingVersionStale) {
		t.Fatalf("stale retry must fail stale, got %v", err)
	}
	run, err = svc.Retry(ctx, failedRun.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: 7})
	if err != nil {
		t.Fatalf("retry: %v", err)
	}
	if run.Status != "provisioning" || run.Version != 8 || run.FailureCode != "" || run.FailureMessage != "" {
		t.Fatalf("retried run mismatch: %+v", run)
	}
	if _, err := svc.Retry(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: 8}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) {
		t.Fatalf("retry from provisioning must be invalid, got %v", err)
	}

	run, err = svc.RecordReadiness(ctx, run.ID, "billing-svc", "billing", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "billing_authorizations", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "billing", map[string]any{"authorization_refs": []any{"auth-1"}}),
	})
	if err != nil || run.Version != 9 {
		t.Fatalf("billing readiness: run=%+v err=%v", run, err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "auth-svc", "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "admin_accepted", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "auth", map[string]any{"admin_user_id": partnerUUID(t), "invite_id": partnerUUID(t)}),
	})
	if err != nil || run.Version != 10 {
		t.Fatalf("admin acceptance: run=%+v err=%v", run, err)
	}
	siteID := partnerUUID(t)
	run, err = svc.RecordReadiness(ctx, run.ID, "site-svc", "site", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "site_staged", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "site", map[string]any{"site_id": siteID, "platform_hostname": "acme.platform.test"}),
	})
	if err != nil || run.Version != 11 || run.SiteID != siteID {
		t.Fatalf("site staged: run=%+v err=%v", run, err)
	}

	// Domain readiness fails closed on pending TLS and wrong host coverage.
	if _, err := svc.RecordReadiness(ctx, run.ID, "site-svc", "site", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "marketing_domain_ready", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "site", map[string]any{"domain_receipts": []any{map[string]any{
			"hostname": "partners.acme.test", "verification_status": "verified", "routing_status": "ready", "tls_status": "pending",
		}}}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("pending TLS must conflict, got %v", err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "site-svc", "site", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "marketing_domain_ready", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "site", map[string]any{"domain_receipts": []any{map[string]any{
			"hostname": "partners.acme.test", "verification_status": "verified", "routing_status": "ready", "tls_status": "ready",
		}}}),
	})
	if err != nil || run.Version != 12 || run.Status != "waiting_readiness" {
		t.Fatalf("marketing domain ready: run=%+v err=%v", run, err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "auth-svc", "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "erp_domain_ready", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "auth", map[string]any{"domain_receipts": []any{map[string]any{
			"hostname": "console.acme.test", "verification_status": "verified", "routing_status": "ready", "tls_status": "ready",
		}}}),
	})
	if err != nil {
		t.Fatalf("erp domain ready: %v", err)
	}
	if run.Status != "completed" || run.Version != 14 {
		t.Fatalf("completed run mismatch: %+v", run)
	}
	var partnerStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, run.PartnerID).Scan(&partnerStatus); err != nil || partnerStatus != "active" {
		t.Fatalf("partner status=%q err=%v, want active", partnerStatus, err)
	}
	if actions := hook.actions(); len(actions) == 0 || actions[len(actions)-1] != "auth.partner.activated" {
		t.Fatalf("audit hook actions missing activation: %v", actions)
	}
	if _, err := svc.RecordReadiness(ctx, run.ID, "auth-svc", "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: 14, Gate: "erp_domain_ready", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "auth", map[string]any{"domain_receipts": []any{map[string]any{
			"hostname": "console.acme.test", "verification_status": "verified", "routing_status": "ready", "tls_status": "ready",
		}}}),
	}); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("completed run must reject readiness receipts, got %v", err)
	}

	// Rejection path and resubmission from rejected.
	rejected, err := svc.CreateDraft(ctx, actor, partnerLifecycleDraft(t, "acme-rejected"))
	if err != nil {
		t.Fatal(err)
	}
	rejected, err = svc.Submit(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: rejected.Version})
	if err != nil {
		t.Fatal(err)
	}
	rejected, err = svc.RecordReadiness(ctx, rejected.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: rejected.Version, Gate: "workflow_approved", Ready: false,
		Receipt: partnerLifecycleReceipt(rejected, "workflow", map[string]any{"reason": "missing evidence"}),
	})
	if err != nil {
		t.Fatalf("workflow rejection: %v", err)
	}
	if rejected.Status != "rejected" || rejected.FailureCode != "workflow_rejected" || rejected.FailureMessage != "missing evidence" {
		t.Fatalf("rejected run mismatch: %+v", rejected)
	}
	rejectedDraft := partnerLifecycleDraft(t, "acme-rejected")
	rejectedDraft.AdminName = "Second Owner"
	rejected, err = svc.Update(ctx, rejected.ID, actor, ceremony.PartnerOnboardingUpdateRequest{ExpectedVersion: rejected.Version, Draft: rejectedDraft})
	if err != nil {
		t.Fatalf("update rejected draft: %v", err)
	}
	rejected, err = svc.Submit(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: rejected.Version})
	if err != nil || rejected.Status != "pending_approval" {
		t.Fatalf("resubmit rejected run: run=%+v err=%v", rejected, err)
	}

	// Cancel requires reason, archives the provisional partner, and is
	// terminal (replay/stale version fails closed).
	if _, err := svc.Cancel(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: rejected.Version}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalid) {
		t.Fatalf("cancel without reason must be invalid, got %v", err)
	}
	cancelled, err := svc.Cancel(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: rejected.Version, Reason: "commercial withdrawal"})
	if err != nil {
		t.Fatalf("cancel run: %v", err)
	}
	if cancelled.Status != "cancelled" || cancelled.FailureCode != "cancelled" || cancelled.FailureMessage != "commercial withdrawal" {
		t.Fatalf("cancelled run mismatch: %+v", cancelled)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, cancelled.PartnerID).Scan(&partnerStatus); err != nil || partnerStatus != "archived" {
		t.Fatalf("cancelled partner status=%q err=%v, want archived", partnerStatus, err)
	}
	if _, err := svc.Cancel(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: cancelled.Version, Reason: "again"}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) {
		t.Fatalf("cancel replay must be invalid transition, got %v", err)
	}
	if _, err := svc.Submit(ctx, rejected.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: cancelled.Version}); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) {
		t.Fatalf("submit cancelled run must be invalid transition, got %v", err)
	}

	// Marketing-site reconciliation cancellation preserves the active partner.
	marketing, err := svc.CreateDraft(ctx, actor, partnerLifecycleDraft(t, "acme-marketing"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.partner_onboarding_runs SET draft_json = jsonb_set(draft_json, '{onboarding_scope}', '"marketing_site"') WHERE id = $1::uuid`, marketing.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.partners SET status = 'active' WHERE id = $1::uuid`, marketing.PartnerID); err != nil {
		t.Fatal(err)
	}
	cancelledMarketing, err := svc.Cancel(ctx, marketing.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: marketing.Version, Reason: "site reconcile cancelled"})
	if err != nil {
		t.Fatalf("cancel marketing run: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, cancelledMarketing.PartnerID).Scan(&partnerStatus); err != nil || partnerStatus != "active" {
		t.Fatalf("marketing cancel must preserve active partner, status=%q err=%v", partnerStatus, err)
	}
}

func TestPartnerOnboardingControlPlaneTransitionsAndReplay(t *testing.T) {
	ctx, _, st := partnerTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	hook := &partnerAuditRecorder{}
	stub := &partnerStubControlPlane{}
	svc, err := ceremony.NewPartnerOnboardingService(st,
		ceremony.WithPartnerOnboardingClock(func() time.Time { return now }),
		ceremony.WithPartnerOnboardingAuditHook(hook),
		ceremony.WithPartnerOnboardingControlPlane(stub))
	if err != nil {
		t.Fatal(err)
	}
	actor := partnerUUID(t)
	run, err := svc.CreateDraft(ctx, actor, partnerLifecycleDraft(t, "acme-control-plane"))
	if err != nil {
		t.Fatal(err)
	}
	run, err = svc.Submit(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: run.Version})
	if err != nil {
		t.Fatal(err)
	}
	// Control plane requires provisioning/waiting_readiness and readiness gates.
	if _, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-1", run.Version); !errors.Is(err, ceremony.ErrPartnerOnboardingInvalidTransition) {
		t.Fatalf("control plane before approval must be invalid transition, got %v", err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "workflow", map[string]any{"workflow_instance_id": partnerUUID(t), "outcome": "approved"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-1", run.Version); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("control plane without catalog readiness must conflict, got %v", err)
	}
	run, err = svc.RecordReadiness(ctx, run.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerLifecycleReceipt(run, "catalog", map[string]any{"package_snapshot_refs": []any{map[string]any{
			"package_version_ref": "school-v1", "snapshot_digest": strings.Repeat("a", 64), "status": "published",
		}}}),
	})
	if err != nil {
		t.Fatal(err)
	}
	applicationID := partnerUUID(t)
	stub.receipt = ceremony.PartnerControlPlaneReceipt{
		OnboardingRef: run.ID, OnboardingDigest: run.RequestDigest,
		ApplicationID: applicationID, OAuthClientID: "customer-web",
		ERPHostname: "console.acme.test", AdminHostname: "admin.acme.test", Status: "provisioning",
	}
	receipt, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-1", run.Version)
	if err != nil {
		t.Fatalf("provision control plane: %v", err)
	}
	if receipt.ApplicationID != applicationID || stub.calls != 1 || stub.lastReq.BaseDomain != "partners.acme.test" ||
		stub.lastReq.AdminEmail != "admin@acme.test" || stub.lastReq.IdempotencyKey != "idem-1" {
		t.Fatalf("control-plane request/receipt mismatch: receipt=%+v req=%+v calls=%d", receipt, stub.lastReq, stub.calls)
	}
	attached, err := svc.Get(ctx, run.ID)
	if err != nil || attached.ApplicationID != applicationID || attached.Status != "waiting_readiness" || attached.Version != run.Version {
		t.Fatalf("attached run mismatch: %+v err=%v", attached, err)
	}
	// Replay with the same expected version/idempotency key is accepted
	// idempotently and keeps the same application reference.
	replayed, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-1", attached.Version)
	if err != nil || replayed.ApplicationID != applicationID || stub.calls != 2 {
		t.Fatalf("control-plane replay: receipt=%+v err=%v calls=%d", replayed, err, stub.calls)
	}
	if _, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-2", attached.Version-1); !errors.Is(err, ceremony.ErrPartnerOnboardingVersionStale) {
		t.Fatalf("stale control-plane version must fail stale, got %v", err)
	}

	// Contract mismatch fails closed without changing the run.
	otherAppID := partnerUUID(t)
	stub.override = func(req ceremony.PartnerControlPlaneProvisionRequest) ceremony.PartnerControlPlaneReceipt {
		return ceremony.PartnerControlPlaneReceipt{
			OnboardingRef: req.OnboardingRef, OnboardingDigest: strings.Repeat("c", 64),
			ApplicationID: otherAppID, Status: "provisioning",
		}
	}
	if _, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-3", attached.Version); !errors.Is(err, ceremony.ErrPartnerOnboardingReceiptConflict) {
		t.Fatalf("control-plane digest mismatch must conflict, got %v", err)
	}
	stub.override = nil
	unchanged, err := svc.Get(ctx, run.ID)
	if err != nil || unchanged.ApplicationID != applicationID || unchanged.Status != "waiting_readiness" {
		t.Fatalf("contract failure mutated run: %+v err=%v", unchanged, err)
	}

	// Provisioning failure transitions the run failed; retry returns to
	// provisioning with the failure cleared.
	stub.failure = errors.New("control plane participant unavailable")
	if _, err := svc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-4", unchanged.Version); !errors.Is(err, ceremony.ErrPartnerOnboardingProvisioningFailed) {
		t.Fatalf("control-plane failure must classify provisioning failure, got %v", err)
	}
	failed, err := svc.Get(ctx, run.ID)
	if err != nil || failed.Status != "failed" || failed.FailureCode != "control_plane_provisioning_failed" ||
		!strings.Contains(failed.FailureMessage, "unavailable") {
		t.Fatalf("failed control-plane run mismatch: %+v err=%v", failed, err)
	}
	stub.failure = nil
	run, err = svc.Retry(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: failed.Version})
	if err != nil || run.Status != "provisioning" || run.FailureCode != "" {
		t.Fatalf("retry failed control plane: run=%+v err=%v", run, err)
	}
	_ = run
	// Port absent fails closed.
	noPortSvc, err := ceremony.NewPartnerOnboardingService(st, ceremony.WithPartnerOnboardingClock(func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := noPortSvc.ProvisionControlPlane(ctx, run.ID, "auth-service", "idem-5", run.Version); !errors.Is(err, ceremony.ErrPartnerOnboardingPortUnavailable) {
		t.Fatalf("missing control-plane port must fail closed, got %v", err)
	}
	var failureEvents int
	for _, event := range hook.events {
		if event.Action == "auth.partner_onboarding.provisioning_failed" {
			failureEvents++
		}
	}
	if failureEvents != 1 {
		t.Fatalf("provisioning_failed audit events=%d, want 1", failureEvents)
	}
}
