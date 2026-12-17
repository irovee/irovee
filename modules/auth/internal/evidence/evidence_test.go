package evidence_test

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/evidence"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	testTenantA = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a11"
	testTenantB = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a12"
	testActorID = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	testAppID   = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	testTarget  = "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e"
)

func testPool(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, file := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read %s: %v", file, err)
		}
		if _, err := pool.Exec(ctx, string(raw)); err != nil {
			t.Fatalf("migrate %s: %v", file, err)
		}
	}
	if err := evidence.EnsureSchema(ctx, pool, ""); err != nil {
		t.Fatalf("ensure outbox schema: %v", err)
	}
	return ctx, pool
}

func randomUUIDv7(t *testing.T) string {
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

func countRows(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var count int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&count); err != nil {
		t.Fatalf("count query %q: %v", query, err)
	}
	return count
}

func TestEnsureSchemaCanonicalBaseOutboxIdempotent(t *testing.T) {
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	if err := evidence.EnsureSchema(ctx, pool, ""); err != nil {
		t.Fatalf("ensure base: %v", err)
	}
	if err := evidence.EnsureSchema(ctx, pool, "base"); err != nil {
		t.Fatalf("ensure base replay: %v", err)
	}
	var table string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(to_regclass('base.outbox')::text, '')`).Scan(&table); err != nil || table != "base.outbox" {
		t.Fatalf("base.outbox table = %q err=%v", table, err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM information_schema.tables WHERE table_schema='base' AND table_name='outbox'`); n != 1 {
		t.Fatalf("base outbox table count = %d, want 1", n)
	}
	if err := evidence.EnsureSchema(ctx, pool, "Bad-Schema"); err == nil {
		t.Fatal("invalid schema name must fail closed")
	}
	if err := evidence.EnsureSchema(ctx, pool, "auth_evidence"); err != nil {
		t.Fatalf("ensure custom schema: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COALESCE(to_regclass('auth_evidence.outbox')::text, '')`).Scan(&table); err != nil || table != "auth_evidence.outbox" {
		t.Fatalf("custom outbox table = %q err=%v", table, err)
	}
}

