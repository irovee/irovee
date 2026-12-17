package ceremony_test

// Wave-3c hosted-login multi-context proofs on isolated scratch
// Postgres: each context type resolves from exact host/domain +
// application/identity + tenant binding, unknown/ambiguous hosts fail
// closed, tenant binding mismatches fail closed, delegated sessions
// require and link a support grant, emergency context is disabled by
// default and audited when allowlisted, and assurance/auth_methods
// round-trip through the bound session.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	hlPartner       = "0198f1a4-7c0e-7d00-8000-000000000001"
	hlGrant         = "0198f1a4-7c0e-7f00-8000-000000000002"
	hlClient        = "0198f1a4-7c0e-7f10-8000-000000000003"
	hlTenant2       = "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e"
	hlApp2          = "0198f1a4-7c0e-7b3b-8b3b-8b3b8b3b8b3b"
	hlClient2       = "0198f1a4-7c0e-7f30-8000-000000000005"
	hlAppHost       = "app.example.test"
	hlTenantHost    = "tenant.example.test"
	hlPartnerBase   = "partner-base.test"
	hlPartnerHost   = "app.partner-base.test"
	hlAmbiguousHost = "ambiguous.example.test"
	hlUnknownHost   = "unknown.example.test"
)

func hlSeedBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	seedAccount(t, ctx, pool, legacyVector)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.example.test', 'Test Realm', 'example.test', 'Test Realm', 'test-realm', 'active', $1::uuid, $1::uuid)`,
		cRealm); err != nil {
		t.Fatalf("seed realm: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'Test App', 'test-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		cApp, cRealm, cAcct); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients (id, application_id, name, secret_hash)
		VALUES ($1::uuid, $2::uuid, 'Test Client', 'x')`, hlClient, cApp); err != nil {
		t.Fatalf("seed client: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants (id, name, slug, app_id, active)
		VALUES ($1::uuid, 'Test Tenant', 'test-tenant', $2::uuid, true)`, cOrg, cApp); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
}

func hlSeedAppIdentityDomain(t *testing.T, ctx context.Context, pool *pgxpool.Pool, appID, clientID, envKey, surfaceKey, hostname string) {
	t.Helper()
	siteID := "site-" + appID + "-" + envKey + "-" + surfaceKey
	handle := "handle-" + appID + "-" + envKey + "-" + surfaceKey
	if _, err := pool.Exec(ctx, `WITH ai AS (
		INSERT INTO auth.app_identities
			(id, application_id, site_id, handle, display_name, audience,
			 resource_server_id, api_client_id, customer_web_client_id,
			 admin_web_client_id, mobile_client_id, identity_policy,
			 configuration_digest, status)
		VALUES (gen_random_uuid(), $1::uuid, $2, $3, 'Test Identity', 'urn:test',
		 gen_random_uuid(), $4::uuid, $4::uuid, $4::uuid, $4::uuid,
		 '{}'::jsonb, 'digest', 'ready')
		RETURNING id, application_id
	)
	INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
	SELECT gen_random_uuid(), application_id, id, $5::text, $6::text, $7::text, 'https://' || $7::text, 'active' FROM ai`,
		appID, siteID, handle, clientID, envKey, surfaceKey, hostname); err != nil {
		t.Fatalf("seed app identity domain %s: %v", hostname, err)
	}
}

func hlSeedTenantDomain(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, hostname string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_domains
		(id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'subdomain', $2, true, 'test-site', 'active', $1::uuid)`,
		tenantID, hostname); err != nil {
		t.Fatalf("seed tenant domain: %v", err)
	}
}

func hlSeedApplicationMembership(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.application_memberships
		(id, application_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		cApp, cAcct); err != nil {
		t.Fatalf("seed application membership: %v", err)
	}
}

func hlSeedTenantMembership(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		cOrg, cAcct); err != nil {
		t.Fatalf("seed tenant membership: %v", err)
	}
}

func hlSeedClientTenantBinding(t *testing.T, ctx context.Context, pool *pgxpool.Pool, appID, clientID, tenantID string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_tenant_bindings
		(id, application_id, client_id, tenant_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3::uuid, 'active', $4::uuid, $4::uuid)`,
		appID, clientID, tenantID, cAcct); err != nil {
		t.Fatalf("seed client tenant binding: %v", err)
	}
}

