package api_test

// Wave-5 API behavior proofs on isolated scratch Postgres: branding HTTP
// lifecycle plus strict rejection of client-supplied tenant/partner
// authority fields and query selectors, tenant-domain management and public
// exact-host resolution payload rejection, and CORS preflight/middleware
// exact allow/deny behavior with fail-closed client evaluation.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/store"
	"github.com/irovee/starter-base/httpx"
)

func wave5APIV7(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := time.Now().UnixMilli()
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func wave5APIPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	return ctx, pool, store.New(pool)
}

func seedWave5APIRealmAppTenant(t *testing.T, ctx context.Context, pool *pgxpool.Pool, realmID, appID, tenantID, slug, name string) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	if realmID != "" {
		exec(`INSERT INTO auth.identity_realms
			(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
			VALUES ($1::uuid, 'local', 'https://auth.example.test', 'API Realm', 'example.test', 'API Realm', $2, 'active', $1::uuid, $1::uuid)`,
			realmID, "api-realm-"+strings.ReplaceAll(realmID, "-", "")[:12])
	}
	if appID != "" && realmID != "" {
		exec(`INSERT INTO auth.applications
			(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
			VALUES ($1::uuid, $2, $3, $4::uuid, 'active', 'multitenant', 'disabled', $1::uuid, $1::uuid)`,
			appID, name+" App", slug+"-app", realmID)
	}
	if tenantID != "" {
		exec(`INSERT INTO auth.tenants (id, name, slug, app_id, active)
			VALUES ($1::uuid, $2, $3, $4::uuid, true)`, tenantID, name, slug, appID)
	}
}

type wave5APIClaims struct {
	subject     string
	platform    bool
	partner     bool
	partnerID   string
	scopeType   string
	tenantID    string
	appID       string
	permissions []string
}

func wave5APIWithClaims(r *http.Request, c wave5APIClaims) *http.Request {
	claims := &httpx.Claims{}
	claims.Subject = c.subject
	claims.PlatformAdmin = c.platform
	claims.PartnerAdmin = c.partner
	claims.PartnerID = c.partnerID
	claims.ScopeType = c.scopeType
	claims.TenantID = c.tenantID
	claims.AppID = c.appID
	permissions := c.permissions
	if permissions == nil {
		permissions = wave5AllRoutePermissions()
	}
	claims.Permissions = append([]string(nil), permissions...)
	if c.platform {
		claims.ID = "wave5-api-test-jti"
	}
	return r.WithContext(httpx.WithClaims(r.Context(), claims))
}

func wave5APITenantClaims(tenantID, subject string) wave5APIClaims {
	return wave5APIClaims{subject: subject, scopeType: "tenant", tenantID: tenantID}
}

func wave5APIRequest(t *testing.T, method, target, body string, claims *wave5APIClaims) *http.Request {
	t.Helper()
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if claims != nil {
		req = wave5APIWithClaims(req, *claims)
	}
	return req
}

func wave5APIDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func TestBrandingHTTPLifecycleAndPayloadRejection(t *testing.T) {
	ctx, pool, st := wave5APIPool(t)
	realmID, appID, tenantID, otherTenant := wave5APIV7(t), wave5APIV7(t), wave5APIV7(t), wave5APIV7(t)
	seedWave5APIRealmAppTenant(t, ctx, pool, realmID, appID, tenantID, "api-acme", "Acme")
	seedWave5APIRealmAppTenant(t, ctx, pool, "", appID, otherTenant, "api-other", "Other")

	h := api.New(st)
	mux := http.NewServeMux()
	h.MountBranding(mux, api.BrandingHTTPOptions{})
	acme := wave5APITenantClaims(tenantID, "admin-acme")

	// Save draft for the token tenant.
	req := wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/branding/draft",
		`{"company_name":"Acme Co","primary_color":"#123456"}`, &acme)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("save draft status = %d body=%s", rec.Code, rec.Body.String())
	}
	if body := wave5APIDecode(t, rec); body["company_name"] != "Acme Co" {
		t.Fatalf("draft body = %v", body)
	}

	// Client-supplied tenant/partner authority fields are rejected.
	for _, payload := range []string{
		`{"company_name":"Evil","tenant_id":"` + otherTenant + `"}`,
		`{"company_name":"Evil","partner_id":"` + wave5APIV7(t) + `"}`,
		`{"company_name":"Evil","app_id":"` + appID + `"}`,
		`{"company_name":"Evil","unknown_field":"x"}`,
	} {
		req := wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/branding/draft", payload, &acme)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("payload %s status = %d body=%s", payload, rec.Code, rec.Body.String())
		}
	}

	// Publish and read back the published profile.
	req = wave5APIRequest(t, http.MethodPost, "http://auth.example.test/v1/branding/publish", "", &acme)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("publish status = %d body=%s", rec.Code, rec.Body.String())
	}
	var published map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &published); err != nil {
		t.Fatal(err)
	}
	if published["state"] != "published" || published["company_name"] != "Acme Co" {
		t.Fatalf("published = %v", published)
	}
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/branding", "", &acme)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("get branding status = %d body=%s", rec.Code, rec.Body.String())
	}
	view := wave5APIDecode(t, rec)
	if view["has_override"] != true || view["published"] == nil {
		t.Fatalf("branding view = %v", view)
	}

	// Query authority selectors are rejected; missing auth fails closed.
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/branding?tenant_id="+otherTenant, "", &acme)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("query tenant_id status = %d", rec.Code)
	}
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/branding", "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Partner routes authorize only matching partner claims; payload
	// partner_id is still rejected.
	partnerID := wave5APIV7(t)
	wrongPartner := wave5APIV7(t)
	partnerClaims := wave5APIClaims{subject: "partner-admin", partner: true, partnerID: partnerID}
	req = wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/partners/"+partnerID+"/branding/draft",
		`{"company_name":"Partner Co"}`, &partnerClaims)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("partner draft status = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/partners/"+partnerID+"/branding/draft",
		`{"company_name":"Partner Co"}`, &wave5APIClaims{subject: "impostor", partner: true, partnerID: wrongPartner})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("wrong partner status = %d body=%s", rec.Code, rec.Body.String())
	}
	req = wave5APIRequest(t, http.MethodPut, "http://auth.example.test/v1/partners/"+partnerID+"/branding/draft",
		`{"company_name":"Partner Co","partner_id":"`+partnerID+`"}`, &partnerClaims)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("partner payload rejection status = %d", rec.Code)
	}

	// Unknown public asset is 404.
	req = wave5APIRequest(t, http.MethodGet, "http://auth.example.test/v1/public/branding/assets/"+wave5APIV7(t), "", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unknown public asset status = %d body=%s", rec.Code, rec.Body.String())
	}
}

type wave5APICNAME struct {
	targets map[string]string
}

func (r *wave5APICNAME) LookupCNAME(_ context.Context, host string) (string, error) {
	if target, ok := r.targets[host]; ok {
		return target, nil
	}
	return "", fmt.Errorf("no cname for %s", host)
}
