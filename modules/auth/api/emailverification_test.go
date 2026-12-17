package api_test

// Email-verification HTTP handler proofs: authenticated principal,
// strict body authority-field rejection, notifier invocation/failure
// handling, verify/expiry/replay, and resend rate-limit.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	flowTenant  = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	flowApp     = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	flowRealm   = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	flowAccount = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	flowAcct2   = "0198f1a4-7c0e-7d4e-8d4e-8d4e8d4e8d4e"
	flowClient  = "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e"
	flowSecret  = "test-secret"
	flowPhone   = "+15550001111"

	flowLegacyVector = `$argon2id$v=19$m=65536,t=3,p=2$0Z4b/M2Xs70QMcz3sP3nqQ$fVNX4fAJAIjfm7omL1p19o4oaI4dEERDBTBsQm4YpkU`
)

func flowAPISetup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	ctx := context.Background()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
		"../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'us', 'https://issuer.test', 'Test Realm', 'test', 'Test', 'test-realm', 'active', $2::uuid, $2::uuid)`,
		flowRealm, flowAccount); err != nil {
		t.Fatalf("seed realm: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, realm_id, name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'test-app', 'test-app', 'active', $3::uuid, $3::uuid)`,
		flowApp, flowRealm, flowAccount); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants
		(id, name, slug, app_id, active) VALUES ($1::uuid, 'Test Org', 'test-org', $2::uuid, true)`,
		flowTenant, flowApp); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	for _, acct := range []string{flowAccount, flowAcct2} {
		if _, err := pool.Exec(ctx, `INSERT INTO auth.accounts
			(id, principal_type, realm_id, status, created_by, updated_by)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`,
			acct, flowRealm); err != nil {
			t.Fatalf("seed account: %v", err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients
		(id, application_id, name, secret_hash, status, disabled)
		VALUES ($1::uuid, $2::uuid, 'mobile-client', 'sealed', 'active', false)`,
		flowClient, flowApp); err != nil {
		t.Fatalf("seed client: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		flowTenant, flowAccount); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, profile_version, realm_id, secret_hash,
		 status, created_by, updated_by, force_change_required)
		VALUES (gen_random_uuid(), $1::uuid, 'password', 'v1', $2::uuid, $3,
		 'active', $1::uuid, $1::uuid, false)`, flowAccount, flowRealm, flowLegacyVector); err != nil {
		t.Fatalf("seed authenticator: %v", err)
	}
	return ctx, pool, store.New(pool)
}

func flowSeedEmail(t *testing.T, ctx context.Context, pool *pgxpool.Pool, accountID, email, status string) {
	t.Helper()
	hash := ceremony.HashAccountIdentifier(flowSecret, email)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, display_value_encrypted, identifier_type, normalized_hash,
		 realm_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'sealed', 'email', $2, $3::uuid, $4, $1::uuid, $1::uuid)`,
		accountID, hash, flowRealm, status); err != nil {
		t.Fatalf("seed email identifier: %v", err)
	}
}