func hlSeedPartner(t *testing.T, ctx context.Context, pool *pgxpool.Pool, linkApp bool, linkTenant bool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.partners (id, name, slug, status)
		VALUES ($1::uuid, 'Partner One', 'partner-one', 'active')`, hlPartner); err != nil {
		t.Fatalf("seed partner: %v", err)
	}
	if linkApp {
		if _, err := pool.Exec(ctx, `UPDATE auth.applications SET partner_id = $1::uuid WHERE id = $2::uuid`, hlPartner, cApp); err != nil {
			t.Fatalf("link partner app: %v", err)
		}
	}
	if linkTenant {
		if _, err := pool.Exec(ctx, `UPDATE auth.tenants SET partner_id = $1::uuid WHERE id = $2::uuid`, hlPartner, cOrg); err != nil {
			t.Fatalf("link partner tenant: %v", err)
		}
	}
}

func hlSeedPartnerMembership(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.partner_memberships
		(id, partner_id, principal_type, principal_id, status)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2::uuid, 'active')`, hlPartner, cAcct); err != nil {
		t.Fatalf("seed partner membership: %v", err)
	}
}

func hlSeedPlatformMembership(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.platform_memberships
		(id, principal_type, principal_id, status)
		VALUES (gen_random_uuid(), 'user', $1::uuid, 'active')`, cAcct); err != nil {
		t.Fatalf("seed platform membership: %v", err)
	}
}

func hlSeedGrant(t *testing.T, ctx context.Context, pool *pgxpool.Pool, grantID string, expiresAt time.Time, status string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.support_delegation_grants
		(id, tenant_id, partner_id, approved_by, permissions_json, status, expires_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'customer-admin', '["tickets.read"]'::jsonb, $4, $5)`,
		grantID, cOrg, hlPartner, status, expiresAt); err != nil {
		t.Fatalf("seed support grant: %v", err)
	}
}

