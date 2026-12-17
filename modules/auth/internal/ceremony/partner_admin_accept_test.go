package ceremony_test

// Wave-5 partner admin invite acceptance completion: accepting an invite
// provisions/reuses a human login identity in the partner application realm
// (copying the verified email identifier and active password credential),
// activates application membership for both the accepting actor and the
// realm identity, activates provisioning application/realm rows, and stays
// idempotent under a second invite. Cross-partner and suspended-partner
// acceptance fail closed without consuming the invite.

import (
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestPartnerAdminInviteAcceptanceCopiesIdentityAndActivatesMembership(t *testing.T) {
	ctx, pool, st := partnerTestPool(t)
	base := seedPartnerEntryBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	pepper := "partner-admin-accept-pepper"
	passwordHash, err := ceremony.HashPassword("CorrectHorse!123", pepper)
	if err != nil {
		t.Fatal(err)
	}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed partner invite accept: %v\n%s", err, sql)
		}
	}
	// Separate partner application realm so accepting the invite must create
	// a new login account rather than reuse the actor's own-realm account.
	appRealm := partnerUUID(t)
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.partner-app.test', 'Partner App Realm', 'partner-app.test', 'Partner App Realm', 'partner-app-realm', 'provisioning', $2::uuid, $2::uuid)`,
		appRealm, base.AccountID)
	exec(`UPDATE auth.applications SET realm_id = $2::uuid, status = 'provisioning' WHERE id = $1::uuid`, base.ApplicationID, appRealm)
	actorID := base.AccountID
	actorEmail := "owner@example.com"
	identifierHash := ceremony.HashAccountIdentifier(pEntrySecret, actorEmail)
	exec(`UPDATE auth.accounts SET display_name_encrypted = 'Actor Display' WHERE id = $1::uuid`, actorID)
	exec(`UPDATE auth.account_identifiers SET display_value_encrypted = 'actor-sealed-email'
		WHERE account_id = $1::uuid AND normalized_hash = $2`, actorID, identifierHash)
	actorAuthID := partnerUUID(t)
	exec(`INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, secret_hash, profile_version, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'password', $3, 'argon2id-v1', $4::uuid, 'active', $2::uuid, $2::uuid)`,
		actorAuthID, actorID, passwordHash, base.RealmID)
	// Pending application invitation for the invited address should be
	// accepted when the application membership activates.
	invitationID := partnerUUID(t)
	exec(`INSERT INTO auth.membership_invitations
		(id, acceptance_host, credential_hash, display_value_encrypted, expires_at, identifier_hash,
		 invited_by_account_id, realm_id, role_key, status, target_ref, target_type, application_id,
		 created_by, updated_by)
		VALUES ($1::uuid, 'admin.partner.test', 'cred', 'sealed', $2, $3, $4::uuid, $5::uuid,
		 'partner_admin', 'pending', 'application', 'application', $6::uuid, $4::uuid, $4::uuid)`,
		invitationID, now.Add(24*time.Hour), identifierHash, actorID, appRealm, base.ApplicationID)

	svc, err := ceremony.NewPartnerAdminService(st, ceremony.Config{TokenSecret: pEntrySecret}, ceremony.WithPartnerAdminClock(func() time.Time { return now }))
	if err != nil {
		t.Fatal(err)
	}
	platform := ceremony.PartnerAdminPrincipal{UserID: partnerUUID(t), PlatformAdmin: true}
	invite, err := svc.CreateInvite(ctx, platform, actorID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: actorEmail, Role: "partner_admin", ExpiresInHours: 72,
	})
	if err != nil {
		t.Fatalf("create invite: %v", err)
	}
	membership, err := svc.AcceptInvite(ctx, actorID, invite.Token)
	if err != nil {
		t.Fatalf("accept invite: %v", err)
	}
	if membership.Status != "active" || membership.PartnerID != base.PartnerID || membership.PrincipalID != actorID {
		t.Fatalf("accepted membership mismatch: %+v", membership)
	}
	var realmAccountID, realmStatus, appStatus string
	if err := pool.QueryRow(ctx, `SELECT account_id::text FROM auth.account_identifiers
		WHERE realm_id = $1::uuid AND identifier_type = 'email' AND normalized_hash = $2 AND deleted_at IS NULL`,
		appRealm, identifierHash).Scan(&realmAccountID); err != nil {
		t.Fatalf("load partner realm account: %v", err)
	}
	if realmAccountID == actorID || realmAccountID == "" {
		t.Fatalf("expected a new partner-realm account, got %q", realmAccountID)
	}
	var principalType, accountStatus, displayName string
	if err := pool.QueryRow(ctx, `SELECT principal_type, status, COALESCE(display_name_encrypted, '') FROM auth.accounts WHERE id = $1::uuid`, realmAccountID).
		Scan(&principalType, &accountStatus, &displayName); err != nil {
		t.Fatal(err)
	}
	if principalType != "human" || accountStatus != "active" || displayName != "Actor Display" {
		t.Fatalf("realm account mismatch: principal=%q status=%q display=%q", principalType, accountStatus, displayName)
	}
	var identifierStatus, emailCiphertext string
	if err := pool.QueryRow(ctx, `SELECT status, display_value_encrypted FROM auth.account_identifiers
		WHERE account_id = $1::uuid AND realm_id = $2::uuid AND normalized_hash = $3`,
		realmAccountID, appRealm, identifierHash).Scan(&identifierStatus, &emailCiphertext); err != nil {
		t.Fatal(err)
	}
	if identifierStatus != "verified" || emailCiphertext != "actor-sealed-email" {
		t.Fatalf("realm identifier copy mismatch: status=%q ciphertext=%q", identifierStatus, emailCiphertext)
	}
	var copiedHash, copiedProfile, authStatus string
	if err := pool.QueryRow(ctx, `SELECT secret_hash, profile_version, status FROM auth.authenticators
		WHERE account_id = $1::uuid AND realm_id = $2::uuid AND authenticator_type = 'password' AND deleted_at IS NULL`,
		realmAccountID, appRealm).Scan(&copiedHash, &copiedProfile, &authStatus); err != nil {
		t.Fatal(err)
	}
	if copiedHash != passwordHash || copiedProfile != "argon2id-v1" || authStatus != "active" {
		t.Fatalf("realm credential copy mismatch: profile=%q status=%q", copiedProfile, authStatus)
	}
	if !ceremony.VerifyPassword(copiedHash, "CorrectHorse!123", pepper) || ceremony.VerifyPassword(copiedHash, "wrong", pepper) {
		t.Fatal("copied password credential must verify with the original password only")
	}
	// Both the accepting actor and the provisioned realm identity receive
	// active partner and application memberships.
	var partnerMemberships int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_memberships
		WHERE partner_id = $1::uuid AND status = 'active' AND role = 'partner_admin'
			AND principal_type = 'user' AND principal_id IN ($2::uuid, $3::uuid)`,
		base.PartnerID, actorID, realmAccountID).Scan(&partnerMemberships); err != nil || partnerMemberships != 2 {
		t.Fatalf("active partner memberships=%d err=%v, want 2", partnerMemberships, err)
	}
	var appMemberships int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.application_memberships
		WHERE application_id = $1::uuid AND status = 'active' AND deleted_at IS NULL
			AND account_id IN ($2::uuid, $3::uuid)`,
		base.ApplicationID, actorID, realmAccountID).Scan(&appMemberships); err != nil || appMemberships != 2 {
		t.Fatalf("active application memberships=%d err=%v, want 2", appMemberships, err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.applications WHERE id = $1::uuid`, base.ApplicationID).Scan(&appStatus); err != nil || appStatus != "active" {
		t.Fatalf("application status=%q err=%v, want active", appStatus, err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.identity_realms WHERE id = $1::uuid`, appRealm).Scan(&realmStatus); err != nil || realmStatus != "active" {
		t.Fatalf("realm status=%q err=%v, want active", realmStatus, err)
	}
	var invitationStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.membership_invitations WHERE id = $1::uuid`, invitationID).Scan(&invitationStatus); err != nil || invitationStatus != "accepted" {
		t.Fatalf("membership invitation status=%q err=%v, want accepted", invitationStatus, err)
	}

	// A second invite for the same email reuses the realm account and does
	// not duplicate memberships (idempotent acceptance). The already consumed
	// invite replay still fails closed.
	if _, err := svc.AcceptInvite(ctx, actorID, invite.Token); err != ceremony.ErrPartnerAdminInviteNotFound {
		t.Fatalf("consumed invite replay must fail not found, got %v", err)
	}
	secondInvite, err := svc.CreateInvite(ctx, platform, actorID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: actorEmail, Role: "partner_super_admin",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvite(ctx, actorID, secondInvite.Token); err != nil {
		t.Fatalf("second invite accept: %v", err)
	}
	var realmAccounts int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.account_identifiers
		WHERE realm_id = $1::uuid AND identifier_type = 'email' AND normalized_hash = $2 AND deleted_at IS NULL`,
		appRealm, identifierHash).Scan(&realmAccounts); err != nil || realmAccounts != 1 {
		t.Fatalf("second accept duplicated realm account: count=%d err=%v", realmAccounts, err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.application_memberships
		WHERE application_id = $1::uuid AND status = 'active' AND deleted_at IS NULL
			AND account_id IN ($2::uuid, $3::uuid)`,
		base.ApplicationID, actorID, realmAccountID).Scan(&appMemberships); err != nil || appMemberships != 2 {
		t.Fatalf("second accept duplicated application memberships: count=%d err=%v", appMemberships, err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.partner_memberships
		WHERE partner_id = $1::uuid AND status = 'active'
			AND principal_type = 'user' AND principal_id IN ($2::uuid, $3::uuid)`,
		base.PartnerID, actorID, realmAccountID).Scan(&partnerMemberships); err != nil || partnerMemberships != 2 {
		t.Fatalf("second accept duplicated partner memberships: count=%d err=%v", partnerMemberships, err)
	}

	// Invite for a partner with no live application fails closed and stays
	// pending (no membership or identity leaked).
	noAppInvite, err := svc.CreateInvite(ctx, platform, actorID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.OtherPartnerID, Email: actorEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptInvite(ctx, actorID, noAppInvite.Token); err != ceremony.ErrPartnerApplicationUnavailable {
		t.Fatalf("partner without application must fail unavailable, got %v", err)
	}
	var noAppInviteStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_admin_invites WHERE id = $1::uuid`, noAppInvite.ID).Scan(&noAppInviteStatus); err != nil || noAppInviteStatus != "pending" {
		t.Fatalf("failed accept consumed invite: status=%q err=%v", noAppInviteStatus, err)
	}
	// Suspended partner acceptance fails closed and leaves the invite pending.
	pendingInvite, err := svc.CreateInvite(ctx, platform, actorID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: base.PartnerID, Email: actorEmail,
	})
	if err != nil {
		t.Fatal(err)
	}
	exec(`UPDATE auth.partners SET status = 'suspended' WHERE id = $1::uuid`, base.PartnerID)
	if _, err := svc.AcceptInvite(ctx, actorID, pendingInvite.Token); err != ceremony.ErrPartnerApplicationUnavailable {
		t.Fatalf("suspended partner accept must fail unavailable, got %v", err)
	}
	var suspendedInviteStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partner_admin_invites WHERE id = $1::uuid`, pendingInvite.ID).Scan(&suspendedInviteStatus); err != nil || suspendedInviteStatus != "pending" {
		t.Fatalf("suspended accept consumed invite: status=%q err=%v", suspendedInviteStatus, err)
	}
}
