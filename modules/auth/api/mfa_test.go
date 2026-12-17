package api_test

// Wave-3b MFA handler proofs: token-context tenant discipline (401
// without claims, 400 on client-supplied tenant_id), enrollment
// through the plain http.Handler API, factor listing, policy upsert
// and evaluation, and recovery-code generation.

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	mfaAPITenant = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	mfaAPIApp    = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	mfaAPIRealm  = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	mfaAPIUser   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	mfaAPISecret = "test-secret"
)

func mfaAPISetup(t *testing.T) (*pgxpool.Pool, *store.Store) {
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
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, realm_id, name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'test-app', 'test-app', 'active', $3::uuid, $3::uuid)`,
		mfaAPIApp, mfaAPIRealm, mfaAPIUser); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.accounts
		(id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`,
		mfaAPIUser, mfaAPIRealm); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants
		(id, name, slug, app_id, active) VALUES ($1::uuid, 'Test Org', 'test-org', $2::uuid, true)`,
		mfaAPITenant, mfaAPIApp); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		mfaAPITenant, mfaAPIUser); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
	return pool, store.New(pool)
}

func mfaAPIClaimsContext(req *http.Request) *http.Request {
	claims := &httpx.Claims{TenantID: mfaAPITenant}
	claims.Subject = mfaAPIUser
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func mfaAPIServe(mux *http.ServeMux, req *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestMFAHandlersTenantContextAndLifecycle(t *testing.T) {
	pool, st := mfaAPISetup(t)
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountMFA(mux, api.MFAHandlerConfig{
		Ceremony: ceremony.Config{PasswordPepper: "pepper", TokenSecret: mfaAPISecret},
	})

	// Missing token context fails closed.
	req := httptest.NewRequest(http.MethodPost, "/v1/mfa/enroll", bytes.NewBufferString(`{}`))
	rec := mfaAPIServe(mux, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("enroll without claims = %d, want 401", rec.Code)
	}

	// Client-supplied tenant_id in body is rejected.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/mfa/enroll",
		bytes.NewBufferString(`{"tenant_id":"`+mfaAPITenant+`","display_name":"phone"}`)))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("enroll with body tenant_id = %d, want 400", rec.Code)
	}

	// Valid enroll.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/mfa/enroll",
		bytes.NewBufferString(`{"display_name":"phone"}`)))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("enroll = %d body=%s, want 201", rec.Code, rec.Body.String())
	}
	var enrolled ceremony.MFAEnrollResult
	if err := json.Unmarshal(rec.Body.Bytes(), &enrolled); err != nil {
		t.Fatal(err)
	}
	if enrolled.FactorID == "" || enrolled.ChallengeID == "" || enrolled.Secret == "" ||
		len(enrolled.OTPAuthURI) < len("otpauth://totp/") {
		t.Fatalf("enroll response incomplete: %+v", enrolled)
	}

	// List factors.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodGet, "/v1/mfa/factors", nil))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list factors = %d body=%s", rec.Code, rec.Body.String())
	}
	var list struct {
		Items []ceremony.MFAFactorSummary `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].ID != enrolled.FactorID || list.Items[0].Status != "pending" {
		t.Fatalf("factor list wrong: %+v", list.Items)
	}

	// Verify via HTTP with computed TOTP for the current step; use
	// a handler clock aligned with the server's default now by issuing
	// a fresh enroll in a deterministic-clock harness is covered by
	// ceremony tests, so here we assert policy + recovery routes.
	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPut, "/v1/mfa/policy",
		bytes.NewBufferString(`{"required":true,"allowed_factors":["authy_compatible_totp"]}`)))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upsert policy = %d body=%s", rec.Code, rec.Body.String())
	}
	var policy ceremony.MFAPolicyResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &policy); err != nil {
		t.Fatal(err)
	}
	if !policy.Required || policy.TenantID != mfaAPITenant {
		t.Fatalf("policy response wrong: %+v", policy)
	}

	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodGet, "/v1/mfa/policy/evaluation", nil))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("evaluate policy = %d body=%s", rec.Code, rec.Body.String())
	}
	var eval ceremony.MFAPolicyEvaluation
	if err := json.Unmarshal(rec.Body.Bytes(), &eval); err != nil {
		t.Fatal(err)
	}
	if !eval.Required || eval.Enrolled {
		t.Fatalf("evaluation wrong: %+v", eval)
	}

	req = mfaAPIClaimsContext(httptest.NewRequest(http.MethodPost, "/v1/mfa/recovery-codes", nil))
	rec = mfaAPIServe(mux, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("recovery codes = %d body=%s", rec.Code, rec.Body.String())
	}
	var codes ceremony.MFARecoveryCodesResult
	if err := json.Unmarshal(rec.Body.Bytes(), &codes); err != nil {
		t.Fatal(err)
	}
	if len(codes.Codes) != 10 {
		t.Fatalf("expected 10 codes, got %d", len(codes.Codes))
	}
	_ = pool
}