func TestHostedLoginContextResolutionAllTypes(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	t.Run("app", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAppHost)
		hlSeedApplicationMembership(t, ctx, pool)

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlAppHost, AccountID: cAcct, RequestedContext: "app",
		}, ceremony.HostedLoginOptions{}, now)
		if err != nil {
			t.Fatalf("resolve app: %v", err)
		}
		if resolved.ContextType != "app" || resolved.ApplicationID != cApp || resolved.RealmID != cRealm {
			t.Fatalf("app resolution mismatch: %+v", resolved)
		}
		if resolved.ClientID != hlClient || resolved.ApplicationMembershipID == "" {
			t.Fatalf("app binding missing client/membership: %+v", resolved)
		}
		if resolved.TenantID != "" || resolved.MembershipID != "" {
			t.Fatalf("app context must not carry tenant authority: %+v", resolved)
		}
		if resolved.DomainSource != "app_identity_domain" {
			t.Fatalf("app domain source = %q", resolved.DomainSource)
		}
	})

	t.Run("tenant", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedTenantDomain(t, ctx, pool, cOrg, hlTenantHost)
		hlSeedClientTenantBinding(t, ctx, pool, cApp, hlClient, cOrg)
		hlSeedTenantMembership(t, ctx, pool)

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlTenantHost, AccountID: cAcct, RequestedContext: "tenant",
		}, ceremony.HostedLoginOptions{}, now)
		if err != nil {
			t.Fatalf("resolve tenant: %v", err)
		}
		if resolved.ContextType != "tenant" || resolved.ApplicationID != cApp || resolved.RealmID != cRealm {
			t.Fatalf("tenant resolution mismatch: %+v", resolved)
		}
		if resolved.TenantID != cOrg || resolved.TenantSlug != "test-tenant" || resolved.MembershipID == "" {
			t.Fatalf("tenant binding incomplete: %+v", resolved)
		}
		if resolved.ApplicationMembershipID != "" {
			t.Fatalf("tenant context must not carry app membership: %+v", resolved)
		}
		if resolved.ClientID != hlClient || resolved.DomainSource != "tenant_domain" {
			t.Fatalf("tenant client/source mismatch: %+v", resolved)
		}
	})

	t.Run("partner", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedPartner(t, ctx, pool, true, false)
		hlSeedPartnerMembership(t, ctx, pool)
		hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "prod", "customer_web", hlPartnerBase)

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlPartnerHost, AccountID: cAcct, RequestedContext: "partner",
		}, ceremony.HostedLoginOptions{}, now)
		if err != nil {
			t.Fatalf("resolve partner: %v", err)
		}
		if resolved.ContextType != "partner" || resolved.PartnerID != hlPartner || resolved.PartnerSlug != "partner-one" {
			t.Fatalf("partner resolution mismatch: %+v", resolved)
		}
		if resolved.ClientID != hlClient || resolved.DomainSource != "partner_entry" {
			t.Fatalf("partner client/source mismatch: %+v", resolved)
		}
		if resolved.TenantID != "" || resolved.MembershipID != "" || resolved.ApplicationMembershipID != "" {
			t.Fatalf("partner context must not carry tenant/app membership: %+v", resolved)
		}
	})

	t.Run("platform", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAppHost)
		hlSeedPlatformMembership(t, ctx, pool)

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlAppHost, AccountID: cAcct, RequestedContext: "platform",
		}, ceremony.HostedLoginOptions{}, now)
		if err != nil {
			t.Fatalf("resolve platform: %v", err)
		}
		if resolved.ContextType != "platform" || resolved.ApplicationID != cApp {
			t.Fatalf("platform resolution mismatch: %+v", resolved)
		}
		if resolved.TenantID != "" || resolved.MembershipID != "" || resolved.ApplicationMembershipID != "" || resolved.PartnerID != "" {
			t.Fatalf("platform context must not carry tenant/partner membership: %+v", resolved)
		}
	})

	t.Run("delegated", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedPartner(t, ctx, pool, false, true)
		hlSeedTenantDomain(t, ctx, pool, cOrg, hlTenantHost)
		hlSeedClientTenantBinding(t, ctx, pool, cApp, hlClient, cOrg)
		hlSeedPartnerMembership(t, ctx, pool)
		hlSeedGrant(t, ctx, pool, hlGrant, now.Add(time.Hour), "active")

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlTenantHost, AccountID: cAcct, RequestedContext: "delegated", DelegationGrantID: hlGrant,
		}, ceremony.HostedLoginOptions{}, now)
		if err != nil {
			t.Fatalf("resolve delegated: %v", err)
		}
		if resolved.ContextType != "delegated_tenant" || resolved.TenantID != cOrg || resolved.PartnerID != hlPartner {
			t.Fatalf("delegated resolution mismatch: %+v", resolved)
		}
		if resolved.DelegationGrantID != hlGrant || resolved.MembershipID != "" || resolved.ApplicationMembershipID != "" {
			t.Fatalf("delegated binding mismatch: %+v", resolved)
		}
	})

	t.Run("emergency", func(t *testing.T) {
		ctx, pool, st := wave2Setup(t)
		hlSeedBase(t, ctx, pool)
		hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAppHost)

		opts := ceremony.HostedLoginOptions{Emergency: ceremony.HostedLoginEmergencyPolicy{
			Enabled: true, AllowedHosts: []string{hlAppHost}, AllowedAccounts: []string{cAcct},
		}}
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
			Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
		}, opts, now)
		if err != nil {
			t.Fatalf("resolve emergency: %v", err)
		}
		if resolved.ContextType != "emergency" || resolved.ApplicationID != cApp || resolved.ClientID != hlClient {
			t.Fatalf("emergency resolution mismatch: %+v", resolved)
		}
		if resolved.MembershipID != "" || resolved.ApplicationMembershipID != "" {
			t.Fatalf("emergency context must not carry tenant/app membership: %+v", resolved)
		}
	})
}

