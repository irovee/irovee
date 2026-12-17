package ceremony_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/irovee/starter-base/httpx"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	tmemberSecret    = "tenant-member-test-secret"
	tmemberRealm     = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c41"
	tmemberApp       = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b41"
	tmemberTenantA   = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a41"
	tmemberTenantB   = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a42"
	tmemberAdminA    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d51"
	tmemberAdminB    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d52"
	tmemberNew       = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d53"
	tmemberUnverif   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d54"
	tmemberOther     = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d55"
	tmemberSuspended = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d56"
	tmemberRevoked   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d57"
	tmemberMember    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d58"
)

type tmemberBase struct {
	SuspendedMembershipID string
	RevokedMembershipID   string
	AdminAMembershipID    string
}

func tmemberTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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

func tenantClaims(tenantID, subject string) context.Context {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: tmemberApp, RealmID: tmemberRealm, ScopeType: "tenant",
	}
	claims.Subject = subject
	return httpx.WithClaims(context.Background(), claims)
}

func seedTenantAdminBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) tmemberBase {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed tenant base: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.example.test', 'Tenant Realm', 'example.test', 'Tenant Realm', 'tenant-realm', 'active', $2::uuid, $2::uuid)`,
		tmemberRealm, tmemberAdminA)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'Tenant App', 'tenant-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		tmemberApp, tmemberRealm, tmemberAdminA)
	exec(`INSERT INTO auth.tenants (id, name, slug, description, app_id, active, created_by, updated_by)
		VALUES ($1::uuid, 'Tenant A', 'tenant-a', 'First tenant', $3::uuid, true, $4, $4),
		       ($2::uuid, 'Tenant B', 'tenant-b', 'Second tenant', $3::uuid, true, $4, $4)`,
		tmemberTenantA, tmemberTenantB, tmemberApp, tmemberAdminA)
	for _, tenantID := range []string{tmemberTenantA, tmemberTenantB} {
		for _, role := range []string{"owner", "admin", "member"} {
			exec(`INSERT INTO auth.roles (id, tenant_id, name, is_managed)
				VALUES (gen_random_uuid(), $1::uuid, $2, true)`, tenantID, role)
		}
	}
	for _, accountID := range []string{tmemberAdminA, tmemberAdminB, tmemberNew, tmemberUnverif, tmemberOther, tmemberSuspended, tmemberRevoked, tmemberMember} {
		exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, accountID, tmemberRealm)
	}
	for _, ident := range []struct {
		AccountID string
		Email     string
		Status    string
	}{
		{tmemberAdminA, "admin-a@example.com", "verified"},
		{tmemberAdminB, "admin-b@example.com", "verified"},
		{tmemberNew, "user@example.com", "verified"},
		{tmemberUnverif, "pending@example.com", "pending"},
		{tmemberOther, "other@example.com", "verified"},
		{tmemberSuspended, "suspended@example.com", "verified"},
		{tmemberRevoked, "revoked@example.com", "verified"},
		{tmemberMember, "member@example.com", "verified"},
	} {
		exec(`INSERT INTO auth.account_identifiers
			(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
			VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', $4, $1::uuid, $1::uuid)`,
			ident.AccountID, tmemberRealm, ceremony.HashAccountIdentifier(tmemberSecret, ident.Email), ident.Status)
	}
	insertMembership := func(tenantID, accountID, status, role string) string {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO auth.tenant_memberships
			(id, tenant_id, account_id, status, membership_version, accepted_at, created_at, updated_at, created_by, updated_by)
			VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, 1, $4, $4, $4, $5::uuid, $5::uuid)
			RETURNING id::text`, tenantID, accountID, status, now, tmemberAdminA).Scan(&id); err != nil {
			t.Fatalf("insert membership: %v", err)
		}
		if role != "" {
			var roleID string
			if err := pool.QueryRow(ctx, `SELECT id::text FROM auth.roles WHERE tenant_id = $1::uuid AND lower(name) = $2`, tenantID, role).Scan(&roleID); err != nil {
				t.Fatalf("role lookup: %v", err)
			}
			exec(`INSERT INTO auth.principal_role_scope_assignments
				(id, tenant_id, app_id, principal_type, principal_id, role_id, effect,
				 scope_type, scope_node_id, include_descendants, status, authorization_version,
				 created_at, updated_at, created_by, updated_by)
				VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'account', $3::uuid, $4::uuid, 'allow',
				 'tenant', $1::uuid, false, 'active', 1, $5, $5, 'seed', 'seed')`,
				tenantID, tmemberApp, accountID, roleID, now)
		}
		return id
	}
	base := tmemberBase{}
	base.AdminAMembershipID = insertMembership(tmemberTenantA, tmemberAdminA, "active", "owner")
	insertMembership(tmemberTenantB, tmemberAdminB, "active", "owner")
	insertMembership(tmemberTenantA, tmemberMember, "active", "member")
	base.SuspendedMembershipID = insertMembership(tmemberTenantA, tmemberSuspended, "suspended", "")
	base.RevokedMembershipID = insertMembership(tmemberTenantA, tmemberRevoked, "revoked", "")
	return base
}

type tmemberAuditRecorder struct {
	memberEvents     []ceremony.TenantMemberAuditEvent
	inviteEvents     []ceremony.TenantInviteAuditEvent
	onboardingEvents []ceremony.TenantOnboardingAuditEvent
}

func (r *tmemberAuditRecorder) RecordTenantMemberMutation(_ context.Context, event ceremony.TenantMemberAuditEvent) error {
	r.memberEvents = append(r.memberEvents, event)
	return nil
}

func (r *tmemberAuditRecorder) RecordTenantInviteMutation(_ context.Context, event ceremony.TenantInviteAuditEvent) error {
	r.inviteEvents = append(r.inviteEvents, event)
	return nil
}

func (r *tmemberAuditRecorder) RecordTenantOnboardingMutation(_ context.Context, event ceremony.TenantOnboardingAuditEvent) error {
	r.onboardingEvents = append(r.onboardingEvents, event)
	return nil
}

func TestTenantInviteLifecycleReactivationAndCrossTenant(t *testing.T) {
	ctx, pool, st := tmemberTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	base := seedTenantAdminBase(t, ctx, pool, now)
	hook := &tmemberAuditRecorder{}
	svc, err := ceremony.NewTenantInviteService(st, ceremony.Config{TokenSecret: tmemberSecret},
		ceremony.WithTenantInviteClock(clock),
		ceremony.WithTenantInviteBaseURL("https://auth.example.test/"),
		ceremony.WithTenantInviteAuditHook(hook))
	if err != nil {
		t.Fatalf("NewTenantInviteService: %v", err)
	}
	ctxA := tenantClaims(tmemberTenantA, tmemberAdminA)
	ctxB := tenantClaims(tmemberTenantB, tmemberAdminB)

	// Create with idempotency key: hashed token, clamped expiry, replay stable.
	created, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: " User@Example.com ", Name: "User One", Role: "member",
		Reason: "onboarding", ExpiresInHours: 999, IdempotencyKey: "idem-tenant-1",
	})
	if err != nil {
		t.Fatalf("create tenant invite: %v", err)
	}
	if created.Token == "" || created.InviteURL != "https://auth.example.test/tenant-invites/accept?token="+created.Token {
		t.Fatalf("dev token/url mismatch: %+v", created)
	}
	if created.Email != "user@example.com" || created.Role != "member" || created.Status != "pending" ||
		created.TenantID != tmemberTenantA || created.InvitedBy != tmemberAdminA {
		t.Fatalf("invite mismatch: %+v", created)
	}
	if got := created.ExpiresAt.Sub(created.CreatedAt); got != 168*time.Hour {
		t.Fatalf("invite expiry = %v, want 168h clamp", got)
	}
	var storedHash, storedStatus string
	if err := pool.QueryRow(ctx, `SELECT token_hash, status FROM auth.tenant_user_invites WHERE id = $1::uuid`, created.ID).
		Scan(&storedHash, &storedStatus); err != nil {
		t.Fatal(err)
	}
	if storedHash == created.Token || len(storedHash) != 64 || storedStatus != "pending" {
		t.Fatalf("tenant invite token stored raw or wrong state: hash=%q status=%q", storedHash, storedStatus)
	}
	replay, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "user@example.com", Name: "User One", Role: "member",
		Reason: "onboarding", ExpiresInHours: 999, IdempotencyKey: "idem-tenant-1",
	})
	if err != nil || replay.ID != created.ID || replay.Token != created.Token {
		t.Fatalf("idempotent replay mismatch: %+v err=%v", replay, err)
	}
	if _, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "different@example.com", Role: "member", ExpiresInHours: 999, IdempotencyKey: "idem-tenant-1",
	}); err != ceremony.ErrTenantInviteIdempotencyConflict {
		t.Fatalf("same key different request must conflict, got %v", err)
	}
	if _, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "user@example.com", Role: "member", IdempotencyKey: "idem-tenant-2",
	}); err != ceremony.ErrTenantInviteDuplicate {
		t.Fatalf("duplicate pending invite must conflict, got %v", err)
	}
	if _, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "admin-a@example.com", Role: "member",
	}); err != ceremony.ErrTenantInviteAlreadyMember {
		t.Fatalf("inviting an active member must conflict, got %v", err)
	}
	// Default expiry and cross-tenant isolation of lists.
	ctxInvite, err := svc.Create(ctxB, ceremony.TenantInviteCreateRequest{Email: "user@example.com", Role: "member"})
	if err != nil {
		t.Fatalf("tenant B create: %v", err)
	}
	if got := ctxInvite.ExpiresAt.Sub(ctxInvite.CreatedAt); got != 72*time.Hour {
		t.Fatalf("default tenant expiry = %v, want 72h", got)
	}
	if ctxInvite.TenantID != tmemberTenantB {
		t.Fatalf("tenant B invite tenant = %q", ctxInvite.TenantID)
	}
	listA, err := svc.List(ctxA)
	if err != nil || len(listA) != 1 || listA[0].TenantID != tmemberTenantA {
		t.Fatalf("tenant A list must only contain tenant A invites: %+v err=%v", listA, err)
	}

	// Accept without claims is unauthorized; mismatched/unverified accounts fail closed.
	if _, err := svc.Accept(context.Background(), created.Token); err != ceremony.ErrTenantUnauthorized {
		t.Fatalf("accept without claims must be unauthorized, got %v", err)
	}
	if _, err := svc.Accept(tenantClaims(tmemberTenantA, tmemberUnverif), created.Token); err != ceremony.ErrTenantInviteEmailMismatch {
		t.Fatalf("pending identifier must not accept, got %v", err)
	}
	if _, err := svc.Accept(tenantClaims(tmemberTenantA, tmemberOther), created.Token); err != ceremony.ErrTenantInviteEmailMismatch {
		t.Fatalf("wrong account must not accept, got %v", err)
	}
	accepted, err := svc.Accept(tenantClaims("", tmemberNew), created.Token)
	if err != nil {
		t.Fatalf("accept tenant invite: %v", err)
	}
	if accepted.Status != "accepted" || accepted.NextAction != "login" ||
		accepted.TenantID != tmemberTenantA || accepted.AccountID != tmemberNew ||
		accepted.Membership.Status != "active" || accepted.Membership.Role != "member" {
		t.Fatalf("accept result mismatch: %+v", accepted)
	}
	var inviteStatus, acceptedBy string
	var acceptedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT status, accepted_by, accepted_at FROM auth.tenant_user_invites WHERE id = $1::uuid`, created.ID).
		Scan(&inviteStatus, &acceptedBy, &acceptedAt); err != nil {
		t.Fatal(err)
	}
	if inviteStatus != "accepted" || acceptedBy != tmemberNew || !acceptedAt.Equal(now) {
		t.Fatalf("accepted invite state status=%q by=%q at=%v", inviteStatus, acceptedBy, acceptedAt)
	}
	// Replay acceptance fails (not pending).
	if _, err := svc.Accept(tenantClaims("", tmemberNew), created.Token); err != ceremony.ErrTenantInviteNotPending {
		t.Fatalf("accepted invite replay must fail not pending, got %v", err)
	}

	// Suspended membership is reactivated by accepting a new invite.
	suspInvite, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "suspended@example.com", Role: "admin",
	})
	if err != nil {
		t.Fatalf("invite suspended account: %v", err)
	}
	reactivated, err := svc.Accept(tenantClaims("", tmemberSuspended), suspInvite.Token)
	if err != nil {
		t.Fatalf("reactivate suspended membership: %v", err)
	}
	if reactivated.Membership.ID != base.SuspendedMembershipID || reactivated.Membership.Status != "active" ||
		reactivated.Membership.Role != "admin" || reactivated.Membership.MembershipVersion < 2 {
		t.Fatalf("reactivated membership mismatch: %+v want id=%s", reactivated.Membership, base.SuspendedMembershipID)
	}
	// Revoked membership is replaced by a new active membership row.
	revokedInvite, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{
		Email: "revoked@example.com", Role: "owner",
	})
	if err != nil {
		t.Fatalf("invite revoked account: %v", err)
	}
	rejoined, err := svc.Accept(tenantClaims("", tmemberRevoked), revokedInvite.Token)
	if err != nil {
		t.Fatalf("re-join revoked account: %v", err)
	}
	if rejoined.Membership.ID == base.RevokedMembershipID || rejoined.Membership.Status != "active" ||
		rejoined.Membership.Role != "owner" {
		t.Fatalf("revoked re-join must create a new active row: %+v old=%s", rejoined.Membership, base.RevokedMembershipID)
	}

	// Expiry is rejected and persisted as expired.
	expInvite, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{Email: "other@example.com", Role: "member"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.tenant_user_invites SET expires_at = $2 WHERE id = $1::uuid`, expInvite.ID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Accept(tenantClaims("", tmemberOther), expInvite.Token); err != ceremony.ErrTenantInviteExpired {
		t.Fatalf("expired invite must fail expired, got %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.tenant_user_invites WHERE id = $1::uuid`, expInvite.ID).Scan(&inviteStatus); err != nil || inviteStatus != "expired" {
		t.Fatalf("expired invite status=%q err=%v", inviteStatus, err)
	}

	// Revoke lifecycle + cross-tenant denial.
	revokeInvite, err := svc.Create(ctxA, ceremony.TenantInviteCreateRequest{Email: "other@example.com", Role: "member"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Revoke(ctxB, revokeInvite.ID, "cross-tenant"); err != ceremony.ErrTenantInviteNotFound {
		t.Fatalf("cross-tenant revoke must fail not found, got %v", err)
	}
	revoked, err := svc.Revoke(ctxA, revokeInvite.ID, "compromised")
	if err != nil {
		t.Fatalf("revoke invite: %v", err)
	}
	if revoked.Status != "revoked" || revoked.RevokedAt == nil || revoked.RevokedReason != "compromised" {
		t.Fatalf("revoked invite mismatch: %+v", revoked)
	}
	if _, err := svc.Accept(tenantClaims("", tmemberOther), revokeInvite.Token); err != ceremony.ErrTenantInviteNotPending {
		t.Fatalf("revoked invite accept must fail not pending, got %v", err)
	}
	if _, err := svc.Revoke(ctxA, revokeInvite.ID, "again"); err != ceremony.ErrTenantInviteNotPending {
		t.Fatalf("revoke non-pending invite must fail not pending, got %v", err)
	}

	seen := map[string]bool{}
	for _, event := range hook.inviteEvents {
		seen[event.Action] = true
	}
	for _, action := range []string{
		"auth.tenant_invite.created", "auth.tenant_invite.accepted", "auth.tenant_invite.revoked",
	} {
		if !seen[action] {
			t.Fatalf("audit hook missing %s", action)
		}
	}
}

func TestTenantMemberLifecycleAndCrossTenantDenial(t *testing.T) {
	ctx, pool, st := tmemberTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	seedTenantAdminBase(t, ctx, pool, now)
	hook := &tmemberAuditRecorder{}
	svc, err := ceremony.NewTenantMemberService(st, ceremony.Config{},
		ceremony.WithTenantMemberClock(clock),
		ceremony.WithTenantMemberAuditHook(hook))
	if err != nil {
		t.Fatalf("NewTenantMemberService: %v", err)
	}
	ctxA := tenantClaims(tmemberTenantA, tmemberAdminA)
	ctxB := tenantClaims(tmemberTenantB, tmemberAdminB)
	ctxMember := tenantClaims(tmemberTenantA, tmemberMember)

	if _, err := svc.Add(ctxMember, tmemberOther, "member", "nope"); err != ceremony.ErrTenantAdminRequired {
		t.Fatalf("non-admin add must be forbidden, got %v", err)
	}
	if _, err := svc.Add(tenantClaims("app", tmemberAdminA), tmemberOther, "member", ""); err != ceremony.ErrTenantScopeForbidden {
		// app is not a valid tenant id -> scope forbidden
		t.Fatalf("non-uuid tenant context must fail closed, got %v", err)
	}
	// Adding unknown role fails closed.
	if _, err := svc.Add(ctxA, tmemberOther, "ghost", ""); err != ceremony.ErrTenantMemberRoleNotConfigured {
		t.Fatalf("unknown role must fail closed, got %v", err)
	}
	// Add creates active membership + role assignment.
	added, err := svc.Add(ctxA, tmemberOther, "member", "seed member")
	if err != nil {
		t.Fatalf("add member: %v", err)
	}
	if added.Status != "active" || added.Role != "member" || added.AccountID != tmemberOther || added.TenantID != tmemberTenantA {
		t.Fatalf("added member mismatch: %+v", added)
	}
	// Role change replaces the active assignment.
	changed, err := svc.ChangeRole(ctxA, added.ID, "admin", "promote")
	if err != nil {
		t.Fatalf("change role: %v", err)
	}
	if changed.Role != "admin" || changed.Status != "active" || changed.MembershipVersion < 2 {
		t.Fatalf("role change mismatch: %+v", changed)
	}
	var activeAssignments int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.principal_role_scope_assignments
		WHERE tenant_id = $1::uuid AND principal_id = $2::uuid AND scope_type = 'tenant'
			AND status = 'active' AND deleted_at IS NULL`, tmemberTenantA, tmemberOther).Scan(&activeAssignments); err != nil || activeAssignments != 1 {
		t.Fatalf("active role assignments = %d err=%v, want 1", activeAssignments, err)
	}
	// Cross-tenant operations fail closed as not found.
	if _, err := svc.ChangeRole(ctxB, added.ID, "owner", "x"); err != ceremony.ErrTenantMemberNotFound {
		t.Fatalf("cross-tenant role change must fail not found, got %v", err)
	}
	if _, err := svc.Suspend(ctxB, added.ID, "x"); err != ceremony.ErrTenantMemberNotFound {
		t.Fatalf("cross-tenant suspend must fail not found, got %v", err)
	}
	if _, err := svc.Remove(ctxB, added.ID, "x"); err != ceremony.ErrTenantMemberNotFound {
		t.Fatalf("cross-tenant remove must fail not found, got %v", err)
	}
	// Any active tenant member may list; non-admin mutations are denied.
	list, err := svc.List(ctxMember)
	if err != nil || len(list) == 0 {
		t.Fatalf("member list: len=%d err=%v", len(list), err)
	}
	if _, err := svc.ChangeRole(ctxMember, added.ID, "owner", "nope"); err != ceremony.ErrTenantAdminRequired {
		t.Fatalf("non-admin role change must be forbidden, got %v", err)
	}
	// Suspend revokes role assignment and tenant-scoped access.
	suspended, err := svc.Suspend(ctxA, added.ID, "leave")
	if err != nil {
		t.Fatalf("suspend member: %v", err)
	}
	if suspended.Status != "suspended" || suspended.SuspendedAt == nil {
		t.Fatalf("suspended member mismatch: %+v", suspended)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.principal_role_scope_assignments
		WHERE tenant_id = $1::uuid AND principal_id = $2::uuid AND scope_type = 'tenant'
			AND status = 'active' AND deleted_at IS NULL`, tmemberTenantA, tmemberOther).Scan(&activeAssignments); err != nil || activeAssignments != 0 {
		t.Fatalf("suspended member active assignments = %d err=%v, want 0", activeAssignments, err)
	}
	// Remove revokes idempotently.
	removed, err := svc.Remove(ctxA, added.ID, "terminated")
	if err != nil {
		t.Fatalf("remove member: %v", err)
	}
	if removed.Status != "revoked" || removed.RevokedAt == nil {
		t.Fatalf("removed member mismatch: %+v", removed)
	}
	removedAgain, err := svc.Remove(ctxA, added.ID, "again")
	if err != nil || removedAgain.Status != "revoked" {
		t.Fatalf("repeat remove must be idempotent: %+v err=%v", removedAgain, err)
	}
	seen := map[string]bool{}
	for _, event := range hook.memberEvents {
		seen[event.Action] = true
	}
	for _, action := range []string{
		"auth.tenant_member.added", "auth.tenant_member.role_changed",
		"auth.tenant_member.suspended", "auth.tenant_member.removed",
	} {
		if !seen[action] {
			t.Fatalf("audit hook missing %s", action)
		}
	}
}

