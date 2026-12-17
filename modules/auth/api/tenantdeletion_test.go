package api_test

// Wave-6 tenant deletion state-machine proofs: request with exact tenant
// name confirmation, Auth credential revocation, purge job scheduling,
// cancel/restore before purge start, retry of failed requests, due execute
// through a port (no cross-schema destructive action in repository), and
// payload authority-field rejection.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type wave6DeletionExecutor struct {
	calls []ceremony.TenantDeletionExecution
	err   error
}

func (e *wave6DeletionExecutor) ExecuteTenantDeletion(_ context.Context, execution ceremony.TenantDeletionExecution) error {
	e.calls = append(e.calls, execution)
	return e.err
}

func TestTenantDeletionRequestCancelExecuteTransitions(t *testing.T) {
	ctx, pool, st := wave6Pool(t)
	wave6SeedBase(t, ctx, pool)
	current := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return current }
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_module_entitlements
		(id, tenant_id, app_id, module_key, status, enabled_at, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $3::uuid, 'school', 'enabled', $4, 'seed'),
		       (gen_random_uuid(), $2::uuid, $3::uuid, 'school', 'enabled', $4, 'seed')`,
		wave6TenantA, wave6TenantB, wave6App, current); err != nil {
		t.Fatalf("seed tenant module entitlements: %v", err)
	}
	const apiKeyID = "0198f1a4-7c0e-7f10-8f10-8f108f108f10"
	if _, err := pool.Exec(ctx, `INSERT INTO auth.api_keys
		(id, tenant_id, owner_type, owner_id, key_prefix, key_hash, name, status)
		VALUES ($1::uuid, $2::uuid, 'user', $3, 'wk6_', 'hash-wave6', 'wave6-key', 'active')`,
		apiKeyID, wave6TenantA, wave6Account); err != nil {
		t.Fatalf("seed api key: %v", err)
	}
	exec := &wave6DeletionExecutor{}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountModulePurge(mux, api.ModulePurgeHTTPOptions{Now: clock, TenantDeletionExecutor: exec})
	do := func(req *http.Request) *httptest.ResponseRecorder { return wave6Serve(mux, req) }

	// Authority field in body rejected; wrong confirmation name rejected.
	req := wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-requests",
		strings.NewReader(`{"reason":"closing","confirm_name":"Acme Tenant","tenant_id":"`+wave6TenantB+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("request tenant_id body = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-requests",
		strings.NewReader(`{"reason":"closing","confirm_name":"Wrong Name"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("wrong confirm_name = %d %s", rec.Code, rec.Body.String())
	}

	// Request creates pending request, revokes Auth credentials, schedules purge job.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-requests",
		strings.NewReader(`{"reason":"closing","confirm_name":"Acme Tenant"}`)), wave6TenantA, wave6App, wave6Account)
	rec := do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("request deletion = %d %s", rec.Code, rec.Body.String())
	}
	firstReq := wave6Decode(t, rec)
	firstID, _ := firstReq["id"].(string)
	if firstID == "" || firstReq["status"] != "pending" || firstReq["target_kind"] != "tenant" || firstReq["retention_days"].(float64) != 15 {
		t.Fatalf("unexpected deletion request: %#v", firstReq)
	}
	var sessionStatus, apiKeyStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.sessions WHERE id::text = $1`, wave6Session).Scan(&sessionStatus); err != nil {
		t.Fatal(err)
	}
	if sessionStatus != "revoked" {
		t.Fatalf("session status after deletion request = %s", sessionStatus)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.api_keys WHERE id::text = $1`, apiKeyID).Scan(&apiKeyStatus); err != nil {
		t.Fatal(err)
	}
	if apiKeyStatus != "revoked" {
		t.Fatalf("api key status after deletion request = %s", apiKeyStatus)
	}
	var jobID, jobStatus string
	if err := pool.QueryRow(ctx, `SELECT id::text, status FROM auth.module_purge_jobs WHERE deletion_request_id::text = $1`, firstID).Scan(&jobID, &jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "pending" {
		t.Fatalf("scheduled purge job status = %s", jobStatus)
	}

	// Read returns the latest request for the token tenant.
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-deletion-request", nil), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["id"] != firstID || wave6Decode(t, rec)["status"] != "pending" {
		t.Fatalf("get deletion request = %d %s", rec.Code, rec.Body.String())
	}

	// Cancel/restore before purge_after cancels pending purge jobs.
	current = current.Add(time.Second)
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/restore",
		strings.NewReader(`{"reason":"changed mind"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("restore deletion = %d %s", rec.Code, rec.Body.String())
	}
	restored := wave6Decode(t, rec)
	if restored["status"] != "restored" || restored["restored_at"] == nil {
		t.Fatalf("restored request = %#v", restored)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.module_purge_jobs WHERE id::text = $1`, jobID).Scan(&jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "cancelled" {
		t.Fatalf("cancelled purge job status = %s", jobStatus)
	}
	// Execute after restore is not ready.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/execute",
		strings.NewReader(`{}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusConflict {
		t.Fatalf("execute restored request = %d %s", rec.Code, rec.Body.String())
	}

	// New request schedules a fresh purge job; execute stays blocked while
	// module job is pending, then completes through port after job completion.
	current = current.Add(time.Second)
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-requests",
		strings.NewReader(`{"reason":"closing for real","confirm_name":"Acme Tenant"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("second request deletion = %d %s", rec.Code, rec.Body.String())
	}
	second := wave6Decode(t, rec)
	secondID, _ := second["id"].(string)
	if secondID == "" || secondID == firstID || second["status"] != "pending" {
		t.Fatalf("second deletion request = %#v", second)
	}
	var secondJobID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM auth.module_purge_jobs WHERE deletion_request_id::text = $1`, secondID).Scan(&secondJobID); err != nil {
		t.Fatal(err)
	}
	current = current.Add(16 * 24 * time.Hour)
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/execute",
		strings.NewReader(`{"reason":"execute"}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusConflict {
		t.Fatalf("execute with pending module job = %d %s", rec.Code, rec.Body.String())
	}
	if len(exec.calls) != 0 {
		t.Fatalf("executor called before readiness: %#v", exec.calls)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'completed', completed_at = $2, updated_at = $2 WHERE id::text = $1`, secondJobID, current); err != nil {
		t.Fatal(err)
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/execute",
		strings.NewReader(`{"reason":"approved"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("execute deletion = %d %s", rec.Code, rec.Body.String())
	}
	completed := wave6Decode(t, rec)
	if completed["status"] != "completed" || completed["completed_at"] == nil {
		t.Fatalf("completed deletion = %#v", completed)
	}
	if len(exec.calls) != 1 || exec.calls[0].RequestID != secondID || exec.calls[0].TenantID != wave6TenantA || exec.calls[0].ConfirmedBy != wave6Account {
		t.Fatalf("execution port calls = %#v", exec.calls)
	}
	var tenantName, accessState string
	var active bool
	if err := pool.QueryRow(ctx, `SELECT name, active, access_state FROM auth.tenants WHERE id::text = $1`, wave6TenantA).Scan(&tenantName, &active, &accessState); err != nil {
		t.Fatal(err)
	}
	if tenantName != "Deleted tenant" || active || accessState != "retired" {
		t.Fatalf("tenant tombstone = name=%q active=%v state=%s", tenantName, active, accessState)
	}
	var sessionCount, proofRequests, proofJobs int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.sessions WHERE tenant_id::text = $1`, wave6TenantA).Scan(&sessionCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.tenant_deletion_requests WHERE tenant_id::text = $1`, wave6TenantA).Scan(&proofRequests); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_jobs WHERE tenant_id::text = $1 AND deletion_request_id::text = $2`, wave6TenantA, secondID).Scan(&proofJobs); err != nil {
		t.Fatal(err)
	}
	if sessionCount != 0 || proofRequests != 2 || proofJobs != 1 {
		t.Fatalf("proof/tombstone counts sessions=%d requests=%d jobs=%d", sessionCount, proofRequests, proofJobs)
	}

	// Failed execution is recorded and retry resets failed purge jobs.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-requests",
		strings.NewReader(`{"reason":"closing beta","confirm_name":"Beta Tenant"}`)), wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("beta request deletion = %d %s", rec.Code, rec.Body.String())
	}
	betaReq := wave6Decode(t, rec)
	betaID, _ := betaReq["id"].(string)
	var betaJobID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM auth.module_purge_jobs WHERE deletion_request_id::text = $1`, betaID).Scan(&betaJobID); err != nil {
		t.Fatal(err)
	}
	current = current.Add(16 * 24 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'completed', completed_at = $2, updated_at = $2 WHERE id::text = $1`, betaJobID, current); err != nil {
		t.Fatal(err)
	}
	exec.err = errors.New("downstream outage")
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/execute",
		strings.NewReader(`{}`)), wave6TenantB, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusBadGateway {
		t.Fatalf("failed execute = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/tenant-deletion-request", nil), wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["status"] != "failed" || !strings.Contains(fmt.Sprint(wave6Decode(t, rec)["last_error"]), "downstream outage") {
		t.Fatalf("failed deletion state = %d %s", rec.Code, rec.Body.String())
	}
	// Simulate a module purge participant failing so retry has a failed job
	// to reset, matching the legacy retry contract.
	if _, err := pool.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'failed', last_error = 'module failed', updated_at = $2 WHERE id::text = $1`, betaJobID, current); err != nil {
		t.Fatal(err)
	}
	exec.err = nil
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/retry",
		strings.NewReader(`{"reason":"operators fixed downstream"}`)), wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["status"] != "pending" {
		t.Fatalf("retry deletion = %d %s", rec.Code, rec.Body.String())
	}
	var betaJobStatus string
	var betaGeneration int
	if err := pool.QueryRow(ctx, `SELECT status, generation FROM auth.module_purge_jobs WHERE id::text = $1`, betaJobID).Scan(&betaJobStatus, &betaGeneration); err != nil {
		t.Fatal(err)
	}
	if betaJobStatus != "pending" || betaGeneration != 2 {
		t.Fatalf("retried beta job = %s generation=%d", betaJobStatus, betaGeneration)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'completed', completed_at = $2, updated_at = $2 WHERE id::text = $1`, betaJobID, current); err != nil {
		t.Fatal(err)
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/tenant-deletion-request/execute",
		strings.NewReader(`{}`)), wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["status"] != "completed" {
		t.Fatalf("execute after retry = %d %s", rec.Code, rec.Body.String())
	}
	if len(exec.calls) != 3 {
		t.Fatalf("executor calls after retry = %d", len(exec.calls))
	}
}