func TestHostedLoginRejectsUnknownAndAmbiguousHost(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAmbiguousHost)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
		Host: hlUnknownHost, AccountID: cAcct, RequestedContext: "app",
	}, ceremony.HostedLoginOptions{}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginHostUnknown) {
		t.Fatalf("unknown host must fail unknown, got %v", err)
	}

	// A second application claiming the same host through a legacy
	// callback redirect URI makes the host ambiguous across sources.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'Second App', 'test-app-2', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		hlApp2, cRealm, cAcct); err != nil {
		t.Fatalf("seed second app: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris)
		VALUES ($1::uuid, $2::uuid, 'Second Client', 'x', $3)`,
		hlClient2, hlApp2, "https://"+hlAmbiguousHost+"/oauth/callback"); err != nil {
		t.Fatalf("seed second client: %v", err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx2, ceremony.HostedLoginParams{
		Host: hlAmbiguousHost, AccountID: cAcct, RequestedContext: "app",
	}, ceremony.HostedLoginOptions{}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginHostAmbiguous) {
		t.Fatalf("ambiguous host must fail ambiguous, got %v", err)
	}

	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx3, ceremony.HostedLoginParams{
		Host: hlAmbiguousHost, AccountID: cAcct, RequestedContext: "bogus",
	}, ceremony.HostedLoginOptions{}, now)
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginContextInvalid) {
		t.Fatalf("invalid context_type must fail invalid, got %v", err)
	}
}

func TestHostedLoginTenantBindingMismatchRejected(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedTenantDomain(t, ctx, pool, cOrg, hlTenantHost)
	hlSeedTenantMembership(t, ctx, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants (id, name, slug, app_id, active)
		VALUES ($1::uuid, 'Other Tenant', 'other-tenant', $2::uuid, true)`, hlTenant2, cApp); err != nil {
		t.Fatalf("seed other tenant: %v", err)
	}
	// Client is bound only to a different tenant than the tenant
	// resolved from the exact host.
	hlSeedClientTenantBinding(t, ctx, pool, cApp, hlClient, hlTenant2)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
		Host: hlTenantHost, AccountID: cAcct, RequestedContext: "tenant",
	}, ceremony.HostedLoginOptions{}, now)
	if !errors.Is(err, ceremony.ErrHostedLoginTenantBindingMismatch) {
		t.Fatalf("tenant binding mismatch must fail mismatch, got %v", err)
	}
}

func TestHostedLoginDelegatedWithoutGrantRejected(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedPartner(t, ctx, pool, false, true)
	hlSeedTenantDomain(t, ctx, pool, cOrg, hlTenantHost)
	hlSeedClientTenantBinding(t, ctx, pool, cApp, hlClient, cOrg)
	hlSeedPartnerMembership(t, ctx, pool)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
		Host: hlTenantHost, AccountID: cAcct, RequestedContext: "delegated",
	}, ceremony.HostedLoginOptions{}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginGrantRequired) {
		t.Fatalf("missing grant must fail grant required, got %v", err)
	}

	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx2, ceremony.HostedLoginParams{
		Host: hlTenantHost, AccountID: cAcct, RequestedContext: "delegated",
		DelegationGrantID: hlGrant,
	}, ceremony.HostedLoginOptions{}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginGrantInvalid) {
		t.Fatalf("nonexistent grant must fail invalid, got %v", err)
	}

	// Expired grant also fails closed.
	hlSeedGrant(t, ctx, pool, hlGrant, now.Add(-time.Minute), "active")
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx3, ceremony.HostedLoginParams{
		Host: hlTenantHost, AccountID: cAcct, RequestedContext: "delegated",
		DelegationGrantID: hlGrant,
	}, ceremony.HostedLoginOptions{}, now)
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginGrantInvalid) {
		t.Fatalf("expired grant must fail invalid, got %v", err)
	}
}

