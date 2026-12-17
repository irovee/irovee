package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	hlAPIRealm      = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	hlAPIApp        = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	hlAPIAccount    = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	hlAPITenant     = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	hlAPIClient     = "0198f1a4-7c0e-7f10-8000-000000000003"
	hlAPIAppHost    = "app.example.test"
	hlAPITenantHost = "tenant.example.test"
	hlAPISecret     = "test-secret"
)

func hlAPISetup(t *testing.T) (context.Context, *store.Store, string) {
	t.Helper()
	pool := jwksPool(t)
	ctx := context.Background()
	st := store.New(pool)
	cfg := ceremony.Config{TokenSecret: hlAPISecret}
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, hlAPIAccount, hlAPIRealm)
	exec(`INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'local', 'https://auth.example.test', 'API Realm', 'example.test', 'API Realm', 'api-realm', 'active', $1::uuid, $1::uuid)`, hlAPIRealm)
	exec(`INSERT INTO auth.applications
		(id, name, slug, realm_id, status, workspace_mode, signup_mode, created_by, updated_by)
		VALUES ($1::uuid, 'API App', 'api-app', $2::uuid, 'active', 'multitenant', 'disabled', $3::uuid, $3::uuid)`,
		hlAPIApp, hlAPIRealm, hlAPIAccount)
	exec(`INSERT INTO auth.clients (id, application_id, name, secret_hash)
		VALUES ($1::uuid, $2::uuid, 'API Client', 'x')`, hlAPIClient, hlAPIApp)
	exec(`INSERT INTO auth.tenants (id, name, slug, app_id, active)
		VALUES ($1::uuid, 'API Tenant', 'api-tenant', $2::uuid, true)`, hlAPITenant, hlAPIApp)
	exec(`INSERT INTO auth.application_memberships
		(id, application_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`, hlAPIApp, hlAPIAccount)
	exec(`INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`, hlAPITenant, hlAPIAccount)
	exec(`INSERT INTO auth.client_tenant_bindings
		(id, application_id, client_id, tenant_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3::uuid, 'active', $4::uuid, $4::uuid)`,
		hlAPIApp, hlAPIClient, hlAPITenant, hlAPIAccount)
	exec(`INSERT INTO auth.tenant_domains
		(id, tenant_id, domain_type, host, is_primary, site_key, status, tenant_ref_id)
		VALUES (gen_random_uuid(), $1::uuid, 'subdomain', $2, true, 'api-site', 'active', $1::uuid)`,
		hlAPITenant, hlAPITenantHost)
	exec(`WITH ai AS (
		INSERT INTO auth.app_identities
			(id, application_id, site_id, handle, display_name, audience,
			 resource_server_id, api_client_id, customer_web_client_id,
			 admin_web_client_id, mobile_client_id, identity_policy,
			 configuration_digest, status)
		VALUES (gen_random_uuid(), $1::uuid, 'api-site', 'api-handle', 'API Identity', 'urn:api',
		 gen_random_uuid(), $2::uuid, $2::uuid, $2::uuid, $2::uuid,
		 '{}'::jsonb, 'digest', 'ready')
		RETURNING id, application_id
	)
	INSERT INTO auth.app_identity_domains
		(id, application_id, app_identity_id, environment_key, surface_key, hostname, origin, status)
	SELECT gen_random_uuid(), application_id, id, 'dev', 'customer_web', $3::text, 'https://' || $3::text, 'active' FROM ai`,
		hlAPIApp, hlAPIClient, hlAPIAppHost)

	now := time.Now().UTC().Truncate(time.Second)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := ceremony.IssueSession(ctx, st, tx, cfg, ceremony.SessionParams{
		AccountID: hlAPIAccount, ApplicationID: hlAPIApp, RealmID: hlAPIRealm,
		UserID: hlAPIAccount, ClientID: hlAPIClient,
		ContextType: "app", AssuranceLevel: "aal1", AuthMethods: []string{"pwd"},
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("seed session: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return ctx, st, pair.SessionToken
}

func TestHostedLoginContextRouteResolvesAppAndRejectsTenantPayload(t *testing.T) {
	_, st, sessionToken := hlAPISetup(t)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountHostedLogin(mux, api.HostedLoginHTTPOptions{Ceremony: ceremony.Config{TokenSecret: hlAPISecret}})

	req := httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+"/v1/public/hosted-login/context",
		strings.NewReader(`{"context_type":"app","client_id":"`+hlAPIClient+`"}`))
	req.Header.Set("Authorization", "Bearer "+sessionToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("context status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Context struct {
			ContextType   string `json:"context_type"`
			ApplicationID string `json:"application_id"`
			ClientID      string `json:"client_id"`
			TenantID      string `json:"tenant_id"`
		} `json:"context"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode context: %v", err)
	}
	if body.Context.ContextType != "app" || body.Context.ApplicationID != hlAPIApp || body.Context.ClientID != hlAPIClient {
		t.Fatalf("context response mismatch: %+v", body.Context)
	}
	if body.Context.TenantID != "" {
		t.Fatalf("app context leaked tenant: %+v", body.Context)
	}

	// Tenant payload fields are rejected (no client-supplied tenant
	// authority).
	badReq := httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+"/v1/public/hosted-login/context",
		strings.NewReader(`{"context_type":"tenant","client_id":"`+hlAPIClient+`","tenant_id":"`+hlAPITenant+`"}`))
	badReq.Header.Set("Authorization", "Bearer "+sessionToken)
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("tenant payload must be rejected, status=%d body=%s", badRec.Code, badRec.Body.String())
	}

	// Missing bearer is unauthorized.
	unauthReq := httptest.NewRequest(http.MethodPost, "http://"+hlAPIAppHost+"/v1/public/hosted-login/context",
		strings.NewReader(`{"context_type":"app"}`))
	unauthRec := httptest.NewRecorder()
	mux.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("missing bearer must be unauthorized, status=%d", unauthRec.Code)
	}
}

func TestHostedLoginSessionRouteBindsTenantFromResolvedHost(t *testing.T) {
	ctx, st, sessionToken := hlAPISetup(t)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountHostedLogin(mux, api.HostedLoginHTTPOptions{Ceremony: ceremony.Config{TokenSecret: hlAPISecret}})

	req := httptest.NewRequest(http.MethodPost, "http://auth.internal.test/v1/public/hosted-login/session",
		strings.NewReader(`{"context_type":"tenant","assurance_level":"aal2","auth_methods":["pwd","totp"]}`))
	req.Header.Set("X-PebbleMonk-Request-Host", hlAPITenantHost)
	req.Header.Set("Authorization", "Bearer "+sessionToken)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("session status = %d body=%s", rec.Code, rec.Body.String())
	}
	var body struct {
		Status  string `json:"status"`
		Context struct {
			ContextType  string `json:"context_type"`
			TenantID     string `json:"tenant_id"`
			MembershipID string `json:"membership_id"`
		} `json:"context"`
		SessionToken   string   `json:"session_token"`
		AssuranceLevel string   `json:"assurance_level"`
		AuthMethods    []string `json:"auth_methods"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	if body.Status != "authenticated" || body.SessionToken == "" {
		t.Fatalf("session response incomplete: %+v", body)
	}
	if body.Context.ContextType != "tenant" || body.Context.TenantID != hlAPITenant || body.Context.MembershipID == "" {
		t.Fatalf("tenant context not bound: %+v", body.Context)
	}
	if body.AssuranceLevel != "aal2" || strings.Join(body.AuthMethods, ",") != "pwd,totp" {
		t.Fatalf("assurance/methods mismatch: %+v", body)
	}
	var count int
	if err := st.Pool().QueryRow(ctx, `SELECT COUNT(*) FROM auth.sessions
		WHERE account_id = $1::uuid AND tenant_id = $2::uuid AND context_type = 'tenant'
		AND assurance_level = 'aal2' AND auth_methods->'methods' ?& array['pwd','totp']`,
		hlAPIAccount, hlAPITenant).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count < 1 {
		t.Fatal("tenant-bound session was not persisted")
	}
}
