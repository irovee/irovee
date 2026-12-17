package ceremony_test

// Wave-5 partner admin invite proofs: hashed single-use invite tokens,
// clamped expiry, partner scope enforcement backed by active partner
// memberships, verified-email accept with principal/membership creation,
// expiry/replay rejection, and revoke lifecycle.

import (
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestPartnerAdminInviteCreateAcceptRevokeAndScope(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	svc, err := ceremony.NewPartnerAdminService(st, ceremony.Config{TokenSecret: pEntrySecret},
		ceremony.WithPartnerAdminClock(clock), ceremony.WithPartnerAdminInviteBaseURL("https://auth.partner.test/"))
	if err != nil {
		t.Fatalf("NewPartnerAdminService: %v", err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed partner admin: %v\n%s", err, sql)
		}
	}
	// Make the base account an active partner administrator of Partner One.
	exec(`INSERT INTO auth.partner_memberships
		(id, partner_id, principal_type, principal_id, email, role, status, activated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2::uuid, 'owner@example.com', 'partner_super_admin', 'active', $3, 'seed', 'seed')`,
		base.PartnerID, base.AccountID, now)

	platform := ceremony.PartnerAdminPrincipal{UserID: base.AccountID, TenantID: base.ApplicationID, PlatformAdmin: true}
	partnerAdmin := ceremony.PartnerAdminPrincipal{
		UserID: base.AccountID, TenantID: base.SellerTenant, ApplicationID: base.ApplicationID,
		PartnerAdmin: true, PartnerID: base.PartnerID,
	}

	// Create invite as platform admin: token stored hashed, expiry clamped to
	// 168h, role normalized, dev token + invite URL returned.
	invite, err := svc.CreateInvite(ctx, platform, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: " Owner@Example.com ", Role: "not-a-role", ExpiresInHours: 999,
	})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	if invite.Token == "" || invite.InviteURL != "https://auth.partner.test/partner-admin-invites/accept#token="+invite.Token {
		t.Fatalf("dev token/url mismatch: %+v", invite)
	}
	if invite.PartnerID != base.PartnerID || invite.Email != "owner@example.com" ||
		invite.Role != "partner_super_admin" || invite.Status != "pending" {
		t.Fatalf("invite mismatch: %+v", invite)
	}
	if got := invite.ExpiresAt.Sub(invite.CreatedAt); got != 168*time.Hour {
		t.Fatalf("invite expiry = %v, want 168h clamp", got)
	}
	var storedHash, storedStatus string
	if err := pool.QueryRow(ctx, `SELECT token_hash, status FROM auth.partner_admin_invites WHERE id = $1::uuid`, invite.ID).Scan(&storedHash, &storedStatus); err != nil {
		t.Fatal(err)
	}
	if storedHash == invite.Token || len(storedHash) != 64 || storedStatus != "pending" {
		t.Fatalf("invite token stored raw or wrong state: hash=%q status=%q", storedHash, storedStatus)
	}
	// Default expiry is 72h when omitted.
	inviteDefault, err := svc.CreateInvite(ctx, partnerAdmin, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		Email: "second@example.com", Role: "partner_admin",
	})
	if err != nil {
		t.Fatalf("partner admin create invite: %v", err)
	}
	if got := inviteDefault.ExpiresAt.Sub(inviteDefault.CreatedAt); got != 72*time.Hour {
		t.Fatalf("default invite expiry = %v, want 72h", got)
	}
	if inviteDefault.PartnerID != base.PartnerID {
		t.Fatalf("partner admin invite partner = %q, want own %q", inviteDefault.PartnerID, base.PartnerID)
	}

	// Cross-partner create is forbidden for a partner admin.
	if _, err := svc.CreateInvite(ctx, partnerAdmin, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.OtherPartnerID, Email: "x@example.com",
	}); err != ceremony.ErrPartnerScopeForbidden {
		t.Fatalf("cross-partner create must be forbidden, got %v", err)
	}
	// Missing claim PartnerID resolves the single unambiguous active membership.
	unscopedAdmin := ceremony.PartnerAdminPrincipal{UserID: base.AccountID, PartnerAdmin: true}
	derived, err := svc.CreateInvite(ctx, unscopedAdmin, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		Email: "derived@example.com",
	})
	if err != nil || derived.PartnerID != base.PartnerID {
		t.Fatalf("derived partner scope invite=%+v err=%v", derived, err)
	}
	// Ambiguous active memberships fail closed without a trusted claim.
	exec(`INSERT INTO auth.partner_memberships
		(id, partner_id, principal_type, principal_id, email, role, status, activated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2::uuid, 'owner@example.com', 'partner_admin', 'active', $3, 'seed', 'seed')`,
		base.OtherPartnerID, base.AccountID, now)
	if _, err := svc.CreateInvite(ctx, unscopedAdmin, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		Email: "ambiguous@example.com",
	}); err != ceremony.ErrPartnerScopeForbidden {
		t.Fatalf("ambiguous scope must fail closed, got %v", err)
	}
	// A principal with no partner membership is forbidden even with a claim.
	nonMember := ceremony.PartnerAdminPrincipal{UserID: partnerUUID(t), PartnerAdmin: true, PartnerID: base.PartnerID}
	if _, err := svc.CreateInvite(ctx, nonMember, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		Email: "nonmember@example.com",
	}); err != ceremony.ErrPartnerScopeForbidden {
		t.Fatalf("non-member partner admin must fail closed, got %v", err)
	}
	// Suspended partner cannot start onboarding invites.
	if _, err := pool.Exec(ctx, `UPDATE auth.partners SET status = 'suspended' WHERE id = $1::uuid`, base.PartnerID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateInvite(ctx, platform, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: "blocked@example.com",
	}); err != ceremony.ErrPartnerSuspended {
		t.Fatalf("suspended partner invite must fail suspended, got %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.partners SET status = 'active' WHERE id = $1::uuid`, base.PartnerID); err != nil {
		t.Fatal(err)
	}

	// Accept invite requires the actor to hold the exact verified email
	// identifier and creates an active membership with valid principal type.
	accepted, err := svc.AcceptInvite(ctx, base.AccountID, invite.Token)
	if err != nil {
		t.Fatalf("accept invite: %v", err)
	}
	if accepted.Status != "active" || accepted.PartnerID != base.PartnerID ||
		accepted.PrincipalType != "user" || accepted.PrincipalID != base.AccountID ||
		accepted.Role != "partner_super_admin" || accepted.ActivatedAt == nil {
		t.Fatalf("accepted membership mismatch: %+v", accepted)
	}
	var inviteStatus, acceptedBy string
	var acceptedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT status, accepted_by, accepted_at FROM auth.partner_admin_invites WHERE id = $1::uuid`, invite.ID).
		Scan(&inviteStatus, &acceptedBy, &acceptedAt); err != nil {
		t.Fatal(err)
	}
	if inviteStatus != "accepted" || acceptedBy != base.AccountID || !acceptedAt.Equal(now) {
		t.Fatalf("accepted invite state: status=%q by=%q at=%v", inviteStatus, acceptedBy, acceptedAt)
	}
	// Single-use replay fails.
	if _, err := svc.AcceptInvite(ctx, base.AccountID, invite.Token); err != ceremony.ErrPartnerAdminInviteNotFound {
		t.Fatalf("accepted invite replay must fail not found, got %v", err)
	}

	// Email mismatch is rejected and leaves invite pending.
	mismatchInvite, err := svc.CreateInvite(ctx, platform, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: "other@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvite(ctx, base.AccountID, mismatchInvite.Token); err != ceremony.ErrPartnerAdminInviteEmailMismatch {
		t.Fatalf("email mismatch must be forbidden, got %v", err)
	}
	// Expired invite is rejected.
	expiredInvite, err := svc.CreateInvite(ctx, platform, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: "owner@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.partner_admin_invites SET expires_at = $2 WHERE id = $1::uuid`, expiredInvite.ID, now.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvite(ctx, base.AccountID, expiredInvite.Token); err != ceremony.ErrPartnerAdminInviteNotFound {
		t.Fatalf("expired invite must fail not found, got %v", err)
	}

	// Revoke enforces partner scope and transitions pending -> revoked.
	revokeTarget, err := svc.CreateInvite(ctx, partnerAdmin, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		Email: "revoke@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	otherInvite, err := svc.CreateInvite(ctx, platform, base.AccountID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.OtherPartnerID, Email: "other-partner@example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RevokeInvite(ctx, partnerAdmin, base.AccountID, otherInvite.ID, "forbidden"); err != ceremony.ErrPartnerScopeForbidden {
		t.Fatalf("cross-partner revoke must be forbidden, got %v", err)
	}
	revoked, err := svc.RevokeInvite(ctx, partnerAdmin, base.AccountID, revokeTarget.ID, "compromised")
	if err != nil {
		t.Fatalf("revoke invite: %v", err)
	}
	if revoked.Status != "revoked" || revoked.RevokedAt == nil || revoked.RevokedReason != "compromised" {
		t.Fatalf("revoked invite mismatch: %+v", revoked)
	}
	if _, err := svc.AcceptInvite(ctx, base.AccountID, revokeTarget.Token); err != ceremony.ErrPartnerAdminInviteNotFound {
		t.Fatalf("revoked invite accept must fail not found, got %v", err)
	}
	if _, err := svc.RevokeInvite(ctx, partnerAdmin, base.AccountID, revokeTarget.ID, "again"); err != ceremony.ErrPartnerAdminInviteNotFound {
		t.Fatalf("revoking non-pending invite must fail not found, got %v", err)
	}
}