func TestHostedLoginEmergencyDisabledByDefaultAndAudited(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAppHost)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx, ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
	}, ceremony.HostedLoginOptions{}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginEmergencyDisabled) {
		t.Fatalf("emergency must be disabled by default, got %v", err)
	}

	partial := ceremony.HostedLoginOptions{Emergency: ceremony.HostedLoginEmergencyPolicy{
		Enabled: true, AllowedHosts: []string{hlAppHost},
	}}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveHostedLoginContext(ctx, st, tx2, ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
	}, partial, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrHostedLoginEmergencyDenied) {
		t.Fatalf("emergency without account allowlist must deny, got %v", err)
	}

	opts := ceremony.HostedLoginOptions{Emergency: ceremony.HostedLoginEmergencyPolicy{
		Enabled: true, AllowedHosts: []string{hlAppHost}, AllowedAccounts: []string{cAcct},
	}}
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	resolved, err := ceremony.ResolveHostedLoginContext(ctx, st, tx3, ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
	}, opts, now)
	if err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("allowlisted emergency resolve: %v", err)
	}
	// Issuance re-checks the gate and fails closed when disabled.
	if _, err := ceremony.IssueHostedLoginSession(ctx, st, tx3, wave2Cfg(), resolved, ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
	}, ceremony.HostedLoginOptions{}, now); !errors.Is(err, ceremony.ErrHostedLoginEmergencyDisabled) {
		tx3.Rollback(ctx)
		t.Fatalf("disabled emergency issue must fail closed, got %v", err)
	}
	tx3.Rollback(ctx)

	issued, err := ceremony.CreateHostedLoginSession(ctx, st, wave2Cfg(), ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "emergency",
		AssuranceLevel: "aal2", AuthMethods: []string{"pwd", "totp"},
	}, opts, now)
	if err != nil {
		t.Fatalf("emergency session issue: %v", err)
	}
	if !issued.EmergencyAuditRecorded || issued.DelegatedSessionLinked {
		t.Fatalf("emergency audit marker wrong: %+v", issued)
	}
	if issued.Pair.ExpiresAt.Sub(now) > 2*time.Minute+time.Second {
		t.Fatalf("emergency session TTL must be capped, got %v", issued.Pair.ExpiresAt.Sub(now))
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events
		WHERE event_type = 'hosted_login.emergency_session_issued'
		AND session_id = $1::uuid AND decision = 'allow'`, issued.Pair.SessionID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("emergency session must record one audit event, got %d", auditCount)
	}
	var eventTenant string
	if err := pool.QueryRow(ctx, `SELECT tenant_id::text FROM auth.security_events
		WHERE session_id = $1::uuid AND event_type = 'hosted_login.emergency_session_issued'`,
		issued.Pair.SessionID).Scan(&eventTenant); err != nil {
		t.Fatal(err)
	}
	if eventTenant != cApp {
		t.Fatalf("emergency audit scope = %s, want application %s", eventTenant, cApp)
	}
}

func TestHostedLoginAssuranceAndAuthMethodsRoundTrip(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedAppIdentityDomain(t, ctx, pool, cApp, hlClient, "dev", "customer_web", hlAppHost)
	hlSeedApplicationMembership(t, ctx, pool)

	issued, err := ceremony.CreateHostedLoginSession(ctx, st, wave2Cfg(), ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "app",
		AssuranceLevel: "AAL2", AuthMethods: []string{"pwd", "WebAuthn", "pwd"},
		IPAddress: "203.0.113.7", UserAgent: "test-agent",
	}, ceremony.HostedLoginOptions{}, now)
	if err != nil {
		t.Fatalf("create app session: %v", err)
	}
	if issued.AssuranceLevel != "aal2" || strings.Join(issued.AuthMethods, ",") != "pwd,webauthn" {
		t.Fatalf("issued assurance/methods mismatch: %+v", issued)
	}
	if issued.Pair.SessionToken == "" || issued.Pair.RefreshToken == "" || issued.Pair.SessionID == "" {
		t.Fatalf("session pair incomplete: %+v", issued.Pair)
	}

	var (
		assurance, contextType, authMethodsRaw string
		tenantID, membershipID, appMembership  string
		accountID, applicationID               string
	)
	if err := pool.QueryRow(ctx, `SELECT assurance_level, auth_methods::text, context_type,
		COALESCE(tenant_id::text,''), COALESCE(membership_id::text,''),
		COALESCE(application_membership_id::text,''), account_id::text, application_id::text
		FROM auth.sessions WHERE id = $1::uuid`, issued.Pair.SessionID).Scan(
		&assurance, &authMethodsRaw, &contextType,
		&tenantID, &membershipID, &appMembership,
		&accountID, &applicationID,
	); err != nil {
		t.Fatalf("load issued session: %v", err)
	}
	if assurance != "aal2" || contextType != "app" || accountID != cAcct || applicationID != cApp {
		t.Fatalf("session binding mismatch: assurance=%s context=%s account=%s app=%s", assurance, contextType, accountID, applicationID)
	}
	if tenantID != "" || membershipID != "" || appMembership == "" {
		t.Fatalf("app session must bind app membership and no tenant: tenant=%q membership=%q appMembership=%q", tenantID, membershipID, appMembership)
	}
	var methods struct {
		Methods []string `json:"methods"`
	}
	if err := json.Unmarshal([]byte(authMethodsRaw), &methods); err != nil {
		t.Fatalf("decode auth_methods %q: %v", authMethodsRaw, err)
	}
	if strings.Join(methods.Methods, ",") != "pwd,webauthn" {
		t.Fatalf("auth_methods round-trip mismatch: %+v", methods.Methods)
	}

	// ValidateSessionToken returns the same assurance/auth_methods.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ceremony.ValidateSessionToken(ctx, st, tx, wave2Cfg(), issued.Pair.SessionToken, now.Add(time.Second))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("validate issued session: %v", err)
	}
	tx.Rollback(ctx)
	if sess.AssuranceLevel != "aal2" {
		t.Fatalf("validated assurance = %q, want aal2", sess.AssuranceLevel)
	}
	rawMethods, ok := sess.AuthMethods["methods"]
	if !ok {
		t.Fatalf("validated auth_methods missing methods: %#v", sess.AuthMethods)
	}
	encoded, _ := json.Marshal(rawMethods)
	var validatedMethods []string
	if err := json.Unmarshal(encoded, &validatedMethods); err != nil {
		t.Fatalf("validated auth_methods decode: %v", err)
	}
	if strings.Join(validatedMethods, ",") != "pwd,webauthn" {
		t.Fatalf("validated auth_methods = %v", validatedMethods)
	}

	var refreshAssurance, refreshContext, refreshAccount, refreshApp string
	if err := pool.QueryRow(ctx, `SELECT assurance_level, context_type, account_id::text, application_id::text
		FROM auth.refresh_tokens WHERE id = $1::uuid`, issued.Pair.RefreshID).Scan(
		&refreshAssurance, &refreshContext, &refreshAccount, &refreshApp,
	); err != nil {
		t.Fatalf("load issued refresh token: %v", err)
	}
	if refreshAssurance != "aal2" || refreshContext != "app" || refreshAccount != cAcct || refreshApp != cApp {
		t.Fatalf("refresh binding mismatch: %s %s %s %s", refreshAssurance, refreshContext, refreshAccount, refreshApp)
	}

	// Defaults: empty assurance/auth_methods resolve to aal1/pwd.
	defaulted, err := ceremony.CreateHostedLoginSession(ctx, st, wave2Cfg(), ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "app",
	}, ceremony.HostedLoginOptions{}, now)
	if err != nil {
		t.Fatalf("create default app session: %v", err)
	}
	if defaulted.AssuranceLevel != "aal1" || strings.Join(defaulted.AuthMethods, ",") != "pwd" {
		t.Fatalf("default assurance/methods mismatch: %+v", defaulted)
	}

	// Invalid assurance fails closed.
	if _, err := ceremony.CreateHostedLoginSession(ctx, st, wave2Cfg(), ceremony.HostedLoginParams{
		Host: hlAppHost, AccountID: cAcct, RequestedContext: "app", AssuranceLevel: "aal9",
	}, ceremony.HostedLoginOptions{}, now); !errors.Is(err, ceremony.ErrHostedLoginInvalidAssurance) {
		t.Fatalf("invalid assurance must fail, got %v", err)
	}
}

func TestHostedLoginDelegatedSessionLinked(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	ctx, pool, st := wave2Setup(t)
	hlSeedBase(t, ctx, pool)
	hlSeedPartner(t, ctx, pool, false, true)
	hlSeedTenantDomain(t, ctx, pool, cOrg, hlTenantHost)
	hlSeedClientTenantBinding(t, ctx, pool, cApp, hlClient, cOrg)
	hlSeedPartnerMembership(t, ctx, pool)
	hlSeedGrant(t, ctx, pool, hlGrant, now.Add(time.Hour), "active")

	issued, err := ceremony.CreateHostedLoginSession(ctx, st, wave2Cfg(), ceremony.HostedLoginParams{
		Host: hlTenantHost, AccountID: cAcct, RequestedContext: "delegated",
		DelegationGrantID: hlGrant, AssuranceLevel: "aal2", AuthMethods: []string{"pwd", "support_grant"},
	}, ceremony.HostedLoginOptions{}, now)
	if err != nil {
		t.Fatalf("create delegated session: %v", err)
	}
	if !issued.DelegatedSessionLinked || issued.Context.ContextType != "delegated_tenant" {
		t.Fatalf("delegated session binding mismatch: %+v", issued)
	}
	var sessionTenant, contextType, appMembership string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(tenant_id::text,''), context_type, COALESCE(application_membership_id::text,'')
		FROM auth.sessions WHERE id = $1::uuid`, issued.Pair.SessionID).Scan(&sessionTenant, &contextType, &appMembership); err != nil {
		t.Fatal(err)
	}
	if sessionTenant != cOrg || contextType != "delegated_tenant" || appMembership != "" {
		t.Fatalf("delegated session row mismatch: tenant=%s context=%s appMembership=%s", sessionTenant, contextType, appMembership)
	}
	var links int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.support_delegated_sessions
		WHERE grant_id = $1::uuid AND session_id = $2::uuid AND tenant_id = $3::uuid`,
		hlGrant, issued.Pair.SessionID, cOrg).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if links != 1 {
		t.Fatalf("delegated session must link grant once, got %d", links)
	}
}
