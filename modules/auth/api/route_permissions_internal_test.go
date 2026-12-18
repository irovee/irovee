package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/irovee/starter-base/httpx"
)

func routePermissionClaims(t *testing.T, subject string, permissions ...string) *httpx.Claims {
	t.Helper()
	claims := &httpx.Claims{Permissions: append([]string(nil), permissions...)}
	claims.Subject = subject
	return claims
}

func TestRequireRoutePermissionHelperStatusAndBypass(t *testing.T) {
	nextCalls := 0
	handler := requireRoutePermission(PermissionBrandingManage, func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		w.WriteHeader(http.StatusNoContent)
	})
	do := func(claims *httpx.Claims) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPut, "/v1/branding/draft", nil)
		if claims != nil {
			req = req.WithContext(httpx.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	// Missing claims and missing subject fail 401.
	if rec := do(nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing claims = %d", rec.Code)
	}
	if rec := do(routePermissionClaims(t, "", PermissionBrandingManage)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing subject = %d", rec.Code)
	}
	// Missing permission fails 403.
	if rec := do(routePermissionClaims(t, "user-1", PermissionBrandingRead)); rec.Code != http.StatusForbidden {
		t.Fatalf("missing permission = %d", rec.Code)
	}
	// Exact permission allows.
	if rec := do(routePermissionClaims(t, "user-1", PermissionBrandingManage)); rec.Code != http.StatusNoContent || nextCalls != 1 {
		t.Fatalf("permission present = %d calls=%d", rec.Code, nextCalls)
	}
	// Platform admin with jti bypasses; without jti is invalid.
	adminNoJTI := routePermissionClaims(t, "user-1")
	adminNoJTI.PlatformAdmin = true
	if rec := do(adminNoJTI); rec.Code != http.StatusForbidden {
		t.Fatalf("platform admin without jti = %d", rec.Code)
	}
	admin := routePermissionClaims(t, "user-1")
	admin.PlatformAdmin = true
	admin.ID = "jti-1"
	if rec := do(admin); rec.Code != http.StatusNoContent || nextCalls != 2 {
		t.Fatalf("platform admin with jti = %d calls=%d", rec.Code, nextCalls)
	}
}

func TestRequireWave5RouteAccessFailsClosedOnUnmappedMutations(t *testing.T) {
	nextCalls := 0
	wrapped := requireWave5RouteAccess(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalls++
		w.WriteHeader(http.StatusNoContent)
	}))
	do := func(method, path string, claims *httpx.Claims) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, nil)
		if claims != nil {
			req = req.WithContext(httpx.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)
		return rec
	}

	// Unmapped mutation fails closed even with many permissions.
	if rec := do(http.MethodPost, "/v1/unmapped-wave5-mutation", routePermissionClaims(t, "user-1", "auth.*")); rec.Code != http.StatusForbidden || nextCalls != 0 {
		t.Fatalf("unmapped mutation = %d calls=%d", rec.Code, nextCalls)
	}
	// Unmapped read remains compliant with generated open list behavior.
	if rec := do(http.MethodGet, "/v1/unmapped-generated-list", nil); rec.Code != http.StatusNoContent || nextCalls != 1 {
		t.Fatalf("unmapped read = %d calls=%d", rec.Code, nextCalls)
	}
	// Public wave5 route stays open.
	if rec := do(http.MethodPost, "/v1/public/tenant-discovery", nil); rec.Code != http.StatusNoContent || nextCalls != 2 {
		t.Fatalf("public route = %d calls=%d", rec.Code, nextCalls)
	}
	// Mapped mutation requires subject and permission.
	if rec := do(http.MethodPost, "/v1/tenant-members", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("mapped mutation missing subject = %d", rec.Code)
	}
	if rec := do(http.MethodPost, "/v1/tenant-members", routePermissionClaims(t, "user-1", PermissionTenantMemberRead)); rec.Code != http.StatusForbidden {
		t.Fatalf("mapped mutation wrong permission = %d", rec.Code)
	}
	if rec := do(http.MethodPost, "/v1/tenant-members", routePermissionClaims(t, "user-1", PermissionTenantMemberManage)); rec.Code != http.StatusNoContent || nextCalls != 3 {
		t.Fatalf("mapped mutation with permission = %d calls=%d", rec.Code, nextCalls)
	}
	// Mapped read uses the read permission variant.
	if rec := do(http.MethodGet, "/v1/tenant-members", routePermissionClaims(t, "user-1", PermissionTenantMemberRead)); rec.Code != http.StatusNoContent || nextCalls != 4 {
		t.Fatalf("mapped read with read permission = %d calls=%d", rec.Code, nextCalls)
	}
	// Platform-admin bypass requires jti.
	admin := routePermissionClaims(t, "user-1")
	admin.PlatformAdmin = true
	if rec := do(http.MethodPost, "/v1/tenant-members", admin); rec.Code != http.StatusForbidden {
		t.Fatalf("mapped mutation platform admin without jti = %d", rec.Code)
	}
	admin.ID = "jti-2"
	if rec := do(http.MethodPost, "/v1/tenant-members", admin); rec.Code != http.StatusNoContent || nextCalls != 5 {
		t.Fatalf("mapped mutation platform admin with jti = %d calls=%d", rec.Code, nextCalls)
	}

	// Public federation ceremony mutations stay open without claims.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/v1/federation/login"},
		{http.MethodPost, "/v1/federation/start"},
		{http.MethodGet, "/v1/federation/callback"},
		{http.MethodPost, "/v1/federation/callback"},
		{http.MethodPost, "/v1/federation/saml/login"},
		{http.MethodPost, "/v1/federation/saml/start"},
		{http.MethodPost, "/v1/federation/saml/acs"},
		{http.MethodPost, "/v1/federation/ldap/login"},
		{http.MethodPost, "/v1/federation/ldap/authenticate"},
		{http.MethodGet, "/v1/scim/v2/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a/Users"},
		{http.MethodPost, "/v1/scim/v2/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a/Users"},
		{http.MethodPatch, "/v1/scim/v2/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a/Users/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"},
		{http.MethodDelete, "/v1/scim/v2/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a/Users/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"},
	} {
		if rec := do(tc.method, tc.path, nil); rec.Code != http.StatusNoContent {
			t.Fatalf("public federation/SCIM route %s %s = %d", tc.method, tc.path, rec.Code)
		}
		nextCalls++
	}
	// SCIM connection administration stays permission-wrapped.
	if rec := do(http.MethodPut, "/v1/scim/connections/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a", nil); rec.Code != http.StatusUnauthorized {
		t.Fatalf("SCIM admin mutation without claims = %d", rec.Code)
	}
	if rec := do(http.MethodPut, "/v1/scim/connections/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a", routePermissionClaims(t, "user-1", PermissionSCIMRead)); rec.Code != http.StatusForbidden {
		t.Fatalf("SCIM admin mutation with read permission = %d", rec.Code)
	}
	if rec := do(http.MethodPut, "/v1/scim/connections/0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a", routePermissionClaims(t, "user-1", PermissionSCIMManage)); rec.Code != http.StatusNoContent {
		t.Fatalf("SCIM admin mutation with manage permission = %d", rec.Code)
	}
	nextCalls++
	// Newly mapped federation/identity connection mutations fail closed when
	// unmapped, require exact permission when mapped, and allow platform-admin
	// jti bypass.
	if rec := do(http.MethodPost, "/v1/federation/connections/abc/unmapped", routePermissionClaims(t, "user-1", "auth.*")); rec.Code != http.StatusForbidden {
		t.Fatalf("unmapped federation mutation = %d", rec.Code)
	}
	if rec := do(http.MethodPost, "/v1/federation/connections", routePermissionClaims(t, "user-1", PermissionFederationRead)); rec.Code != http.StatusForbidden {
		t.Fatalf("federation manage with read permission = %d", rec.Code)
	}
	if rec := do(http.MethodPost, "/v1/federation/connections", routePermissionClaims(t, "user-1", PermissionFederationManage)); rec.Code != http.StatusNoContent {
		t.Fatalf("federation manage with manage permission = %d", rec.Code)
	}
	nextCalls++
	fedAdmin := routePermissionClaims(t, "user-1")
	fedAdmin.PlatformAdmin = true
	if rec := do(http.MethodGet, "/v1/identity-connections", fedAdmin); rec.Code != http.StatusForbidden {
		t.Fatalf("identity connection platform admin without jti = %d", rec.Code)
	}
	fedAdmin.ID = "jti-3"
	if rec := do(http.MethodGet, "/v1/identity-connections", fedAdmin); rec.Code != http.StatusNoContent {
		t.Fatalf("identity connection platform admin with jti = %d", rec.Code)
	}
	nextCalls++
}

