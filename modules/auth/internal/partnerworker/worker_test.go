package partnerworker_test

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
	"github.com/irovee/irovee/modules/auth/internal/partnerworker"
	"github.com/irovee/irovee/modules/auth/store"
)

const testDigest = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func testUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := uint64(time.Now().UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func testPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
		t.Fatal(err)
	}
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read migration %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func testDraft(slug string) ceremony.PartnerOnboardingDraft {
	return ceremony.PartnerOnboardingDraft{
		PartnerName:  "Acme Partner",
		PartnerSlug:  slug,
		ERPModuleKey: "school",
		AdminName:    "Partner Admin",
		AdminEmail:   "admin@acme.test",
		PackageVersions: []ceremony.PartnerOnboardingPackageSelection{{
			PackageVersionRef: "school-v1",
			PackageKey:        "school",
			SnapshotDigest:    testDigest,
			ModuleKeys:        []string{"school"},
			Currency:          "inr",
			SiteTemplateRef:   "school",
			Marketing:         map[string]any{"headline": "Acme"},
		}},
		SiteThemeVersionID: "0198f1a4-7c0e-7f10-8000-000000000999",
		Branding:           map[string]any{"company_name": "Acme"},
		Domains: []ceremony.PartnerOnboardingDomainSelection{
			{Hostname: "partners." + slug + ".test", Purpose: "marketing", Primary: true, OwnershipEvidenceRef: "ev-marketing"},
			{Hostname: "console." + slug + ".test", Purpose: "erp", OwnershipEvidenceRef: "ev-erp"},
		},
		AgreementReference: "agreement-acme",
	}
}

func newTestService(t *testing.T, st *store.Store, now func() time.Time) *ceremony.PartnerOnboardingService {
	t.Helper()
	svc, err := ceremony.NewPartnerOnboardingService(st,
		ceremony.WithPartnerOnboardingClock(func() time.Time { return now() }))
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func partnerReceipt(run *ceremony.PartnerOnboardingRun, issuer string, extra map[string]any) map[string]any {
	out := map[string]any{
		"issuer": issuer, "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
	}
	for key, value := range extra {
		out[key] = value
	}
	return out
}

func createDraftAndSubmit(t *testing.T, ctx context.Context, svc *ceremony.PartnerOnboardingService, actor, slug string) *ceremony.PartnerOnboardingRun {
	t.Helper()
	run, err := svc.CreateDraft(ctx, actor, testDraft(slug))
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	run, err = svc.Submit(ctx, run.ID, actor, ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: run.Version})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	return run
}

func approveAndCatalog(t *testing.T, ctx context.Context, svc *ceremony.PartnerOnboardingService, run *ceremony.PartnerOnboardingRun) *ceremony.PartnerOnboardingRun {
	t.Helper()
	workflowRun, err := svc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerReceipt(run, "workflow", map[string]any{
			"workflow_instance_id": testUUID(t), "outcome": "approved",
		}),
	})
	if err != nil {
		t.Fatalf("record workflow approval: %v", err)
	}
	catalogRun, err := svc.RecordReadiness(ctx, workflowRun.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: workflowRun.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerReceipt(workflowRun, "catalog", map[string]any{
			"package_snapshot_refs": []any{map[string]any{
				"package_version_ref": "school-v1", "snapshot_digest": testDigest, "status": "published",
				"site_template_ref": "school", "marketing": map[string]any{"headline": "Acme"},
			}},
		}),
	})
	if err != nil {
		t.Fatalf("record catalog readiness: %v", err)
	}
	return catalogRun
}

func seedApprovedRun(t *testing.T, ctx context.Context, st *store.Store, now func() time.Time, slug string) (*ceremony.PartnerOnboardingService, *ceremony.PartnerOnboardingRun) {
	t.Helper()
	svc := newTestService(t, st, now)
	run := createDraftAndSubmit(t, ctx, svc, testUUID(t), slug)
	run = approveAndCatalog(t, ctx, svc, run)
	return svc, run
}