func TestTenantOnboardingReadUpdateAndCrossTenant(t *testing.T) {
	ctx, pool, st := tmemberTestPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	seedTenantAdminBase(t, ctx, pool, now)
	hook := &tmemberAuditRecorder{}
	svc, err := ceremony.NewTenantOnboardingService(st,
		ceremony.WithTenantOnboardingClock(clock),
		ceremony.WithTenantOnboardingAuditHook(hook))
	if err != nil {
		t.Fatalf("NewTenantOnboardingService: %v", err)
	}
	ctxA := tenantClaims(tmemberTenantA, tmemberAdminA)
	ctxB := tenantClaims(tmemberTenantB, tmemberAdminB)
	ctxMember := tenantClaims(tmemberTenantA, tmemberMember)

	view, err := svc.Get(ctxA)
	if err != nil {
		t.Fatalf("get onboarding: %v", err)
	}
	if view.TenantID != tmemberTenantA || view.TenantName != "Tenant A" ||
		view.TenantSlug != "tenant-a" || view.Organization != nil ||
		view.LegalEntity != nil || view.RegionalSettings != nil {
		t.Fatalf("initial onboarding view mismatch: %+v", view)
	}
	if _, err := svc.Get(tenantClaims("", tmemberAdminA)); err != ceremony.ErrTenantScopeForbidden {
		t.Fatalf("missing tenant context must be forbidden, got %v", err)
	}
	if _, err := svc.UpdateOrganization(ctxMember, ceremony.TenantOnboardingOrganizationInput{
		Code: "HQ", Name: "Head Office",
	}); err != ceremony.ErrTenantAdminRequired {
		t.Fatalf("non-admin onboarding update must be forbidden, got %v", err)
	}
	if _, err := svc.UpdateLegalEntity(ctxA, ceremony.TenantOnboardingLegalEntityInput{
		Code: "LE1", Name: "Legal One", CountryCode: "US", BaseCurrency: "USD",
	}); err != ceremony.ErrTenantOnboardingOrganizationRequired {
		t.Fatalf("legal entity without organization must fail, got %v", err)
	}

	org, err := svc.UpdateOrganization(ctxA, ceremony.TenantOnboardingOrganizationInput{
		Code: " HQ ", Name: " Head Office ",
	})
	if err != nil {
		t.Fatalf("update organization: %v", err)
	}
	if org.ID == "" || org.Code != "hq" || org.Name != "Head Office" || org.Status != "active" || org.TenantID != tmemberTenantA {
		t.Fatalf("organization mismatch: %+v", org)
	}
	org2, err := svc.UpdateOrganization(ctxA, ceremony.TenantOnboardingOrganizationInput{
		Code: "HQ2", Name: "Head Office 2", Status: "inactive",
	})
	if err != nil || org2.ID != org.ID || org2.Status != "inactive" {
		t.Fatalf("second organization upsert must update same row: %+v err=%v", org2, err)
	}

	legal, err := svc.UpdateLegalEntity(ctxA, ceremony.TenantOnboardingLegalEntityInput{
		OrganizationID: org.ID, Code: " LE1 ", Name: " Legal One ",
		CountryCode: "us", BaseCurrency: "usd", TaxIdentifier: "TAX-1",
	})
	if err != nil {
		t.Fatalf("update legal entity: %v", err)
	}
	if legal.Code != "le1" || legal.Name != "Legal One" || legal.CountryCode != "US" ||
		legal.BaseCurrency != "USD" || legal.OrganizationID != org.ID ||
		legal.TaxIdentifier != "TAX-1" || legal.Status != "active" {
		t.Fatalf("legal entity mismatch: %+v", legal)
	}
	if _, err := svc.UpdateLegalEntity(ctxA, ceremony.TenantOnboardingLegalEntityInput{
		Code: "LE2", Name: "Bad", CountryCode: "USA", BaseCurrency: "USD",
	}); err != ceremony.ErrTenantOnboardingInvalid {
		t.Fatalf("invalid country code must fail, got %v", err)
	}

	regional, err := svc.UpdateRegionalSettings(ctxA, ceremony.TenantOnboardingRegionalSettingsInput{
		DefaultCountryCode: "us", DefaultCurrencyCode: "usd", DefaultLocale: "en-US",
		EnabledCountryCodes: []string{"us", "gb"}, EnabledCurrencyCodes: []string{"usd"},
		EnabledLocales: []string{"en-US", "hi-IN"}, TimeZone: "Asia/Kolkata",
	})
	if err != nil {
		t.Fatalf("update regional settings: %v", err)
	}
	if regional.DefaultCountryCode != "US" || regional.DefaultCurrencyCode != "USD" ||
		regional.DefaultLocale != "en-us" || regional.TimeZone != "Asia/Kolkata" ||
		len(regional.EnabledCountryCodes) != 2 || len(regional.EnabledLocales) != 2 {
		t.Fatalf("regional settings mismatch: %+v", regional)
	}
	regional2, err := svc.UpdateRegionalSettings(ctxA, ceremony.TenantOnboardingRegionalSettingsInput{
		DefaultLocale: "fr", TimeZone: "UTC", EnabledLocales: []string{"fr"},
	})
	if err != nil || regional2.ID != regional.ID || regional2.DefaultLocale != "fr" {
		t.Fatalf("second regional upsert must update same row: %+v err=%v", regional2, err)
	}

	// Aggregate read reflects all basics.
	view, err = svc.Get(ctxA)
	if err != nil || view.Organization == nil || view.Organization.ID != org.ID ||
		view.LegalEntity == nil || view.LegalEntity.ID != legal.ID ||
		view.RegionalSettings == nil || view.RegionalSettings.ID != regional.ID {
		t.Fatalf("updated onboarding view mismatch: %+v err=%v", view, err)
	}
	// Tenant B can only read/update its own rows.
	viewB, err := svc.Get(ctxB)
	if err != nil || viewB.TenantID != tmemberTenantB || viewB.Organization != nil {
		t.Fatalf("tenant B isolation mismatch: %+v err=%v", viewB, err)
	}
	if _, err := svc.UpdateOrganization(ctxB, ceremony.TenantOnboardingOrganizationInput{Code: "B", Name: "Beta"}); err != nil {
		t.Fatalf("tenant B org: %v", err)
	}
	viewA2, err := svc.Get(ctxA)
	if err != nil || viewA2.Organization == nil || viewA2.Organization.Code != "hq2" {
		t.Fatalf("tenant A organization changed by tenant B: %+v err=%v", viewA2, err)
	}
	seen := map[string]bool{}
	for _, event := range hook.onboardingEvents {
		seen[event.Action] = true
	}
	for _, action := range []string{
		"auth.tenant_onboarding.organization.updated",
		"auth.tenant_onboarding.legal_entity.updated",
		"auth.tenant_onboarding.regional_settings.updated",
	} {
		if !seen[action] {
			t.Fatalf("audit hook missing %s", action)
		}
	}
}