func TestOutboxWriterIdempotentReplayAndRedaction(t *testing.T) {
	ctx, pool := testPool(t)
	writer := evidence.NewOutboxWriter()
	record := evidence.OutboxRecord{
		Module:         "auth",
		Aggregate:      "tenant:" + testTenantA,
		EventType:      "auth.tenant.provisioning_started.v1",
		IdempotencyKey: "test-outbox-key-1",
		Payload: map[string]any{
			"tenant_id": testTenantA,
			"safe":      "ok",
			"token":     "super-secret-token",
			"nested":    map[string]any{"password": "p", "value": 7},
		},
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	inserted, err := writer.Write(ctx, tx, record)
	if err != nil || !inserted {
		t.Fatalf("first write inserted=%v err=%v", inserted, err)
	}
	inserted, err = writer.Write(ctx, tx, record)
	if err != nil || inserted {
		t.Fatalf("duplicate write inserted=%v err=%v", inserted, err)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox WHERE idempotency_key = $1`, record.IdempotencyKey).Scan(&count); err != nil || count != 1 {
		t.Fatalf("tx outbox count = %d err=%v, want 1", count, err)
	}
	var tokenText, safeText string
	if err := tx.QueryRow(ctx, `SELECT payload->>'token', payload->>'safe' FROM base.outbox WHERE idempotency_key = $1`, record.IdempotencyKey).Scan(&tokenText, &safeText); err != nil {
		t.Fatal(err)
	}
	if tokenText != "[REDACTED]" || safeText != "ok" {
		t.Fatalf("payload redaction token=%q safe=%q", tokenText, safeText)
	}
	var rawText string
	if err := tx.QueryRow(ctx, `SELECT payload::text FROM base.outbox WHERE idempotency_key = $1`, record.IdempotencyKey).Scan(&rawText); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rawText, "super-secret-token") {
		t.Fatalf("raw outbox payload leaked secret: %s", rawText)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM base.outbox`); n != 0 {
		t.Fatalf("rollback left %d outbox rows", n)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(ctx, tx, record); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM base.outbox`); n != 1 {
		t.Fatalf("commit outbox count = %d, want 1", n)
	}
}

func TestAuditWriterValidationDedupeAndTenantScope(t *testing.T) {
	ctx, pool := testPool(t)
	writer := evidence.NewAuditWriter()
	fixed := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	event := evidence.AuditEvent{
		EventID:     "evt-audit-1",
		EventType:   "authorization.policy.applied",
		TenantID:    testTenantA,
		ActorID:     testActorID,
		Decision:    "allow",
		OccurredAt:  fixed,
		ReasonCodes: []string{"policy_applied"},
		Metadata:    map[string]any{"app_id": testAppID, "reason": "initial", "role_count": 2},
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Write(ctx, tx, event); err != nil {
		t.Fatalf("write audit: %v", err)
	}
	if err := writer.Write(ctx, tx, event); err != nil {
		t.Fatalf("replay audit: %v", err)
	}
	var count int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantA).Scan(&count); err != nil || count != 1 {
		t.Fatalf("dedupe count = %d err=%v, want 1", count, err)
	}
	var metadataText, decision, userID string
	if err := tx.QueryRow(ctx, `SELECT metadata::text, decision, user_id::text FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantA).Scan(&metadataText, &decision, &userID); err != nil {
		t.Fatal(err)
	}
	if decision != "allow" || userID != testActorID || !strings.Contains(metadataText, "role_count") {
		t.Fatalf("stored audit mismatch metadata=%s decision=%s user=%s", metadataText, decision, userID)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events`); n != 0 {
		t.Fatalf("rollback left %d security events", n)
	}

	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Write(ctx, tx, event); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, err = pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := writer.Write(ctx, tx, event); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantA); n != 1 {
		t.Fatalf("tenant A events = %d, want 1", n)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantB); n != 0 {
		t.Fatalf("tenant B events = %d, want 0", n)
	}

	badCases := []struct {
		name  string
		event evidence.AuditEvent
	}{
		{name: "unknown type", event: func() evidence.AuditEvent { e := event; e.EventType = "authorization.unknown.event"; return e }()},
		{name: "sensitive metadata", event: func() evidence.AuditEvent {
			e := event
			e.EventID = "evt-bad-1"
			e.Metadata = map[string]any{"token": "secret"}
			return e
		}()},
		{name: "unknown metadata", event: func() evidence.AuditEvent {
			e := event
			e.EventID = "evt-bad-2"
			e.Metadata = map[string]any{"raw_payload": "x"}
			return e
		}()},
		{name: "invalid tenant", event: func() evidence.AuditEvent {
			e := event
			e.EventID = "evt-bad-3"
			e.TenantID = "11111111-1111-4111-8111-111111111111"
			return e
		}()},
		{name: "invalid decision", event: func() evidence.AuditEvent { e := event; e.EventID = "evt-bad-4"; e.Decision = "unknown"; return e }()},
	}
	for _, tc := range badCases {
		if err := writer.Write(ctx, pool, tc.event); err == nil {
			t.Fatalf("%s: expected validation error", tc.name)
		}
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events`); n != 1 {
		t.Fatalf("invalid writes changed security event count: %d", n)
	}
}

func testPartnerDraft(slug string) ceremony.PartnerOnboardingDraft {
	return ceremony.PartnerOnboardingDraft{
		PartnerName:  "Acme Partner",
		PartnerSlug:  slug,
		ERPModuleKey: "school",
		AdminName:    "Partner Admin",
		AdminEmail:   "admin@acme.test",
		PackageVersions: []ceremony.PartnerOnboardingPackageSelection{{
			PackageVersionRef: "school-v1", PackageKey: "school",
			SnapshotDigest: strings.Repeat("a", 64), ModuleKeys: []string{"school"}, Currency: "inr",
		}},
		SiteThemeVersionID: "0198f1a4-7c0e-7f10-8000-000000000999",
		Branding:           map[string]any{"company_name": "Acme"},
		Domains: []ceremony.PartnerOnboardingDomainSelection{{
			Hostname: "partners.acme.test", Purpose: "marketing", Primary: true, OwnershipEvidenceRef: "ev-marketing",
		}},
	}
}

func TestPartnerLifecycleHookWritesOutboxAndRollsBackOnFailure(t *testing.T) {
	ctx, pool := testPool(t)
	st := store.New(pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	hook := evidence.NewPartnerLifecycleAuditAdapter(pool)
	svc, err := ceremony.NewPartnerOnboardingService(st,
		ceremony.WithPartnerOnboardingClock(clock),
		ceremony.WithPartnerOnboardingAuditHook(hook))
	if err != nil {
		t.Fatal(err)
	}
	run, err := svc.CreateDraft(ctx, randomUUIDv7(t), testPartnerDraft("acme-evidence"))
	if err != nil {
		t.Fatalf("create draft: %v", err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM base.outbox WHERE type = 'auth.partner_onboarding.draft_created'`); n != 1 {
		t.Fatalf("partner outbox rows = %d, want 1", n)
	}
	var payloadText, eventID, idemKey string
	if err := pool.QueryRow(ctx, `SELECT payload::text, COALESCE(payload->>'event_id',''), idempotency_key FROM base.outbox WHERE type = 'auth.partner_onboarding.draft_created'`).Scan(&payloadText, &eventID, &idemKey); err != nil {
		t.Fatal(err)
	}
	if eventID == "" || !strings.Contains(payloadText, run.PartnerID) {
		t.Fatalf("partner outbox payload mismatch event_id=%q payload=%s", eventID, payloadText)
	}
	if strings.Contains(payloadText, `"draft"`) || strings.Contains(payloadText, "admin_email") || strings.Contains(payloadText, "admin@acme.test") {
		t.Fatalf("partner outbox leaked raw draft/pii fields: %s", payloadText)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events`); n != 0 {
		t.Fatalf("tenantless partner event should not write security_events, got %d", n)
	}

	failingHook := evidence.NewPartnerLifecycleAuditAdapter(pool, evidence.WithOutboxSchema("missing_schema"))
	failingSvc, err := ceremony.NewPartnerOnboardingService(st,
		ceremony.WithPartnerOnboardingClock(clock),
		ceremony.WithPartnerOnboardingAuditHook(failingHook))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := failingSvc.CreateDraft(ctx, randomUUIDv7(t), testPartnerDraft("acme-evidence-fail")); err == nil {
		t.Fatal("create draft must fail when audit sink fails")
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.partners WHERE slug = 'acme-evidence-fail'`); n != 0 {
		t.Fatalf("failed audit left partner row: %d", n)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.partner_onboarding_runs`); n != 1 {
		t.Fatalf("failed audit left onboarding run rows: %d", n)
	}
}

func TestTenantHookAdapterContextTxAtomicityRedactionAndScoping(t *testing.T) {
	ctx, pool := testPool(t)
	adapter := evidence.NewTenantMemberAuditAdapter(pool)
	fixed := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	event := ceremony.TenantMemberAuditEvent{
		Action: "auth.tenant_member.added", TenantID: testTenantA, ActorID: testActorID,
		TargetType: "tenant_member", TargetID: testTarget, Outcome: "success", OccurredAt: fixed,
		Metadata: map[string]any{
			"account_id": testTarget, "role": "member", "reason": "seed",
			"token": "super-secret-token", "password": "pw", "email": "alice@example.com",
		},
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	txCtx := evidence.WithTx(ctx, tx)
	if err := adapter.RecordTenantMemberMutation(txCtx, event); err != nil {
		t.Fatalf("record member audit: %v", err)
	}
	if err := adapter.RecordTenantMemberMutation(txCtx, event); err != nil {
		t.Fatalf("replay member audit: %v", err)
	}
	var outboxCount, securityCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox WHERE type = 'auth.tenant_member.added'`).Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid AND event_type = 'auth.tenant_member.added'`, testTenantA).Scan(&securityCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 1 || securityCount != 1 {
		t.Fatalf("dedupe counts outbox=%d security=%d, want 1/1", outboxCount, securityCount)
	}
	var payloadText, metadataText string
	if err := tx.QueryRow(ctx, `SELECT payload::text FROM base.outbox WHERE type = 'auth.tenant_member.added'`).Scan(&payloadText); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT metadata::text FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantA).Scan(&metadataText); err != nil {
		t.Fatal(err)
	}
	for _, leaked := range []string{"super-secret-token", "alice@example.com", `"password"`, `"token"`} {
		if strings.Contains(payloadText, leaked) || strings.Contains(metadataText, leaked) {
			t.Fatalf("evidence leaked %q: payload=%s metadata=%s", leaked, payloadText, metadataText)
		}
	}
	var tenantInPayload string
	if err := tx.QueryRow(ctx, `SELECT payload->>'tenant_id' FROM base.outbox WHERE type = 'auth.tenant_member.added'`).Scan(&tenantInPayload); err != nil || tenantInPayload != testTenantA {
		t.Fatalf("outbox tenant scope = %q err=%v", tenantInPayload, err)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM base.outbox`); n != 0 {
		t.Fatalf("rollback left %d outbox rows", n)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events`); n != 0 {
		t.Fatalf("rollback left %d security events", n)
	}

	// Tenant is mandatory and must be UUIDv7 for tenant-scoped adapters.
	if err := adapter.RecordTenantMemberMutation(ctx, ceremony.TenantMemberAuditEvent{
		Action: event.Action, TenantID: "", ActorID: testActorID, TargetType: "tenant_member", TargetID: testTarget,
	}); err == nil {
		t.Fatal("missing tenant must fail closed")
	}
	if err := adapter.RecordTenantMemberMutation(ctx, ceremony.TenantMemberAuditEvent{
		Action: event.Action, TenantID: "11111111-1111-4111-8111-111111111111", ActorID: testActorID,
		TargetType: "tenant_member", TargetID: testTarget,
	}); err == nil {
		t.Fatal("non-UUIDv7 tenant must fail closed")
	}

	// Committed tenant B event stays scoped to tenant B only.
	eventB := event
	eventB.TenantID = testTenantB
	txB, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := adapter.RecordTenantMemberMutation(evidence.WithTx(ctx, txB), eventB); err != nil {
		t.Fatal(err)
	}
	if err := txB.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantB); n != 1 {
		t.Fatalf("tenant B security events = %d, want 1", n)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, testTenantA); n != 0 {
		t.Fatalf("tenant A security events = %d, want 0", n)
	}
}

func TestDomainAdaptersAndPurgeDispatchOutbox(t *testing.T) {
	ctx, pool := testPool(t)
	fixed := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	txCtx := evidence.WithTx(ctx, tx)
	if err := evidence.NewSupportDelegationAuditAdapter(pool).RecordSupportDelegationMutation(txCtx, nil, evidence.SupportDelegationAuditEvent{
		Action: "auth.support_delegation.grant.approved", TenantID: testTenantA, ActorID: testActorID,
		TargetType: "support_delegation_grant", TargetID: testTarget, OccurredAt: fixed,
		Metadata: map[string]any{"grant_id": testTarget, "reason": "support", "secret": "hidden"},
	}); err != nil {
		t.Fatalf("support delegation audit: %v", err)
	}
	if err := evidence.NewModuleEntitlementAuditAdapter(pool).RecordModuleEntitlementMutation(txCtx, nil, evidence.ModuleEntitlementAuditEvent{
		Action: "auth.module_entitlement.tenant.changed", TenantID: testTenantA, ActorID: testActorID,
		TargetType: "tenant_module_entitlement", TargetID: testAppID, OccurredAt: fixed,
		Metadata: map[string]any{"module_key": "school", "enabled": true},
	}); err != nil {
		t.Fatalf("module entitlement audit: %v", err)
	}
	if err := evidence.NewModulePurgeAuditAdapter(pool).RecordModulePurgeMutation(txCtx, nil, evidence.ModulePurgeAuditEvent{
		Action: "auth.module_purge.job.created", TenantID: testTenantA, ActorID: testActorID,
		TargetType: "module_purge_job", TargetID: testTarget, OccurredAt: fixed,
		Metadata: map[string]any{"job_id": testTarget, "module_key": "school"},
	}); err != nil {
		t.Fatalf("module purge audit: %v", err)
	}
	if err := evidence.NewTenantDeletionAuditAdapter(pool).RecordTenantDeletionMutation(txCtx, nil, evidence.TenantDeletionAuditEvent{
		Action: "auth.tenant_deletion.requested", TenantID: testTenantA, ActorID: testActorID,
		TargetType: "tenant_deletion_request", TargetID: testTenantA, OccurredAt: fixed,
		Metadata: map[string]any{"reason": "customer request"},
	}); err != nil {
		t.Fatalf("tenant deletion audit: %v", err)
	}
	dispatch := evidence.NewModulePurgeDispatchAdapter(pool)
	dispatchEvent := ceremony.ModulePurgeDispatchEvent{
		EventID: randomUUIDv7(t), EventType: "auth.module_data.purge_requested",
		JobID: testTarget, AttemptID: randomUUIDv7(t), Generation: 1,
		TenantID: testTenantA, AppID: testAppID, ModuleKey: "school",
		DueAt: fixed, OccurredAt: fixed,
	}
	if err := dispatch.PublishModulePurgeRequested(txCtx, dispatchEvent); err != nil {
		t.Fatalf("dispatch publish: %v", err)
	}
	if err := dispatch.PublishModulePurgeRequested(txCtx, dispatchEvent); err != nil {
		t.Fatalf("dispatch replay: %v", err)
	}
	var outboxCount, securityCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox`).Scan(&outboxCount); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events`).Scan(&securityCount); err != nil {
		t.Fatal(err)
	}
	if outboxCount != 5 || securityCount != 5 {
		t.Fatalf("domain evidence counts outbox=%d security=%d, want 5/5", outboxCount, securityCount)
	}
	var supportPayload string
	if err := tx.QueryRow(ctx, `SELECT payload::text FROM base.outbox WHERE type = 'auth.support_delegation.grant.approved'`).Scan(&supportPayload); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(supportPayload, "hidden") {
		t.Fatalf("support delegation metadata leaked secret: %s", supportPayload)
	}
	if err := tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM base.outbox`); n != 0 {
		t.Fatalf("rollback left %d outbox rows", n)
	}
	if n := countRows(t, pool, `SELECT COUNT(*) FROM auth.security_events`); n != 0 {
		t.Fatalf("rollback left %d security events", n)
	}
}
