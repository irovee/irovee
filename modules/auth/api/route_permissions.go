package api

// Wave-5 route-level permission enforcement.
//
// Every authenticated wave-5 HTTP route requires verified claims with a
// non-empty subject (401 otherwise) and an explicit permission grant carried
// in the signed httpx.Claims permissions list (403 otherwise). Request
// headers, query parameters, and bodies are never permission authority
// sources. Handler-level tenant/platform/partner authorization checks remain
// in place as defense in depth.
//
// Platform-administrator bypass follows the signed claim contract: a token
// with platform_admin=true and a non-empty jti may bypass the route
// permission check. A platform_admin claim without jti is rejected as invalid
// (403 auth.platform_admin_invalid) instead of being trusted.
//
// Public routes under /v1/public/ (partner entry/signup/bootstrap, public
// branding assets, tenant resolution/discovery) stay unauthenticated and are
// never wrapped by these helpers.
//
// Permission codes below are Auth-owned OSS constants. They must be published
// in the EE auth policy catalog/manifest before role grants can carry them:
//   - auth.platform_admin.read / auth.platform_admin.manage
//   - auth.tenant_member.read / auth.tenant_member.manage
//   - auth.tenant_invite.read / auth.tenant_invite.manage
//   - auth.tenant_onboarding.read / auth.tenant_onboarding.manage
//   - auth.partner_admin.read / auth.partner_admin.manage
//   - auth.partner_onboarding.read / auth.partner_onboarding.manage
//   - auth.support_delegation.read / auth.support_delegation.manage
//   - auth.module_entitlement.read / auth.module_entitlement.manage
//   - auth.module_purge.read / auth.module_purge.manage
//   - auth.tenant_deletion.read / auth.tenant_deletion.manage
//   - auth.branding.read / auth.branding.manage
//   - auth.tenant_domain.read / auth.tenant_domain.manage
//   - auth.federation.read / auth.federation.manage
//   - auth.identity_connection.read / auth.identity_connection.manage
//   - auth.scim.read / auth.scim.manage
// auth.partner_onboarding.execute is already published and continues to gate
// internal partner onboarding participant routes.
//
// The protocol-public federation ceremony routes (/v1/federation/login,
// /v1/federation/start, /v1/federation/callback, /v1/federation/saml/*,
// /v1/federation/ldap/*) and credential-authenticated SCIM provisioning
// routes (/v1/scim/v2/*, /scim/v2/*) stay outside these wrappers; the
// handlers derive tenant authority from stored connection/domain/client rows,
// protocol state/assertions, or connection-bound provisioning credentials and
// fail closed on invalid state. Connection management routes under
// /v1/federation/connections, /v1/identity-connections, and SCIM admin routes
// under /v1/scim/connections are always permission-wrapped.
//
// Generated Auth CRUD list routes (GET /v1/<resource> in api.gen.go) are
// wrapped with the explicit generatedListRoutePermissions path table via
// requireGeneratedListPermission. That guard is applied by the shared auth
// route middleware so both the OSS Routes() mux and the EE tenant overlay
// enforce the same exact path to permission mapping. Public surfaces,
// Swagger docs, and method-specific wave-5 routes (including manage-only
// mutations on shared list paths) remain governed by their existing wrappers.

import (
	"net/http"
	"sort"
	"strings"

	"github.com/irovee/starter-base/httpx"
)

