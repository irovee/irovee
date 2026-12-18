package api_test

// Wave-5 route permission enforcement proofs: explicit subject (401) and
// permission (403) gating for authenticated routes, public route
// compatibility, and platform-admin signed bypass semantics.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/api"
)

func wave5AllRoutePermissions() []string {
	permissions := []string{
		api.PermissionPlatformAdminRead,
		api.PermissionPlatformAdminManage,
		api.PermissionTenantMemberRead,
		api.PermissionTenantMemberManage,
		api.PermissionTenantInviteRead,
		api.PermissionTenantInviteManage,
		api.PermissionTenantOnboardingRead,
		api.PermissionTenantOnboardingManage,
		api.PermissionPartnerAdminRead,
		api.PermissionPartnerAdminManage,
		api.PermissionPartnerOnboardingRead,
		api.PermissionPartnerOnboardingManage,
		api.PermissionPartnerOnboardingExecute,
		api.PermissionSupportDelegationRead,
		api.PermissionSupportDelegationManage,
		api.PermissionModuleEntitlementRead,
		api.PermissionModuleEntitlementManage,
		api.PermissionModulePurgeRead,
		api.PermissionModulePurgeManage,
		api.PermissionTenantDeletionRead,
		api.PermissionTenantDeletionManage,
		api.PermissionBrandingRead,
		api.PermissionBrandingManage,
		api.PermissionTenantDomainRead,
		api.PermissionTenantDomainManage,
		api.PermissionFederationRead,
		api.PermissionFederationManage,
		api.PermissionIdentityConnectionRead,
		api.PermissionIdentityConnectionManage,
		api.PermissionSCIMRead,
		api.PermissionSCIMManage,
	}
	seen := make(map[string]struct{}, len(permissions))
	for _, permission := range permissions {
		seen[permission] = struct{}{}
	}
	for _, permission := range api.GeneratedListPermissions() {
		if _, ok := seen[permission]; ok {
			continue
		}
		seen[permission] = struct{}{}
		permissions = append(permissions, permission)
	}
	return permissions
}

func routePermissionErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	body := routeMountDecode(t, rec)
	errBody, _ := body["error"].(map[string]any)
	code, _ := errBody["code"].(string)
	return code
}

func routePermissionTestClaims(subject string, permissions []string) *httpx.Claims {
	claims := &httpx.Claims{
		TenantID: routeMountTenant, AppID: routeMountApp, RealmID: routeMountRealm,
		ScopeType:   "tenant",
		Permissions: append([]string{}, permissions...),
	}
	claims.Subject = subject
	return claims
}

func routePermissionRequest(method, target, body string, claims *httpx.Claims) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if claims != nil {
		req = req.WithContext(httpx.WithClaims(req.Context(), claims))
	}
	return req
}

