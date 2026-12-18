package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	scimAPIRealm   = "0198f1a4-7c0e-7c31-8c31-8c318c318c31"
	scimAPIApp     = "0198f1a4-7c0e-7b31-8b31-8b318b318b31"
	scimAPITenant  = "0198f1a4-7c0e-7a31-8a31-8a318a318a31"
	scimAPITenant2 = "0198f1a4-7c0e-7a32-8a32-8a328a328a32"
	scimAPIClient  = "0198f1a4-7c0e-7e31-8e31-8e318e318e31"
	scimAPIConn    = "0198f1a4-7c0e-7f31-8f31-8f318f318f31"
	scimAPIConn2   = "0198f1a4-7c0e-7f32-8f32-8f328f328f32"
	scimAPISubject = "0198f1a4-7c0e-7d31-8d31-8d318d318d31"
	scimAPISecret  = "scim-api-token-secret"
)

type scimAPIFixture struct {
	ctx    context.Context
	pool   *pgxpool.Pool
	st     *store.Store
	svc    *ceremony.SCIMService
	actor  ceremony.FederationActor
	token  string
	token2 string
	mux    *http.ServeMux
	h      *api.Handler
}

func scimAPISetup(t *testing.T) *scimAPIFixture {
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
		"../db/migrations/0005_scim_provisioning.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0001_add_tenant.up.sql",
		"../../../../irovee-ee/modules/auth/db/overlays/0002_partner_scope.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatalf("read migration %s: %v", mig, err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	if _, err := pool.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS base;
		CREATE TABLE IF NOT EXISTS base.outbox (
			id uuid PRIMARY KEY,
			schema text NOT NULL,
			aggregate text NOT NULL,
			type text NOT NULL,
			payload jsonb NOT NULL,
			idempotency_key text NOT NULL UNIQUE,
			status text NOT NULL DEFAULT 'pending',
			created_at timestamptz NOT NULL DEFAULT now(),
			claimed_at timestamptz NULL
		);`); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.scimapi.test', 'SCIM API Realm', 'auth.scimapi.test', 'SCIM API', 'scim-api-realm', 'active', $1::uuid, $1::uuid, $2, $2)`, []any{scimAPIRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM API App', $2::uuid, 'scim-api-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{scimAPIApp, scimAPIRealm, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM API Tenant', 'scim-api-tenant', true, $2::uuid, $3, $3)`, []any{scimAPITenant, scimAPIApp, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'SCIM API Tenant Two', 'scim-api-tenant-two', true, $2::uuid, $3, $3)`, []any{scimAPITenant2, scimAPIApp, now}},
		{`INSERT INTO auth.clients (id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes, confidential, disabled, require_pkce, allow_refresh, status, authorization_code_lifetime_seconds, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, 'SCIM API Client', '', 'https://app.scimapi.test/callback', 'authorization_code', 'openid', false, false, true, true, 'active', 300, $3, $3)`, []any{scimAPIClient, scimAPIApp, now}},
		{`INSERT INTO auth.identity_connections
			(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 'scim-api-primary', 'https://idp.scimapi.test', 'scim', $4::uuid, NULL, 'active', $5::uuid, $6::uuid, $6::uuid, $7, $7)`,
			[]any{scimAPIConn, scimAPIApp, scimAPIClient, scimAPIRealm, scimAPITenant, scimAPISubject, now}},
		{`INSERT INTO auth.identity_connections
			(id, application_id, client_id, config_version, connection_key, issuer, protocol, realm_id, secret_ref, status, tenant_id, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 1, 'scim-api-secondary', 'https://idp2.scimapi.test', 'scim', $4::uuid, NULL, 'active', $5::uuid, $6::uuid, $6::uuid, $7, $7)`,
			[]any{scimAPIConn2, scimAPIApp, scimAPIClient, scimAPIRealm, scimAPITenant2, scimAPISubject, now}},
	}
	for _, stmt := range stmts {
		if _, err := pool.Exec(ctx, stmt.sql, stmt.args...); err != nil {
			t.Fatalf("seed api scim fixture: %v", err)
		}
	}
	st := store.New(pool)
	svc, err := ceremony.NewSCIMService(st, ceremony.SCIMServiceOptions{
		Config: ceremony.Config{TokenSecret: scimAPISecret}, Enabled: true,
		AllowedConnections: []string{scimAPIConn, scimAPIConn2},
		MaxBodyBytes:       1024, MaxPageSize: 2, DefaultPageSize: 2, MaxFilterLength: 128,
	})
	if err != nil {
		t.Fatal(err)
	}
	actor := ceremony.FederationActor{
		TenantID: scimAPITenant, ApplicationID: scimAPIApp,
		RealmID: scimAPIRealm, Subject: scimAPISubject,
	}
	cfg, err := svc.ConfigureSCIMConnection(ctx, actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimAPIConn, Enabled: true,
		GroupRoleMappings: map[string][]string{"engineering": {"member"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	actor2 := actor
	actor2.TenantID = scimAPITenant2
	cfg2, err := svc.ConfigureSCIMConnection(ctx, actor2, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimAPIConn2, Enabled: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	h := api.NewWithConfig(st, ceremony.Config{TokenSecret: scimAPISecret}, ceremony.WebAuthnConfig{})
	mux := http.NewServeMux()
	h.MountSCIM(mux, api.SCIMHTTPOptions{Service: svc})
	return &scimAPIFixture{
		ctx: ctx, pool: pool, st: st, svc: svc, actor: actor,
		token: cfg.CredentialToken, token2: cfg2.CredentialToken, mux: mux, h: h,
	}
}

func scimAPIReq(method, path string, body any, token, contentType, ifMatch string) *http.Request {
	var reader *strings.Reader
	if body != nil {
		switch v := body.(type) {
		case string:
			reader = strings.NewReader(v)
		default:
			raw, _ := json.Marshal(v)
			reader = strings.NewReader(string(raw))
		}
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	return req
}

func scimAPIServe(h http.Handler, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func scimAPIDecode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode scim json status=%d body=%s err=%v", rec.Code, rec.Body.String(), err)
	}
	return body
}

func scimAPIPath(connID, suffix string) string {
	return "/v1/scim/v2/" + connID + suffix
}

func scimAPIErrorCode(body map[string]any) string {
	code, _ := body["code"].(string)
	return code
}

func TestSCIMHTTPUsersStrictJSONAuthEtagsFiltersPaginationAndDeprovision(t *testing.T) {
	f := scimAPISetup(t)
	const ct = "application/scim+json"

	// Missing/wrong credential fail closed.
	rec := scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users"), nil, "", "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("missing credential status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users"), nil, "wrong-token", "", ""))
	if rec.Code != http.StatusUnauthorized || scimAPIErrorCode(scimAPIDecode(t, rec)) != ceremony.SCIMCodeUnauthorized {
		t.Fatalf("wrong credential status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("content-type") == "" || !strings.Contains(rec.Header().Get("content-type"), "application/scim+json") {
		t.Fatalf("error content-type = %q", rec.Header().Get("content-type"))
	}

	// Default disabled mount fails closed.
	disabledMux := http.NewServeMux()
	f.h.MountSCIM(disabledMux)
	rec = scimAPIServe(disabledMux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users"), nil, f.token, "", ""))
	if rec.Code != http.StatusForbidden || scimAPIErrorCode(scimAPIDecode(t, rec)) != ceremony.SCIMCodeFeatureDisabled {
		t.Fatalf("disabled mount status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Create user strict fixed shape.
	createBody := map[string]any{
		"schemas":     []string{scimUserSchemaConst()},
		"externalId":  "http-ext-1",
		"userName":    "api-alice@example.test",
		"displayName": "Api Alice",
		"name":        map[string]any{"givenName": "Api", "familyName": "Alice"},
		"emails":      []map[string]any{{"value": "api-alice@example.test", "primary": true, "type": "work"}},
		"active":      true,
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), createBody, f.token, ct, ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := scimAPIDecode(t, rec)
	userID, _ := created["id"].(string)
	if userID == "" || created["userName"] != "api-alice@example.test" || created["active"] != true {
		t.Fatalf("created user body = %v", created)
	}
	meta, _ := created["meta"].(map[string]any)
	if meta["resourceType"] != "User" || meta["version"] != `W/"1"` {
		t.Fatalf("created meta = %v", meta)
	}
	if rec.Header().Get("ETag") != `W/"1"` || !strings.HasSuffix(rec.Header().Get("Location"), "/"+userID) {
		t.Fatalf("created headers ETag=%q Location=%q", rec.Header().Get("ETag"), rec.Header().Get("Location"))
	}
	if strings.Contains(rec.Body.String(), f.token) || strings.Contains(rec.Body.String(), scimAPISecret) {
		t.Fatalf("response leaked credential material: %s", rec.Body.String())
	}

	// Second user.
	secondBody := map[string]any{
		"schemas": []string{scimUserSchemaConst()}, "userName": "api-bob@example.test",
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), secondBody, f.token, ct, ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create second user status=%d body=%s", rec.Code, rec.Body.String())
	}
	second := scimAPIDecode(t, rec)
	secondID, _ := second["id"].(string)

	// GET one user.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users/"+userID), nil, f.token, "", ""))
	if rec.Code != http.StatusOK || rec.Header().Get("ETag") != `W/"1"` {
		t.Fatalf("get user status=%d body=%s", rec.Code, rec.Body.String())
	}

	// List + strict filter + pagination bounds.
	filter := url.QueryEscape(`userName eq "api-alice@example.test"`)
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?filter="+filter, nil, f.token, "", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list filtered status=%d body=%s", rec.Code, rec.Body.String())
	}
	listBody := scimAPIDecode(t, rec)
	if listBody["totalResults"].(float64) != 1 || listBody["itemsPerPage"].(float64) != 1 {
		t.Fatalf("filtered list = %v", listBody)
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?startIndex=1&count=1000", nil, f.token, "", ""))
	listBody = scimAPIDecode(t, rec)
	if rec.Code != http.StatusOK || listBody["totalResults"].(float64) != 2 || listBody["itemsPerPage"].(float64) != 2 {
		t.Fatalf("bounded list = %v status=%d", listBody, rec.Code)
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?count=0", nil, f.token, "", ""))
	listBody = scimAPIDecode(t, rec)
	if rec.Code != http.StatusOK || listBody["itemsPerPage"].(float64) != 0 || listBody["totalResults"].(float64) != 2 {
		t.Fatalf("count zero list = %v status=%d", listBody, rec.Code)
	}
	// Injection/unsupported filters rejected with SCIM error.
	for _, bad := range []string{
		`userName eq "x" or 1=1`,
		`userName eq "x" and (id eq "` + userID + `")`,
		`userName sw "a"`,
		strings.Repeat("a", 200),
	} {
		rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?filter="+url.QueryEscape(bad), nil, f.token, "", ""))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("bad filter %q status=%d body=%s", bad, rec.Code, rec.Body.String())
		}
		errBody := scimAPIDecode(t, rec)
		if errBody["scimType"] != "invalidFilter" || errBody["status"] != "400" {
			t.Fatalf("bad filter %q error body=%v", bad, errBody)
		}
	}
	// Escaped quote is treated as literal and safely matches nothing.
	escaped := `userName eq "x\" or 1=1"`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?filter="+url.QueryEscape(escaped), nil, f.token, "", ""))
	if rec.Code != http.StatusOK || scimAPIDecode(t, rec)["totalResults"].(float64) != 0 {
		t.Fatalf("escaped filter status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Strict JSON rejection cases.
	unknown := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"u@example.test","evil":true}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), unknown, f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown field status=%d body=%s", rec.Code, rec.Body.String())
	}
	duplicate := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"a@example.test","userName":"b@example.test"}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), duplicate, f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate key status=%d body=%s", rec.Code, rec.Body.String())
	}
	trailing := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"c@example.test"}{}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), trailing, f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("trailing json status=%d body=%s", rec.Code, rec.Body.String())
	}
	wrongSchema := `{"schemas":["urn:example:unsupported"],"userName":"d@example.test"}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), wrongSchema, f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong schema status=%d body=%s", rec.Code, rec.Body.String())
	}
	oversize := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:User"],"userName":"` + strings.Repeat("e", 1500) + `@example.test"}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), oversize, f.token, ct, ""))
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize body status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), secondBody, f.token, "text/plain", ""))
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("bad content-type status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users")+"?tenant_id="+scimAPITenant2, nil, f.token, "", ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("authority query status=%d body=%s", rec.Code, rec.Body.String())
	}

	// PATCH requires If-Match; stale version fails 412; valid updates active false + audit.
	patchBody := map[string]any{
		"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		"Operations": []map[string]any{
			{"op": "replace", "path": "active", "value": false},
		},
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Users/"+userID), patchBody, f.token, ct, ""))
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("patch missing If-Match status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Users/"+userID), patchBody, f.token, ct, `W/"99"`))
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("patch stale If-Match status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Duplicate keys inside patch op rejected.
	dupPatch := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"active","value":false,"value":true}]}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Users/"+userID), dupPatch, f.token, ct, `W/"1"`))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("duplicate patch value status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Users/"+userID), patchBody, f.token, ct, `W/"1"`))
	if rec.Code != http.StatusOK {
		t.Fatalf("patch user status=%d body=%s", rec.Code, rec.Body.String())
	}
	patched := scimAPIDecode(t, rec)
	if patched["active"] != false || rec.Header().Get("ETag") != `W/"2"` {
		t.Fatalf("patched user body=%v ETag=%q", patched, rec.Header().Get("ETag"))
	}
	var auditCount, outboxCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid AND event_type = 'scim.user.deprovisioned'`, scimAPITenant).Scan(&auditCount); err != nil || auditCount != 1 {
		t.Fatalf("deprovision audit count=%d err=%v", auditCount, err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM base.outbox WHERE type = 'auth.scim.user.deprovisioned'`).Scan(&outboxCount); err != nil || outboxCount != 1 {
		t.Fatalf("deprovision outbox count=%d err=%v", outboxCount, err)
	}

	// PUT replace with If-Match, reactivating; mismatched body id rejected.
	replaceBody := map[string]any{
		"schemas": []string{scimUserSchemaConst()}, "id": userID,
		"externalId": "http-ext-1", "userName": "api-alice@example.test",
		"displayName": "Alice Updated", "active": true,
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPut, scimAPIPath(scimAPIConn, "/Users/"+userID), replaceBody, f.token, ct, `W/"2"`))
	if rec.Code != http.StatusOK || scimAPIDecode(t, rec)["active"] != true {
		t.Fatalf("replace user status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPut, scimAPIPath(scimAPIConn, "/Users/"+userID), replaceBody, f.token, ct, `W/"3"`))
	if rec.Code != http.StatusOK {
		t.Fatalf("second replace status=%d body=%s", rec.Code, rec.Body.String())
	}

	// DELETE requires If-Match; then GET returns 404.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodDelete, scimAPIPath(scimAPIConn, "/Users/"+userID), nil, f.token, "", ""))
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("delete missing If-Match status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodDelete, scimAPIPath(scimAPIConn, "/Users/"+userID), nil, f.token, "", `W/"4"`))
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("delete user status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users/"+userID), nil, f.token, "", ""))
	if rec.Code != http.StatusNotFound || scimAPIErrorCode(scimAPIDecode(t, rec)) != ceremony.SCIMCodeNotFound {
		t.Fatalf("get deleted user status=%d body=%s", rec.Code, rec.Body.String())
	}
	_ = secondID

	// Cross-tenant/connection credential rejection at HTTP.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users"), nil, f.token2, "", ""))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("cross-credential HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, "/scim/v2/"+scimAPIConn+"/Users", nil, f.token, "", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("alias path status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Revoked credential returns 401 typed error.
	if _, err := f.svc.RevokeSCIMCredential(f.ctx, f.actor, scimAPIConn); err != nil {
		t.Fatal(err)
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Users"), nil, f.token, "", ""))
	if rec.Code != http.StatusUnauthorized || scimAPIErrorCode(scimAPIDecode(t, rec)) != ceremony.SCIMCodeCredentialRevoked {
		t.Fatalf("revoked HTTP status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func scimUserSchemaConst() string  { return "urn:ietf:params:scim:schemas:core:2.0:User" }
func scimGroupSchemaConst() string { return "urn:ietf:params:scim:schemas:core:2.0:Group" }

func TestSCIMHTTPGroupsPatchMembersStrictDecodeAndPrivilege(t *testing.T) {
	f := scimAPISetup(t)
	const ct = "application/scim+json"

	// Privilege guard via service config.
	if _, err := f.svc.ConfigureSCIMConnection(f.ctx, f.actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID: scimAPIConn, Enabled: true,
		GroupRoleMappings: map[string][]string{"admins": {"platform_admin"}},
	}); ceremony.SCIMErrorCode(err) != ceremony.SCIMCodePrivilegeDenied {
		t.Fatalf("privilege guard code=%s err=%v", ceremony.SCIMErrorCode(err), err)
	}

	createUser := func(userName string) (string, string) {
		body := map[string]any{"schemas": []string{scimUserSchemaConst()}, "userName": userName}
		rec := scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Users"), body, f.token, ct, ""))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create user %s status=%d body=%s", userName, rec.Code, rec.Body.String())
		}
		decoded := scimAPIDecode(t, rec)
		return decoded["id"].(string), rec.Header().Get("ETag")
	}
	user1, _ := createUser("grp-u1@example.test")
	user2, _ := createUser("grp-u2@example.test")

	createGroup := map[string]any{
		"schemas":     []string{scimGroupSchemaConst()},
		"externalId":  "http-grp-1",
		"displayName": "engineering",
		"members":     []map[string]any{{"value": user1}},
	}
	rec := scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Groups"), createGroup, f.token, ct, ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create group status=%d body=%s", rec.Code, rec.Body.String())
	}
	group := scimAPIDecode(t, rec)
	groupID := group["id"].(string)
	if group["displayName"] != "engineering" || len(group["members"].([]any)) != 1 || rec.Header().Get("ETag") != `W/"1"` {
		t.Fatalf("created group body=%v ETag=%q", group, rec.Header().Get("ETag"))
	}

	// List + filter.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Groups")+"?filter="+url.QueryEscape(`displayName eq "engineering"`), nil, f.token, "", ""))
	if rec.Code != http.StatusOK || scimAPIDecode(t, rec)["totalResults"].(float64) != 1 {
		t.Fatalf("list groups status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Patch add member with If-Match.
	addPatch := map[string]any{
		"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		"Operations": []map[string]any{
			{"op": "add", "path": "members", "value": []map[string]any{{"value": user2}}},
		},
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Groups/"+groupID), addPatch, f.token, ct, `W/"1"`))
	if rec.Code != http.StatusOK {
		t.Fatalf("patch add group member status=%d body=%s", rec.Code, rec.Body.String())
	}
	group = scimAPIDecode(t, rec)
	if len(group["members"].([]any)) != 2 || rec.Header().Get("ETag") != `W/"2"` {
		t.Fatalf("group after add member=%v ETag=%q", group, rec.Header().Get("ETag"))
	}

	// Patch remove member via member filter path (standard SCIM shape).
	removePatch := map[string]any{
		"schemas": []string{"urn:ietf:params:scim:api:messages:2.0:PatchOp"},
		"Operations": []map[string]any{
			{"op": "remove", "path": `members[value eq "` + user1 + `"]`},
		},
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Groups/"+groupID), removePatch, f.token, ct, `W/"2"`))
	if rec.Code != http.StatusOK {
		t.Fatalf("patch remove group member status=%d body=%s", rec.Code, rec.Body.String())
	}
	group = scimAPIDecode(t, rec)
	members := group["members"].([]any)
	if len(members) != 1 || members[0].(map[string]any)["value"] != user2 || rec.Header().Get("ETag") != `W/"3"` {
		t.Fatalf("group after remove member=%v ETag=%q", group, rec.Header().Get("ETag"))
	}

	// PUT replace group display/members with If-Match.
	replaceGroup := map[string]any{
		"schemas": []string{scimGroupSchemaConst()}, "id": groupID,
		"externalId": "http-grp-1", "displayName": "engineering-renamed",
		"members": []map[string]any{{"value": user1}, {"value": user2}},
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPut, scimAPIPath(scimAPIConn, "/Groups/"+groupID), replaceGroup, f.token, ct, `W/"3"`))
	if rec.Code != http.StatusOK || len(scimAPIDecode(t, rec)["members"].([]any)) != 2 {
		t.Fatalf("replace group status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Strict decode: unknown group field, unknown patch op/path, unknown resource key.
	unknownGroup := `{"schemas":["urn:ietf:params:scim:schemas:core:2.0:Group"],"displayName":"x","tenant_id":"t"}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Groups"), unknownGroup, f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown group field status=%d body=%s", rec.Code, rec.Body.String())
	}
	badPatch := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"tenant_id","value":"x"}]}`
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPatch, scimAPIPath(scimAPIConn, "/Groups/"+groupID), badPatch, f.token, ct, `W/"4"`))
	if rec.Code != http.StatusBadRequest || scimAPIDecode(t, rec)["scimType"] != "invalidPath" {
		t.Fatalf("bad group patch status=%d body=%s", rec.Code, rec.Body.String())
	}
	unknownMemberGroup, _ := json.Marshal(map[string]any{
		"schemas": []string{scimGroupSchemaConst()}, "displayName": "new-group",
		"members": []map[string]any{{"value": "0198f1a4-7c0e-7c99-8c99-8c998c998c99"}},
	})
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodPost, scimAPIPath(scimAPIConn, "/Groups"), string(unknownMemberGroup), f.token, ct, ""))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("unknown member status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Delete with stale then valid version; subsequent lookup 404.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodDelete, scimAPIPath(scimAPIConn, "/Groups/"+groupID), nil, f.token, "", `W/"3"`))
	if rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("delete group stale status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodDelete, scimAPIPath(scimAPIConn, "/Groups/"+groupID), nil, f.token, "", `W/"4"`))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete group status=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/Groups/"+groupID), nil, f.token, "", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted group status=%d body=%s", rec.Code, rec.Body.String())
	}

	// ServiceProviderConfig route fail-closed/valid.
	rec = scimAPIServe(f.mux, scimAPIReq(http.MethodGet, scimAPIPath(scimAPIConn, "/ServiceProviderConfig"), nil, f.token, "", ""))
	if rec.Code != http.StatusOK || !bytes.Contains(rec.Body.Bytes(), []byte("ServiceProviderConfig")) {
		t.Fatalf("service provider config status=%d body=%s", rec.Code, rec.Body.String())
	}
}
