package ceremony_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	padminSecret  = "platform-admin-test-secret"
	padminRealm   = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	padminAdmin   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d41"
	padminInvitee = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d42"
	padminOther   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d43"
	padminService = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d44"
)

func padminTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func seedPlatformAdminBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed platform admin: %v\n%s", err, sql)
		}
	}
	for _, accountID := range []string{padminAdmin, padminInvitee, padminOther, padminService} {
		exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, accountID, padminRealm)
	}
	exec(`INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', 'verified', $1::uuid, $1::uuid)`,
		padminInvitee, padminRealm, ceremony.HashAccountIdentifier(padminSecret, "invitee@example.com"))
	exec(`INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', 'verified', $1::uuid, $1::uuid)`,
		padminOther, padminRealm, ceremony.HashAccountIdentifier(padminSecret, "other@example.com"))
	exec(`INSERT INTO auth.platform_memberships
		(id, principal_type, principal_id, email, status, activated_at, created_at, updated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), 'user', $1::uuid, 'admin@example.com', 'active', $2, $2, $2, 'seed', 'seed')`,
		padminAdmin, now)
	exec(`INSERT INTO auth.platform_memberships
		(id, principal_type, principal_id, email, status, activated_at, created_at, updated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), 'service_client', $1::uuid, 'svc@example.com', 'active', $2, $2, $2, 'seed', 'seed')`,
		padminService, now)
}

type padminAuditRecorder struct {
	events []ceremony.PlatformAdminAuditEvent
}

func (r *padminAuditRecorder) RecordPlatformAdminMutation(_ context.Context, event ceremony.PlatformAdminAuditEvent) error {
	r.events = append(r.events, event)
	return nil
}

