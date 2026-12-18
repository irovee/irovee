package api_test

// Generated Auth CRUD list route permission proofs: explicit path table
// coverage (all 113 generated list paths), missing subject (401), missing or
// wrong permission (403), exact read permission (200), header/query authority
// rejection, platform-admin jti bypass semantics, and public Swagger/public
// route compatibility.

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/store"
)

func TestGeneratedListPermissionTableCoversEveryGeneratedListPath(t *testing.T) {
	raw, err := os.ReadFile("api.gen.go")
	if err != nil {
		t.Fatalf("read api.gen.go: %v", err)
	}
	re := regexp.MustCompile(`mux\.HandleFunc\("/v1/([a-z0-9-]+)", h\.list[A-Za-z0-9]+\)`)
	matches := re.FindAllStringSubmatch(string(raw), -1)
	if len(matches) != 113 {
		t.Fatalf("generated list route count = %d, want 113", len(matches))
	}
	seen := make(map[string]string, len(matches))
	for _, match := range matches {
		path := "/v1/" + match[1]
		if _, duplicate := seen[path]; duplicate {
			t.Fatalf("duplicate generated list path %q", path)
		}
		permission, ok := api.GeneratedListPermissionForPath(path)
		if !ok || strings.TrimSpace(permission) == "" {
			t.Fatalf("generated list path %q has no explicit permission mapping", path)
		}
		if !strings.HasPrefix(permission, "auth.") {
			t.Fatalf("generated list path %q has malformed permission %q", path, permission)
		}
		seen[path] = permission
	}
	expected := map[string]string{
		"/v1/accounts":       "auth.account.read",
		"/v1/applications":   "auth.application.read",
		"/v1/roles":          "auth.role.read",
		"/v1/login-attempts": "auth.audit.read",
		"/v1/tenant-domains": "auth.tenant_domain.read",
	}
	for path, want := range expected {
		got, ok := api.GeneratedListPermissionForPath(path)
		if !ok || got != want {
			t.Fatalf("permission for %s = (%q, %v), want %q", path, got, ok, want)
		}
	}
	// Public surfaces and Swagger are never part of the generated-list table.
	for _, path := range []string{"/v1/swagger/doc.json", "/v1/public/tenant-resolution", "/v1/public/hosted-login/context"} {
		if permission, ok := api.GeneratedListPermissionForPath(path); ok || permission != "" {
			t.Fatalf("non-list path %q unexpectedly mapped to %q", path, permission)
		}
	}
	if permissions := api.GeneratedListPermissions(); len(permissions) == 0 {
		t.Fatal("generated list permission set must not be empty")
	}
}

