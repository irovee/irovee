package ceremony_test

// Wave-5 tenant-domain and tenant-discovery behavior proofs on isolated
// scratch Postgres: normalized custom host lifecycle, CNAME verification
// conflict/activation, transient verification errors, set-primary over the
// partial-unique active-primary index, disable promotion of generated
// subdomain, cross-tenant isolation, exact-host tenant discovery with
// fail-closed unknown/ambiguous results, and rejection of unauthenticated
// email-based discovery enumeration.

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type wave5CNAME struct {
	targets map[string]string
	err     error
}

func (r *wave5CNAME) LookupCNAME(_ context.Context, host string) (string, error) {
	if r.err != nil {
		return "", r.err
	}
	if target, ok := r.targets[host]; ok {
		return target, nil
	}
	return "", errors.New("not found")
}

func seedWave5TenantDomain(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, host, domainType, status string, isPrimary bool, verified bool) string {
	t.Helper()
	id := wave5V7(t)
	var verifiedAt any
	if verified {
		verifiedAt = time.Now().UTC().Truncate(time.Second)
	}
	createdBy := wave5V7(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_domains
		(id, tenant_id, tenant_ref_id, domain_type, host, is_primary, site_key, status,
		 cname_target, verified_at, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $2::uuid, $3, $4, $5, $6, $7, 'edge.sites.example.net', $8, now(), now(), $9, $9)`,
		id, tenantID, domainType, host, isPrimary, "tenant-"+strings.ReplaceAll(tenantID, "-", "")[:12],
		status, verifiedAt, createdBy); err != nil {
		t.Fatalf("seed tenant domain: %v", err)
	}
	return id
}

func seedWave5Client(t *testing.T, ctx context.Context, pool *pgxpool.Pool, clientID, appID, name string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients (id, application_id, name, secret_hash)
		VALUES ($1::uuid, $2::uuid, $3, 'x')`, clientID, appID, name); err != nil {
		t.Fatalf("seed client: %v", err)
	}
}

