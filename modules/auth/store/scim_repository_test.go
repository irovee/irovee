package store_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	scimStoreRealm   = "0198f1a4-7c0e-7c11-8c11-8c118c118c11"
	scimStoreApp     = "0198f1a4-7c0e-7b11-8b11-8b118b118b11"
	scimStoreTenant  = "0198f1a4-7c0e-7a11-8a11-8a118a118a11"
	scimStoreClient  = "0198f1a4-7c0e-7e11-8e11-8e118e118e11"
	scimStoreConn    = "0198f1a4-7c0e-7f11-8f11-8f118f118f11"
	scimStoreSubject = "0198f1a4-7c0e-7d11-8d11-8d118d118d11"
)

func scimStorePool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
		"../db/migrations/0005_scim_provisioning.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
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
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	stmts := []string{
		`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ('` + scimStoreRealm + `'::uuid, 'us', 'https://auth.scimstore.test', 'SCIM Store Realm', 'auth.scimstore.test', 'SCIM', 'scim-store-realm', 'active', '` + scimStoreRealm + `'::uuid, '` + scimStoreRealm + `'::uuid, now(), now())`,
		`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ('` + scimStoreApp + `'::uuid, 'SCIM Store App', '` + scimStoreRealm + `'::uuid, 'scim-store-app', 'active', '` + scimStoreApp + `'::uuid, '` + scimStoreApp + `'::uuid, now(), now())`,
		`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ('` + scimStoreTenant + `'::uuid, 'SCIM Store Tenant', 'scim-store-tenant', true, '` + scimStoreApp + `'::uuid, now(), now())`,
		`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ('` + scimStoreClient + `'::uuid, '` + scimStoreApp + `'::uuid, 'SCIM Store Client', '', 'https://app.scim.test/callback', 'authorization_code', 'openid', false, false, true, true, 'active', 300, now(), now())`,
		`INSERT INTO auth.identity_connections
			(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ('` + scimStoreConn + `'::uuid, '` + scimStoreApp + `'::uuid, '` + scimStoreClient + `'::uuid, 1, 'scim-store-conn', 'https://idp.scimstore.test', 'scim', '` + scimStoreRealm + `'::uuid, NULL, 'active', '` + scimStoreTenant + `'::uuid, '` + scimStoreSubject + `'::uuid, '` + scimStoreSubject + `'::uuid, now(), now())`,
	}
	for _, stmt := range stmts {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			t.Fatalf("seed store fixture: %v", err)
		}
	}
	_ = now
	return ctx, pool, store.New(pool)
}

