package api_test

// Wave-6 support delegation HTTP + repository proofs: exact-permission
// grant creation, expiry enforcement, partner eligibility, cross-tenant
// isolation, single-use delegated session linkage, atomic revocation of
// linked sessions, and strict payload authority-field rejection.

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	wave6Realm       = "0198f1a4-7c0e-7c01-8c01-8c018c018c01"
	wave6App         = "0198f1a4-7c0e-7b01-8b01-8b018b018b01"
	wave6AppB        = "0198f1a4-7c0e-7b02-8b02-8b028b028b02"
	wave6TenantA     = "0198f1a4-7c0e-7a01-8a01-8a018a018a01"
	wave6TenantB     = "0198f1a4-7c0e-7a02-8a02-8a028a028a02"
	wave6PartnerA    = "0198f1a4-7c0e-7d01-8d01-8d018d018d01"
	wave6PartnerB    = "0198f1a4-7c0e-7d02-8d02-8d028d028d02"
	wave6Account     = "0198f1a4-7c0e-7e01-8e01-8e018e018e01"
	wave6Session     = "0198f1a4-7c0e-7f01-8f01-8f018f018f01"
	wave6SessionTwo  = "0198f1a4-7c0e-7f02-8f02-8f028f028f02"
	wave6TestSecret  = "wave6-test-secret"
	wave6SessionHash = "wave6-session-hash-1"
)

func wave6Pool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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

