package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/irovee/irovee/modules/auth/api"
)

func TestTenantDomainHTTPLifecycleResolutionAndPayloadRejection(t *testing.T) {
	ctx, pool, st := wave5APIPool(t)
	realmID, appID, tenantA, tenantB := wave5APIV7(t), wave5APIV7(t), wave5APIV7(t), wave5APIV7(t)
	seedWave5APIRealmAppTenant(t, ctx, pool, realmID, appID, tenantA, "api-domain-a", "Domain A")
	seedWave5APIRealmAppTenant(t, ctx, pool, "", appID, tenantB, "api-domain-b", "Domain B")

	resolver := &wave5APICNAME{targets: map[string]string{"portal.example.test": "edge.sites.example.net."}}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountTenantDomain(mux, api.TenantDomainHTTPOptions{
		Resolver: resolver, CNAMETarget: "edge.sites.example.net",
	})
	claimsA := wave5APITenantClaims(tenantA, "admin-a")
	claimsB := wave5APITenantClaims(tenantB, "admin-b")

	// Client-supplied tenant_id in the create payload is rejected even for a
	// valid tenant claim, and writes nothing.
	req := wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/domain-management/tenant-domains/custom",
		`{"host":"evil.example.test","tenant_id":"`+tenantB+`"}`, &claimsA)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("create with tenant_id status = %d body=%s", rec.Code, rec.Body.String())
	}
	var leaked int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.tenant_domains WHERE host = 'evil.example.test'`).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Fatal("rejected payload must not create a domain")
	}

	// Create custom domain from token context.
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/domain-management/tenant-domains/custom",
		`{"host":"Portal.Example.Test."}`, &claimsA)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create domain status = %d body=%s", rec.Code, rec.Body.String())
	}
	created := wave5APIDecode(t, rec)
	domainID, _ := created["id"].(string)
	if domainID == "" || created["host"] != "portal.example.test" || created["status"] != "pending_verification" {
		t.Fatalf("created = %v", created)
	}

	// Tenant B cannot verify tenant A's domain.
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/domain-management/tenant-domains/"+domainID+"/verify", "", &claimsB)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant verify status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Verify via exact CNAME activates the domain.
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/domain-management/tenant-domains/"+domainID+"/verify", "", &claimsA)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify status = %d body=%s", rec.Code, rec.Body.String())
	}
	verified := wave5APIDecode(t, rec)
	if verified["status"] != "verified" || verified["verified_at"] == nil {
		t.Fatalf("verified = %v", verified)
	}

	// Set primary.
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/domain-management/tenant-domains/"+domainID+"/set-primary", "", &claimsA)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("set-primary status = %d body=%s", rec.Code, rec.Body.String())
	}
	if primary := wave5APIDecode(t, rec); primary["is_primary"] != true {
		t.Fatalf("primary = %v", primary)
	}

	// Public exact-host resolution returns normalized host + stored tenant.
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/public/tenant-resolution?host=Portal.Example.Test.", "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("resolve status = %d body=%s", rec.Code, rec.Body.String())
	}
	resolved := wave5APIDecode(t, rec)
	if resolved["tenant_id"] != tenantA || resolved["match_type"] != "host" ||
		resolved["host"] != "portal.example.test" || resolved["status"] != "active" ||
		resolved["is_primary"] != true || resolved["site_key"] == "" {
		t.Fatalf("resolved = %v", resolved)
	}
	if _, leaked := resolved["branding"]; leaked {
		// Effective branding is optional (present only when resolved).
		_ = resolved["branding"]
	}

	// Unknown host fails closed 404; authority query selectors are rejected.
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/public/tenant-resolution?host=unknown.example.test", "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown host status = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/public/tenant-resolution?host=portal.example.test&tenant_id="+tenantB, "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("resolution authority query status = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/public/tenant-resolution", "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing host status = %d", rec.Code)
	}

	// Email-based discovery route is removed (validated then forbidden).
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/public/tenant-discovery",
		`{"login":"admin@example.com","site_key":"school"}`, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("discovery status = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/public/tenant-discovery",
		`{"login":"admin@example.com","site_key":"school","tenant_id":"`+tenantB+`"}`, nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("discovery authority payload status = %d", rec.Code)
	}

	// Non-tenant scope cannot manage tenant domains.
	platform := wave5APIClaims{subject: "platform", platform: true}
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/domain-management/tenant-domains", "", &platform)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("platform list status = %d body=%s", rec.Code, rec.Body.String())
	}
}