func TestPlatformAdminInviteMembershipLifecycle(t *testing.T) {
	ctx, pool, st := padminTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	seedPlatformAdminBase(t, ctx, pool, now)
	hook := &padminAuditRecorder{}
	svc, err := ceremony.NewPlatformAdminService(st, ceremony.Config{TokenSecret: padminSecret},
		ceremony.WithPlatformAdminClock(clock),
		ceremony.WithPlatformAdminInviteBaseURL("https://auth.example.test/"),
		ceremony.WithPlatformAdminAuditHook(hook))
	if err != nil {
		t.Fatalf("NewPlatformAdminService: %v", err)
	}
	admin := ceremony.PlatformAdminPrincipal{UserID: padminAdmin, PlatformAdmin: true}

	// Non-admin and claim-only/service-client principals fail closed.
	if _, err := svc.CreateInvite(ctx, ceremony.PlatformAdminPrincipal{UserID: padminOther}, ceremony.PlatformAdminInviteCreateRequest{Email: "x@example.com"}); err != ceremony.ErrPlatformAdminForbidden {
		t.Fatalf("non-admin create must be forbidden, got %v", err)
	}
	if _, err := svc.CreateInvite(ctx, ceremony.PlatformAdminPrincipal{UserID: padminOther, PlatformAdmin: true}, ceremony.PlatformAdminInviteCreateRequest{Email: "x@example.com"}); err != ceremony.ErrPlatformAdminForbidden {
		t.Fatalf("claim-only create must be forbidden, got %v", err)
	}
	if _, err := svc.CreateInvite(ctx, ceremony.PlatformAdminPrincipal{UserID: padminService, PlatformAdmin: true}, ceremony.PlatformAdminInviteCreateRequest{Email: "x@example.com"}); err != ceremony.ErrPlatformAdminForbidden {
		t.Fatalf("service_client principal must not authorize platform admin, got %v", err)
	}

	// Create with Idempotency-Key: token hashed, expiry clamped, replay stable.
	invite, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{
		Email: " Invitee@Example.com ", ExpiresInHours: 999, IdempotencyKey: "idem-platform-1",
	})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	if invite.Token == "" || invite.InviteURL != "https://auth.example.test/platform-admin-invites/accept?token="+invite.Token {
		t.Fatalf("dev token/url mismatch: %+v", invite)
	}
	if invite.Email != "invitee@example.com" || invite.Status != "pending" || invite.InvitedBy != padminAdmin {
		t.Fatalf("invite mismatch: %+v", invite)
	}
	if got := invite.ExpiresAt.Sub(invite.CreatedAt); got != 168*time.Hour {
		t.Fatalf("expiry = %v, want 168h clamp", got)
	}
	var storedHash, storedStatus string
	if err := pool.QueryRow(ctx, `SELECT token_hash, status FROM auth.platform_admin_invites WHERE id = $1::uuid`, invite.ID).
		Scan(&storedHash, &storedStatus); err != nil {
		t.Fatal(err)
	}
	if storedHash == invite.Token || len(storedHash) != 64 || storedStatus != "pending" {
		t.Fatalf("invite token must be stored hashed: hash=%q status=%q", storedHash, storedStatus)
	}
	replay, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{
		Email: "invitee@example.com", ExpiresInHours: 999, IdempotencyKey: "idem-platform-1",
	})
	if err != nil {
		t.Fatalf("idempotent replay: %v", err)
	}
	if replay.ID != invite.ID || replay.Token != invite.Token {
		t.Fatalf("replay must return same invite/token: %+v vs %+v", replay, invite)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.platform_admin_invites`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("replay must not create a second invite: count=%d err=%v", count, err)
	}
	if _, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{
		Email: "different@example.com", ExpiresInHours: 999, IdempotencyKey: "idem-platform-1",
	}); err != ceremony.ErrPlatformAdminIdempotencyConflict {
		t.Fatalf("same key with different email must conflict, got %v", err)
	}
	// Default expiry is 72h when omitted.
	defaultInvite, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{Email: "second@example.com"})
	if err != nil {
		t.Fatalf("default invite: %v", err)
	}
	if got := defaultInvite.ExpiresAt.Sub(defaultInvite.CreatedAt); got != 72*time.Hour {
		t.Fatalf("default expiry = %v, want 72h", got)
	}

	// Accept requires active human account with exact verified email.
	if _, err := svc.AcceptInvite(ctx, padminOther, invite.Token); err != ceremony.ErrPlatformAdminInviteEmailMismatch {
		t.Fatalf("email mismatch must be forbidden, got %v", err)
	}
	accepted, err := svc.AcceptInvite(ctx, padminInvitee, invite.Token)
	if err != nil {
		t.Fatalf("accept invite: %v", err)
	}
	if accepted.Status != "active" || accepted.PrincipalType != "user" ||
		accepted.PrincipalID != padminInvitee || accepted.Email != "invitee@example.com" || accepted.ActivatedAt == nil {
		t.Fatalf("accepted membership mismatch: %+v", accepted)
	}
	var inviteStatus, acceptedBy string
	var acceptedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT status, accepted_by, accepted_at FROM auth.platform_admin_invites WHERE id = $1::uuid`, invite.ID).
		Scan(&inviteStatus, &acceptedBy, &acceptedAt); err != nil {
		t.Fatal(err)
	}
	if inviteStatus != "accepted" || acceptedBy != padminInvitee || !acceptedAt.Equal(now) {
		t.Fatalf("accepted invite state: status=%q by=%q at=%v", inviteStatus, acceptedBy, acceptedAt)
	}
	// Single-use replay fails.
	if _, err := svc.AcceptInvite(ctx, padminInvitee, invite.Token); err != ceremony.ErrPlatformAdminInviteNotFound {
		t.Fatalf("accepted invite replay must fail not found, got %v", err)
	}

	// List returns invites and memberships.
	memberships, err := svc.List(ctx, admin)
	if err != nil || len(memberships) < 2 {
		t.Fatalf("list memberships: len=%d err=%v", len(memberships), err)
	}
	invites, err := svc.ListInvites(ctx, admin)
	if err != nil || len(invites) < 2 {
		t.Fatalf("list invites: len=%d err=%v", len(invites), err)
	}

	// Expired invite is rejected and transitioned to expired.
	expiredInvite, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{Email: "invitee@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.platform_admin_invites SET expires_at = $2 WHERE id = $1::uuid`, expiredInvite.ID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvite(ctx, padminInvitee, expiredInvite.Token); err != ceremony.ErrPlatformAdminInviteNotFound {
		t.Fatalf("expired invite accept must fail not found, got %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.platform_admin_invites WHERE id = $1::uuid`, expiredInvite.ID).Scan(&inviteStatus); err != nil || inviteStatus != "expired" {
		t.Fatalf("expired invite status=%q err=%v", inviteStatus, err)
	}

	// Revoke pending invite and reject later acceptance.
	pendingInvite, err := svc.CreateInvite(ctx, admin, ceremony.PlatformAdminInviteCreateRequest{Email: "revoke@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := svc.RevokeInvite(ctx, admin, pendingInvite.ID, "compromised")
	if err != nil {
		t.Fatalf("revoke invite: %v", err)
	}
	if revoked.Status != "revoked" || revoked.RevokedAt == nil || revoked.RevokedReason != "compromised" {
		t.Fatalf("revoked invite mismatch: %+v", revoked)
	}
	if _, err := svc.AcceptInvite(ctx, padminInvitee, pendingInvite.Token); err != ceremony.ErrPlatformAdminInviteNotFound {
		t.Fatalf("revoked invite accept must fail not found, got %v", err)
	}
	if _, err := svc.RevokeInvite(ctx, admin, pendingInvite.ID, "again"); err != ceremony.ErrPlatformAdminInviteNotFound {
		t.Fatalf("revoking non-pending invite must fail not found, got %v", err)
	}

	// Revoke membership idempotently; revoked admin loses access.
	revokedMembership, err := svc.RevokeMembership(ctx, admin, accepted.ID, "offboarded")
	if err != nil {
		t.Fatalf("revoke membership: %v", err)
	}
	if revokedMembership.Status != "revoked" || revokedMembership.RevokedAt == nil || revokedMembership.RevokedReason != "offboarded" {
		t.Fatalf("revoked membership mismatch: %+v", revokedMembership)
	}
	again, err := svc.RevokeMembership(ctx, admin, accepted.ID, "second")
	if err != nil || again.Status != "revoked" || again.RevokedReason != "offboarded" {
		t.Fatalf("repeat revoke must be idempotent: %+v err=%v", again, err)
	}
	if _, err := svc.CreateInvite(ctx, ceremony.PlatformAdminPrincipal{UserID: padminInvitee, PlatformAdmin: true},
		ceremony.PlatformAdminInviteCreateRequest{Email: "after-revoke@example.com"}); err != ceremony.ErrPlatformAdminForbidden {
		t.Fatalf("revoked platform admin must lose access, got %v", err)
	}

	// Audit hook observed mutations.
	wantActions := map[string]bool{
		"auth.platform_admin.invite.created":     false,
		"auth.platform_admin.invite.accepted":    false,
		"auth.platform_admin.invite.revoked":     false,
		"auth.platform_admin.membership.revoked": false,
	}
	for _, event := range hook.events {
		if _, ok := wantActions[event.Action]; ok {
			wantActions[event.Action] = true
		}
	}
	for action, seen := range wantActions {
		if !seen {
			t.Fatalf("audit hook missing %s; events=%+v", action, hook.events)
		}
	}
}