const (
	PermissionPlatformAdminRead   = "auth.platform_admin.read"
	PermissionPlatformAdminManage = "auth.platform_admin.manage"

	PermissionTenantMemberRead   = "auth.tenant_member.read"
	PermissionTenantMemberManage = "auth.tenant_member.manage"

	PermissionTenantInviteRead   = "auth.tenant_invite.read"
	PermissionTenantInviteManage = "auth.tenant_invite.manage"

	PermissionTenantOnboardingRead   = "auth.tenant_onboarding.read"
	PermissionTenantOnboardingManage = "auth.tenant_onboarding.manage"

	PermissionPartnerAdminRead   = "auth.partner_admin.read"
	PermissionPartnerAdminManage = "auth.partner_admin.manage"

	PermissionPartnerOnboardingRead   = "auth.partner_onboarding.read"
	PermissionPartnerOnboardingManage = "auth.partner_onboarding.manage"

	// PermissionPartnerOnboardingExecute is the existing Auth-owned
	// participant permission for internal partner onboarding service routes.
	PermissionPartnerOnboardingExecute = "auth.partner_onboarding.execute"

	PermissionSupportDelegationRead   = "auth.support_delegation.read"
	PermissionSupportDelegationManage = "auth.support_delegation.manage"

	PermissionModuleEntitlementRead   = "auth.module_entitlement.read"
	PermissionModuleEntitlementManage = "auth.module_entitlement.manage"

	PermissionModulePurgeRead   = "auth.module_purge.read"
	PermissionModulePurgeManage = "auth.module_purge.manage"

	PermissionTenantDeletionRead   = "auth.tenant_deletion.read"
	PermissionTenantDeletionManage = "auth.tenant_deletion.manage"

	PermissionBrandingRead   = "auth.branding.read"
	PermissionBrandingManage = "auth.branding.manage"

	PermissionTenantDomainRead   = "auth.tenant_domain.read"
	PermissionTenantDomainManage = "auth.tenant_domain.manage"

	PermissionFederationRead   = "auth.federation.read"
	PermissionFederationManage = "auth.federation.manage"

	PermissionIdentityConnectionRead   = "auth.identity_connection.read"
	PermissionIdentityConnectionManage = "auth.identity_connection.manage"

	PermissionSCIMRead   = "auth.scim.read"
	PermissionSCIMManage = "auth.scim.manage"

	// Generated Auth CRUD list route read permissions. Existing catalog
	// read permissions are reused for generated list resources so the
	// App catalog stays within its exact-string wire budget.
	PermissionAccountRead                      = "auth.account.read"
	PermissionAccountSecurity                  = "auth.account.security"
	PermissionApiKeyRead                       = "auth.api_key.read"
	PermissionApplicationRead                  = "auth.application.read"
	PermissionAuditRead                        = "auth.audit.read"
	PermissionAuthorizationPolicyRead          = "auth.authorization_policy.read"
	PermissionAuthorizationVersionRead         = "auth.authorization_version.read"
	PermissionClientRead                       = "auth.client.read"
	PermissionConsentRead                      = "auth.consent.read"
	PermissionDataSharingPolicyDefinitionRead  = "auth.data_sharing_policy_definition.read"
	PermissionInvitationRead                   = "auth.invitation.read"
	PermissionJwtKeyRead                       = "auth.jwt_key.read"
	PermissionLegalEntityRead                  = "auth.legal_entity.read"
	PermissionMfaPolicyRead                    = "auth.mfa_policy.read"
	PermissionModuleRead                       = "auth.module.read"
	PermissionOrganizationRead                 = "auth.organization.read"
	PermissionOrganizationalUnitRead           = "auth.organizational_unit.read"
	PermissionPartnerCustomerRead              = "auth.partner_customer.read"
	PermissionPermissionCatalogRead            = "auth.permission_catalog.read"
	PermissionPrincipalRoleScopeAssignmentRead = "auth.principal_role_scope_assignment.read"
	PermissionRbacRead                         = "auth.rbac.read"
	PermissionRegionalSettingsRead             = "auth.regional_settings.read"
	PermissionRoleRead                         = "auth.role.read"
	PermissionRolePermissionGrantRead          = "auth.role_permission_grant.read"
	PermissionScopeRead                        = "auth.scope.read"
	PermissionScopeHierarchyClosureRead        = "auth.scope_hierarchy_closure.read"
	PermissionScopeNodeRead                    = "auth.scope_node.read"
	PermissionSessionAdmin                     = "auth.session.admin"
	PermissionTenantRead                       = "auth.tenant.read"
)

func writeRoutePermissionError(w http.ResponseWriter, status int, code, message string) {
	tmWriteError(w, status, code, message)
}

// checkRoutePermission enforces verified subject plus required permission
// from request-context claims. Empty required permissions fail closed.
func checkRoutePermission(w http.ResponseWriter, r *http.Request, required string) bool {
	if r == nil {
		writeRoutePermissionError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return false
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		writeRoutePermissionError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return false
	}
	if claims.PlatformAdmin {
		if strings.TrimSpace(claims.ID) == "" {
			writeRoutePermissionError(w, http.StatusForbidden, "auth.platform_admin_invalid", "platform admin token requires jti")
			return false
		}
		return true
	}
	required = strings.TrimSpace(required)
	if required == "" {
		writeRoutePermissionError(w, http.StatusForbidden, "auth.permission_denied", "required permission is not configured")
		return false
	}
	if !httpx.PermissionInList(claims.Permissions, required) {
		writeRoutePermissionError(w, http.StatusForbidden, "auth.permission_denied", "missing required permission")
		return false
	}
	return true
}

// requireRoutePermission wraps next with a verified-subject + permission
// check for one explicit permission code.
func requireRoutePermission(permission string, next http.HandlerFunc) http.HandlerFunc {
	if next == nil {
		next = http.NotFound
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if !checkRoutePermission(w, r, permission) {
			return
		}
		next(w, r)
	}
}

// requireRoutePermissionByMethod wraps a multi-method handler that mixes read
// and mutation methods. GET/HEAD require readPermission; every other method
// requires managePermission (fail closed for unmapped mutations).
func requireRoutePermissionByMethod(readPermission, managePermission string, next http.HandlerFunc) http.HandlerFunc {
	if next == nil {
		next = http.NotFound
	}
	return func(w http.ResponseWriter, r *http.Request) {
		permission := managePermission
		if r != nil && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			permission = readPermission
		}
		if !checkRoutePermission(w, r, permission) {
			return
		}
		next(w, r)
	}
}

