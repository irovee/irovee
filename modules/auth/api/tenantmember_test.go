package api_test

// Pilot platform-admin, tenant-member, tenant-invite, and tenant-onboarding
// HTTP proofs: strict JSON/authority rejection (tenant_id payload/query),
// fail-closed platform admin context, invite lifecycle, and cross-tenant
// denial through the MountPlatformAdmin / MountTenantMember /
// MountTenantInvite / MountTenantOnboarding route surfaces.

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/irovee/starter-base/httpx"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	tmAPISecret    = "tm-api-test-secret"
	tmAPIRealm     = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c61"
	tmAPIApp       = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b61"
	tmAPITenantA   = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a61"
	tmAPITenantB   = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a62"
	tmAPIAdminA    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d61"
	tmAPIAdminB    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d62"
	tmAPIMember    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d63"
	tmAPIUser      = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d64"
	tmAPIInvitee   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d65"
	tmAPIPlatform  = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d66"
	tmAPIPlatGuest = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d67"
	tmAPIService   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d68"
)

func tmAPIPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
		t.Fatal(err)
	}
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func seedTMAPIBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool, now time.Time) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed tm api: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.example.test', 'TM API Realm', 'example.test', 'TM API Realm', 'tm-api-realm', 'active', $2::uuid, $2::uuid)`,
		tmAPIRealm, tmAPIAdminA)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'TM API App', 'tm-api-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		tmAPIApp, tmAPIRealm, tmAPIAdminA)
	exec(`INSERT INTO auth.tenants (id, name, slug, description, app_id, active, created_by, updated_by)
		VALUES ($1::uuid, 'TM Tenant A', 'tm-tenant-a', 'First tenant', $3::uuid, true, $4, $4),
		       ($2::uuid, 'TM Tenant B', 'tm-tenant-b', 'Second tenant', $3::uuid, true, $4, $4)`,
		tmAPITenantA, tmAPITenantB, tmAPIApp, tmAPIAdminA)
	for _, tenantID := range []string{tmAPITenantA, tmAPITenantB} {
		for _, role := range []string{"owner", "admin", "member"} {
			exec(`INSERT INTO auth.roles (id, tenant_id, name, is_managed)
				VALUES (gen_random_uuid(), $1::uuid, $2, true)`, tenantID, role)
		}
	}
	for _, accountID := range []string{
		tmAPIAdminA, tmAPIAdminB, tmAPIMember, tmAPIUser, tmAPIInvitee,
		tmAPIPlatform, tmAPIPlatGuest, tmAPIService,
	} {
		exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, accountID, tmAPIRealm)
	}
	for _, ident := range []struct{ AccountID, Email string }{
		{tmAPIAdminA, "admin-a@example.com"},
		{tmAPIAdminB, "admin-b@example.com"},
		{tmAPIMember, "member@example.com"},
		{tmAPIUser, "user@example.com"},
		{tmAPIInvitee, "newapi@example.com"},
		{tmAPIPlatform, "platform@example.com"},
		{tmAPIPlatGuest, "platform-guest@example.com"},
		{tmAPIService, "service@example.com"},
	} {
		exec(`INSERT INTO auth.account_identifiers
			(id, account_id, realm_id, identifier_type, normalized_hash, display_value_encrypted, status, created_by, updated_by)
			VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'email', $3, 'sealed', 'verified', $1::uuid, $1::uuid)`,
			ident.AccountID, tmAPIRealm, ceremony.HashAccountIdentifier(tmAPISecret, ident.Email))
	}
	insertTenantMembership := func(tenantID, accountID, status, role string) {
		t.Helper()
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO auth.tenant_memberships
			(id, tenant_id, account_id, status, membership_version, accepted_at, created_at, updated_at, created_by, updated_by)
			VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, 1, $4, $4, $4, $5::uuid, $5::uuid)
			RETURNING id::text`, tenantID, accountID, status, now, tmAPIAdminA).Scan(&id); err != nil {
			t.Fatalf("insert tenant membership: %v", err)
		}
		if role != "" {
			exec(`INSERT INTO auth.principal_role_scope_assignments
				(id, tenant_id, app_id, principal_type, principal_id, role_id, effect,
				 scope_type, scope_node_id, include_descendants, status, authorization_version,
				 created_at, updated_at, created_by, updated_by)
				SELECT gen_random_uuid(), $1::uuid, $2::uuid, 'account', $3::uuid, r.id, 'allow',
				 'tenant', $1::uuid, false, 'active', 1, $4, $4, 'seed', 'seed'
				FROM auth.roles r WHERE r.tenant_id = $1::uuid AND lower(r.name) = $5`,
				tenantID, tmAPIApp, accountID, now, role)
		}
	}
	insertTenantMembership(tmAPITenantA, tmAPIAdminA, "active", "owner")
	insertTenantMembership(tmAPITenantB, tmAPIAdminB, "active", "owner")
	insertTenantMembership(tmAPITenantA, tmAPIMember, "active", "member")
	exec(`INSERT INTO auth.platform_memberships
		(id, principal_type, principal_id, email, status, activated_at, created_at, updated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), 'user', $1::uuid, 'platform@example.com', 'active', $2, $2, $2, 'seed', 'seed')`,
		tmAPIPlatform, now)
	exec(`INSERT INTO auth.platform_memberships
		(id, principal_type, principal_id, email, status, activated_at, created_at, updated_at, created_by, updated_by)
		VALUES (gen_random_uuid(), 'service_client', $1::uuid, 'service@example.com', 'active', $2, $2, $2, 'seed', 'seed')`,
		tmAPIService, now)
}

func tmAPIWithClaims(req *http.Request, tenantID, subject string, platformAdmin bool) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: tmAPIApp, RealmID: tmAPIRealm,
		ScopeType: "tenant", PlatformAdmin: platformAdmin,
		Permissions: wave5AllRoutePermissions(),
	}
	claims.Subject = subject
	if tenantID == "" {
		claims.ScopeType = "app"
	}
	if platformAdmin {
		claims.ID = "tm-api-test-jti"
	}
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func tmAPIServe(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func tmAPIDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

type tmAPIAuditRecorder struct {
	padminEvents     []ceremony.PlatformAdminAuditEvent
	memberEvents     []ceremony.TenantMemberAuditEvent
	inviteEvents     []ceremony.TenantInviteAuditEvent
	onboardingEvents []ceremony.TenantOnboardingAuditEvent
}

func (r *tmAPIAuditRecorder) RecordPlatformAdminMutation(_ context.Context, e ceremony.PlatformAdminAuditEvent) error {
	r.padminEvents = append(r.padminEvents, e)
	return nil
}

func (r *tmAPIAuditRecorder) RecordTenantMemberMutation(_ context.Context, e ceremony.TenantMemberAuditEvent) error {
	r.memberEvents = append(r.memberEvents, e)
	return nil
}

func (r *tmAPIAuditRecorder) RecordTenantInviteMutation(_ context.Context, e ceremony.TenantInviteAuditEvent) error {
	r.inviteEvents = append(r.inviteEvents, e)
	return nil
}

func (r *tmAPIAuditRecorder) RecordTenantOnboardingMutation(_ context.Context, e ceremony.TenantOnboardingAuditEvent) error {
	r.onboardingEvents = append(r.onboardingEvents, e)
	return nil
}

func TestPlatformAdminHTTPLifecycleAndAuthority(t *testing.T) {
	ctx, pool, st := tmAPIPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	seedTMAPIBase(t, ctx, pool, now)
	hook := &tmAPIAuditRecorder{}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPlatformAdmin(mux, api.PlatformAdminHTTPOptions{
		Ceremony:      ceremony.Config{TokenSecret: tmAPISecret},
		InviteBaseURL: "https://auth.example.test",
		Now:           func() time.Time { return now },
		Audit:         hook,
	})

	// Missing claims / non-admin / service-client fail closed.
	rec := tmAPIServe(mux, httptest.NewRequest(http.MethodGet, "/v1/platform-admin-invites", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("platform list without claims = %d", rec.Code)
	}
	req := tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites",
		strings.NewReader(`{"email":"x@example.com"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin platform create = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites",
		strings.NewReader(`{"email":"x@example.com"}`)), tmAPITenantA, tmAPIService, true)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("service_client principal platform create = %d body=%s", rec.Code, rec.Body.String())
	}

	// Payload/query authority selectors rejected.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites",
		strings.NewReader(`{"email":"guest@example.com","tenant_id":"`+tmAPITenantA+`"}`)), tmAPITenantA, tmAPIPlatform, true)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("platform invite payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/platform-admin-invites?tenant_id="+tmAPITenantA, nil), tmAPITenantA, tmAPIPlatform, true)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("platform list query tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}

	// Platform admin create + idempotent replay.
	createInvite := func() *httptest.ResponseRecorder {
		req := tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites",
			strings.NewReader(`{"email":"platform-guest@example.com","expires_in_hours":999}`)), "", tmAPIPlatform, true)
		req.Header.Set("Idempotency-Key", "http-platform-1")
		return tmAPIServe(mux, req)
	}
	rec = createInvite()
	if rec.Code != http.StatusCreated {
		t.Fatalf("platform invite create = %d body=%s", rec.Code, rec.Body.String())
	}
	created := tmAPIDecode(t, rec)
	token, _ := created["token"].(string)
	inviteID, _ := created["id"].(string)
	if token == "" || inviteID == "" {
		t.Fatalf("platform invite create missing token/id: %v", created)
	}
	rep := tmAPIDecode(t, createInvite())
	if rep["id"] != inviteID || rep["token"] != token {
		t.Fatalf("platform invite replay mismatch: %v vs %v", rep, created)
	}

	// Accept requires authenticated subject; payload authority rejected.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites/accept",
		strings.NewReader(`{"token":"`+token+`","tenant_id":"`+tmAPITenantA+`"}`)), "", tmAPIPlatGuest, false)
	req.Header.Set("Content-Type", "application/json")
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("platform accept payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites/accept",
		strings.NewReader(`{"token":"`+token+`"}`)), "", tmAPIPlatGuest, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("platform accept = %d body=%s", rec.Code, rec.Body.String())
	}
	accepted := tmAPIDecode(t, rec)
	if accepted["status"] != "active" || accepted["principal_type"] != "user" || accepted["principal_id"] != tmAPIPlatGuest {
		t.Fatalf("platform accept body mismatch: %v", accepted)
	}
	membershipID, _ := accepted["id"].(string)

	// List admins and revoke membership (idempotent).
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/platform-admins", nil), "", tmAPIPlatform, true)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("platform admins list = %d body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), tmAPIPlatGuest) {
		t.Fatalf("platform admins list missing accepted member: %s", rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admins/"+membershipID+"/revoke",
		strings.NewReader(`{"reason":"offboarded"}`)), "", tmAPIPlatform, true)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"revoked"`) {
		t.Fatalf("platform membership revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admins/"+membershipID+"/revoke",
		strings.NewReader(`{"tenant_id":"`+tmAPITenantA+`"}`)), "", tmAPIPlatform, true)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("platform revoke payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}

	// Invite revoke lifecycle on a fresh pending invite.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites",
		strings.NewReader(`{"email":"revoke-plat@example.com"}`)), "", tmAPIPlatform, true)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create platform invite for revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	revokeInviteBody := tmAPIDecode(t, rec)
	revokeInviteID, _ := revokeInviteBody["id"].(string)
	revokeToken, _ := revokeInviteBody["token"].(string)
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites/"+revokeInviteID+"/revoke",
		strings.NewReader(`{"reason":"too late"}`)), "", tmAPIPlatform, true)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"revoked"`) {
		t.Fatalf("platform invite revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/platform-admin-invites/accept",
		strings.NewReader(`{"token":"`+revokeToken+`"}`)), "", tmAPIPlatGuest, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusNotFound {
		t.Fatalf("revoked platform invite accept = %d body=%s", rec.Code, rec.Body.String())
	}
	if len(hook.padminEvents) < 3 {
		t.Fatalf("expected admin audit events, got %+v", hook.padminEvents)
	}
}