func wave6SeedBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed wave6: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.wave6.test', 'Wave6 Realm', 'wave6.test', 'Wave6 Realm', 'wave6-realm', 'active', $2::uuid, $2::uuid)`,
		wave6Realm, wave6Account)
	exec(`INSERT INTO auth.partners (id, name, slug, status, brand_config_json)
		VALUES ($1::uuid, 'Partner One', 'partner-one', 'active', '{}'::jsonb),
		       ($2::uuid, 'Partner Two', 'partner-two', 'active', '{}'::jsonb)`, wave6PartnerA, wave6PartnerB)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'Wave6 App', 'wave6-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		wave6App, wave6Realm, wave6Account)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, partner_id, active)
		VALUES ($1::uuid, 'Acme Tenant', 'acme-tenant', $3::uuid, $4::uuid, true),
		       ($2::uuid, 'Beta Tenant', 'beta-tenant', $3::uuid, $5::uuid, true)`,
		wave6TenantA, wave6TenantB, wave6App, wave6PartnerA, wave6PartnerB)
	exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, wave6Account, wave6Realm)
	exec(`INSERT INTO auth.sessions
		(id, tenant_id, user_id, expires_at, session_hash, status, account_id, application_id,
		 assurance_level, auth_time, context_type, last_seen_at, realm_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, 'active', $3::uuid, $6::uuid,
		 'aal1', $7, 'tenant', $7, $8::uuid)`,
		wave6Session, wave6TenantA, wave6Account, time.Now().UTC().Add(24*time.Hour), wave6SessionHash,
		wave6App, time.Now().UTC(), wave6Realm)
	exec(`INSERT INTO auth.sessions
		(id, tenant_id, user_id, expires_at, session_hash, status, account_id, application_id,
		 assurance_level, auth_time, context_type, last_seen_at, realm_id)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'wave6-session-hash-2', 'active', $3::uuid, $5::uuid,
		 'aal1', $6, 'tenant', $6, $7::uuid)`,
		wave6SessionTwo, wave6TenantA, wave6Account, time.Now().UTC().Add(24*time.Hour), wave6App, time.Now().UTC(), wave6Realm)
}

func wave6WithClaims(r *http.Request, tenantID, appID, subject string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: appID, RealmID: wave6Realm, ScopeType: "tenant",
		Permissions: wave5AllRoutePermissions(),
	}
	claims.Subject = subject
	return r.WithContext(httpx.WithClaims(r.Context(), claims))
}

func wave6Serve(mux *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func wave6Decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func TestSupportDelegationGrantLifecycleAndAuthorityRejections(t *testing.T) {
	ctx, pool, st := wave6Pool(t)
	wave6SeedBase(t, ctx, pool)
	current := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return current }
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountSupportDelegation(mux, api.SupportDelegationHTTPOptions{Now: clock})

	do := func(req *http.Request) *httptest.ResponseRecorder { return wave6Serve(mux, req) }
	expires := current.Add(time.Hour).Format(time.RFC3339)

	// Authority field in body is rejected.
	req := wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants",
		strings.NewReader(`{"partner_ref":"`+wave6PartnerA+`","permissions":["school.student.read"],"expires_at":"`+expires+`","tenant_id":"`+wave6TenantB+`"}`)),
		wave6TenantA, wave6App, wave6Account)
	rec := do(req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("tenant_id body accepted: %d %s", rec.Code, rec.Body.String())
	}

	// Wildcard, overlong expiry, and ineligible partner are rejected.
	for _, tc := range []struct {
		body string
		want int
	}{
		{`{"partner_ref":"` + wave6PartnerA + `","permissions":["school.*"],"expires_at":"` + expires + `"}`, http.StatusBadRequest},
		{`{"partner_ref":"` + wave6PartnerA + `","permissions":["school.student.read"],"expires_at":"` + current.Add(25*time.Hour).Format(time.RFC3339) + `"}`, http.StatusBadRequest},
		{`{"partner_ref":"` + wave6PartnerB + `","permissions":["school.student.read"],"expires_at":"` + expires + `"}`, http.StatusForbidden},
	} {
		req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants", strings.NewReader(tc.body)),
			wave6TenantA, wave6App, wave6Account)
		rec = do(req)
		if rec.Code != tc.want {
			t.Fatalf("create status = %d want %d body=%s", rec.Code, tc.want, rec.Body.String())
		}
	}

	// Create succeeds with trusted tenant/partner/approver.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants",
		strings.NewReader(`{"partner_ref":"`+wave6PartnerA+`","permissions":["school.student.read","school.attendance.read"],"expires_at":"`+expires+`","reason":"support case 42"}`)),
		wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create grant = %d %s", rec.Code, rec.Body.String())
	}
	grantBody := wave6Decode(t, rec)
	grantID, _ := grantBody["id"].(string)
	if grantID == "" || grantBody["status"] != "active" || grantBody["partner_ref"] != wave6PartnerA {
		t.Fatalf("unexpected grant response: %#v", grantBody)
	}
	perms, _ := grantBody["permissions"].([]any)
	if len(perms) != 2 || perms[0] != "school.attendance.read" || perms[1] != "school.student.read" {
		t.Fatalf("grant permissions not normalized: %#v", grantBody["permissions"])
	}

	// Cross-tenant reads cannot see or fetch tenant A's grant.
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/support-delegation-grants", nil),
		wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant B list = %d %s", rec.Code, rec.Body.String())
	}
	if items, _ := wave6Decode(t, rec)["items"].([]any); len(items) != 0 {
		t.Fatalf("tenant B saw tenant A grants: %#v", items)
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/support-delegation-grants/"+grantID, nil),
		wave6TenantB, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get = %d %s", rec.Code, rec.Body.String())
	}

	// Active validation succeeds for exact permissions and fails closed for
	// wrong partner, extra permission, and wrong tenant.
	svc, err := ceremony.NewSupportDelegationService(st, ceremony.WithSupportDelegationClock(clock))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ValidateDelegatedAuthority(ctx, wave6TenantA, wave6PartnerA, grantID, []string{"school.student.read"}); err != nil {
		t.Fatalf("active grant validation failed: %v", err)
	}
	if _, err := svc.ValidateDelegatedAuthority(ctx, wave6TenantA, wave6PartnerB, grantID, []string{"school.student.read"}); !errors.Is(err, ceremony.ErrSupportDelegationPermissionDenied) {
		t.Fatalf("wrong partner validation = %v", err)
	}
	if _, err := svc.ValidateActiveGrant(ctx, wave6TenantA, grantID, []string{"school.student.write"}); !errors.Is(err, ceremony.ErrSupportDelegationPermissionDenied) {
		t.Fatalf("unapproved permission validation = %v", err)
	}
	if _, err := svc.ValidateActiveGrant(ctx, wave6TenantB, grantID, []string{"school.student.read"}); !errors.Is(err, ceremony.ErrSupportDelegationGrantNotFound) {
		t.Fatalf("cross-tenant validation = %v", err)
	}

	// Link delegated session once; replay fails closed; cross-tenant fails closed.
	linkReq := func(tenantID, sessionID string) *httptest.ResponseRecorder {
		req := wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants/"+grantID+"/sessions",
			strings.NewReader(`{"session_id":"`+sessionID+`"}`)), tenantID, wave6App, wave6Account)
		return do(req)
	}
	if rec = linkReq(wave6TenantB, wave6Session); rec.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant link = %d %s", rec.Code, rec.Body.String())
	}
	if rec = linkReq(wave6TenantA, wave6Session); rec.Code != http.StatusOK {
		t.Fatalf("link session = %d %s", rec.Code, rec.Body.String())
	}
	if rec = linkReq(wave6TenantA, wave6Session); rec.Code != http.StatusConflict {
		t.Fatalf("replay link = %d %s", rec.Code, rec.Body.String())
	}
	// Payload authority field in session link body is rejected.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants/"+grantID+"/sessions",
		strings.NewReader(`{"session_id":"`+wave6SessionTwo+`","tenant_id":"`+wave6TenantA+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("link tenant_id body = %d %s", rec.Code, rec.Body.String())
	}

	// Revoke terminates linked sessions atomically and requires reason.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants/"+grantID+"/revoke",
		strings.NewReader(`{"reason":""}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("empty revoke reason = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants/"+grantID+"/revoke",
		strings.NewReader(`{"reason":"support complete"}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusOK {
		t.Fatalf("revoke = %d %s", rec.Code, rec.Body.String())
	}
	revokeBody := wave6Decode(t, rec)
	if revoked, _ := revokeBody["revoked_sessions"].(float64); revoked != 1 {
		t.Fatalf("revoked_sessions = %#v body=%s", revokeBody["revoked_sessions"], rec.Body.String())
	}
	var sessionStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.sessions WHERE id::text = $1`, wave6Session).Scan(&sessionStatus); err != nil {
		t.Fatal(err)
	}
	if sessionStatus != "revoked" {
		t.Fatalf("linked session status = %s", sessionStatus)
	}
	if _, err := svc.ValidateActiveGrant(ctx, wave6TenantA, grantID, []string{"school.student.read"}); !errors.Is(err, ceremony.ErrSupportDelegationGrantInactive) {
		t.Fatalf("revoked grant validation = %v", err)
	}

	// Expired grant becomes non-linkable and non-validatable.
	expiresSoon := current.Add(30 * time.Minute).Format(time.RFC3339)
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants",
		strings.NewReader(`{"partner_ref":"`+wave6PartnerA+`","permissions":["school.student.read"],"expires_at":"`+expiresSoon+`"}`)),
		wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create expiring grant = %d %s", rec.Code, rec.Body.String())
	}
	expiringID, _ := wave6Decode(t, rec)["id"].(string)
	current = current.Add(31 * time.Minute)
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/support-delegation-grants/"+expiringID, nil),
		wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["status"] != "expired" {
		t.Fatalf("expired grant get = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/support-delegation-grants/"+expiringID+"/sessions",
		strings.NewReader(`{"session_id":"`+wave6SessionTwo+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusForbidden {
		t.Fatalf("expired grant link = %d %s", rec.Code, rec.Body.String())
	}
}