func TestGeneratedListRoutesRequireExactPermissionAndSubject(t *testing.T) {
	pool := routeMountPool(t)
	h := api.New(store.New(pool)).Routes()

	cases := []struct {
		name       string
		path       string
		permission string
	}{
		{"accounts existing read", "/v1/accounts?limit=5", api.PermissionAccountRead},
		{"applications existing read", "/v1/applications?limit=5", api.PermissionApplicationRead},
		{"roles existing read", "/v1/roles?limit=5", api.PermissionRoleRead},
		{"login attempts audit read", "/v1/login-attempts?limit=5", api.PermissionAuditRead},
		{"tenant domains existing read", "/v1/tenant-domains?limit=5", api.PermissionTenantDomainRead},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Missing claims fail 401.
			rec := routeMountServe(h, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if rec.Code != http.StatusUnauthorized || routePermissionErrorCode(t, rec) != "unauthorized" {
				t.Fatalf("GET %s without claims = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// Missing subject fails 401 even with the required permission.
			req := routePermissionRequest(http.MethodGet, tc.path, "", routePermissionTestClaims("", []string{tc.permission}))
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("GET %s missing subject = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// Verified subject without the required permission fails 403.
			req = routePermissionRequest(http.MethodGet, tc.path, "", routePermissionTestClaims(routeMountAccount, nil))
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
				t.Fatalf("GET %s missing permission = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// Wrong permission fails 403 (even another valid read permission).
			wrong := "auth.unrelated.read"
			if tc.permission == api.PermissionAccountRead {
				wrong = api.PermissionRoleRead
			} else {
				wrong = api.PermissionAccountRead
			}
			req = routePermissionRequest(http.MethodGet, tc.path, "", routePermissionTestClaims(routeMountAccount, []string{wrong}))
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
				t.Fatalf("GET %s wrong permission = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// Permission-carrying headers/query never establish authority.
			req = routePermissionRequest(http.MethodGet, tc.path+"&permission="+tc.permission, "",
				routePermissionTestClaims(routeMountAccount, nil))
			req.Header.Set("X-Permissions", tc.permission)
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
				t.Fatalf("GET %s header/query authority = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}

			// Exact read permission allows the generated list response shape.
			req = routePermissionRequest(http.MethodGet, tc.path, "", routePermissionTestClaims(routeMountAccount, []string{tc.permission}))
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s with exact permission = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}
			if _, ok := routeMountDecode(t, rec)["items"]; !ok {
				t.Fatalf("GET %s response missing items: %s", tc.path, rec.Body.String())
			}

			// Platform-admin bypass requires non-empty jti.
			noJTI := routePermissionTestClaims(routeMountAccount, nil)
			noJTI.PlatformAdmin = true
			req = routePermissionRequest(http.MethodGet, tc.path, "", noJTI)
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.platform_admin_invalid" {
				t.Fatalf("GET %s platform admin without jti = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}
			withJTI := routePermissionTestClaims(routeMountAccount, nil)
			withJTI.PlatformAdmin = true
			withJTI.ID = "generated-list-jti"
			req = routePermissionRequest(http.MethodGet, tc.path, "", withJTI)
			rec = routeMountServe(h, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("GET %s platform admin with jti = %d body=%s", tc.path, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGeneratedListGuardPreservesPublicRoutesAndMethodSpecificWave5Access(t *testing.T) {
	pool := routeMountPool(t)
	h := api.New(store.New(pool)).Routes()

	// Public Swagger doc remains reachable without claims.
	rec := routeMountServe(h, httptest.NewRequest(http.MethodGet, "/v1/swagger/doc.json", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/swagger/doc.json without claims = %d body=%s", rec.Code, rec.Body.String())
	}

	// Public route behavior is unchanged (handler-level 400/404, not guard 401).
	rec = routeMountServe(h, httptest.NewRequest(http.MethodGet, "/v1/public/tenant-resolution?host=unknown.example.test", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /v1/public/tenant-resolution unknown host = %d body=%s", rec.Code, rec.Body.String())
	}

	// Method-specific wave-5 mutation on a shared list path still uses the
	// manage permission wrapper, not the generated GET list permission.
	manageOnly := routePermissionTestClaims(routeMountAccount, []string{api.PermissionTenantDeletionManage})
	req := routePermissionRequest(http.MethodPost, "/v1/tenant-deletion-requests", `{}`, manageOnly)
	req.Header.Set("Content-Type", "application/json")
	rec = routeMountServe(h, req)
	if rec.Code == http.StatusUnauthorized || rec.Code == http.StatusForbidden {
		t.Fatalf("POST /v1/tenant-deletion-requests with manage permission blocked: %d body=%s", rec.Code, rec.Body.String())
	}
	// Same path GET is still governed by the generated-list read permission.
	req = routePermissionRequest(http.MethodGet, "/v1/tenant-deletion-requests", "", manageOnly)
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
		t.Fatalf("GET /v1/tenant-deletion-requests with manage-only permission = %d body=%s", rec.Code, rec.Body.String())
	}
	readOnly := routePermissionTestClaims(routeMountAccount, []string{api.PermissionTenantDeletionRead})
	req = routePermissionRequest(http.MethodGet, "/v1/tenant-deletion-requests", "", readOnly)
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/tenant-deletion-requests with read permission = %d body=%s", rec.Code, rec.Body.String())
	}

	// Claims without subject still fail closed on a shared list path.
	req = routePermissionRequest(http.MethodGet, "/v1/accounts", "",
		&httpx.Claims{TenantID: routeMountTenant, AppID: routeMountApp, RealmID: routeMountRealm,
			ScopeType: "tenant", Permissions: []string{api.PermissionAccountRead}})
	rec = routeMountServe(h, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /v1/accounts missing subject = %d body=%s", rec.Code, rec.Body.String())
	}
}
