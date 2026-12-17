package ceremony_test

import (
	"context"
	"encoding/json"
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
	fedRealm    = "0198f1a4-7c0e-7c11-8c11-8c118c118c11"
	fedApp      = "0198f1a4-7c0e-7b11-8b11-8b118b118b11"
	fedAppOther = "0198f1a4-7c0e-7b12-8b12-8b128b128b12"
	fedTenant   = "0198f1a4-7c0e-7a11-8a11-8a118a118a11"
	fedTenant2  = "0198f1a4-7c0e-7a12-8a12-8a128a128a12"
	fedClient   = "0198f1a4-7c0e-7e11-8e11-8e118e118e11"
	fedClient2  = "0198f1a4-7c0e-7e12-8e12-8e128e128e12"
	fedAccount  = "0198f1a4-7c0e-7d11-8d11-8d118d118d11"
	fedAccount2 = "0198f1a4-7c0e-7d12-8d12-8d128d128d12"
	fedSubject  = "0198f1a4-7c0e-7f11-8f11-8f118f118f11"
)

func federationTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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
	return ctx, pool, store.New(pool)
}

type federationFixture struct {
	ctx    context.Context
	pool   *pgxpool.Pool
	st     *store.Store
	secret string
	now    time.Time
}

func seedFederationFixture(t *testing.T) *federationFixture {
	t.Helper()
	ctx, pool, st := federationTestPool(t)
	now := time.Now().UTC().Truncate(time.Second)
	stmts := []string{
		`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.example.test', 'Federation Realm', 'auth.example.test', 'Federation', 'fed-realm', 'active', $1::uuid, $1::uuid, $2, $2)`,
		`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'Federation App', $2::uuid, 'fed-app', 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'Other Federation App', $2::uuid, 'fed-other-app', 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'Federation Tenant', 'fed-tenant', true, $2::uuid, $3, $3)`,
		`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'Federation Tenant Two', 'fed-tenant-two', true, $2::uuid, $3, $3)`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'Federation Client', '', 'https://app.example.test/callback', 'authorization_code refresh_token', 'openid profile email', false, false, true, true, 'active', 300, $3, $3)`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'Other App Client', '', 'https://app.example.test/callback', 'authorization_code', 'openid', false, false, true, true, 'active', 300, $3, $3)`,
		`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`,
		`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`,
	}
	type args struct {
		sql  string
		vals []any
	}
	items := []args{
		{stmts[0], []any{fedRealm, now}},
		{stmts[1], []any{fedApp, fedRealm, now}},
		{stmts[2], []any{fedAppOther, fedRealm, now}},
		{stmts[3], []any{fedTenant, fedApp, now}},
		{stmts[4], []any{fedTenant2, fedApp, now}},
		{stmts[5], []any{fedClient, fedApp, now}},
		{stmts[6], []any{fedClient2, fedAppOther, now}},
		{stmts[7], []any{fedAccount, fedRealm, now}},
		{stmts[8], []any{fedAccount2, fedRealm, now}},
	}
	for _, it := range items {
		if _, err := pool.Exec(ctx, it.sql, it.vals...); err != nil {
			t.Fatalf("seed federation fixture: %v", err)
		}
	}
	secret := "federation-test-token-secret"
	emailHash := ceremony.HashAccountIdentifier(secret, "link@example.test")
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, verified_at, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, 'sealed', 'verified', $5, $2::uuid, $2::uuid, $5, $5)`,
		"0198f1a4-7c0e-7d21-8d21-8d218d218d21", fedAccount, fedRealm, emailHash, now); err != nil {
		t.Fatalf("seed verified email: %v", err)
	}
	secondEmailHash := ceremony.HashAccountIdentifier(secret, "cross@tenant-b.test")
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, verified_at, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, 'sealed', 'verified', $5, $2::uuid, $2::uuid, $5, $5)`,
		"0198f1a4-7c0e-7d22-8d22-8d228d228d22", fedAccount2, fedRealm, secondEmailHash, now); err != nil {
		t.Fatalf("seed second verified email: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.application_memberships
		(id, application_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d31-8d31-8d318d318d31", fedApp, fedAccount, now); err != nil {
		t.Fatalf("seed app membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d32-8d32-8d328d328d32", fedTenant, fedAccount, now); err != nil {
		t.Fatalf("seed tenant membership: %v", err)
	}
	// Second account intentionally has only a tenant-A membership while its
	// verified email belongs to tenant-B.test; used for cross-tenant denial.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`,
		"0198f1a4-7c0e-7d33-8d33-8d338d338d33", fedTenant, fedAccount2, now); err != nil {
		t.Fatalf("seed cross account tenant membership: %v", err)
	}
	return &federationFixture{ctx: ctx, pool: pool, st: st, secret: secret, now: now}
}

func (f *federationFixture) providerActor() ceremony.FederationActor {
	return ceremony.FederationActor{
		TenantID: fedTenant, ApplicationID: fedApp, RealmID: fedRealm, Subject: fedSubject,
	}
}

func (f *federationFixture) identityActor() ceremony.FederationActor {
	return ceremony.FederationActor{
		TenantID: fedTenant, ApplicationID: fedApp, RealmID: fedRealm, Subject: fedSubject,
	}
}

func federationErrorCode(err error) string { return ceremony.FederationErrorCode(err) }

func TestProviderConnectionLifecycleStrictConfigClientsAndDomains(t *testing.T) {
	f := seedFederationFixture(t)
	svc, err := ceremony.NewProviderConnectionService(f.st, ceremony.Config{TokenSecret: f.secret})
	if err != nil {
		t.Fatal(err)
	}
	actor := f.providerActor()
	ctx := f.ctx

	config := `{"metadata_url":"https://idp.example.test/.well-known/openid-configuration","issuer":"https://idp.example.test","client_id":"idp-client","client_secret":"super-secret-value","scopes":["openid","email"],"redirect_origins":["https://app.example.test"],"email_linking":"verified_existing_user_only","jit_provisioning":false}`
	created, err := svc.CreateProviderConnection(ctx, actor, ceremony.ProviderConnectionCreateRequest{
		Name: "Example OIDC", Strategy: "oidc", DisplayName: "Example OIDC",
		Configuration: json.RawMessage(config), Metadata: map[string]any{"tier": "enterprise"},
	})
	if err != nil {
		t.Fatalf("create provider connection: %v", err)
	}
	if created.ID == "" || created.Status != "active" || created.Version != 1 {
		t.Fatalf("unexpected created connection: %+v", created)
	}
	if _, ok := created.Configuration["client_secret"]; ok {
		t.Fatalf("redacted configuration leaked client_secret: %+v", created.Configuration)
	}
	rawView, _ := json.Marshal(created)
	if strings.Contains(string(rawView), "super-secret-value") {
		t.Fatalf("connection view leaked secret: %s", rawView)
	}

	invalidCases := []struct {
		name string
		req  ceremony.ProviderConnectionCreateRequest
		code string
	}{
		{"unknown strategy", ceremony.ProviderConnectionCreateRequest{Name: "bad-strategy", Strategy: "mystery", Configuration: json.RawMessage(`{}`)}, "federation.unsupported_protocol"},
		{"malformed json", ceremony.ProviderConnectionCreateRequest{Name: "bad-json", Strategy: "oidc", Configuration: json.RawMessage(`{"client_id":`)}, "federation.connection_invalid"},
		{"unknown config field", ceremony.ProviderConnectionCreateRequest{Name: "bad-shape", Strategy: "oidc", Configuration: json.RawMessage(`{"client_id":"x","client_secret":"y","issuer":"https://idp.example.test","unexpected":true}`)}, "federation.connection_invalid"},
		{"missing client creds", ceremony.ProviderConnectionCreateRequest{Name: "missing-creds", Strategy: "oidc", Configuration: json.RawMessage(`{"issuer":"https://idp.example.test"}`)}, "federation.connection_invalid"},
		{"malformed saml", ceremony.ProviderConnectionCreateRequest{Name: "bad-saml", Strategy: "saml", Configuration: json.RawMessage(`{"idp_entity_id":"idp"}`)}, "federation.connection_invalid"},
		{"non-empty database config", ceremony.ProviderConnectionCreateRequest{Name: "bad-db", Strategy: "database", Configuration: json.RawMessage(`{"x":1}`)}, "federation.connection_invalid"},
		{"forbidden metadata", ceremony.ProviderConnectionCreateRequest{Name: "bad-meta", Strategy: "database", Metadata: map[string]any{"tenant_id": fedTenant}}, "federation.connection_invalid"},
	}
	for _, tc := range invalidCases {
		_, err := svc.CreateProviderConnection(ctx, actor, tc.req)
		if federationErrorCode(err) != tc.code {
			t.Fatalf("%s: code = %q err=%v, want %s", tc.name, federationErrorCode(err), err, tc.code)
		}
	}

	if _, err := svc.CreateProviderConnection(ctx, actor, ceremony.ProviderConnectionCreateRequest{
		Name: "Example OIDC", Strategy: "database",
	}); federationErrorCode(err) != "federation.connection_conflict" {
		t.Fatalf("duplicate name err = %v", err)
	}

	// Update version + strict config replacement.
	newConfig := `{"metadata_url":"https://idp2.example.test/.well-known/openid-configuration","client_id":"idp-client-2","client_secret":"new-secret","scopes":["openid"],"redirect_origins":["https://app.example.test"]}`
	display := "Updated Display"
	updated, err := svc.UpdateProviderConnection(ctx, actor, created.ID, ceremony.ProviderConnectionUpdateRequest{
		DisplayName: &display, Configuration: json.RawMessage(newConfig), ExpectedVersion: &created.Version,
	})
	if err != nil {
		t.Fatalf("update provider connection: %v", err)
	}
	if updated.Version != 2 || updated.DisplayName != "Updated Display" {
		t.Fatalf("updated = %+v", updated)
	}
	if updated.Configuration["client_id"] != "idp-client-2" {
		t.Fatalf("updated config = %+v", updated.Configuration)
	}
	if _, ok := updated.Configuration["client_secret"]; ok {
		t.Fatalf("updated config leaked secret")
	}
	if _, err := svc.UpdateProviderConnection(ctx, actor, created.ID, ceremony.ProviderConnectionUpdateRequest{
		ExpectedVersion: &created.Version,
	}); federationErrorCode(err) != "federation.connection_conflict" {
		t.Fatalf("stale update err = %v", err)
	}

	disabled, err := svc.DisableProviderConnection(ctx, actor, created.ID)
	if err != nil || disabled.Status != "disabled" {
		t.Fatalf("disable: %+v err=%v", disabled, err)
	}
	enabled, err := svc.EnableProviderConnection(ctx, actor, created.ID)
	if err != nil || enabled.Status != "active" {
		t.Fatalf("enable: %+v err=%v", enabled, err)
	}

	// Tenant isolation: another tenant cannot see/update the connection.
	otherActor := actor
	otherActor.TenantID = fedTenant2
	if _, err := svc.GetProviderConnection(ctx, otherActor, created.ID); federationErrorCode(err) != "federation.connection_not_found" {
		t.Fatalf("cross-tenant get err = %v", err)
	}
	if _, err := svc.DisableProviderConnection(ctx, otherActor, created.ID); federationErrorCode(err) != "federation.connection_not_found" {
		t.Fatalf("cross-tenant disable err = %v", err)
	}
	list, err := svc.ListProviderConnections(ctx, actor, "oidc", "active")
	if err != nil || len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list = %+v err=%v", list, err)
	}

	// connection_clients lifecycle and ownership.
	cclient, err := svc.AddProviderConnectionClient(ctx, actor, created.ID, fedClient)
	if err != nil || cclient.ClientID != fedClient || !cclient.IsEnabled {
		t.Fatalf("add client: %+v err=%v", cclient, err)
	}
	if _, err := svc.AddProviderConnectionClient(ctx, actor, created.ID, fedClient); federationErrorCode(err) != "federation.connection_client_conflict" {
		t.Fatalf("duplicate client err = %v", err)
	}
	if _, err := svc.AddProviderConnectionClient(ctx, actor, created.ID, fedClient2); federationErrorCode(err) != "federation.connection_client_invalid" {
		t.Fatalf("foreign client err = %v", err)
	}
	off, err := svc.SetProviderConnectionClientEnabled(ctx, actor, created.ID, fedClient, false)
	if err != nil || off.IsEnabled {
		t.Fatalf("disable client err=%v row=%+v", err, off)
	}
	if clients, err := svc.ListProviderConnectionClients(ctx, actor, created.ID); err != nil || len(clients) != 1 {
		t.Fatalf("list clients = %+v err=%v", clients, err)
	}
	if err := svc.RemoveProviderConnectionClient(ctx, actor, created.ID, fedClient); err != nil {
		t.Fatalf("remove client: %v", err)
	}

	// connection_domains exact normalized uniqueness/conflict + verification.
	badDomains := []string{"*", "https://example.test", "example.test/path", "example.test:443", "bad domain", "singlelabel"}
	for _, raw := range badDomains {
		if _, err := svc.AddProviderConnectionDomain(ctx, actor, created.ID, raw); federationErrorCode(err) != "federation.domain_invalid" {
			t.Fatalf("domain %q err = %v", raw, err)
		}
	}
	domain, err := svc.AddProviderConnectionDomain(ctx, actor, created.ID, "  Example.Test. ")
	if err != nil {
		t.Fatalf("add domain: %v", err)
	}
	if domain.Domain != "example.test" || domain.VerificationStatus != "pending" || domain.VerificationToken == "" {
		t.Fatalf("domain = %+v", domain)
	}
	if _, err := svc.AddProviderConnectionDomain(ctx, actor, created.ID, "EXAMPLE.test"); federationErrorCode(err) != "federation.domain_conflict" {
		t.Fatalf("duplicate domain err = %v", err)
	}
	second, err := svc.CreateProviderConnection(ctx, actor, ceremony.ProviderConnectionCreateRequest{
		Name: "Second OIDC", Strategy: "oidc", Configuration: json.RawMessage(config),
	})
	if err != nil {
		t.Fatalf("create second connection: %v", err)
	}
	if _, err := svc.AddProviderConnectionDomain(ctx, actor, second.ID, "example.test"); federationErrorCode(err) != "federation.domain_conflict" {
		t.Fatalf("cross-connection duplicate domain err = %v", err)
	}
	if _, err := svc.VerifyProviderConnectionDomain(ctx, actor, created.ID, domain.ID, "wrong-token"); federationErrorCode(err) != "federation.domain_invalid" {
		t.Fatalf("wrong domain token err = %v", err)
	}
	verified, err := svc.VerifyProviderConnectionDomain(ctx, actor, created.ID, domain.ID, domain.VerificationToken)
	if err != nil || verified.VerificationStatus != "verified" || verified.VerifiedAt == nil {
		t.Fatalf("verify domain: %+v err=%v", verified, err)
	}
	revoked, err := svc.RevokeProviderConnectionDomain(ctx, actor, created.ID, domain.ID)
	if err != nil || revoked.VerificationStatus != "revoked" {
		t.Fatalf("revoke domain: %+v err=%v", revoked, err)
	}
	// Revoked domain can be re-added exactly normalized.
	readd, err := svc.AddProviderConnectionDomain(ctx, actor, created.ID, "EXAMPLE.TEST")
	if err != nil || readd.Domain != "example.test" {
		t.Fatalf("re-add revoked domain: %+v err=%v", readd, err)
	}
}