func TestWave5RoutePermissionsRequireSubjectAndPermission(t *testing.T) {
	h, _ := wave5RoutesHandler(t, nil)

	protected := []struct {
		name, method, path, body string
	}{
		{"platform admin invites list", http.MethodGet, "/v1/platform-admin-invites", ""},
		{"platform admin invite create", http.MethodPost, "/v1/platform-admin-invites", `{}`},
		{"platform admin invite accept", http.MethodPost, "/v1/platform-admin-invites/accept", `{}`},
		{"platform admin invite revoke", http.MethodPost, "/v1/platform-admin-invites/" + routeMountApp + "/revoke", `{}`},
		{"platform admins list", http.MethodGet, "/v1/platform-admins", ""},
		{"platform admin revoke", http.MethodPost, "/v1/platform-admins/" + routeMountApp + "/revoke", `{}`},
		{"tenant members list", http.MethodGet, "/v1/tenant-members", ""},
		{"tenant member add", http.MethodPost, "/v1/tenant-members", `{}`},
		{"tenant member role", http.MethodPost, "/v1/tenant-members/" + routeMountApp + "/role", `{}`},
		{"tenant invites list", http.MethodGet, "/v1/tenant-invites", ""},
		{"tenant invite create", http.MethodPost, "/v1/tenant-invites", `{}`},
		{"tenant invite accept", http.MethodPost, "/v1/tenant-invites/accept", `{}`},
		{"tenant onboarding read", http.MethodGet, "/v1/tenant-onboarding", ""},
		{"tenant onboarding organization", http.MethodPut, "/v1/tenant-onboarding/organization", `{}`},
		{"tenant onboarding legal entity", http.MethodPut, "/v1/tenant-onboarding/legal-entity", `{}`},
		{"tenant onboarding regional settings", http.MethodPut, "/v1/tenant-onboarding/regional-settings", `{}`},
		{"partner admin list", http.MethodGet, "/v1/partners", ""},
		{"partner admin invite create", http.MethodPost, "/v1/partner-admin-invites", `{}`},
		{"partner admin invite accept", http.MethodPost, "/v1/partner-admin-invites/accept", `{}`},
		{"partner admin invite revoke", http.MethodPost, "/v1/partner-admin-invites/" + routeMountApp + "/revoke", `{}`},
		{"partner admin membership revoke", http.MethodPost, "/v1/partner-admins/" + routeMountApp + "/revoke", `{}`},
		{"partner admin targeted invite", http.MethodPost, "/v1/partners/" + routeMountApp + "/admin-invites", `{}`},
		{"partner onboarding list", http.MethodGet, "/v1/platform/partner-onboardings", ""},
		{"partner onboarding create", http.MethodPost, "/v1/platform/partner-onboardings", `{}`},
		{"partner onboarding get", http.MethodGet, "/v1/platform/partner-onboardings/" + routeMountApp, ""},
		{"partner onboarding canonical update", http.MethodPatch, "/v1/platform/partner-onboardings/" + routeMountApp, `{}`},
		{"partner onboarding internal readiness", http.MethodPost, "/v1/internal/partner-onboardings/" + routeMountApp + "/readiness", `{}`},
		{"partner continuity apply", http.MethodPost, "/v1/internal/partner-customers/continuity", `{}`},
		{"partner continuity verify", http.MethodGet, "/v1/internal/partner-customers/continuity/" + routeMountApp, ""},
		{"support delegation list", http.MethodGet, "/v1/support-delegation-grants", ""},
		{"support delegation create", http.MethodPost, "/v1/support-delegation-grants", `{}`},
		{"support delegation revoke", http.MethodPost, "/v1/support-delegation-grants/" + routeMountApp + "/revoke", `{}`},
		{"module entitlement effective", http.MethodGet, "/v1/modules/effective", ""},
		{"module entitlement app set", http.MethodPut, "/v1/app/modules/school", `{}`},
		{"module entitlement deletion policy", http.MethodPut, "/v1/app/deletion-policy", `{}`},
		{"module purge jobs list", http.MethodGet, "/v1/module-purge-jobs", ""},
		{"module purge job create", http.MethodPost, "/v1/module-purge-jobs", `{}`},
		{"module purge terminal event", http.MethodPost, "/v1/module-purge-events/terminal", `{}`},
		{"tenant deletion request", http.MethodPost, "/v1/tenant-deletion-requests", `{}`},
		{"tenant deletion get", http.MethodGet, "/v1/tenant-deletion-request", ""},
		{"tenant deletion restore", http.MethodPost, "/v1/tenant-deletion-request/restore", `{}`},
		{"branding get", http.MethodGet, "/v1/branding", ""},
		{"branding draft", http.MethodPut, "/v1/branding/draft", `{}`},
		{"branding publish", http.MethodPost, "/v1/branding/publish", ""},
		{"branding partner base domains", http.MethodGet, "/v1/partners/" + routeMountApp + "/branding/base-domains", ""},
		{"branding internal evidence", http.MethodGet, "/v1/internal/partner-branding-domains/" + routeMountApp + "/evidence", ""},
		{"tenant domain list", http.MethodGet, "/v1/domain-management/tenant-domains", ""},
		{"tenant domain create", http.MethodPost, "/v1/domain-management/tenant-domains/custom", `{}`},
		{"tenant domain verify", http.MethodPost, "/v1/domain-management/tenant-domains/" + routeMountApp + "/verify", ""},
		{"provider connections list", http.MethodGet, "/v1/federation/connections", ""},
		{"provider connection get", http.MethodGet, "/v1/federation/connections/" + routeMountApp, ""},
		{"provider connection clients list", http.MethodGet, "/v1/federation/connections/" + routeMountApp + "/clients", ""},
		{"provider connection domains list", http.MethodGet, "/v1/federation/connections/" + routeMountApp + "/domains", ""},
		{"provider connection create", http.MethodPost, "/v1/federation/connections", `{}`},
		{"provider connection update", http.MethodPatch, "/v1/federation/connections/" + routeMountApp, `{}`},
		{"provider connection enable", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/enable", ""},
		{"provider connection disable", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/disable", ""},
		{"provider connection client add", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/clients", `{}`},
		{"provider connection client enable", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/clients/" + routeMountApp + "/enable", ""},
		{"provider connection client disable", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/clients/" + routeMountApp + "/disable", ""},
		{"provider connection client remove", http.MethodDelete, "/v1/federation/connections/" + routeMountApp + "/clients/" + routeMountApp, ""},
		{"provider connection domain add", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/domains", `{}`},
		{"provider connection domain verify", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/domains/" + routeMountApp + "/verify", `{}`},
		{"provider connection domain revoke", http.MethodPost, "/v1/federation/connections/" + routeMountApp + "/domains/" + routeMountApp + "/revoke", ""},
		{"provider connection domain delete", http.MethodDelete, "/v1/federation/connections/" + routeMountApp + "/domains/" + routeMountApp, ""},
		{"identity connections list", http.MethodGet, "/v1/identity-connections", ""},
		{"identity connection get", http.MethodGet, "/v1/identity-connections/" + routeMountApp, ""},
		{"identity connection domains list", http.MethodGet, "/v1/identity-connections/" + routeMountApp + "/domains", ""},
		{"identity connection create", http.MethodPost, "/v1/identity-connections", `{}`},
		{"identity connection update", http.MethodPatch, "/v1/identity-connections/" + routeMountApp, `{}`},
		{"identity connection enable", http.MethodPost, "/v1/identity-connections/" + routeMountApp + "/enable", ""},
		{"identity connection disable", http.MethodPost, "/v1/identity-connections/" + routeMountApp + "/disable", ""},
		{"identity connection domain add", http.MethodPost, "/v1/identity-connections/" + routeMountApp + "/domains", `{}`},
		{"identity connection domain verify", http.MethodPost, "/v1/identity-connections/" + routeMountApp + "/domains/" + routeMountApp + "/verify", `{}`},
		{"identity connection domain revoke", http.MethodPost, "/v1/identity-connections/" + routeMountApp + "/domains/" + routeMountApp + "/revoke", ""},
		{"identity connection domain delete", http.MethodDelete, "/v1/identity-connections/" + routeMountApp + "/domains/" + routeMountApp, ""},
		{"scim connection config get", http.MethodGet, "/v1/scim/connections/" + routeMountApp, ""},
		{"scim connection config put", http.MethodPut, "/v1/scim/connections/" + routeMountApp, `{}`},
		{"scim credential rotate", http.MethodPost, "/v1/scim/connections/" + routeMountApp + "/rotate-credential", `{}`},
		{"scim credential revoke", http.MethodPost, "/v1/scim/connections/" + routeMountApp + "/revoke-credential", ""},
	}

	for _, tc := range protected {
		// Missing subject (even with permissions) fails 401.
		missingSubject := routePermissionRequest(tc.method, tc.path, tc.body,
			routePermissionTestClaims("", wave5AllRoutePermissions()))
		rec := routeMountServe(h, missingSubject)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s missing subject: %s %s = %d want 401 body=%s", tc.name, tc.method, tc.path, rec.Code, rec.Body.String())
		}

		// Verified subject without any permission fails 403.
		missingPermission := routePermissionRequest(tc.method, tc.path, tc.body,
			routePermissionTestClaims(routeMountAccount, []string{}))
		rec = routeMountServe(h, missingPermission)
		if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
			t.Fatalf("%s missing permission: %s %s = %d want 403 auth.permission_denied body=%s", tc.name, tc.method, tc.path, rec.Code, rec.Body.String())
		}

		// Permission-carrying headers/query values are never authority sources.
		headerReq := routePermissionRequest(tc.method, tc.path+"?permission=auth.branding.manage", tc.body,
			routePermissionTestClaims(routeMountAccount, []string{}))
		headerReq.Header.Set("X-Permissions", strings.Join(wave5AllRoutePermissions(), ","))
		headerReq.Header.Set("X-Actress-Permissions", "auth.branding.manage")
		rec = routeMountServe(h, headerReq)
		if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
			t.Fatalf("%s header authority: %s %s = %d want 403 auth.permission_denied body=%s", tc.name, tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}

func TestWave5RoutePermissionsAllowedAndPublicCompatibility(t *testing.T) {
	ctx, pool, st := wave5APIPool(t)
	realmID, appID, tenantID := wave5APIV7(t), wave5APIV7(t), wave5APIV7(t)
	seedWave5APIRealmAppTenant(t, ctx, pool, realmID, appID, tenantID, "perm-api", "Perm API")

	h := api.New(st)
	mux := http.NewServeMux()
	h.MountBranding(mux, api.BrandingHTTPOptions{})
	claimsFor := func(permissions ...string) *httpx.Claims {
		claims := &httpx.Claims{
			TenantID: tenantID, AppID: appID, RealmID: realmID, ScopeType: "tenant",
			Permissions: append([]string(nil), permissions...),
		}
		claims.Subject = "perm-admin"
		return claims
	}

	// Read permission allows read but not mutation.
	rec := routeMountServe(mux, routePermissionRequest(http.MethodGet, "http://auth.example.test/v1/branding", "", claimsFor(api.PermissionBrandingRead)))
	if rec.Code != http.StatusOK {
		t.Fatalf("branding read with read permission = %d body=%s", rec.Code, rec.Body.String())
	}
	rec = routeMountServe(mux, routePermissionRequest(http.MethodPut, "http://auth.example.test/v1/branding/draft",
		`{"company_name":"No Write"}`, claimsFor(api.PermissionBrandingRead)))
	if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.permission_denied" {
		t.Fatalf("branding write with read permission = %d body=%s", rec.Code, rec.Body.String())
	}

	// Manage permission allows mutation.
	rec = routeMountServe(mux, routePermissionRequest(http.MethodPut, "http://auth.example.test/v1/branding/draft",
		`{"company_name":"With Write"}`, claimsFor(api.PermissionBrandingManage)))
	if rec.Code != http.StatusOK {
		t.Fatalf("branding write with manage permission = %d body=%s", rec.Code, rec.Body.String())
	}

	// Platform-admin signed bypass requires platform_admin + non-empty jti.
	noJTI := &httpx.Claims{
		TenantID: tenantID, AppID: appID, RealmID: realmID, ScopeType: "tenant",
		PlatformAdmin: true, Permissions: []string{api.PermissionBrandingRead},
	}
	noJTI.Subject = "perm-admin"
	rec = routeMountServe(mux, routePermissionRequest(http.MethodGet, "http://auth.example.test/v1/branding", "", noJTI))
	if rec.Code != http.StatusForbidden || routePermissionErrorCode(t, rec) != "auth.platform_admin_invalid" {
		t.Fatalf("platform admin without jti = %d body=%s", rec.Code, rec.Body.String())
	}

	withJTI := &httpx.Claims{
		TenantID: tenantID, AppID: appID, RealmID: realmID, ScopeType: "tenant",
		PlatformAdmin: true,
	}
	withJTI.ID = "perm-admin-jti"
	withJTI.Subject = "perm-admin"
	rec = routeMountServe(mux, routePermissionRequest(http.MethodGet, "http://auth.example.test/v1/branding", "", withJTI))
	if rec.Code != http.StatusOK {
		t.Fatalf("platform admin with jti bypass = %d body=%s", rec.Code, rec.Body.String())
	}

	// Public routes remain open without claims.
	rec = routeMountServe(mux, routePermissionRequest(http.MethodGet,
		"http://auth.example.test/v1/public/branding/assets/"+wave5APIV7(t), "", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("public branding asset without claims = %d body=%s", rec.Code, rec.Body.String())
	}

	routes, _ := wave5RoutesHandler(t, nil)
	publicCases := []struct {
		name, method, path, body string
		wantStatus               int
		wantContains             string
	}{
		{"public branding asset", http.MethodGet, "/v1/public/branding/assets/" + routeMountApp, "", http.StatusNotFound, ""},
		{"public tenant resolution missing host", http.MethodGet, "/v1/public/tenant-resolution", "", http.StatusBadRequest, ""},
		{"public tenant discovery removed", http.MethodPost, "/v1/public/tenant-discovery",
			`{"login":"admin@example.com","site_key":"school"}`, http.StatusForbidden, "auth.tenant_discovery.removed"},
		{"public partner entry bootstrap", http.MethodGet, "/v1/public/partner-entry/bootstrap", "", http.StatusNotFound, "auth.partner_entry.host_not_found"},
	}
	for _, tc := range publicCases {
		rec := routeMountServe(routes, routePermissionRequest(tc.method, tc.path, tc.body, nil))
		if rec.Code != tc.wantStatus {
			t.Fatalf("%s = %d want %d body=%s", tc.name, rec.Code, tc.wantStatus, rec.Body.String())
		}
		if tc.wantContains != "" && !strings.Contains(rec.Body.String(), tc.wantContains) {
			t.Fatalf("%s body missing %q: %s", tc.name, tc.wantContains, rec.Body.String())
		}
	}
}