// generatedListRoutePermissions is the explicit exact-path permission table
// for the generated Auth CRUD list endpoints in api.gen.go (GET/HEAD
// /v1/<resource>). Every generated list path has exactly one entry and maps
// to an existing code-owned Auth catalog permission; related resources reuse
// the narrowest existing read permission so the App catalog remains within
// its exact-string wire budget.
var generatedListRoutePermissions = map[string]string{
	"/v1/access-tokens":                          PermissionSessionAdmin,
	"/v1/accounts":                               PermissionAccountRead,
	"/v1/account-identifiers":                    PermissionAccountRead,
	"/v1/account-preferences":                    PermissionAccountRead,
	"/v1/api-keys":                               PermissionApiKeyRead,
	"/v1/app-custom-permission-definitions":      PermissionApplicationRead,
	"/v1/app-identities":                         PermissionApplicationRead,
	"/v1/app-identity-domains":                   PermissionApplicationRead,
	"/v1/app-identity-operations":                PermissionApplicationRead,
	"/v1/app-module-entitlements":                PermissionModuleEntitlementRead,
	"/v1/app-product-bindings":                   PermissionApplicationRead,
	"/v1/applications":                           PermissionApplicationRead,
	"/v1/application-memberships":                PermissionApplicationRead,
	"/v1/authentication-challenges":              PermissionAccountSecurity,
	"/v1/authenticators":                         PermissionAccountSecurity,
	"/v1/authorization-codes":                    PermissionSessionAdmin,
	"/v1/authorization-scope-versions":           PermissionAuthorizationVersionRead,
	"/v1/authorization-transactions":             PermissionAuthorizationPolicyRead,
	"/v1/blocked-identifiers":                    PermissionAccountSecurity,
	"/v1/brand-assets":                           PermissionBrandingRead,
	"/v1/brand-base-domains":                     PermissionBrandingRead,
	"/v1/brand-profiles":                         PermissionBrandingRead,
	"/v1/brand-profile-versions":                 PermissionBrandingRead,
	"/v1/breached-credential-events":             PermissionAccountSecurity,
	"/v1/clients":                                PermissionClientRead,
	"/v1/client-grants":                          PermissionClientRead,
	"/v1/client-grant-scopes":                    PermissionClientRead,
	"/v1/client-grant-types":                     PermissionClientRead,
	"/v1/client-logout-uriss":                    PermissionClientRead,
	"/v1/client-redirect-uriss":                  PermissionClientRead,
	"/v1/client-scopes":                          PermissionClientRead,
	"/v1/client-secrets":                         PermissionClientRead,
	"/v1/client-settings":                        PermissionClientRead,
	"/v1/client-tenant-bindings":                 PermissionClientRead,
	"/v1/client-web-origins":                     PermissionClientRead,
	"/v1/connections":                            PermissionFederationRead,
	"/v1/connection-clients":                     PermissionFederationRead,
	"/v1/connection-domains":                     PermissionFederationRead,
	"/v1/consent-grants":                         PermissionConsentRead,
	"/v1/csrf-tokens":                            PermissionSessionAdmin,
	"/v1/custom-field-registry-definitions":      PermissionApplicationRead,
	"/v1/custom-field-registry-versions":         PermissionApplicationRead,
	"/v1/custom-lookup-option-registries":        PermissionApplicationRead,
	"/v1/data-sharing-policy-definitions":        PermissionDataSharingPolicyDefinitionRead,
	"/v1/device-codes":                           PermissionSessionAdmin,
	"/v1/federated-identities":                   PermissionFederationRead,
	"/v1/groups":                                 PermissionRbacRead,
	"/v1/group-memberships":                      PermissionRbacRead,
	"/v1/identity-connections":                   PermissionIdentityConnectionRead,
	"/v1/identity-realms":                        PermissionApplicationRead,
	"/v1/ip-risk-states":                         PermissionAccountSecurity,
	"/v1/jwt-signing-keys":                       PermissionJwtKeyRead,
	"/v1/legal-entities":                         PermissionLegalEntityRead,
	"/v1/login-attempts":                         PermissionAuditRead,
	"/v1/membership-invitations":                 PermissionInvitationRead,
	"/v1/mfa-policies":                           PermissionMfaPolicyRead,
	"/v1/mobile-codes":                           PermissionAccountSecurity,
	"/v1/module-dependencies":                    PermissionModuleRead,
	"/v1/module-entitlement-histories":           PermissionModuleEntitlementRead,
	"/v1/module-permission-definitions":          PermissionModuleRead,
	"/v1/module-purge-event-inboxs":              PermissionModulePurgeRead,
	"/v1/module-purge-jobs":                      PermissionModulePurgeRead,
	"/v1/module-purge-terminal-evidences":        PermissionModulePurgeRead,
	"/v1/organizations":                          PermissionOrganizationRead,
	"/v1/organization-connections":               PermissionOrganizationRead,
	"/v1/organization-invitations":               PermissionOrganizationRead,
	"/v1/organization-members":                   PermissionOrganizationRead,
	"/v1/organization-member-roles":              PermissionOrganizationRead,
	"/v1/organization-unit-relationships":        PermissionOrganizationalUnitRead,
	"/v1/organizational-units":                   PermissionOrganizationalUnitRead,
	"/v1/partner-customer-continuity-operations": PermissionPartnerCustomerRead,
	"/v1/partner-entry-challenges":               PermissionPartnerAdminRead,
	"/v1/partner-login-handoffs":                 PermissionPartnerAdminRead,
	"/v1/partner-memberships":                    PermissionPartnerAdminRead,
	"/v1/partner-onboarding-runs":                PermissionPartnerOnboardingRead,
	"/v1/partner-public-signups":                 PermissionPartnerCustomerRead,
	"/v1/partner-signup-sessions":                PermissionPartnerCustomerRead,
	"/v1/password-histories":                     PermissionAccountSecurity,
	"/v1/password-policies":                      PermissionAccountSecurity,
	"/v1/password-reset-tokens":                  PermissionAccountSecurity,
	"/v1/permission-catalog-versions":            PermissionPermissionCatalogRead,
	"/v1/platform-memberships":                   PermissionPlatformAdminRead,
	"/v1/platform-modules":                       PermissionModuleRead,
	"/v1/principal-role-scope-assignments":       PermissionPrincipalRoleScopeAssignmentRead,
	"/v1/provisioning-runs":                      PermissionModuleEntitlementRead,
	"/v1/provisioning-step-receipts":             PermissionAuditRead,
	"/v1/refresh-families":                       PermissionSessionAdmin,
	"/v1/refresh-tokens":                         PermissionSessionAdmin,
	"/v1/resource-servers":                       PermissionClientRead,
	"/v1/resource-server-scopes":                 PermissionClientRead,
	"/v1/review-event-dead-letters":              PermissionAuditRead,
	"/v1/roles":                                  PermissionRoleRead,
	"/v1/role-permission-grants":                 PermissionRolePermissionGrantRead,
	"/v1/saga-commands":                          PermissionAuditRead,
	"/v1/saga-histories":                         PermissionAuditRead,
	"/v1/saga-runs":                              PermissionAuditRead,
	"/v1/saga-steps":                             PermissionAuditRead,
	"/v1/scopes":                                 PermissionScopeRead,
	"/v1/scope-hierarchy-closures":               PermissionScopeHierarchyClosureRead,
	"/v1/scope-nodes":                            PermissionScopeNodeRead,
	"/v1/security-events":                        PermissionAuditRead,
	"/v1/sessions":                               PermissionSessionAdmin,
	"/v1/session-clients":                        PermissionSessionAdmin,
	"/v1/support-delegated-sessions":             PermissionSupportDelegationRead,
	"/v1/support-delegation-grants":              PermissionSupportDelegationRead,
	"/v1/tenants":                                PermissionTenantRead,
	"/v1/tenant-deletion-requests":               PermissionTenantDeletionRead,
	"/v1/tenant-domains":                         PermissionTenantDomainRead,
	"/v1/tenant-memberships":                     PermissionTenantMemberRead,
	"/v1/tenant-module-entitlements":             PermissionModuleEntitlementRead,
	"/v1/tenant-regional-settings":               PermissionRegionalSettingsRead,
	"/v1/tenant-user-invites":                    PermissionTenantInviteRead,
	"/v1/verification-codes":                     PermissionAccountSecurity,
}