func TestSCIMRepositoryConnectionConfigCredentialAndAudit(t *testing.T) {
	ctx, pool, st := scimStorePool(t)
	repo := store.NewSCIMRepository(st)

	conn, err := repo.GetSCIMConnection(ctx, nil, scimStoreConn)
	if err != nil || conn.ID != scimStoreConn || conn.TenantID != scimStoreTenant || conn.Protocol != "scim" {
		t.Fatalf("get connection by id: %+v err=%v", conn, err)
	}
	if byKey, err := repo.GetSCIMConnection(ctx, nil, "scim-store-conn"); err != nil || byKey.ID != scimStoreConn {
		t.Fatalf("get connection by key: %+v err=%v", byKey, err)
	}
	if _, err := repo.GetSCIMConnection(ctx, nil, "0198f1a4-7c0e-7f99-8f99-8f998f998f99"); !errors.Is(err, store.ErrSCIMConnectionNotFound) {
		t.Fatalf("missing connection err=%v", err)
	}

	now := time.Now().UTC()
	cfgID := "0198f1a4-7c0e-7c12-8c12-8c128c128c12"
	created, err := repo.CreateSCIMConnectionConfig(ctx, nil, store.SCIMConnectionConfigCreateInput{
		ID: cfgID, TenantID: scimStoreTenant, ApplicationID: scimStoreApp,
		RealmID: scimStoreRealm, ConnectionID: scimStoreConn, Enabled: true,
		CredentialHash: "hash-v1", GroupRoleMappings: map[string][]string{"engineering": {"member"}},
		AllowPrivilegedGroups: false, DeprovisionRevokeSessions: true,
		CreatedBy: scimStoreSubject, UpdatedBy: scimStoreSubject, Now: now,
	})
	if err != nil || created.ID != cfgID || !created.Enabled || created.CredentialHash != "hash-v1" || created.ConfigVersion != 1 {
		t.Fatalf("create config: %+v err=%v", created, err)
	}
	if _, err := repo.CreateSCIMConnectionConfig(ctx, nil, store.SCIMConnectionConfigCreateInput{
		ID: "0198f1a4-7c0e-7c13-8c13-8c138c138c13", TenantID: scimStoreTenant,
		ApplicationID: scimStoreApp, RealmID: scimStoreRealm, ConnectionID: scimStoreConn,
		CredentialHash: "hash-v1", UpdatedBy: scimStoreSubject, Now: now,
	}); !errors.Is(err, store.ErrSCIMConnectionConfigConflict) {
		t.Fatalf("duplicate config err=%v", err)
	}
	updated, err := repo.UpdateSCIMConnectionConfig(ctx, nil, store.SCIMConnectionConfigUpdateInput{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, Enabled: true,
		GroupRoleMappings:         map[string][]string{"engineering": {"member", "builder"}},
		DeprovisionRevokeSessions: true, UpdatedBy: scimStoreSubject,
		ExpectedVersion: 1, Now: now.Add(time.Second),
	})
	if err != nil || updated.ConfigVersion != 2 || len(updated.GroupRoleMappings["engineering"]) != 2 {
		t.Fatalf("update config: %+v err=%v", updated, err)
	}
	if _, err := repo.UpdateSCIMConnectionConfig(ctx, nil, store.SCIMConnectionConfigUpdateInput{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, Enabled: true,
		GroupRoleMappings: map[string][]string{}, UpdatedBy: scimStoreSubject,
		ExpectedVersion: 1, Now: now,
	}); !errors.Is(err, store.ErrSCIMConnectionConfigConflict) {
		t.Fatalf("stale config update err=%v", err)
	}
	rotated, err := repo.RotateSCIMCredential(ctx, nil, scimStoreConn, scimStoreTenant, "hash-v2", scimStoreSubject, nil, now.Add(2*time.Second))
	if err != nil || rotated.CredentialHash != "hash-v2" || rotated.CredentialStatus != "active" || rotated.CredentialRotatedAt == nil {
		t.Fatalf("rotate credential: %+v err=%v", rotated, err)
	}
	revoked, err := repo.RevokeSCIMCredential(ctx, nil, scimStoreConn, scimStoreTenant, scimStoreSubject, now.Add(3*time.Second))
	if err != nil || revoked.CredentialStatus != "revoked" || revoked.CredentialRevokedAt == nil {
		t.Fatalf("revoke credential: %+v err=%v", revoked, err)
	}

	// Audit event writes both security_events and idempotent base.outbox.
	eventID := "0198f1a4-7c0e-7c14-8c14-8c148c148c14"
	if err := repo.RecordSCIMAuditEvent(ctx, nil, store.SCIMAuditEvent{
		ID: eventID, TenantID: scimStoreTenant, EventType: "scim.user.created",
		UserID: "0198f1a4-7c0e-7c15-8c15-8c158c158c15", ClientID: scimStoreClient,
		ConnectionID: scimStoreConn, ResourceType: "user", ResourceID: "0198f1a4-7c0e-7c15-8c15-8c158c158c15",
		Action: "create", Outcome: "success", ActorID: scimStoreClient,
		ReasonCodes: []string{"scim.user.created"}, Metadata: map[string]any{"active": true},
		OccurredAt: now,
	}); err != nil {
		t.Fatalf("record audit: %v", err)
	}
	var auditCount, outboxCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE id = $1::uuid AND event_type = 'scim.user.created'`, eventID).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("security event count=%d err=%v", auditCount, err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM base.outbox WHERE id = $1::uuid AND type = 'auth.scim.user.created' AND schema = 'auth'`, eventID).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatalf("outbox count=%d err=%v", outboxCount, err)
	}
}

