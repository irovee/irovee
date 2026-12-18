package ceremony_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	scimTestRealm   = "0198f1a4-7c0e-7c01-8c01-8c018c018c01"
	scimTestApp     = "0198f1a4-7c0e-7b01-8b01-8b018b018b01"
	scimTestTenant  = "0198f1a4-7c0e-7a01-8a01-8a018a018a01"
	scimTestTenant2 = "0198f1a4-7c0e-7a02-8a02-8a028a028a02"
	scimTestClient  = "0198f1a4-7c0e-7e01-8e01-8e018e018e01"
	scimTestConn    = "0198f1a4-7c0e-7f01-8f01-8f018f018f01"
	scimTestConn2   = "0198f1a4-7c0e-7f02-8f02-8f028f028f02"
	scimTestSubject = "0198f1a4-7c0e-7d01-8d01-8d018d018d01"
	scimTestSecret  = "scim-test-token-secret"
)

type scimFixture struct {
	ctx    context.Context
	pool   *pgxpool.Pool
	st     *store.Store
	svc    *ceremony.SCIMService
	actor  ceremony.FederationActor
	token  string
	token2 string
	now    time.Time
}

func scimTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
		"../../db/migrations/0005_scim_provisioning.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read migration %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	if _, err := pool.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS base;
		CREATE TABLE IF NOT EXISTS base.outbox (
			id uuid PRIMARY KEY,
			schema text NOT NULL,
			aggregate text NOT NULL,
			type text NOT NULL,
			payload jsonb NOT NULL,
			idempotency_key text NOT NULL UNIQUE,
			status text NOT NULL DEFAULT 'pending',
			created_at timestamptz NOT NULL DEFAULT now(),
			claimed_at timestamptz NULL
		);`); err != nil {
		t.Fatalf("create base outbox: %v", err)
	}
	return ctx, pool, store.New(pool)
}

func seedSCIMFixture(t *testing.T) *scimFixture {
	t.Helper()
	ctx, pool, st := scimTestPool(t)
	now := time.Now().UTC().Truncate(time.Second)
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.scim.test', 'SCIM Realm', 'auth.scim.test', 'SCIM', 'scim-realm', 'active', $1::uuid, $1::uuid, $2, $2)`, []any{scimTestRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM App', $2::uuid, 'scim-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{scimTestApp, scimTestRealm, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM Tenant', 'scim-tenant', true, $2::uuid, $3, $3)`, []any{scimTestTenant, scimTestApp, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM Tenant Two', 'scim-tenant-two', true, $2::uuid, $3, $3)`, []any{scimTestTenant2, scimTestApp, now}},
		{`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'SCIM Client', '', 'https://app.scim.test/callback', 'authorization_code refresh_token', 'openid profile email', false, false, true, true, 'active', 300, $3, $3)`, []any{scimTestClient, scimTestApp, now}},
		{`INSERT INTO auth.identity_connections
			(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 'scim-primary', 'https://idp.scim.test', 'scim', $4::uuid, NULL, 'active', $5::uuid, $6::uuid, $6::uuid, $7, $7)`,
			[]any{scimTestConn, scimTestApp, scimTestClient, scimTestRealm, scimTestTenant, scimTestSubject, now}},
		{`INSERT INTO auth.identity_connections
			(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 'scim-secondary', 'https://idp2.scim.test', 'scim', $4::uuid, NULL, 'active', $5::uuid, $6::uuid, $6::uuid, $7, $7)`,
			[]any{scimTestConn2, scimTestApp, scimTestClient, scimTestRealm, scimTestTenant2, scimTestSubject, now}},
	}
	for _, stmt := range stmts {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed scim fixture: %v", err)
		}
	}
	actor := ceremony.FederationActor{
		TenantID: scimTestTenant, ApplicationID: scimTestApp,
		RealmID: scimTestRealm, Subject: scimTestSubject,
	}
	svc, err := ceremony.NewSCIMService(st, ceremony.SCIMServiceOptions{
		Config:             ceremony.Config{TokenSecret: scimTestSecret},
		Enabled:            true,
		AllowedConnections: []string{scimTestConn, scimTestConn2},
		Now:                func() time.Time { return now },
		MaxPageSize:        2, DefaultPageSize: 2, MaxFilterLength: 128,
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := svc.ConfigureSCIMConnection(ctx, actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn, Enabled: true,
		GroupRoleMappings: map[string][]string{"engineering": {"member"}},
	})
	if err != nil {
		t.Fatalf("configure scim connection: %v", err)
	}
	if cfg.CredentialToken == "" {
		t.Fatal("configure did not return credential token once")
	}
	actor2 := actor
	actor2.TenantID = scimTestTenant2
	cfg2, err := svc.ConfigureSCIMConnection(ctx, actor2, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn2, Enabled: true,
	})
	if err != nil {
		t.Fatalf("configure second scim connection: %v", err)
	}
	return &scimFixture{
		ctx: ctx, pool: pool, st: st, svc: svc, actor: actor,
		token: cfg.CredentialToken, token2: cfg2.CredentialToken, now: now,
	}
}

func scimBearerAuth(token string) string { return "Bearer " + token }

func unwrapSCIMCause(err error) error {
	for err != nil {
		next := errors.Unwrap(err)
		if next == nil {
			return err
		}
		err = next
	}
	return nil
}

func TestSCIMCredentialBindingRotationRevocationAndCrossTenant(t *testing.T) {
	f := seedSCIMFixture(t)
	ctx := f.ctx

	// Missing/wrong credentials fail closed without leaking details.
	if _, err := f.svc.Authenticate(ctx, scimTestConn, ""); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("missing credential err = %v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	if _, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth("scim_wrong")); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("wrong credential err = %v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	auth, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token))
	if err != nil {
		t.Fatalf("valid credential: %v", err)
	}
	if auth.ConnectionID != scimTestConn || auth.TenantID != scimTestTenant ||
		auth.ApplicationID != scimTestApp || auth.RealmID != scimTestRealm {
		t.Fatalf("auth scope mismatch: %+v", auth)
	}
	// Connection key resolution works too.
	if keyAuth, err := f.svc.Authenticate(ctx, "scim-primary", scimBearerAuth(f.token)); err != nil || keyAuth.ConnectionID != scimTestConn {
		t.Fatalf("connection key auth: %+v err=%v", keyAuth, err)
	}
	// Cross-connection credential binding: token2 cannot authenticate conn1 and vice versa.
	if _, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token2)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("cross-credential err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	if _, err := f.svc.Authenticate(ctx, scimTestConn2, scimBearerAuth(f.token)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("cross-credential reverse err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// Rotation invalidates old token and accepts new token.
	rotated, err := f.svc.RotateSCIMCredential(ctx, f.actor, scimTestConn, nil)
	if err != nil || rotated.CredentialToken == "" {
		t.Fatalf("rotate credential: %+v err=%v", rotated, err)
	}
	if _, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("old credential after rotate err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	newAuth, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(rotated.CredentialToken))
	if err != nil || newAuth.CredentialSource != "hash" {
		t.Fatalf("rotated credential auth: %+v err=%v", newAuth, err)
	}
	f.token = rotated.CredentialToken

	// Revocation rejects the credential.
	if _, err := f.svc.RevokeSCIMCredential(ctx, f.actor, scimTestConn); err != nil {
		t.Fatalf("revoke credential: %v", err)
	}
	if _, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeCredentialRevoked {
		t.Fatalf("revoked credential err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// Cross-tenant config actor cannot configure another tenant's connection.
	otherActor := f.actor
	otherActor.TenantID = scimTestTenant2
	if _, err := f.svc.ConfigureSCIMConnection(ctx, otherActor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn, Enabled: true,
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeConnectionInvalid {
		t.Fatalf("cross-tenant config err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// Feature flag/allowlist fail closed even for a valid credential.
	disabledSvc, err := ceremony.NewSCIMService(f.st, ceremony.SCIMServiceOptions{
		Config: ceremony.Config{TokenSecret: scimTestSecret},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := disabledSvc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeFeatureDisabled {
		t.Fatalf("disabled service err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	notAllowedSvc, err := ceremony.NewSCIMService(f.st, ceremony.SCIMServiceOptions{
		Config: ceremony.Config{TokenSecret: scimTestSecret}, Enabled: true,
		AllowedConnections: []string{"another-connection"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := notAllowedSvc.Authenticate(ctx, scimTestConn2, scimBearerAuth(f.token2)); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeConnectionDisabled {
		t.Fatalf("allowlist denied err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// Error and config response never expose hashes/tokens.
	view, err := f.svc.GetSCIMConnectionConfig(ctx, f.actor, scimTestConn)
	if err != nil {
		t.Fatalf("get config: %v", err)
	}
	rawView, _ := json.Marshal(view)
	if strings.Contains(string(rawView), f.token) || strings.Contains(string(rawView), "credential_hash") {
		t.Fatalf("config view leaked credential material: %s", rawView)
	}
}

func TestSCIMSecretRefCredentialFallback(t *testing.T) {
	f := seedSCIMFixture(t)
	ctx := f.ctx
	now := f.now
	conn3 := "0198f1a4-7c0e-7f03-8f03-8f038f038f03"
	if _, err := f.pool.Exec(ctx, `INSERT INTO auth.identity_connections
		(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 'scim-secret-ref', 'https://idp3.scim.test', 'scim', $4::uuid, 'env:SCIM_SECRET_REF_TEST', 'active', $5::uuid, $6::uuid, $6::uuid, $7, $7)`,
		conn3, scimTestApp, scimTestClient, scimTestRealm, scimTestTenant, scimTestSubject, now); err != nil {
		t.Fatal(err)
	}
	resolver := func(_ context.Context, ref string) (string, error) {
		if ref == "env:SCIM_SECRET_REF_TEST" {
			return "secret-ref-token", nil
		}
		return "", ceremony.NewFederationError("federation.connection_invalid", "secret unavailable")
	}
	svc, err := ceremony.NewSCIMService(f.st, ceremony.SCIMServiceOptions{
		Config: ceremony.Config{TokenSecret: scimTestSecret}, Enabled: true,
		AllowedConnections: []string{conn3}, SecretResolver: resolver,
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	auth, err := svc.Authenticate(ctx, conn3, "Bearer secret-ref-token")
	if err != nil || auth.CredentialSource != "secret_ref" {
		t.Fatalf("secret ref auth: %+v err=%v", auth, err)
	}
	if _, err := svc.Authenticate(ctx, conn3, "Bearer wrong"); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("secret ref wrong token err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
}

func TestSCIMUserLifecycleStrictFiltersPaginationAndDeprovisionAudit(t *testing.T) {
	f := seedSCIMFixture(t)
	ctx := f.ctx
	auth, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token))
	if err != nil {
		t.Fatal(err)
	}

	// Create user.
	active := true
	created, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{
		ExternalID: "ext-alice-1", UserName: "alice@example.test",
		DisplayName: "Alice Example", GivenName: "Alice", FamilyName: "Example",
		Emails: []ceremony.SCIMEmail{{Value: "Alice@Example.Test", Primary: true, Type: "work", Display: "Alice"}},
		Active: &active,
	})
	if err != nil {
		t.Fatalf("create user: %v cause=%v", err, unwrapSCIMCause(err))
	}
	if created.ID == "" || created.Version != 1 || !created.Active || created.UserName != "alice@example.test" {
		t.Fatalf("created user = %+v", created)
	}
	if len(created.Emails) != 1 || created.Emails[0].Value != "alice@example.test" || !created.Emails[0].Primary {
		t.Fatalf("created emails = %+v", created.Emails)
	}
	// Canonical model assertions: account/federated identity/memberships, no password authenticator/session/token issued.
	var accountStatus string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.accounts WHERE id = $1::uuid`, created.ID).Scan(&accountStatus); err != nil || accountStatus != "active" {
		t.Fatalf("account status=%q err=%v", accountStatus, err)
	}
	var passwordCount int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.authenticators WHERE account_id = $1::uuid AND authenticator_type = 'password'`, created.ID).Scan(&passwordCount); err != nil || passwordCount != 0 {
		t.Fatalf("password authenticators=%d err=%v", passwordCount, err)
	}
	var sessionCount int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.sessions WHERE account_id = $1::uuid`, created.ID).Scan(&sessionCount); err != nil || sessionCount != 0 {
		t.Fatalf("sessions created by scim=%d err=%v", sessionCount, err)
	}
	var fedStatus string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.federated_identities WHERE account_id = $1::uuid AND connection_id = $2::uuid`, created.ID, scimTestConn).Scan(&fedStatus); err != nil || fedStatus != "active" {
		t.Fatalf("federated identity status=%q err=%v", fedStatus, err)
	}
	var identifierCount int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.account_identifiers WHERE account_id = $1::uuid AND identifier_type = 'email' AND status = 'verified'`, created.ID).Scan(&identifierCount); err != nil || identifierCount != 1 {
		t.Fatalf("email identifiers=%d err=%v", identifierCount, err)
	}
	var appMembershipStatus, tenantMembershipStatus string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.application_memberships WHERE account_id = $1::uuid AND application_id = $2::uuid`, created.ID, scimTestApp).Scan(&appMembershipStatus); err != nil {
		t.Fatalf("application membership: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.tenant_memberships WHERE account_id = $1::uuid AND tenant_id = $2::uuid`, created.ID, scimTestTenant).Scan(&tenantMembershipStatus); err != nil {
		t.Fatalf("tenant membership: %v", err)
	}
	if appMembershipStatus != "active" || tenantMembershipStatus != "active" {
		t.Fatalf("membership statuses app=%q tenant=%q", appMembershipStatus, tenantMembershipStatus)
	}

	// Duplicate externalId/userName conflicts.
	if _, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{
		ExternalID: "ext-alice-1", UserName: "other@example.test",
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeConflict {
		t.Fatalf("duplicate externalId err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	if _, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{
		UserName: "ALICE@example.test",
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeConflict {
		t.Fatalf("duplicate userName err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// Second user for list/pagination/filter tests.
	second, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{
		ExternalID: "ext-bob-2", UserName: "bob@example.test", DisplayName: "Bob",
	})
	if err != nil {
		t.Fatalf("create second user: %v", err)
	}
	if _, err := f.svc.GetUser(ctx, *auth, second.ID); err != nil {
		t.Fatalf("get second user: %v", err)
	}

	// Filters: exact allowlisted equality; escaping and injection fail safe.
	list, err := f.svc.ListUsers(ctx, *auth, `userName eq "alice@example.test"`, 1, 10)
	if err != nil || list.TotalResults != 1 || len(list.Resources) != 1 || list.Resources[0].ID != created.ID {
		t.Fatalf("filter userName: %+v err=%v", list, err)
	}
	list, err = f.svc.ListUsers(ctx, *auth, `externalId eq "ext-bob-2"`, 1, 10)
	if err != nil || list.TotalResults != 1 || list.Resources[0].ID != second.ID {
		t.Fatalf("filter externalId: %+v err=%v", list, err)
	}
	list, err = f.svc.ListUsers(ctx, *auth, `displayName eq "Alice Example"`, 1, 10)
	if err != nil || list.TotalResults != 1 {
		t.Fatalf("filter displayName: %+v err=%v", list, err)
	}
	list, err = f.svc.ListUsers(ctx, *auth, `id eq "`+created.ID+`"`, 1, 10)
	if err != nil || list.TotalResults != 1 {
		t.Fatalf("filter id: %+v err=%v", list, err)
	}
	// Escaped quote parses as a literal value and matches nothing (no injection).
	list, err = f.svc.ListUsers(ctx, *auth, `userName eq "x\" or 1=1 --"`, 1, 10)
	if err != nil || list.TotalResults != 0 {
		t.Fatalf("escaped injection filter: %+v err=%v", list, err)
	}
	for _, bad := range []string{
		`userName eq "x" or userName eq "y"`,
		`userName eq "x" and (userName eq "y")`,
		`userName sw "a"`,
		`userName eq "unterminated`,
		`userName eq "a\q"`,
		`unknown eq "x"`,
		`id eq "not-a-uuid"`,
		`userName eq "x"; DROP TABLE auth.accounts`,
		strings.Repeat("a", 200),
	} {
		if _, err := f.svc.ListUsers(ctx, *auth, bad, 1, 10); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidFilter {
			t.Fatalf("bad filter %q err=%v code=%s", bad, err, ceremony.SCIMErrorCode(err))
		}
	}

	// Pagination bounds: max page size clamped; startIndex offset; count=0 returns total only.
	page, err := f.svc.ListUsers(ctx, *auth, "", 1, 1000)
	if err != nil || page.TotalResults != 2 || len(page.Resources) != 2 || page.ItemsPerPage != 2 {
		t.Fatalf("bounded pagination: %+v err=%v", page, err)
	}
	page, err = f.svc.ListUsers(ctx, *auth, "", 2, 1)
	if err != nil || page.TotalResults != 2 || len(page.Resources) != 1 {
		t.Fatalf("pagination offset: %+v err=%v", page, err)
	}
	page, err = f.svc.ListUsers(ctx, *auth, "", 1, 0)
	if err != nil || page.TotalResults != 2 || len(page.Resources) != 0 {
		t.Fatalf("count zero: %+v err=%v", page, err)
	}
	if _, err := f.svc.ListUsers(ctx, *auth, "", 1, -1); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidValue {
		t.Fatalf("negative count err=%v", err)
	}
	if _, err := f.svc.ListUsers(ctx, *auth, "", scimMaxStartIndexForTest+1, 1); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidValue {
		t.Fatalf("huge startIndex err=%v", err)
	}

	// Seed a live session/refresh token/family to prove deprovisioning revocation.
	now := f.now
	sessionID := "0198f1a4-7c0e-7901-8901-890189018901"
	familyID := "0198f1a4-7c0e-7902-8902-890289028902"
	refreshID := "0198f1a4-7c0e-7903-8903-890389038903"
	if _, err := f.pool.Exec(ctx, `INSERT INTO auth.sessions
		(id, tenant_id, account_id, application_id, realm_id, client_id, user_id,
		 expires_at, session_hash, status, assurance_level, auth_methods, auth_time,
		 context_type, last_seen_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6::uuid, $3::uuid,
		 $7, 'scim-session-hash', 'active', 'aal1', '[]'::jsonb, $8,
		 'tenant', $8, $8, $8)`,
		sessionID, scimTestTenant, created.ID, scimTestApp, scimTestRealm, scimTestClient, now.Add(time.Hour), now); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO auth.refresh_families
		(id, tenant_id, account_id, application_id, audience, authorization_version,
		 client_id, context_type, expires_at, realm_id, scope, status, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'scim-app', 1, $5::uuid,
		 'tenant', $6, $7::uuid, 'openid profile', 'active', $3::uuid, $3::uuid, $8, $8)`,
		familyID, scimTestTenant, created.ID, scimTestApp, scimTestClient, now.Add(time.Hour), scimTestRealm, now); err != nil {
		t.Fatalf("seed refresh family: %v", err)
	}
	if _, err := f.pool.Exec(ctx, `INSERT INTO auth.refresh_tokens
		(id, tenant_id, client_id, token_hash, expires_at, refresh_family_id, status,
		 session_id, account_id, application_id, assurance_level, authorization_version,
		 context_type, realm_id, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'scim-refresh-hash', $4, $5::uuid, 'active',
		 $6::uuid, $7::uuid, $8::uuid, 'aal1', 1, 'tenant', $9::uuid, $10, $10)`,
		refreshID, scimTestTenant, scimTestClient, now.Add(time.Hour), familyID,
		sessionID, created.ID, scimTestApp, scimTestRealm, now); err != nil {
		t.Fatalf("seed refresh token: %v", err)
	}

	// Stale/missing If-Match precondition semantics.
	falseVal := false
	if _, err := f.svc.PatchUser(ctx, *auth, created.ID, 0, ceremony.SCIMUserPatch{SetActive: &falseVal}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodePreconditionFailed {
		t.Fatalf("missing version err=%v", err)
	}
	if _, err := f.svc.PatchUser(ctx, *auth, created.ID, 99, ceremony.SCIMUserPatch{SetActive: &falseVal}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodePreconditionFailed {
		t.Fatalf("stale version err=%v", err)
	}
	patched, err := f.svc.PatchUser(ctx, *auth, created.ID, created.Version, ceremony.SCIMUserPatch{SetActive: &falseVal})
	if err != nil {
		t.Fatalf("deprovision patch: %v", err)
	}
	if patched.Active || patched.Version != created.Version+1 || patched.Status != "deprovisioned" {
		t.Fatalf("patched user = %+v", patched)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.accounts WHERE id = $1::uuid`, created.ID).Scan(&accountStatus); err != nil || accountStatus != "suspended" {
		t.Fatalf("account after deprovision status=%q err=%v", accountStatus, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.federated_identities WHERE account_id = $1::uuid AND connection_id = $2::uuid`, created.ID, scimTestConn).Scan(&fedStatus); err != nil || fedStatus != "suspended" {
		t.Fatalf("federated identity after deprovision status=%q err=%v", fedStatus, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.application_memberships WHERE account_id = $1::uuid AND application_id = $2::uuid`, created.ID, scimTestApp).Scan(&appMembershipStatus); err != nil || appMembershipStatus != "suspended" {
		t.Fatalf("app membership after deprovision status=%q err=%v", appMembershipStatus, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.tenant_memberships WHERE account_id = $1::uuid AND tenant_id = $2::uuid`, created.ID, scimTestTenant).Scan(&tenantMembershipStatus); err != nil || tenantMembershipStatus != "suspended" {
		t.Fatalf("tenant membership after deprovision status=%q err=%v", tenantMembershipStatus, err)
	}
	var sessionStatus, sessionReason string
	if err := f.pool.QueryRow(ctx, `SELECT status, COALESCE(revoked_reason,'') FROM auth.sessions WHERE id = $1::uuid`, sessionID).Scan(&sessionStatus, &sessionReason); err != nil || sessionStatus != "revoked" || sessionReason != "scim_deprovisioned" {
		t.Fatalf("session after deprovision status=%q reason=%q err=%v", sessionStatus, sessionReason, err)
	}
	var refreshStatus string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.refresh_tokens WHERE id = $1::uuid`, refreshID).Scan(&refreshStatus); err != nil || refreshStatus != "revoked" {
		t.Fatalf("refresh token after deprovision status=%q err=%v", refreshStatus, err)
	}
	var familyStatus string
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.refresh_families WHERE id = $1::uuid`, familyID).Scan(&familyStatus); err != nil || familyStatus != "revoked" {
		t.Fatalf("refresh family after deprovision status=%q err=%v", familyStatus, err)
	}
	// Audit + outbox evidence emitted in the same transaction, redacted.
	var auditCount, outboxCount int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND event_type = 'scim.user.deprovisioned'`, scimTestTenant, scimTestConn).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("deprovision audit count=%d err=%v", auditCount, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox WHERE type = 'auth.scim.user.deprovisioned'`).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatalf("deprovision outbox count=%d err=%v", outboxCount, err)
	}
	var auditMeta string
	if err := f.pool.QueryRow(ctx, `SELECT metadata::text FROM auth.security_events WHERE tenant_id = $1::uuid AND event_type = 'scim.user.deprovisioned' LIMIT 1`, scimTestTenant).Scan(&auditMeta); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(auditMeta, f.token) || strings.Contains(auditMeta, "alice@example.test") {
		t.Fatalf("audit metadata leaked sensitive values: %s", auditMeta)
	}

	// Reactivation restores account/identity/memberships.
	trueVal := true
	reactivated, err := f.svc.PatchUser(ctx, *auth, created.ID, patched.Version, ceremony.SCIMUserPatch{SetActive: &trueVal})
	if err != nil || !reactivated.Active || reactivated.Version != patched.Version+1 {
		t.Fatalf("reactivate: %+v err=%v", reactivated, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.accounts WHERE id = $1::uuid`, created.ID).Scan(&accountStatus); err != nil || accountStatus != "active" {
		t.Fatalf("account after reactivate status=%q err=%v", accountStatus, err)
	}

	// Delete soft-deletes mapping and preserves canonical account while revoking sessions.
	if err := f.svc.DeleteUser(ctx, *auth, created.ID, reactivated.Version); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := f.svc.GetUser(ctx, *auth, created.ID); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeNotFound {
		t.Fatalf("get deleted user err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	var deletedAt *time.Time
	var accountExists int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts WHERE id = $1::uuid AND deleted_at IS NULL`, created.ID).Scan(&accountExists); err != nil || accountExists != 1 {
		t.Fatalf("canonical account hard-deleted exists=%d err=%v", accountExists, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT deleted_at FROM auth.scim_resources WHERE id = $1::uuid`, created.ID).Scan(&deletedAt); err != nil || deletedAt == nil {
		t.Fatalf("scim mapping not soft-deleted: %v err=%v", deletedAt, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid AND event_type = 'scim.user.deleted'`, scimTestTenant).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("delete audit count=%d err=%v", auditCount, err)
	}

	// Cross-connection IDOR: connection2 cannot read connection1 user records.
	auth2, err := f.svc.Authenticate(ctx, scimTestConn2, scimBearerAuth(f.token2))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.GetUser(ctx, *auth2, second.ID); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeNotFound {
		t.Fatalf("cross-tenant get user err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
}

const scimMaxStartIndexForTest = 1_000_000

func TestSCIMGroupLifecycleMembershipPrivilegeGuardAndAudit(t *testing.T) {
	f := seedSCIMFixture(t)
	ctx := f.ctx
	auth, err := f.svc.Authenticate(ctx, scimTestConn, scimBearerAuth(f.token))
	if err != nil {
		t.Fatal(err)
	}
	user1, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{UserName: "u1@example.test", DisplayName: "U1"})
	if err != nil {
		t.Fatal(err)
	}
	user2, err := f.svc.CreateUser(ctx, *auth, ceremony.SCIMUserCreateInput{UserName: "u2@example.test", DisplayName: "U2"})
	if err != nil {
		t.Fatal(err)
	}

	// Privileged group-to-role mapping rejected unless explicitly allowlisted.
	if _, err := f.svc.ConfigureSCIMConnection(ctx, f.actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn, Enabled: true,
		GroupRoleMappings: map[string][]string{"admins": {"platform_admin"}},
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodePrivilegeDenied {
		t.Fatalf("privileged mapping guard err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	if _, err := f.svc.ConfigureSCIMConnection(ctx, f.actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn, Enabled: true,
		GroupRoleMappings: map[string][]string{"admins": {"owner"}},
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodePrivilegeDenied {
		t.Fatalf("owner mapping guard err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	allowCfg, err := f.svc.ConfigureSCIMConnection(ctx, f.actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimTestConn, Enabled: true,
		GroupRoleMappings:     map[string][]string{"admins": {"platform_admin"}, "engineering": {"member"}},
		AllowPrivilegedGroups: true,
	})
	if err != nil {
		t.Fatalf("explicit privileged allowlist config: %v", err)
	}
	if !allowCfg.AllowPrivilegedGroups || allowCfg.ConfigVersion != 2 {
		t.Fatalf("allow config view = %+v", allowCfg)
	}
	// Even with allowlist, SCIM never writes role assignments.
	var roleAssignments int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.principal_role_scope_assignments WHERE tenant_id = $1::uuid`, scimTestTenant).Scan(&roleAssignments); err != nil || roleAssignments != 0 {
		t.Fatalf("scim wrote role assignments=%d err=%v", roleAssignments, err)
	}

	// Create group with member.
	group, err := f.svc.CreateGroup(ctx, *auth, ceremony.SCIMGroupCreateInput{
		ExternalID: "grp-eng", DisplayName: "engineering",
		Members: []ceremony.SCIMMemberRef{{Value: user1.ID}},
	})
	if err != nil {
		t.Fatalf("create group: %v cause=%v", err, unwrapSCIMCause(err))
	}
	if group.ID == "" || group.DisplayName != "engineering" || len(group.Members) != 1 || group.Members[0].Value != user1.ID {
		t.Fatalf("created group = %+v", group)
	}
	var groupName, groupStatus string
	if err := f.pool.QueryRow(ctx, `SELECT name, status FROM auth.groups WHERE id = $1::uuid AND tenant_id = $2::uuid`, group.ID, scimTestTenant).Scan(&groupName, &groupStatus); err != nil || groupName != "engineering" || groupStatus != "active" {
		t.Fatalf("auth.groups projection name=%q status=%q err=%v", groupName, groupStatus, err)
	}
	var membershipRows int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.group_memberships WHERE group_id = $1::uuid AND membership_id = $2::uuid AND status = 'active' AND deleted_at IS NULL`, group.ID, user1.ID).Scan(&membershipRows); err != nil || membershipRows != 1 {
		t.Fatalf("group membership rows=%d err=%v", membershipRows, err)
	}
	// Duplicate displayName conflict.
	if _, err := f.svc.CreateGroup(ctx, *auth, ceremony.SCIMGroupCreateInput{DisplayName: "ENGINEERING"}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeConflict {
		t.Fatalf("duplicate group err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}

	// List + filter displayName.
	groups, err := f.svc.ListGroups(ctx, *auth, `displayName eq "engineering"`, 1, 10)
	if err != nil || groups.TotalResults != 1 || len(groups.Resources) != 1 || groups.Resources[0].ID != group.ID {
		t.Fatalf("list groups filter: %+v err=%v", groups, err)
	}

	// PATCH add member (by replace/add operations resolved in service patch).
	addPatch := ceremony.SCIMGroupPatch{AddMembers: []ceremony.SCIMMemberRef{{Value: user2.ID}}}
	updated, err := f.svc.PatchGroup(ctx, *auth, group.ID, group.Version, addPatch)
	if err != nil || len(updated.Members) != 2 || updated.Version != group.Version+1 {
		t.Fatalf("patch add member: %+v err=%v", updated, err)
	}
	// PATCH remove member.
	removePatch := ceremony.SCIMGroupPatch{RemoveMembers: []string{user1.ID}}
	updated2, err := f.svc.PatchGroup(ctx, *auth, group.ID, updated.Version, removePatch)
	if err != nil || len(updated2.Members) != 1 || updated2.Members[0].Value != user2.ID {
		t.Fatalf("patch remove member: %+v err=%v", updated2, err)
	}
	var revokedMemberships int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.group_memberships WHERE group_id = $1::uuid AND membership_id = $2::uuid AND status = 'revoked' AND deleted_at IS NOT NULL`, group.ID, user1.ID).Scan(&revokedMemberships); err != nil || revokedMemberships != 1 {
		t.Fatalf("revoked membership rows=%d err=%v", revokedMemberships, err)
	}
	// Replace group members full.
	replacePatch := ceremony.SCIMGroupPatch{
		ReplaceMembers: &[]ceremony.SCIMMemberRef{{Value: user1.ID}},
	}
	updated3, err := f.svc.PatchGroup(ctx, *auth, group.ID, updated2.Version, replacePatch)
	if err != nil || len(updated3.Members) != 1 || updated3.Members[0].Value != user1.ID {
		t.Fatalf("patch replace members: %+v err=%v", updated3, err)
	}
	// Deprovisioning user revokes active group memberships.
	falseVal := false
	deprovisionedUser, err := f.svc.PatchUser(ctx, *auth, user1.ID, user1.Version, ceremony.SCIMUserPatch{SetActive: &falseVal})
	if err != nil {
		t.Fatal(err)
	}
	var activeMemberships int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.group_memberships WHERE membership_id = $1::uuid AND status = 'active' AND deleted_at IS NULL`, user1.ID).Scan(&activeMemberships); err != nil || activeMemberships != 0 {
		t.Fatalf("active group memberships after user deprovision=%d err=%v", activeMemberships, err)
	}
	// Adding deprovisioned member rejected.
	if _, err := f.svc.PatchGroup(ctx, *auth, group.ID, updated3.Version, ceremony.SCIMGroupPatch{AddMembers: []ceremony.SCIMMemberRef{{Value: user1.ID}}}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeInvalidValue {
		t.Fatalf("add deprovisioned member err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	_ = deprovisionedUser

	// Delete group revokes remaining memberships and preserves auth.groups row retired.
	if err := f.svc.DeleteGroup(ctx, *auth, group.ID, updated3.Version); err != nil {
		t.Fatalf("delete group: %v", err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT status FROM auth.groups WHERE id = $1::uuid`, group.ID).Scan(&groupStatus); err != nil || groupStatus != "retired" {
		t.Fatalf("deleted group status=%q err=%v", groupStatus, err)
	}
	if _, err := f.svc.GetGroup(ctx, *auth, group.ID); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodeNotFound {
		t.Fatalf("get deleted group err=%v code=%s", err, ceremony.SCIMErrorCode(err))
	}
	var auditCount, outboxCount int
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid AND event_type IN ('scim.group.created','scim.group.updated','scim.group.deleted')`, scimTestTenant).Scan(&auditCount); err != nil || auditCount < 4 {
		t.Fatalf("group audit count=%d err=%v", auditCount, err)
	}
	if err := f.pool.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox WHERE type = 'auth.scim.group.deleted'`).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatalf("group delete outbox count=%d err=%v", outboxCount, err)
	}
}