// GeneratedListPermissionForPath returns the explicit read permission for a
// generated Auth CRUD list path. Unknown paths return ("", false).
func GeneratedListPermissionForPath(path string) (string, bool) {
	permission, ok := generatedListRoutePermissions[strings.TrimSpace(path)]
	return permission, ok
}

// GeneratedListPermissions returns the sorted, deduplicated permission codes
// required by the generated Auth CRUD list route table.
func GeneratedListPermissions() []string {
	set := make(map[string]struct{}, len(generatedListRoutePermissions))
	for _, permission := range generatedListRoutePermissions {
		if permission != "" {
			set[permission] = struct{}{}
		}
	}
	permissions := make([]string, 0, len(set))
	for permission := range set {
		permissions = append(permissions, permission)
	}
	sort.Strings(permissions)
	return permissions
}

// requireGeneratedListPermission wraps generated Auth CRUD list dispatch with
// the explicit path permission table. Only GET/HEAD requests to mapped list
// paths are guarded; OPTIONS preflight, public routes, Swagger docs, and
// method-specific wave-5 mutations/subroutes pass through to their existing
// handlers. Missing verified subject -> 401; missing exact permission -> 403;
// platform_admin without jti -> 403 auth.platform_admin_invalid.
func requireGeneratedListPermission(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r == nil {
			writeRoutePermissionError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			next.ServeHTTP(w, r)
			return
		}
		permission, ok := generatedListRoutePermissions[r.URL.Path]
		if !ok {
			next.ServeHTTP(w, r)
			return
		}
		if !checkRoutePermission(w, r, permission) {
			return
		}
		next.ServeHTTP(w, r)
	})
}