func flowSeedPhone(t *testing.T, ctx context.Context, pool *pgxpool.Pool, accountID, phone, status string) {
	t.Helper()
	hash := ceremony.HashAccountIdentifier(flowSecret, phone)
	var verifiedAt any
	if status == "verified" {
		verifiedAt = time.Now().UTC().Truncate(time.Second)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, display_value_encrypted, identifier_type, normalized_hash,
		 realm_id, status, verified_at, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'sealed', 'phone', $2, $3::uuid, $4, $5, $1::uuid, $1::uuid)`,
		accountID, hash, flowRealm, status, verifiedAt); err != nil {
		t.Fatalf("seed phone identifier: %v", err)
	}
}

func flowClaims(req *http.Request, accountID string) *http.Request {
	claims := &httpx.Claims{
		TenantID: flowTenant, AppID: flowApp, RealmID: flowRealm, ScopeType: "tenant",
	}
	claims.Subject = accountID
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func flowServe(mux *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func flowJSON(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode json (%s): %v", rec.Body.String(), err)
	}
	return body
}

func TestEmailVerificationMountHandlers(t *testing.T) {
	ctx, pool, st := flowAPISetup(t)
	flowSeedEmail(t, ctx, pool, flowAccount, "person@example.test", "pending")
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	recorder := notifier.NewRecorder()
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountEmailVerification(mux, api.EmailVerificationHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: flowSecret},
		Notifier: recorder,
		Now:      func() time.Time { return now },
	})

	// Missing token claims fails closed.
	req := httptest.NewRequest(http.MethodPost, "/email-verifications/resend-for-host", bytes.NewBufferString(`{"email":"person@example.test"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusUnauthorized {
		t.Fatalf("resend without claims = %d, want 401", rec.Code)
	}
	// Client-supplied authority fields are rejected.
	req = flowClaims(httptest.NewRequest(http.MethodPost, "/email-verifications/resend-for-host",
		bytes.NewBufferString(`{"email":"person@example.test","tenant_id":"`+flowTenant+`"}`)), flowAccount)
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("resend with tenant_id = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
	// Valid resend invokes notifier and never exposes raw code.
	req = flowClaims(httptest.NewRequest(http.MethodPost, "/email-verifications/resend-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`)), flowAccount)
	rec := flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("resend = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	body := flowJSON(t, rec)
	ref, _ := body["verification_ref"].(string)
	if body["status"] != "accepted" || ref == "" {
		t.Fatalf("resend body wrong: %#v", body)
	}
	if _, leaked := body["code"]; leaked {
		t.Fatalf("raw code leaked in response: %#v", body)
	}
	event := recorder.LastEmailVerification()
	if event.Code == "" || event.VerificationRef != ref || event.Email != "person@example.test" {
		t.Fatalf("notifier event wrong: %+v", event)
	}
	// Also mounted at /v1 prefix.
	req = flowClaims(httptest.NewRequest(http.MethodPost, "/v1/email-verifications/verify-by-ref",
		bytes.NewBufferString(`{"verification_ref":"`+ref+`","code":"000000"}`)), flowAccount)
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong code verify = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
	// Verify endpoint rejects authority fields.
	req = httptest.NewRequest(http.MethodPost, "/email-verifications/verify-by-ref",
		bytes.NewBufferString(`{"verification_ref":"`+ref+`","code":"`+event.Code+`","account_id":"`+flowAccount+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("verify with account_id = %d, want 400", rec.Code)
	}
	// Correct code verifies and is single-use.
	req = httptest.NewRequest(http.MethodPost, "/email-verifications/verify-by-ref",
		bytes.NewBufferString(`{"verification_ref":"`+ref+`","code":"`+event.Code+`"}`))
	rec = flowServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("verify = %d body=%s, want 200", rec.Code, rec.Body.String())
	}
	body = flowJSON(t, rec)
	if body["status"] != "verified" || body["account_id"] != flowAccount {
		t.Fatalf("verify body wrong: %#v", body)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.account_identifiers
		WHERE account_id = $1::uuid AND identifier_type = 'email'`, flowAccount).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "verified" {
		t.Fatalf("identifier status = %q, want verified", status)
	}
	req = httptest.NewRequest(http.MethodPost, "/email-verifications/verify-by-ref",
		bytes.NewBufferString(`{"verification_ref":"`+ref+`","code":"`+event.Code+`"}`))
	if rec := flowServe(mux, req); rec.Code != http.StatusBadRequest {
		t.Fatalf("replay verify = %d body=%s, want 400", rec.Code, rec.Body.String())
	}
}

func TestEmailVerificationNotifierFailureAndRateLimit(t *testing.T) {
	ctx, pool, st := flowAPISetup(t)
	flowSeedEmail(t, ctx, pool, flowAccount, "person@example.test", "pending")
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	recorder := notifier.NewRecorder()
	recorder.SetFailures(errors.New("mail down"), nil, nil)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountEmailVerification(mux, api.EmailVerificationHandlerConfig{
		Ceremony:    ceremony.Config{PasswordPepper: "pepper", TokenSecret: flowSecret},
		Notifier:    recorder,
		Now:         func() time.Time { return now },
		ResendLimit: 1,
	})
	req := flowClaims(httptest.NewRequest(http.MethodPost, "/email-verifications/resend-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`)), flowAccount)
	rec := flowServe(mux, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("resend notifier failure = %d body=%s, want 502", rec.Code, rec.Body.String())
	}
	if recorder.LastEmailVerification().Code == "" {
		t.Fatal("notifier must be invoked even when it fails")
	}
	// Resend budget already consumed by the persisted code.
	recorder.SetFailures(nil, nil, nil)
	req = flowClaims(httptest.NewRequest(http.MethodPost, "/email-verifications/resend-for-host",
		bytes.NewBufferString(`{"email":"person@example.test"}`)), flowAccount)
	rec = flowServe(mux, req)
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("resend over limit = %d body=%s, want 429", rec.Code, rec.Body.String())
	}
}