func TestIdentityConnectionLifecycleScopeAndDomains(t *testing.T) {
	f := seedFederationFixture(t)
	svc, err := ceremony.NewIdentityConnectionService(f.st, ceremony.Config{TokenSecret: f.secret})
	if err != nil {
		t.Fatal(err)
	}
	actor := f.identityActor()
	ctx := f.ctx

	created, err := svc.CreateIdentityConnection(ctx, actor, ceremony.IdentityConnectionCreateRequest{
		ConnectionKey: "Workforce-OIDC", Protocol: "oidc", Issuer: "https://idp.example.test/",
		ClientID: fedClient, SecretRef: "vault://idp/client-secret",
	})
	if err != nil {
		t.Fatalf("create identity connection: %v", err)
	}
	if created.Status != "draft" || created.ConfigVersion != 1 || created.ConnectionKey != "workforce-oidc" || created.Issuer != "https://idp.example.test" {
		t.Fatalf("created = %+v", created)
	}

	invalid := []struct {
		name string
		req  ceremony.IdentityConnectionCreateRequest
		code string
	}{
		{"bad protocol", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "proto", Protocol: "oauth2", Issuer: "https://idp.example.test", ClientID: fedClient}, "federation.unsupported_protocol"},
		{"malformed issuer", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "issuer", Protocol: "oidc", Issuer: "not-a-url", ClientID: fedClient}, "federation.connection_invalid"},
		{"insecure issuer", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "insecure", Protocol: "oidc", Issuer: "http://idp.example.test", ClientID: fedClient}, "federation.connection_invalid"},
		{"bad key", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "bad key!", Protocol: "oidc", Issuer: "https://idp2.example.test", ClientID: fedClient}, "federation.connection_invalid"},
		{"foreign client", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "foreign", Protocol: "oidc", Issuer: "https://idp3.example.test", ClientID: fedClient2}, "federation.connection_client_invalid"},
		{"duplicate key", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "workforce-oidc", Protocol: "oidc", Issuer: "https://idp4.example.test", ClientID: fedClient}, "federation.connection_conflict"},
		{"duplicate issuer", ceremony.IdentityConnectionCreateRequest{ConnectionKey: "other-key", Protocol: "oidc", Issuer: "https://idp.example.test", ClientID: fedClient}, "federation.connection_conflict"},
	}
	for _, tc := range invalid {
		if _, err := svc.CreateIdentityConnection(ctx, actor, tc.req); federationErrorCode(err) != tc.code {
			t.Fatalf("%s: err=%v code=%q want %s", tc.name, err, federationErrorCode(err), tc.code)
		}
	}

	wrongScope := actor
	wrongScope.ApplicationID = fedAppOther
	if _, err := svc.GetIdentityConnection(ctx, wrongScope, created.ID); federationErrorCode(err) != "federation.connection_scope_denied" && federationErrorCode(err) != "federation.connection_not_found" {
		t.Fatalf("wrong app scope get err = %v", err)
	}

	newKey := "workforce-oidc-v2"
	newIssuer := "https://idp-v2.example.test"
	updated, err := svc.UpdateIdentityConnection(ctx, actor, created.ID, ceremony.IdentityConnectionUpdateRequest{
		ConnectionKey: &newKey, Issuer: &newIssuer, ExpectedVersion: &created.ConfigVersion,
	})
	if err != nil {
		t.Fatalf("update identity connection: %v", err)
	}
	if updated.ConfigVersion != 2 || updated.ConnectionKey != "workforce-oidc-v2" || updated.Issuer != "https://idp-v2.example.test" {
		t.Fatalf("updated = %+v", updated)
	}
	if _, err := svc.UpdateIdentityConnection(ctx, actor, created.ID, ceremony.IdentityConnectionUpdateRequest{
		ExpectedVersion: &created.ConfigVersion,
	}); federationErrorCode(err) != "federation.connection_conflict" {
		t.Fatalf("stale identity update err = %v", err)
	}
	disabled, err := svc.DisableIdentityConnection(ctx, actor, created.ID)
	if err != nil || disabled.Status != "suspended" {
		t.Fatalf("disable identity connection: %+v err=%v", disabled, err)
	}
	enabled, err := svc.EnableIdentityConnection(ctx, actor, created.ID)
	if err != nil || enabled.Status != "active" {
		t.Fatalf("enable identity connection: %+v err=%v", enabled, err)
	}
	list, err := svc.ListIdentityConnections(ctx, actor, "oidc", "active")
	if err != nil || len(list) != 1 || list[0].ID != created.ID {
		t.Fatalf("list identity connections = %+v err=%v", list, err)
	}

	domain, err := svc.AddIdentityConnectionDomain(ctx, actor, created.ID, "Corp.Example.Test.")
	if err != nil || domain.Domain != "corp.example.test" {
		t.Fatalf("add identity domain: %+v err=%v", domain, err)
	}
	if _, err := svc.AddIdentityConnectionDomain(ctx, actor, created.ID, "corp.example.test"); federationErrorCode(err) != "federation.domain_conflict" {
		t.Fatalf("duplicate identity domain err = %v", err)
	}
	if _, err := svc.VerifyIdentityConnectionDomain(ctx, actor, created.ID, domain.ID, "bad"); federationErrorCode(err) != "federation.domain_invalid" {
		t.Fatalf("bad identity domain token err = %v", err)
	}
	verified, err := svc.VerifyIdentityConnectionDomain(ctx, actor, created.ID, domain.ID, domain.VerificationToken)
	if err != nil || verified.VerificationStatus != "verified" {
		t.Fatalf("verify identity domain: %+v err=%v", verified, err)
	}
	if err := svc.DeleteIdentityConnectionDomain(ctx, actor, created.ID, domain.ID); err != nil {
		t.Fatalf("delete identity domain: %v", err)
	}
}