func TestTenantDomainLifecycleVerifyPrimaryAndDisable(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appID := wave5V7(t), wave5V7(t)
	tenantA, tenantB := wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appID, tenantA, "", "tenant-a", "Tenant A")
	seedWave5RealmAppTenant(t, ctx, pool, "", appID, tenantB, "", "tenant-b", "Tenant B")

	resolver := &wave5CNAME{targets: map[string]string{}}
	scopes := ceremony.NewBrandingService(st, ceremony.BrandingOptions{})
	svc := ceremony.NewTenantDomainService(st, ceremony.TenantDomainOptions{
		Resolver: resolver, CNAMETarget: "EDGE.SITES.EXAMPLE.NET.", Scopes: scopes,
	})
	tenantACtx := wave5TenantClaims(tenantA, "admin-a")
	tenantBCtx := wave5TenantClaims(tenantB, "admin-b")

	// Apex, wildcard, and malformed hostnames are rejected.
	for _, bad := range []string{"example.com", "*.example.com", "https://portal.example.test", "not a host"} {
		if _, err := svc.Create(tenantACtx, bad); err == nil {
			t.Fatalf("host %q must be rejected", bad)
		}
	}

	created, err := svc.Create(tenantACtx, " Portal.Example.COM. ")
	if err != nil {
		t.Fatalf("create custom domain: %v", err)
	}
	if created.Host != "portal.example.com" || created.DomainType != "custom" ||
		created.Status != "pending_verification" || created.IsPrimary ||
		created.CNAMETarget != "edge.sites.example.net" ||
		created.SiteKey != "tenant-"+strings.ReplaceAll(tenantA, "-", "")[:12] {
		t.Fatalf("created domain = %+v", created)
	}
	if _, err := svc.Create(tenantACtx, "portal.example.com"); err == nil {
		t.Fatal("duplicate host must conflict")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorConflict {
		t.Fatalf("duplicate host error = %v", err)
	}
	// Host uniqueness is global: another tenant cannot claim the same exact
	// hostname either.
	if _, err := svc.Create(tenantBCtx, "portal.example.com"); err == nil {
		t.Fatal("cross-tenant duplicate host must conflict")
	}

	// Unverified custom domain cannot become primary.
	if _, err := svc.SetPrimary(tenantACtx, created.ID); err == nil {
		t.Fatal("unverified custom domain must not become primary")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.domain.not_verified" {
		t.Fatalf("set-primary unverified error = %v", err)
	}

	// CNAME mismatch records a transient verification error and stays pending.
	resolver.targets["portal.example.com"] = "other.example.net."
	if _, err := svc.Verify(tenantACtx, created.ID); err == nil {
		t.Fatal("CNAME mismatch must fail")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.domain.cname_mismatch" {
		t.Fatalf("CNAME mismatch error = %v", err)
	}
	pending, found, err := st.GetTenantDomain(ctx, pool, tenantA, created.ID)
	if err != nil || !found {
		t.Fatalf("load pending domain: found=%v err=%v", found, err)
	}
	if pending.Status != "pending_verification" || pending.VerifiedAt != nil ||
		!strings.Contains(pending.LastVerificationError, "other.example.net") {
		t.Fatalf("pending domain after mismatch = %+v", pending)
	}

	// Exact CNAME (case/trailing-dot normalized) activates the domain.
	resolver.targets["portal.example.com"] = "EDGE.SITES.EXAMPLE.NET."
	verified, err := svc.Verify(tenantACtx, created.ID)
	if err != nil {
		t.Fatalf("verify custom domain: %v", err)
	}
	if verified.Status != "verified" || verified.VerifiedAt == nil ||
		verified.LastVerificationError != "" {
		t.Fatalf("verified domain = %+v", verified)
	}
	// Seed an active primary generated subdomain; setting custom primary must
	// clear the previous active primary so the partial unique index holds.
	subdomainID := seedWave5TenantDomain(t, ctx, pool, tenantA, "tenant-a.example.test", "subdomain", "active", true, false)
	primary, err := svc.SetPrimary(tenantACtx, created.ID)
	if err != nil {
		t.Fatalf("set primary custom after generated primary: %v", err)
	}
	if !primary.IsPrimary {
		t.Fatalf("custom primary = %+v", primary)
	}
	var primaryCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.tenant_domains
		WHERE tenant_ref_id = $1::uuid AND is_primary = true AND status = 'active'`, tenantA).Scan(&primaryCount); err != nil {
		t.Fatal(err)
	}
	if primaryCount != 1 {
		t.Fatalf("active primary count = %d, want 1", primaryCount)
	}
	sub, _, err := st.GetTenantDomain(ctx, pool, tenantA, subdomainID)
	if err != nil {
		t.Fatal(err)
	}
	if sub.IsPrimary {
		t.Fatal("previous primary subdomain must be cleared")
	}

	// Disabling the primary custom domain promotes the generated subdomain.
	if err := svc.Disable(tenantACtx, created.ID); err != nil {
		t.Fatalf("disable custom domain: %v", err)
	}
	disabled, _, err := st.GetTenantDomain(ctx, pool, tenantA, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if disabled.Status != "disabled" || disabled.IsPrimary {
		t.Fatalf("disabled domain = %+v", disabled)
	}
	sub, _, err = st.GetTenantDomain(ctx, pool, tenantA, subdomainID)
	if err != nil {
		t.Fatal(err)
	}
	if !sub.IsPrimary {
		t.Fatalf("generated subdomain must be promoted to primary: %+v", sub)
	}
	if err := svc.Disable(tenantACtx, subdomainID); err == nil {
		t.Fatal("generated subdomain must not be disable-able")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Code != "auth.domain.generated_domain_protected" {
		t.Fatalf("generated disable error = %v", err)
	}

	// Cross-tenant isolation: tenant B sees nothing and cannot mutate A's ids.
	itemsB, err := svc.List(tenantBCtx)
	if err != nil {
		t.Fatal(err)
	}
	if len(itemsB) != 0 {
		t.Fatalf("tenant B must not see tenant A domains: %+v", itemsB)
	}
	if _, err := svc.Verify(tenantBCtx, created.ID); err == nil {
		t.Fatal("cross-tenant verify must fail")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorNotFound {
		t.Fatalf("cross-tenant verify error = %v", err)
	}
	if _, err := svc.SetPrimary(tenantBCtx, created.ID); err == nil {
		t.Fatal("cross-tenant set-primary must fail")
	}
	if err := svc.Disable(tenantBCtx, created.ID); err == nil {
		t.Fatal("cross-tenant disable must fail")
	}

	// Non-tenant scopes cannot manage tenant domains.
	if _, err := svc.List(wave5PlatformClaims("platform-admin")); err == nil {
		t.Fatal("platform scope must not list tenant domains")
	}
}

func TestTenantDiscoveryExactFailClosedAndAmbiguity(t *testing.T) {
	ctx, pool, st := wave5TestPool(t)
	realmID, appA, tenantA, appB, tenantB := wave5V7(t), wave5V7(t), wave5V7(t), wave5V7(t), wave5V7(t)
	clientA, clientB := wave5V7(t), wave5V7(t)
	seedWave5RealmAppTenant(t, ctx, pool, realmID, appA, tenantA, "", "acme", "Acme")
	seedWave5Client(t, ctx, pool, clientA, appA, "Acme Web")

	// App B is single-tenant so app_identity_domains can resolve its default tenant.
	actor := wave5V7(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, default_tenant_id, created_by, updated_by)
		VALUES ($1::uuid, 'Beta App', 'beta-app', $2::uuid, 'active', 'singletenant', 'disabled', $3::uuid, $4::uuid, $4::uuid)`,
		appB, realmID, tenantB, actor); err != nil {
		t.Fatalf("seed app B: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants (id, name, slug, app_id, active)
		VALUES ($1::uuid, 'Beta Tenant', 'beta-tenant', $2::uuid, true)`, tenantB, appB); err != nil {
		t.Fatalf("seed tenant B: %v", err)
	}
	seedWave5Client(t, ctx, pool, clientB, appB, "Beta Web")

	seedWave5TenantDomain(t, ctx, pool, tenantA, "portal.example.test", "custom", "active", true, true)

	resolved, err := ceremony.ResolveTenantByHost(ctx, st, pool, " Portal.Example.Test. ")
	if err != nil {
		t.Fatalf("resolve exact host: %v", err)
	}
	if resolved.TenantID != tenantA || resolved.TenantSlug != "acme" || resolved.TenantName != "Acme" ||
		resolved.ClientID != clientA || resolved.SiteKey != "tenant-"+strings.ReplaceAll(tenantA, "-", "")[:12] ||
		resolved.Host != "portal.example.test" || resolved.DomainType != "custom" ||
		resolved.Status != "active" || !resolved.IsPrimary {
		t.Fatalf("resolved = %+v", resolved)
	}

	for _, host := range []string{"unknown.example.test", "", "*.example.test", "portal.example.test.evil"} {
		if _, err := ceremony.ResolveTenantByHost(ctx, st, pool, host); !errors.Is(err, ceremony.ErrTenantDomainHostUnknown) {
			t.Fatalf("host %q error = %v, want unknown", host, err)
		}
	}

	// Pending and disabled rows never resolve.
	pendingID := seedWave5TenantDomain(t, ctx, pool, tenantA, "pending.example.test", "custom", "pending_verification", false, false)
	if _, err := ceremony.ResolveTenantByHost(ctx, st, pool, "pending.example.test"); !errors.Is(err, ceremony.ErrTenantDomainHostUnknown) {
		t.Fatalf("pending host error = %v, want unknown", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.tenant_domains SET status = 'disabled' WHERE id = $1::uuid`, pendingID); err != nil {
		t.Fatal(err)
	}
	if _, err := ceremony.ResolveTenantByHost(ctx, st, pool, "pending.example.test"); !errors.Is(err, ceremony.ErrTenantDomainHostUnknown) {
		t.Fatalf("disabled host error = %v, want unknown", err)
	}

	// Project app-identity domain fallback resolves when no tenant_domains
	// binding exists and binds the surface client.
	identityID := wave5V7(t)
	serverID := wave5V7(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.app_identities
		(id, application_id, site_id, handle, display_name, audience, resource_server_id,
		 api_client_id, customer_web_client_id, admin_web_client_id, mobile_client_id,
		 identity_policy, configuration_digest, status)
		VALUES ($1::uuid, $2::uuid, 'site-b', 'handle-b', 'Beta Identity', 'urn:beta', $3::uuid,
		 $4::uuid, $4::uuid, $4::uuid, $4::uuid, '{}'::jsonb, 'digest', 'ready')`,
		identityID, appB, serverID, clientB); err != nil {
		t.Fatalf("seed app identity: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'dev', 'customer_web', 'shop.example.test', 'https://shop.example.test', 'active')`,
		appB, identityID); err != nil {
		t.Fatalf("seed app identity domain: %v", err)
	}
	project, err := ceremony.ResolveTenantByHost(ctx, st, pool, "shop.example.test")
	if err != nil {
		t.Fatalf("resolve project app host: %v", err)
	}
	if project.TenantID != tenantB || project.ClientID != clientB || project.DomainType != "project_app" ||
		project.SiteKey != "beta-app" || !project.IsPrimary || project.Status != "active" {
		t.Fatalf("project resolution = %+v", project)
	}

	// Conflicting bindings across tenant_domains and app_identity_domains
	// fail closed as ambiguous.
	seedWave5TenantDomain(t, ctx, pool, tenantA, "conflict.example.test", "custom", "active", false, true)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'prod', 'customer_web', 'conflict.example.test', 'https://conflict.example.test', 'active')`,
		appB, identityID); err != nil {
		t.Fatalf("seed conflicting domain: %v", err)
	}
	if _, err := ceremony.ResolveTenantByHost(ctx, st, pool, "conflict.example.test"); !errors.Is(err, ceremony.ErrTenantDomainHostAmbiguous) {
		t.Fatalf("conflicting host error = %v, want ambiguous", err)
	}

	// Unauthenticated email discovery remains forbidden after validation.
	if _, err := ceremony.DiscoverTenantOptions("not-an-email", "school"); err == nil {
		t.Fatal("invalid login must fail validation")
	}
	if _, err := ceremony.DiscoverTenantOptions(" Admin@Example.com ", "school"); err == nil {
		t.Fatal("valid login discovery must remain forbidden")
	} else if be := asBrandingErrorForTest(err); be == nil || be.Kind != ceremony.BrandingErrorForbidden {
		t.Fatalf("discovery error = %v", err)
	}
}