func TestTenantMemberInviteOnboardingHTTPRoutes(t *testing.T) {
	ctx, pool, st := tmAPIPool(t)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	seedTMAPIBase(t, ctx, pool, now)
	hook := &tmAPIAuditRecorder{}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountTenantMember(mux, api.TenantMemberHTTPOptions{
		Ceremony: ceremony.Config{TokenSecret: tmAPISecret},
		Now:      func() time.Time { return now }, Audit: hook,
	})
	h.MountTenantInvite(mux, api.TenantInviteHTTPOptions{
		Ceremony:      ceremony.Config{TokenSecret: tmAPISecret},
		InviteBaseURL: "https://auth.example.test",
		Now:           func() time.Time { return now }, Audit: hook,
	})
	h.MountTenantOnboarding(mux, api.TenantOnboardingHTTPOptions{
		Now: func() time.Time { return now }, Audit: hook,
	})

	// --- Tenant members ---
	rec := tmAPIServe(mux, httptest.NewRequest(http.MethodGet, "/v1/tenant-members", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("member list without claims = %d", rec.Code)
	}
	req := tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-members?tenant_id="+tmAPITenantA, nil), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("member list query tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members",
		strings.NewReader(`{"tenant_id":"`+tmAPITenantA+`","account_id":"`+tmAPIUser+`","role":"member"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("member add payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members",
		strings.NewReader(`{"account_id":"`+tmAPIUser+`","role":"member"}`)), tmAPITenantA, tmAPIMember, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin member add = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members",
		strings.NewReader(`{"account_id":"`+tmAPIUser+`","role":"member"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("member add = %d body=%s", rec.Code, rec.Body.String())
	}
	member := tmAPIDecode(t, rec)
	memberID, _ := member["id"].(string)
	if member["status"] != "active" || member["role"] != "member" || member["account_id"] != tmAPIUser {
		t.Fatalf("member add body mismatch: %v", member)
	}
	// Role change, cross-tenant denial, suspend, remove.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members/"+memberID+"/role",
		strings.NewReader(`{"role":"admin","reason":"promote"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"role":"admin"`) {
		t.Fatalf("member role change = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members/"+memberID+"/role",
		strings.NewReader(`{"role":"owner"}`)), tmAPITenantB, tmAPIAdminB, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant role change = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members/"+memberID+"/suspend",
		strings.NewReader(`{"reason":"pause"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"suspended"`) {
		t.Fatalf("member suspend = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-members/"+memberID+"/remove",
		strings.NewReader(`{"reason":"done"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"revoked"`) {
		t.Fatalf("member remove = %d body=%s", rec.Code, rec.Body.String())
	}

	// --- Tenant invites ---
	rec = tmAPIServe(mux, httptest.NewRequest(http.MethodPost, "/v1/tenant-invites", strings.NewReader(`{"email":"user@example.com"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("invite create without claims = %d", rec.Code)
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites",
		strings.NewReader(`{"tenant_id":"`+tmAPITenantB+`","email":"newapi@example.com","role":"member"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("invite create payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	createInvite := func() *httptest.ResponseRecorder {
		req := tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites",
			strings.NewReader(`{"email":"newapi@example.com","name":"New API","role":"member","expires_in_hours":999}`)), tmAPITenantA, tmAPIAdminA, false)
		req.Header.Set("Idempotency-Key", "http-tenant-idem-1")
		return tmAPIServe(mux, req)
	}
	rec = createInvite()
	if rec.Code != http.StatusCreated {
		t.Fatalf("tenant invite create = %d body=%s", rec.Code, rec.Body.String())
	}
	created := tmAPIDecode(t, rec)
	inviteID, _ := created["id"].(string)
	token, _ := created["token"].(string)
	if inviteID == "" || token == "" || created["tenant_id"] != tmAPITenantA {
		t.Fatalf("tenant invite create body mismatch: %v", created)
	}
	replayed := tmAPIDecode(t, createInvite())
	if replayed["id"] != inviteID || replayed["token"] != token {
		t.Fatalf("tenant invite replay mismatch: %v vs %v", replayed, created)
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-invites", nil), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), inviteID) {
		t.Fatalf("tenant invite list = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-invites?tenant_id="+tmAPITenantB, nil), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("invite list query tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	// Accept with verified account (app-scope subject claim, no tenant claims needed).
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites/accept",
		strings.NewReader(`{"token":"`+token+`","tenant_id":"`+tmAPITenantB+`"}`)), "", tmAPIInvitee, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("invite accept payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites/accept",
		strings.NewReader(`{"token":"`+token+`"}`)), "", tmAPIInvitee, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant invite accept = %d body=%s", rec.Code, rec.Body.String())
	}
	accepted := tmAPIDecode(t, rec)
	if accepted["status"] != "accepted" || accepted["tenant_id"] != tmAPITenantA || accepted["account_id"] != tmAPIInvitee {
		t.Fatalf("tenant invite accept body mismatch: %v", accepted)
	}
	// Replay accept fails conflict.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites/accept",
		strings.NewReader(`{"token":"`+token+`"}`)), "", tmAPIInvitee, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusConflict {
		t.Fatalf("tenant invite accept replay = %d body=%s", rec.Code, rec.Body.String())
	}
	// Cross-tenant revoke fails; owner revoke succeeds.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites",
		strings.NewReader(`{"email":"cross@example.com","role":"member"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create second tenant invite = %d body=%s", rec.Code, rec.Body.String())
	}
	second := tmAPIDecode(t, rec)
	secondID, _ := second["id"].(string)
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites/"+secondID+"/revoke",
		strings.NewReader(`{"reason":"x"}`)), tmAPITenantB, tmAPIAdminB, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant invite revoke = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-invites/"+secondID+"/revoke",
		strings.NewReader(`{"reason":"x"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"revoked"`) {
		t.Fatalf("tenant invite revoke = %d body=%s", rec.Code, rec.Body.String())
	}

	// --- Tenant onboarding ---
	rec = tmAPIServe(mux, httptest.NewRequest(http.MethodGet, "/v1/tenant-onboarding", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("onboarding read without claims = %d", rec.Code)
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-onboarding", nil), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"tenant_id":"`+tmAPITenantA+`"`) {
		t.Fatalf("onboarding read = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPut, "/v1/tenant-onboarding/organization",
		strings.NewReader(`{"tenant_id":"`+tmAPITenantB+`","code":"HQ","name":"Head Office"}`)), tmAPITenantA, tmAPIAdminA, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("onboarding payload tenant_id must be rejected: %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPut, "/v1/tenant-onboarding/organization",
		strings.NewReader(`{"code":"HQ","name":"Head Office"}`)), tmAPITenantA, tmAPIMember, false)
	if rec := tmAPIServe(mux, req); rec.Code != http.StatusForbidden {
		t.Fatalf("non-admin onboarding update = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPut, "/v1/tenant-onboarding/organization",
		strings.NewReader(`{"code":"HQ","name":"Head Office"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("onboarding organization update = %d body=%s", rec.Code, rec.Body.String())
	}
	org := tmAPIDecode(t, rec)
	orgID, _ := org["id"].(string)
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPut, "/v1/tenant-onboarding/legal-entity",
		strings.NewReader(`{"organization_id":"`+orgID+`","code":"LE1","name":"Legal One","country_code":"US","base_currency":"USD","tax_identifier":"T1"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"country_code":"US"`) {
		t.Fatalf("onboarding legal entity update = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodPut, "/v1/tenant-onboarding/regional-settings",
		strings.NewReader(`{"default_country_code":"US","default_currency_code":"USD","default_locale":"en-US","enabled_country_codes":["US"],"enabled_currency_codes":["USD"],"enabled_locales":["en-US"],"time_zone":"UTC"}`)), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"time_zone":"UTC"`) {
		t.Fatalf("onboarding regional update = %d body=%s", rec.Code, rec.Body.String())
	}
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-onboarding", nil), tmAPITenantA, tmAPIAdminA, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"organization"`) ||
		!strings.Contains(rec.Body.String(), `"legal_entity"`) || !strings.Contains(rec.Body.String(), `"regional_settings"`) {
		t.Fatalf("onboarding aggregate read = %d body=%s", rec.Code, rec.Body.String())
	}
	// Tenant B sees only its own basics.
	req = tmAPIWithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-onboarding", nil), tmAPITenantB, tmAPIAdminB, false)
	rec = tmAPIServe(mux, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"tenant_id":"`+tmAPITenantB+`"`) ||
		strings.Contains(rec.Body.String(), `"organization"`) {
		t.Fatalf("tenant B onboarding read = %d body=%s", rec.Code, rec.Body.String())
	}
	if len(hook.memberEvents) == 0 || len(hook.inviteEvents) == 0 || len(hook.onboardingEvents) == 0 {
		t.Fatalf("expected audit events: member=%d invite=%d onboarding=%d",
			len(hook.memberEvents), len(hook.inviteEvents), len(hook.onboardingEvents))
	}
}