func TestWave5FederationAndIdentityConnectionPermissionTable(t *testing.T) {
	const id = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	cases := []struct {
		method, path string
		permission   string
		public       bool
	}{
		// Public federation login ceremony routes.
		{http.MethodPost, "/v1/federation/login", "", true},
		{http.MethodPost, "/v1/federation/start", "", true},
		{http.MethodGet, "/v1/federation/callback", "", true},
		{http.MethodPost, "/v1/federation/callback", "", true},
		// Provider connection management.
		{http.MethodGet, "/v1/federation/connections", PermissionFederationRead, false},
		{http.MethodHead, "/v1/federation/connections", PermissionFederationRead, false},
		{http.MethodPost, "/v1/federation/connections", PermissionFederationManage, false},
		{http.MethodGet, "/v1/federation/connections/" + id, PermissionFederationRead, false},
		{http.MethodPatch, "/v1/federation/connections/" + id, PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/enable", PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/disable", PermissionFederationManage, false},
		{http.MethodGet, "/v1/federation/connections/" + id + "/clients", PermissionFederationRead, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/clients", PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/clients/" + id + "/enable", PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/clients/" + id + "/disable", PermissionFederationManage, false},
		{http.MethodDelete, "/v1/federation/connections/" + id + "/clients/" + id, PermissionFederationManage, false},
		{http.MethodGet, "/v1/federation/connections/" + id + "/domains", PermissionFederationRead, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/domains", PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/domains/" + id + "/verify", PermissionFederationManage, false},
		{http.MethodPost, "/v1/federation/connections/" + id + "/domains/" + id + "/revoke", PermissionFederationManage, false},
		{http.MethodDelete, "/v1/federation/connections/" + id + "/domains/" + id, PermissionFederationManage, false},
		// Identity connection management.
		{http.MethodGet, "/v1/identity-connections", PermissionIdentityConnectionRead, false},
		{http.MethodHead, "/v1/identity-connections", PermissionIdentityConnectionRead, false},
		{http.MethodPost, "/v1/identity-connections", PermissionIdentityConnectionManage, false},
		{http.MethodGet, "/v1/identity-connections/" + id, PermissionIdentityConnectionRead, false},
		{http.MethodPatch, "/v1/identity-connections/" + id, PermissionIdentityConnectionManage, false},
		{http.MethodPost, "/v1/identity-connections/" + id + "/enable", PermissionIdentityConnectionManage, false},
		{http.MethodPost, "/v1/identity-connections/" + id + "/disable", PermissionIdentityConnectionManage, false},
		{http.MethodGet, "/v1/identity-connections/" + id + "/domains", PermissionIdentityConnectionRead, false},
		{http.MethodPost, "/v1/identity-connections/" + id + "/domains", PermissionIdentityConnectionManage, false},
		{http.MethodPost, "/v1/identity-connections/" + id + "/domains/" + id + "/verify", PermissionIdentityConnectionManage, false},
		{http.MethodPost, "/v1/identity-connections/" + id + "/domains/" + id + "/revoke", PermissionIdentityConnectionManage, false},
		{http.MethodDelete, "/v1/identity-connections/" + id + "/domains/" + id, PermissionIdentityConnectionManage, false},
		// Public SAML/LDAP/SCIM protocol routes.
		{http.MethodPost, "/v1/federation/saml/login", "", true},
		{http.MethodPost, "/v1/federation/saml/start", "", true},
		{http.MethodPost, "/v1/federation/saml/acs", "", true},
		{http.MethodPost, "/v1/federation/ldap/login", "", true},
		{http.MethodPost, "/v1/federation/ldap/authenticate", "", true},
		{http.MethodPost, "/v1/scim/v2/" + id + "/Users", "", true},
		{http.MethodPatch, "/v1/scim/v2/" + id + "/Groups/" + id, "", true},
		// SCIM connection administration.
		{http.MethodGet, "/v1/scim/connections/" + id, PermissionSCIMRead, false},
		{http.MethodHead, "/v1/scim/connections/" + id, PermissionSCIMRead, false},
		{http.MethodPut, "/v1/scim/connections/" + id, PermissionSCIMManage, false},
		{http.MethodPost, "/v1/scim/connections/" + id + "/rotate-credential", PermissionSCIMManage, false},
		{http.MethodPost, "/v1/scim/connections/" + id + "/revoke-credential", PermissionSCIMManage, false},
	}
	for _, tc := range cases {
		permission, public, found := wave5RoutePermissionFor(tc.method, tc.path)
		if !found || permission != tc.permission || public != tc.public {
			t.Fatalf("permission mapping %s %s = (%q, public=%t, found=%t), want (%q, public=%t, found=true)",
				tc.method, tc.path, permission, public, found, tc.permission, tc.public)
		}
	}
	// Unknown mutations under the federation/identity-connection prefixes stay
	// unmapped so the catch-all fails closed.
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/v1/federation/connections/" + id + "/unknown"},
		{http.MethodDelete, "/v1/identity-connections/" + id + "/unknown"},
		{http.MethodPost, "/v1/scim/connections/" + id + "/unknown"},
	} {
		if permission, public, found := wave5RoutePermissionFor(tc.method, tc.path); found || public || permission != "" {
			t.Fatalf("unexpected mapping for %s %s: permission=%q public=%t found=%t", tc.method, tc.path, permission, public, found)
		}
	}
}
