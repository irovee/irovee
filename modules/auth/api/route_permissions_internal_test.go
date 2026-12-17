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
}