func seedAcceptedAdminInvite(t *testing.T, ctx context.Context, pool *pgxpool.Pool, run *ceremony.PartnerOnboardingRun, acceptedBy string) string {
	t.Helper()
	inviteID := testUUID(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.partner_admin_invites
		(id, partner_id, email, role, token_hash, status, invited_by, accepted_by, expires_at, accepted_at)
		VALUES ($1::uuid, $2::uuid, $3, 'partner_super_admin', $4, 'accepted', 'inviter', $5, now(), now())`,
		inviteID, run.PartnerID, "admin@acme.test", "hash-"+inviteID, acceptedBy); err != nil {
		t.Fatalf("seed accepted admin invite: %v", err)
	}
	return inviteID
}

func defaultControlPlaneReceipt(req ceremony.PartnerControlPlaneProvisionRequest) ceremony.PartnerControlPlaneReceipt {
	return ceremony.PartnerControlPlaneReceipt{
		OnboardingRef: req.OnboardingRef, OnboardingDigest: req.OnboardingDigest,
		ApplicationID: "0198f1a4-7c0e-7f10-8000-000000000501", OAuthClientID: "customer-web",
		ERPHostname:   "console." + req.PartnerSlug + ".test",
		AdminHostname: "admin." + req.PartnerSlug + ".test",
		Status:        "provisioning",
	}
}

type controlPlaneStub struct {
	mu    sync.Mutex
	calls int
	fn    func(context.Context, ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error)
}

func (s *controlPlaneStub) ProvisionPartnerControlPlane(ctx context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
	s.mu.Lock()
	s.calls++
	fn := s.fn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, req)
	}
	return defaultControlPlaneReceipt(req), nil
}

func (s *controlPlaneStub) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

type billingStub struct {
	mu    sync.Mutex
	calls int
	fn    func(context.Context, ceremony.PartnerBillingActivationRequest) (ceremony.PartnerBillingActivationReceipt, error)
}

func (s *billingStub) ActivatePartnerAuthorizations(ctx context.Context, req ceremony.PartnerBillingActivationRequest) (ceremony.PartnerBillingActivationReceipt, error) {
	s.mu.Lock()
	s.calls++
	fn := s.fn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, req)
	}
	refs := make([]string, 0, len(req.Packages))
	for index := range req.Packages {
		refs = append(refs, fmt.Sprintf("auth-%d", index+1))
	}
	return ceremony.PartnerBillingActivationReceipt{
		AuthorizationRefs: refs, OnboardingRef: req.OnboardingRef,
		SnapshotDigest: req.OnboardingDigest, Status: "ready",
	}, nil
}

func (s *billingStub) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

type siteStub struct {
	mu    sync.Mutex
	calls int
	fn    func(context.Context, ceremony.PartnerSiteProvisionRequest) (ceremony.PartnerSiteReceipt, error)
}

func (s *siteStub) ProvisionPartnerSite(ctx context.Context, req ceremony.PartnerSiteProvisionRequest) (ceremony.PartnerSiteReceipt, error) {
	s.mu.Lock()
	s.calls++
	fn := s.fn
	s.mu.Unlock()
	if fn != nil {
		return fn(ctx, req)
	}
	domains := make([]ceremony.PartnerSiteDomainReceipt, 0, len(req.Domains))
	for index, domain := range req.Domains {
		domains = append(domains, ceremony.PartnerSiteDomainReceipt{
			DomainRef: fmt.Sprintf("domain-%d", index+1), Hostname: domain.Hostname,
			VerificationStatus: "verified", RoutingStatus: "ready", TLSStatus: "ready",
		})
	}
	return ceremony.PartnerSiteReceipt{
		OnboardingRef: req.OnboardingRef, SiteRef: "0198f1a4-7c0e-7f10-8000-000000000601",
		Status: "published", PlatformHostname: "hub." + req.Slug + ".test",
		Domains: domains, RequestDigest: testDigest,
	}, nil
}

func (s *siteStub) Calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

type domainProbeStub struct {
	mu       sync.Mutex
	calls    int
	hostname string
	ready    bool
	err      error
}

func (p *domainProbeStub) EvaluateERPDomain(_ context.Context, run *ceremony.PartnerOnboardingRun) (partnerworker.ERPDomainReadiness, error) {
	p.mu.Lock()
	p.calls++
	hostname, ready, err := p.hostname, p.ready, p.err
	p.mu.Unlock()
	if err != nil {
		return partnerworker.ERPDomainReadiness{}, err
	}
	if hostname == "" && len(run.Draft) > 0 {
		hostname = "console." + valueStringForTest(run.Draft["partner_slug"]) + ".test"
	}
	return partnerworker.ERPDomainReadiness{
		Ready: ready, Hostname: hostname,
		DomainReceipts: []map[string]any{{
			"hostname": hostname, "verification_status": "verified",
			"routing_status": "ready", "tls_status": "ready",
		}},
	}, nil
}

func (p *domainProbeStub) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

func valueStringForTest(value any) string {
	text, _ := value.(string)
	return text
}

type auditRecorder struct {
	mu     sync.Mutex
	events []ceremony.PartnerLifecycleEvent
}

func (r *auditRecorder) RecordPartnerLifecycleEvent(_ context.Context, _ store.Querier, event ceremony.PartnerLifecycleEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
	return nil
}

func (r *auditRecorder) hasAction(action string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, event := range r.events {
		if event.Action == action {
			return true
		}
	}
	return false
}

func TestWorkerRunOnceProcessesEligibleRunAndReplayIsIdempotent(t *testing.T) {
	ctx, pool, st := testPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-lifecycle")
	adminUser := testUUID(t)
	seedAcceptedAdminInvite(t, ctx, pool, run, adminUser)

	cp := &controlPlaneStub{}
	billing := &billingStub{}
	site := &siteStub{}
	probe := &domainProbeStub{hostname: "console.acme-lifecycle.test", ready: true}
	audit := &auditRecorder{}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports:          partnerworker.Ports{Billing: billing, Site: site, ControlPlane: cp},
		AuditHook:      audit,
		DomainProbe:    probe,
		Now:            clock,
		PlatformSuffix: "site.local.com",
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-1", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 3,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatalf("new worker: %v", err)
	}

	result, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if result.Claimed != 1 || result.Completed != 1 || cp.Calls() != 1 || billing.Calls() != 1 || site.Calls() != 1 || probe.Calls() != 1 {
		t.Fatalf("unexpected result/calls: result=%+v cp=%d billing=%d site=%d probe=%d",
			result, cp.Calls(), billing.Calls(), site.Calls(), probe.Calls())
	}
	completed, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if completed.Status != "completed" {
		t.Fatalf("run status=%q want completed readiness=%#v", completed.Status, completed.Readiness)
	}
	for _, gate := range []string{
		"workflow_approved", "catalog_packages", "auth_control_plane", "billing_authorizations",
		"admin_accepted", "site_staged", "marketing_domain_ready", "erp_domain_ready",
	} {
		if !readinessReady(completed.Readiness, gate) {
			t.Fatalf("gate %s not ready: %#v", gate, completed.Readiness[gate])
		}
	}
	if !audit.hasAction("auth.partner.activated") || !audit.hasAction("auth.partner_onboarding.readiness_recorded") {
		t.Fatalf("audit hook events missing expected actions")
	}
	var partnerStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, run.PartnerID).Scan(&partnerStatus); err != nil || partnerStatus != "active" {
		t.Fatalf("partner status=%q err=%v want active", partnerStatus, err)
	}

	// Replaying a completed run never contacts participants again.
	replay, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("replay run once: %v", err)
	}
	if replay.Claimed != 0 || cp.Calls() != 1 || billing.Calls() != 1 || site.Calls() != 1 || probe.Calls() != 1 {
		t.Fatalf("replay duplicated work: result=%+v calls cp=%d billing=%d site=%d probe=%d",
			replay, cp.Calls(), billing.Calls(), site.Calls(), probe.Calls())
	}
}

func readinessReady(readiness map[string]any, gate string) bool {
	item, ok := readiness[gate].(map[string]any)
	if !ok {
		return false
	}
	ready, _ := item["ready"].(bool)
	return ready
}

func TestWorkerConcurrentClaimsNeverDoubleProvision(t *testing.T) {
	ctx, pool, st := testPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-concurrent")

	entered := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	cp := &controlPlaneStub{fn: func(_ context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
		once.Do(func() { close(entered) })
		select {
		case <-release:
			return defaultControlPlaneReceipt(req), nil
		case <-time.After(5 * time.Second):
			return ceremony.PartnerControlPlaneReceipt{}, errors.New("release timeout")
		}
	}}
	billing := &billingStub{}
	site := &siteStub{}
	makeWorker := func(owner string) *partnerworker.Worker {
		worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
			Ports: partnerworker.Ports{Billing: billing, Site: site, ControlPlane: cp},
			Now:   clock,
		}, partnerworker.WorkerConfig{
			OwnerID: owner, Now: clock, LeaseDuration: 30 * time.Second,
			AttemptTimeout: 10 * time.Second, MaxAttempts: 3,
			RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
		})
		if err != nil {
			t.Fatalf("new worker %s: %v", owner, err)
		}
		return worker
	}
	worker1 := makeWorker("worker-1")
	worker2 := makeWorker("worker-2")

	type outcome struct {
		result partnerworker.WorkerResult
		err    error
	}
	done := make(chan outcome, 1)
	go func() {
		res, err := worker1.RunOnce(ctx, 10)
		done <- outcome{result: res, err: err}
	}()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("worker1 never entered control-plane participant")
	}
	res2, err := worker2.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("worker2 run once: %v", err)
	}
	if res2.Claimed != 0 || cp.Calls() != 1 {
		t.Fatalf("worker2 overlapped lease: result=%+v cp calls=%d", res2, cp.Calls())
	}
	close(release)
	out := <-done
	if out.err != nil {
		t.Fatalf("worker1 run once: %v", out.err)
	}
	if out.result.Claimed != 1 || cp.Calls() != 1 {
		t.Fatalf("worker1 result=%+v cp calls=%d", out.result, cp.Calls())
	}
	updated, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !readinessReady(updated.Readiness, "auth_control_plane") {
		t.Fatalf("auth_control_plane gate not recorded after worker1: %#v", updated.Readiness)
	}
}

func TestWorkerTransientFailureBackoffThenSuccess(t *testing.T) {
	ctx, pool, st := testPool(t)
	t0 := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	now := t0
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-transient")

	var cpAttempts int
	var cpMu sync.Mutex
	cp := &controlPlaneStub{fn: func(_ context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
		cpMu.Lock()
		cpAttempts++
		attempt := cpAttempts
		cpMu.Unlock()
		if attempt == 1 {
			return ceremony.PartnerControlPlaneReceipt{}, &partneradapters.PartnerParticipantError{
				Participant: "control-plane-test", Operation: "provision",
				Kind: partneradapters.PartnerParticipantErrorTransport, Err: errors.New("participant unavailable"),
			}
		}
		return defaultControlPlaneReceipt(req), nil
	}}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{ControlPlane: cp}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-transient", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 3,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	result, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("first run once: %v", err)
	}
	if result.Claimed != 1 || result.Retried != 1 || cp.Calls() != 1 {
		t.Fatalf("first result=%+v cp calls=%d", result, cp.Calls())
	}
	failed, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != "failed" || failed.FailureCode != "control_plane_provisioning_failed" {
		t.Fatalf("failed run=%+v want failed control_plane_provisioning_failed", failed)
	}

	// Before backoff expiry the run is not claimed again.
	early, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("early run once: %v", err)
	}
	if early.Claimed != 0 || cp.Calls() != 1 {
		t.Fatalf("backoff not respected: result=%+v cp calls=%d", early, cp.Calls())
	}

	now = t0.Add(2 * time.Minute)
	retried, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("retry run once: %v", err)
	}
	if retried.Claimed != 1 || retried.Advanced != 1 || cp.Calls() != 2 {
		t.Fatalf("retry result=%+v cp calls=%d", retried, cp.Calls())
	}
	updated, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Status != "waiting_readiness" || updated.FailureCode != "" || !readinessReady(updated.Readiness, "auth_control_plane") {
		t.Fatalf("updated run mismatch: %+v", updated)
	}
}

func TestWorkerBillingTransientRetriesExhaustAndStopTerminally(t *testing.T) {
	ctx, pool, st := testPool(t)
	t0 := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	now := t0
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-exhaust")

	cp := &controlPlaneStub{}
	billing := &billingStub{fn: func(context.Context, ceremony.PartnerBillingActivationRequest) (ceremony.PartnerBillingActivationReceipt, error) {
		return ceremony.PartnerBillingActivationReceipt{}, errors.New("billing temporarily unavailable")
	}}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{ControlPlane: cp, Billing: billing}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-exhaust", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 2,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}

	first, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if first.Claimed != 1 || first.Retried != 1 || billing.Calls() != 1 {
		t.Fatalf("first result=%+v billing calls=%d", first, billing.Calls())
	}
	pending, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pending.Status != "waiting_readiness" || !readinessReady(pending.Readiness, "auth_control_plane") || readinessReady(pending.Readiness, "billing_authorizations") {
		t.Fatalf("pending run mismatch: %+v", pending)
	}

	now = t0.Add(2 * time.Minute)
	second, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if second.Claimed != 1 || second.Failed != 1 || billing.Calls() != 2 {
		t.Fatalf("second result=%+v billing calls=%d", second, billing.Calls())
	}
	failed, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != "failed" || failed.FailureCode != "partner_worker_retry_exhausted" {
		t.Fatalf("failed run mismatch: %+v", failed)
	}

	// Terminal failure is not retried forever.
	now = t0.Add(10 * time.Minute)
	after, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("after terminal run: %v", err)
	}
	if after.Claimed != 0 || billing.Calls() != 2 || cp.Calls() != 1 {
		t.Fatalf("terminal run retried: result=%+v billing=%d cp=%d", after, billing.Calls(), cp.Calls())
	}
}

func TestWorkerTerminalParticipantFailureNotRetried(t *testing.T) {
	ctx, pool, st := testPool(t)
	t0 := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	now := t0
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-terminal")

	cp := &controlPlaneStub{fn: func(context.Context, ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
		return ceremony.PartnerControlPlaneReceipt{}, &partneradapters.PartnerParticipantError{
			Participant: "control-plane-test", Operation: "provision",
			Kind: partneradapters.PartnerParticipantErrorContract, Err: errors.New("receipt contract invalid"),
		}
	}}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{ControlPlane: cp}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-terminal", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 5,
		RetryBaseDelay: time.Second, RetryMaxDelay: time.Minute, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	if first.Claimed != 1 || first.Failed != 1 || cp.Calls() != 1 {
		t.Fatalf("first result=%+v cp=%d", first, cp.Calls())
	}
	failed, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if failed.Status != "failed" || failed.FailureCode != "control_plane_provisioning_failed" {
		t.Fatalf("failed run mismatch: %+v", failed)
	}
	now = t0.Add(time.Hour)
	again, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if again.Claimed != 0 || cp.Calls() != 1 {
		t.Fatalf("terminal failure retried: result=%+v cp=%d", again, cp.Calls())
	}
}

func TestWorkerReadinessGatingAndCancelledRuns(t *testing.T) {
	ctx, pool, st := testPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	setupSvc := newTestService(t, st, clock)
	actor := testUUID(t)
	run := createDraftAndSubmit(t, ctx, setupSvc, actor, "acme-gating")

	cp := &controlPlaneStub{}
	billing := &billingStub{}
	site := &siteStub{}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{Billing: billing, Site: site, ControlPlane: cp}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-gating", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 3,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	// pending_approval is not eligible work.
	res, err := worker.RunOnce(ctx, 10)
	if err != nil || res.Claimed != 0 || cp.Calls() != 0 {
		t.Fatalf("pending_approval processed: result=%+v err=%v", res, err)
	}
	// Workflow approval without Catalog readiness cannot provision Auth.
	workflowRun, err := setupSvc.RecordReadiness(ctx, run.ID, "workflow-svc", "workflow", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "workflow_approved", Ready: true,
		Receipt: partnerReceipt(run, "workflow", map[string]any{"workflow_instance_id": testUUID(t), "outcome": "approved"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err = worker.RunOnce(ctx, 10)
	if err != nil || res.Claimed != 0 || cp.Calls() != 0 {
		t.Fatalf("catalog-gated run processed: result=%+v err=%v", res, err)
	}
	// Catalog ready but no control-plane port: billing/site must remain gated
	// on auth_control_plane.
	catalogRun, err := setupSvc.RecordReadiness(ctx, workflowRun.ID, "catalog-svc", "catalog", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: workflowRun.Version, Gate: "catalog_packages", Ready: true,
		Receipt: partnerReceipt(workflowRun, "catalog", map[string]any{
			"package_snapshot_refs": []any{map[string]any{"package_version_ref": "school-v1", "snapshot_digest": testDigest, "status": "published"}},
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	noControlPlaneWorker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{Billing: billing, Site: site}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-gating-no-cp", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 3,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err = noControlPlaneWorker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("gated worker run: %v", err)
	}
	if res.Claimed != 1 || billing.Calls() != 0 || site.Calls() != 0 {
		t.Fatalf("participants invoked before auth gate: result=%+v billing=%d site=%d", res, billing.Calls(), site.Calls())
	}
	gated, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if readinessReady(gated.Readiness, "auth_control_plane") || readinessReady(gated.Readiness, "billing_authorizations") {
		t.Fatalf("gated run unexpectedly ready: %+v", gated)
	}
	// Recording auth_control_plane unlocks billing and site.
	applicationID := testUUID(t)
	_, err = setupSvc.RecordReadiness(ctx, catalogRun.ID, "auth-svc", "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: catalogRun.Version, Gate: "auth_control_plane", Ready: true,
		Receipt: partnerReceipt(catalogRun, "auth", map[string]any{
			"application_id": applicationID, "oauth_client_id": "customer-web",
			"erp_hostname": "console.acme-gating.test", "admin_hostname": "admin.acme-gating.test",
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	res, err = noControlPlaneWorker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("unlocked worker run: %v", err)
	}
	if res.Claimed != 1 || billing.Calls() != 1 || site.Calls() != 1 {
		t.Fatalf("participants after unlock: result=%+v billing=%d site=%d", res, billing.Calls(), site.Calls())
	}
	updated, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !readinessReady(updated.Readiness, "billing_authorizations") || !readinessReady(updated.Readiness, "site_staged") || !readinessReady(updated.Readiness, "marketing_domain_ready") {
		t.Fatalf("unlocked gates missing: %#v", updated.Readiness)
	}
	if _, err := setupSvc.Cancel(ctx, updated.ID, actor, ceremony.PartnerOnboardingCommandRequest{
		ExpectedVersion: updated.Version, Reason: "test cleanup",
	}); err != nil {
		t.Fatalf("cancel gating run: %v", err)
	}

	// Cancelled runs are never claimed or sent to participants.
	cancelledRun := createDraftAndSubmit(t, ctx, setupSvc, actor, "acme-cancelled")
	cancelledRun, err = setupSvc.Cancel(ctx, cancelledRun.ID, actor, ceremony.PartnerOnboardingCommandRequest{
		ExpectedVersion: cancelledRun.Version, Reason: "withdrawn",
	})
	if err != nil {
		t.Fatal(err)
	}
	callsBefore := cp.Calls() + billing.Calls() + site.Calls()
	res, err = worker.RunOnce(ctx, 10)
	if err != nil || res.Claimed != 0 {
		t.Fatalf("cancelled run processed: result=%+v err=%v", res, err)
	}
	if cp.Calls()+billing.Calls()+site.Calls() != callsBefore {
		t.Fatalf("cancelled run invoked participants")
	}
	if cancelledRun.Status != "cancelled" {
		t.Fatalf("cancelled run status=%q", cancelledRun.Status)
	}
}

func TestWorkerReplayDoesNotDuplicateParticipantCalls(t *testing.T) {
	ctx, pool, st := testPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-replay")

	cp := &controlPlaneStub{}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{ControlPlane: cp}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-replay", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 3,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	first, err := worker.RunOnce(ctx, 10)
	if err != nil || first.Claimed != 1 || first.Advanced != 1 || cp.Calls() != 1 {
		t.Fatalf("first run: result=%+v err=%v cp=%d", first, err, cp.Calls())
	}
	afterFirst, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterFirst.Status != "waiting_readiness" || !readinessReady(afterFirst.Readiness, "auth_control_plane") {
		t.Fatalf("run after first: %+v", afterFirst)
	}
	second, err := worker.RunOnce(ctx, 10)
	if err != nil || second.Claimed != 1 || cp.Calls() != 1 {
		t.Fatalf("replay run: result=%+v err=%v cp=%d", second, err, cp.Calls())
	}
	afterSecond, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if afterSecond.Version != afterFirst.Version {
		t.Fatalf("replay mutated readiness/version: before=%d after=%d", afterFirst.Version, afterSecond.Version)
	}
}

func TestWorkerRunLoopStopsOnContextCancellation(t *testing.T) {
	ctx, pool, _ := testPool(t)
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Now: func() time.Time { return time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC) },
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-loop", PollInterval: time.Hour, ErrorBackoff: time.Hour,
		LeaseDuration: 30 * time.Second, AttemptTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	loopCtx, cancel := context.WithCancel(ctx)
	errCh := make(chan error, 1)
	go func() { errCh <- worker.Run(loopCtx) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("run loop returned error after cancel: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run loop did not stop after cancellation")
	}
	if _, err := worker.RunOnce(loopCtx, 1); !errors.Is(err, context.Canceled) {
		t.Fatalf("RunOnce with canceled context must fail canceled, got %v", err)
	}
}

func TestWorkerFailProvisioningRespectsCancelledRun(t *testing.T) {
	ctx, pool, st := testPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	setupSvc, run := seedApprovedRun(t, ctx, st, clock, "acme-cancel-race")

	cp := &controlPlaneStub{fn: func(_ context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
		// Cancel the run while the participant call is in flight; the worker
		// must classify the stale write and leave the cancelled/archived run
		// untouched.
		if _, err := setupSvc.Cancel(ctx, run.ID, testUUID(t), ceremony.PartnerOnboardingCommandRequest{
			ExpectedVersion: 4, Reason: "operator cancelled during provisioning",
		}); err != nil {
			return ceremony.PartnerControlPlaneReceipt{}, err
		}
		return defaultControlPlaneReceipt(req), nil
	}}
	worker, err := partnerworker.NewWorker(pool, partnerworker.Deps{
		Ports: partnerworker.Ports{ControlPlane: cp}, Now: clock,
	}, partnerworker.WorkerConfig{
		OwnerID: "worker-cancel-race", Now: clock, LeaseDuration: 30 * time.Second,
		AttemptTimeout: 5 * time.Second, MaxAttempts: 2,
		RetryBaseDelay: time.Minute, RetryMaxDelay: time.Hour, PollInterval: time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Note: Cancel bumps version before ProvisionControlPlane commits, so the
	// service's informational call uses the current row; the worker then sees
	// the run is cancelled and must not record readiness or fail it.
	res, err := worker.RunOnce(ctx, 10)
	if err != nil {
		t.Fatalf("run once: %v", err)
	}
	if res.Claimed != 1 {
		t.Fatalf("expected claimed=1, got %+v", res)
	}
	final, err := setupSvc.Get(ctx, run.ID)
	if err != nil {
		t.Fatal(err)
	}
	if final.Status != "cancelled" {
		t.Fatalf("cancelled run mutated to status=%q readiness=%#v", final.Status, final.Readiness)
	}
	var partnerStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, run.PartnerID).Scan(&partnerStatus); err != nil || partnerStatus != "archived" {
		t.Fatalf("partner status=%q err=%v want archived", partnerStatus, err)
	}
}

var _ = strings.Repeat