// wave5RoutePermissionRule is one explicit method + path pattern permission
// mapping. Pattern segments wrapped in {braces} match one non-empty path
// segment; a trailing slash matches any subroute under that prefix.
type wave5RoutePermissionRule struct {
	Method     string
	Pattern    string
	Permission string
	Public     bool
}

// wave5RoutePermissionTable is the explicit mapping used by the optional
// catch-all route permission wrapper and by permission documentation/tests.
// The individual Mount* methods wrap every route with the same permissions.
var wave5RoutePermissionTable = []wave5RoutePermissionRule{
	// Public surfaces stay open.
	{Method: "", Pattern: "/v1/public/", Public: true},
	// Federation login ceremony start/callback are protocol-public; handlers
	// derive tenant authority from stored connection/domain/client rows and
	// fail closed on bad state/redirects. Connection management stays closed.
	{Method: http.MethodPost, Pattern: "/v1/federation/login", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/start", Public: true},
	{Method: http.MethodGet, Pattern: "/v1/federation/callback", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/callback", Public: true},
	// SAML SP login start/ACS and LDAP directory login are protocol-public;
	// adapters enforce feature flags, allowlists, state/assertion/credential
	// validation, and derive authority only from stored rows.
	{Method: http.MethodPost, Pattern: "/v1/federation/saml/login", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/saml/start", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/saml/acs", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/ldap/login", Public: true},
	{Method: http.MethodPost, Pattern: "/v1/federation/ldap/authenticate", Public: true},
	// SCIM provisioning routes authenticate a connection-bound provisioning
	// credential in the handler; they are not session/permission routes.
	{Method: "", Pattern: "/v1/scim/v2/", Public: true},
	{Method: "", Pattern: "/scim/v2/", Public: true},

	// Platform administration.
	{Method: http.MethodGet, Pattern: "/v1/platform-admin-invites", Permission: PermissionPlatformAdminRead},
	{Method: http.MethodPost, Pattern: "/v1/platform-admin-invites", Permission: PermissionPlatformAdminManage},
	{Method: http.MethodPost, Pattern: "/v1/platform-admin-invites/accept", Permission: PermissionPlatformAdminManage},
	{Method: http.MethodPost, Pattern: "/v1/platform-admin-invites/{id}/revoke", Permission: PermissionPlatformAdminManage},
	{Method: http.MethodGet, Pattern: "/v1/platform-admins", Permission: PermissionPlatformAdminRead},
	{Method: http.MethodPost, Pattern: "/v1/platform-admins/{id}/revoke", Permission: PermissionPlatformAdminManage},

	// Tenant members.
	{Method: http.MethodGet, Pattern: "/v1/tenant-members", Permission: PermissionTenantMemberRead},
	{Method: http.MethodPost, Pattern: "/v1/tenant-members", Permission: PermissionTenantMemberManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-members/{id}/remove", Permission: PermissionTenantMemberManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-members/{id}/suspend", Permission: PermissionTenantMemberManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-members/{id}/role", Permission: PermissionTenantMemberManage},

	// Tenant invites.
	{Method: http.MethodGet, Pattern: "/v1/tenant-invites", Permission: PermissionTenantInviteRead},
	{Method: http.MethodPost, Pattern: "/v1/tenant-invites", Permission: PermissionTenantInviteManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-invites/accept", Permission: PermissionTenantInviteManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-invites/{id}/revoke", Permission: PermissionTenantInviteManage},

	// Tenant onboarding basics.
	{Method: http.MethodGet, Pattern: "/v1/tenant-onboarding", Permission: PermissionTenantOnboardingRead},
	{Method: http.MethodPut, Pattern: "/v1/tenant-onboarding/organization", Permission: PermissionTenantOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-onboarding/organization", Permission: PermissionTenantOnboardingManage},
	{Method: http.MethodPut, Pattern: "/v1/tenant-onboarding/legal-entity", Permission: PermissionTenantOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-onboarding/legal-entity", Permission: PermissionTenantOnboardingManage},
	{Method: http.MethodPut, Pattern: "/v1/tenant-onboarding/regional-settings", Permission: PermissionTenantOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-onboarding/regional-settings", Permission: PermissionTenantOnboardingManage},

	// Partner administration.
	{Method: http.MethodGet, Pattern: "/v1/partners", Permission: PermissionPartnerAdminRead},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/admin-invites", Permission: PermissionPartnerAdminManage},
	{Method: http.MethodGet, Pattern: "/v1/partner-admin-invites", Permission: PermissionPartnerAdminRead},
	{Method: http.MethodPost, Pattern: "/v1/partner-admin-invites", Permission: PermissionPartnerAdminManage},
	{Method: http.MethodPost, Pattern: "/v1/partner-admin-invites/accept", Permission: PermissionPartnerAdminManage},
	{Method: http.MethodPost, Pattern: "/v1/partner-admin-invites/{id}/revoke", Permission: PermissionPartnerAdminManage},
	{Method: http.MethodPost, Pattern: "/v1/partner-admins/{id}/revoke", Permission: PermissionPartnerAdminManage},

	// Partner onboarding + continuity.
	{Method: http.MethodGet, Pattern: "/v1/platform/partner-onboardings", Permission: PermissionPartnerOnboardingRead},
	{Method: http.MethodPost, Pattern: "/v1/platform/partner-onboardings", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodGet, Pattern: "/v1/platform/partner-onboardings/{id}", Permission: PermissionPartnerOnboardingRead},
	{Method: http.MethodPatch, Pattern: "/v1/platform/partner-onboardings/{id}", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/platform/partner-onboardings/{id}/submit", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/platform/partner-onboardings/{id}/retry", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/platform/partner-onboardings/{id}/cancel", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodPost, Pattern: "/v1/internal/partner-onboardings/{id}/readiness", Permission: PermissionPartnerOnboardingExecute},
	{Method: http.MethodPost, Pattern: "/v1/internal/partner-onboardings/{id}/control-plane", Permission: PermissionPartnerOnboardingExecute},
	{Method: http.MethodPost, Pattern: "/v1/internal/partner-customers/continuity", Permission: PermissionPartnerOnboardingManage},
	{Method: http.MethodGet, Pattern: "/v1/internal/partner-customers/continuity/{id}", Permission: PermissionPartnerOnboardingRead},

	// Support delegation.
	{Method: http.MethodPost, Pattern: "/v1/support-delegation-grants", Permission: PermissionSupportDelegationManage},
	{Method: http.MethodGet, Pattern: "/v1/support-delegation-grants", Permission: PermissionSupportDelegationRead},
	{Method: http.MethodGet, Pattern: "/v1/support-delegation-grants/{id}", Permission: PermissionSupportDelegationRead},
	{Method: http.MethodPost, Pattern: "/v1/support-delegation-grants/{id}/sessions", Permission: PermissionSupportDelegationManage},
	{Method: http.MethodPost, Pattern: "/v1/support-delegation-grants/{id}/revoke", Permission: PermissionSupportDelegationManage},

	// Module entitlements.
	{Method: http.MethodGet, Pattern: "/v1/modules/catalog", Permission: PermissionModuleEntitlementRead},
	{Method: http.MethodGet, Pattern: "/v1/modules/effective", Permission: PermissionModuleEntitlementRead},
	{Method: http.MethodGet, Pattern: "/v1/modules", Permission: PermissionModuleEntitlementRead},
	{Method: http.MethodPost, Pattern: "/v1/modules/{moduleKey}/{action}", Permission: PermissionModuleEntitlementManage},
	{Method: http.MethodGet, Pattern: "/v1/app/modules", Permission: PermissionModuleEntitlementRead},
	{Method: http.MethodPut, Pattern: "/v1/app/modules/{moduleKey}", Permission: PermissionModuleEntitlementManage},
	{Method: http.MethodGet, Pattern: "/v1/app/deletion-policy", Permission: PermissionModuleEntitlementRead},
	{Method: http.MethodPut, Pattern: "/v1/app/deletion-policy", Permission: PermissionModuleEntitlementManage},

	// Module purge jobs.
	{Method: http.MethodPost, Pattern: "/v1/module-purge-jobs", Permission: PermissionModulePurgeManage},
	{Method: http.MethodGet, Pattern: "/v1/module-purge-jobs", Permission: PermissionModulePurgeRead},
	{Method: http.MethodGet, Pattern: "/v1/module-purge-jobs/{id}", Permission: PermissionModulePurgeRead},
	{Method: http.MethodPost, Pattern: "/v1/module-purge-jobs/{id}/cancel", Permission: PermissionModulePurgeManage},
	{Method: http.MethodPost, Pattern: "/v1/module-purge-jobs/{id}/retry", Permission: PermissionModulePurgeManage},
	{Method: http.MethodGet, Pattern: "/v1/module-purge-jobs/{id}/events", Permission: PermissionModulePurgeRead},
	{Method: http.MethodGet, Pattern: "/v1/module-purge-jobs/{id}/terminal-evidence", Permission: PermissionModulePurgeRead},
	{Method: http.MethodPost, Pattern: "/v1/module-purge-events", Permission: PermissionModulePurgeManage},
	{Method: http.MethodPost, Pattern: "/v1/module-purge-events/terminal", Permission: PermissionModulePurgeManage},
	{Method: http.MethodPost, Pattern: "/v1/module-purge-events/inbox", Permission: PermissionModulePurgeManage},

	// Tenant deletion lifecycle.
	{Method: http.MethodPost, Pattern: "/v1/tenant-deletion-requests", Permission: PermissionTenantDeletionManage},
	{Method: http.MethodGet, Pattern: "/v1/tenant-deletion-request", Permission: PermissionTenantDeletionRead},
	{Method: http.MethodPost, Pattern: "/v1/tenant-deletion-request/restore", Permission: PermissionTenantDeletionManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-deletion-request/cancel", Permission: PermissionTenantDeletionManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-deletion-request/retry", Permission: PermissionTenantDeletionManage},
	{Method: http.MethodPost, Pattern: "/v1/tenant-deletion-request/execute", Permission: PermissionTenantDeletionManage},

	// Branding administration (public assets stay under /v1/public/).
	{Method: http.MethodGet, Pattern: "/v1/branding", Permission: PermissionBrandingRead},
	{Method: http.MethodPut, Pattern: "/v1/branding/draft", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/publish", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/restore-inherited", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/assets", Permission: PermissionBrandingManage},
	{Method: http.MethodGet, Pattern: "/v1/partners/{id}/branding", Permission: PermissionBrandingRead},
	{Method: http.MethodPut, Pattern: "/v1/partners/{id}/branding/draft", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/publish", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/assets", Permission: PermissionBrandingManage},
	{Method: http.MethodGet, Pattern: "/v1/branding/base-domains", Permission: PermissionBrandingRead},
	{Method: http.MethodPost, Pattern: "/v1/branding/base-domains", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/base-domains/{id}/verify", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/base-domains/{id}/rotate-challenge", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/branding/base-domains/{id}/disable", Permission: PermissionBrandingManage},
	{Method: http.MethodGet, Pattern: "/v1/partners/{id}/branding/base-domains", Permission: PermissionBrandingRead},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/base-domains", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/base-domains/{domainID}/verify", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/base-domains/{domainID}/rotate-challenge", Permission: PermissionBrandingManage},
	{Method: http.MethodPost, Pattern: "/v1/partners/{id}/branding/base-domains/{domainID}/disable", Permission: PermissionBrandingManage},
	{Method: http.MethodGet, Pattern: "/v1/internal/partner-branding-domains/{domainID}/evidence", Permission: PermissionBrandingRead},
	{Method: http.MethodGet, Pattern: "/v1/internal/partner-branding-domains:resolve-evidence", Permission: PermissionBrandingRead},

	// Tenant-domain management (public resolution/discovery stay under /v1/public/).
	{Method: http.MethodGet, Pattern: "/v1/domain-management/base-domains/effective", Permission: PermissionTenantDomainRead},
	{Method: http.MethodGet, Pattern: "/v1/domain-management/tenant-domains", Permission: PermissionTenantDomainRead},
	{Method: http.MethodPost, Pattern: "/v1/domain-management/tenant-domains/custom", Permission: PermissionTenantDomainManage},
	{Method: http.MethodPost, Pattern: "/v1/domain-management/tenant-domains/{id}/verify", Permission: PermissionTenantDomainManage},
	{Method: http.MethodPost, Pattern: "/v1/domain-management/tenant-domains/{id}/set-primary", Permission: PermissionTenantDomainManage},
	{Method: http.MethodPost, Pattern: "/v1/domain-management/tenant-domains/{id}/disable", Permission: PermissionTenantDomainManage},

	// Federation provider connection administration. Reads require
	// auth.federation.read; every mutation requires auth.federation.manage.
	{Method: http.MethodGet, Pattern: "/v1/federation/connections", Permission: PermissionFederationRead},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections", Permission: PermissionFederationManage},
	{Method: http.MethodGet, Pattern: "/v1/federation/connections/{id}", Permission: PermissionFederationRead},
	{Method: http.MethodPatch, Pattern: "/v1/federation/connections/{id}", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/enable", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/disable", Permission: PermissionFederationManage},
	{Method: http.MethodGet, Pattern: "/v1/federation/connections/{id}/clients", Permission: PermissionFederationRead},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/clients", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/clients/{clientID}/enable", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/clients/{clientID}/disable", Permission: PermissionFederationManage},
	{Method: http.MethodDelete, Pattern: "/v1/federation/connections/{id}/clients/{clientID}", Permission: PermissionFederationManage},
	{Method: http.MethodGet, Pattern: "/v1/federation/connections/{id}/domains", Permission: PermissionFederationRead},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/domains", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/domains/{domainID}/verify", Permission: PermissionFederationManage},
	{Method: http.MethodPost, Pattern: "/v1/federation/connections/{id}/domains/{domainID}/revoke", Permission: PermissionFederationManage},
	{Method: http.MethodDelete, Pattern: "/v1/federation/connections/{id}/domains/{domainID}", Permission: PermissionFederationManage},

	// Identity connection administration. Reads require
	// auth.identity_connection.read; every mutation requires
	// auth.identity_connection.manage.
	{Method: http.MethodGet, Pattern: "/v1/identity-connections", Permission: PermissionIdentityConnectionRead},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodGet, Pattern: "/v1/identity-connections/{id}", Permission: PermissionIdentityConnectionRead},
	{Method: http.MethodPatch, Pattern: "/v1/identity-connections/{id}", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections/{id}/enable", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections/{id}/disable", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodGet, Pattern: "/v1/identity-connections/{id}/domains", Permission: PermissionIdentityConnectionRead},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections/{id}/domains", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections/{id}/domains/{domainID}/verify", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodPost, Pattern: "/v1/identity-connections/{id}/domains/{domainID}/revoke", Permission: PermissionIdentityConnectionManage},
	{Method: http.MethodDelete, Pattern: "/v1/identity-connections/{id}/domains/{domainID}", Permission: PermissionIdentityConnectionManage},

	// SCIM connection configuration and provisioning-credential lifecycle.
	// Reads require auth.scim.read; every mutation requires auth.scim.manage.
	{Method: http.MethodGet, Pattern: "/v1/scim/connections/{connectionID}", Permission: PermissionSCIMRead},
	{Method: http.MethodPut, Pattern: "/v1/scim/connections/{connectionID}", Permission: PermissionSCIMManage},
	{Method: http.MethodPost, Pattern: "/v1/scim/connections/{connectionID}/rotate-credential", Permission: PermissionSCIMManage},
	{Method: http.MethodPost, Pattern: "/v1/scim/connections/{connectionID}/revoke-credential", Permission: PermissionSCIMManage},
}

func normalizeRoutePermissionMethod(method string) string {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == http.MethodHead {
		return http.MethodGet
	}
	return method
}

func wave5RoutePatternMatches(pattern, path string) bool {
	pattern = strings.TrimSpace(pattern)
	path = strings.TrimSpace(path)
	if pattern == "" {
		return false
	}
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(path, pattern)
	}
	pSegs := strings.Split(strings.Trim(pattern, "/"), "/")
	pathSegs := strings.Split(strings.Trim(path, "/"), "/")
	if len(pSegs) != len(pathSegs) {
		return false
	}
	for i := range pSegs {
		seg := pSegs[i]
		if strings.HasPrefix(seg, "{") && strings.HasSuffix(seg, "}") {
			if strings.TrimSpace(pathSegs[i]) == "" {
				return false
			}
			continue
		}
		if seg != pathSegs[i] {
			return false
		}
	}
	return true
}

// wave5RoutePermissionFor resolves the explicit mapping for a request.
func wave5RoutePermissionFor(method, path string) (permission string, public bool, found bool) {
	method = normalizeRoutePermissionMethod(method)
	for _, rule := range wave5RoutePermissionTable {
		if rule.Method != "" && normalizeRoutePermissionMethod(rule.Method) != method {
			continue
		}
		if !wave5RoutePatternMatches(rule.Pattern, path) {
			continue
		}
		return rule.Permission, rule.Public, true
	}
	return "", false, false
}

func isMutatingHTTPMethod(method string) bool {
	switch strings.ToUpper(strings.TrimSpace(method)) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	default:
		return true
	}
}

// requireWave5RouteAccess is an optional catch-all wrapper over the explicit
// wave5RoutePermissionTable. Public routes pass through; mapped routes require
// the mapped permission; unmapped mutating routes fail closed with 403 so a
// newly added mutation cannot accidentally serve without an explicit gate.
func requireWave5RouteAccess(next http.Handler) http.Handler {
	if next == nil {
		next = http.NotFoundHandler()
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		permission, public, found := wave5RoutePermissionFor(r.Method, r.URL.Path)
		if !found {
			if isMutatingHTTPMethod(r.Method) {
				writeRoutePermissionError(w, http.StatusForbidden, "auth.permission_denied", "route permission is not configured")
				return
			}
			next.ServeHTTP(w, r)
			return
		}
		if public {
			next.ServeHTTP(w, r)
			return
		}
		if !checkRoutePermission(w, r, permission) {
			return
		}
		next.ServeHTTP(w, r)
	})
}