func TestSCIMRepositoryResourceListingFiltersAndSoftDelete(t *testing.T) {
	ctx, pool, st := scimStorePool(t)
	repo := store.NewSCIMRepository(st)
	now := time.Now().UTC()
	ids := []string{
		"0198f1a4-7c0e-7c21-8c21-8c218c218c21",
		"0198f1a4-7c0e-7c22-8c22-8c228c228c22",
		"0198f1a4-7c0e-7c23-8c23-8c238c238c23",
	}
	names := []string{"alice@example.test", "bob@example.test", "carol@example.test"}
	exts := []string{"ext-1", "ext-2", "ext-3"}
	for i := range ids {
		if _, err := pool.Exec(ctx, `INSERT INTO auth.scim_resources
			(id, tenant_id, connection_id, application_id, realm_id, resource_type,
			 external_id, user_name, display_name, emails, active, status, version,
			 last_modified, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'user',
			 $6, $7, $8, $9::jsonb, true, 'active', 1, $10, $10, $10)`,
			ids[i], scimStoreTenant, scimStoreConn, scimStoreApp, scimStoreRealm,
			exts[i], names[i], names[i], `[]`, now.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("seed scim resource: %v", err)
		}
	}
	rows, total, err := repo.ListSCIMResources(ctx, nil, store.SCIMResourceListParams{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, ResourceType: "user",
		Filter: &store.SCIMResourceFilter{Attribute: "userName", Value: "ALICE@example.test"},
		Offset: 0, Limit: 10,
	})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != ids[0] {
		t.Fatalf("filter userName: %+v total=%d err=%v", rows, total, err)
	}
	rows, total, err = repo.ListSCIMResources(ctx, nil, store.SCIMResourceListParams{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, ResourceType: "user",
		Filter: &store.SCIMResourceFilter{And: []store.SCIMResourceFilter{
			{Attribute: "displayName", Value: "Bob@Example.Test"},
			{Attribute: "externalId", Value: "ext-2"},
			{Attribute: "active", Value: "true"},
		}},
		Offset: 0, Limit: 10,
	})
	if err != nil || total != 1 || len(rows) != 1 || rows[0].ID != ids[1] {
		t.Fatalf("conjunction filter: %+v total=%d err=%v", rows, total, err)
	}
	rows, total, err = repo.ListSCIMResources(ctx, nil, store.SCIMResourceListParams{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, ResourceType: "user",
		Offset: 1, Limit: 1,
	})
	if err != nil || total != 3 || len(rows) != 1 || rows[0].ID != ids[1] {
		t.Fatalf("pagination: %+v total=%d err=%v", rows, total, err)
	}
	if _, _, err := repo.ListSCIMResources(ctx, nil, store.SCIMResourceListParams{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, ResourceType: "user",
		Filter: &store.SCIMResourceFilter{Attribute: "tenant_id; DROP TABLE auth.accounts", Value: "x"},
	}); err == nil {
		t.Fatal("unknown filter attribute must be rejected")
	}
	if _, _, err := repo.ListSCIMResources(ctx, nil, store.SCIMResourceListParams{
		ConnectionID: scimStoreConn, TenantID: scimStoreTenant, ResourceType: "user",
		Filter: &store.SCIMResourceFilter{Attribute: "active", Value: "true; DROP TABLE auth.accounts"},
	}); err == nil {
		t.Fatal("invalid boolean filter value must be rejected")
	}

	// Optimistic version conflict + soft-delete.
	if _, err := repo.GetSCIMResource(ctx, nil, scimStoreConn, scimStoreTenant, "user", ids[0], false); err != nil {
		t.Fatalf("get resource: %v", err)
	}
	if _, err := repo.MarkSCIMResourceDeleted(ctx, nil, scimStoreConn, scimStoreTenant, "user", ids[0], 99, now); !errors.Is(err, store.ErrSCIMVersionConflict) {
		t.Fatalf("stale delete err=%v", err)
	}
	deleted, err := repo.MarkSCIMResourceDeleted(ctx, nil, scimStoreConn, scimStoreTenant, "user", ids[0], 1, now)
	if err != nil || deleted.DeletedAt == nil || deleted.Status != "deleted" || deleted.Version != 2 {
		t.Fatalf("soft delete: %+v err=%v", deleted, err)
	}
	if _, err := repo.GetSCIMResource(ctx, nil, scimStoreConn, scimStoreTenant, "user", ids[0], false); !errors.Is(err, store.ErrSCIMResourceNotFound) {
		t.Fatalf("get deleted resource err=%v", err)
	}
}
