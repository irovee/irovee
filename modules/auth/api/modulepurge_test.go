package api_test

// Wave-6 module purge-lite proofs: idempotent job creation, leased port
// dispatch, immutable terminal evidence, idempotent event inbox replay,
// failed/retry/cancel states, local purge_mode=none completion, and strict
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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type wave6PurgePort struct {
	events []ceremony.ModulePurgeDispatchEvent
	err    error
}

func (p *wave6PurgePort) PublishModulePurgeRequested(_ context.Context, event ceremony.ModulePurgeDispatchEvent) error {
	if p.err != nil {
		return p.err
	}
	p.events = append(p.events, event)
	return nil
}

func wave6SeedPurgeModules(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.platform_modules
		(id, module_key, display_name, description, manifest_version, status, origin, purge_mode, purge_readiness, removable)
		VALUES (gen_random_uuid(), 'school', 'School', 'School module', 'v1', 'active', 'platform', 'event_v1', 'pending', true),
		       (gen_random_uuid(), 'schoolfail', 'School Fail', 'Fail module', 'v1', 'active', 'platform', 'event_v1', 'pending', true),
		       (gen_random_uuid(), 'schoolnone', 'School None', 'No data module', 'v1', 'active', 'platform', 'none', 'verified', true)`); err != nil {
		t.Fatalf("seed purge modules: %v", err)
	}
}

func TestModulePurgeEventIdempotentReplayAndTerminalEvidence(t *testing.T) {
	ctx, pool, st := wave6Pool(t)
	wave6SeedBase(t, ctx, pool)
	wave6SeedPurgeModules(t, ctx, pool)
	current := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return current }
	port := &wave6PurgePort{}
	svc, err := ceremony.NewModulePurgeService(st,
		ceremony.WithModulePurgeClock(clock),
		ceremony.WithModulePurgeDispatchPort(port),
		ceremony.WithModulePurgeLease(time.Minute),
		ceremony.WithModulePurgeMaxAttempts(2))
	if err != nil {
		t.Fatal(err)
	}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountModulePurge(mux, api.ModulePurgeHTTPOptions{Service: svc, Now: clock})
	do := func(req *http.Request) *httptest.ResponseRecorder { return wave6Serve(mux, req) }

	due := current.Format(time.RFC3339)
	// Payload authority field is rejected.
	req := wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-jobs",
		strings.NewReader(`{"module_key":"school","due_at":"`+due+`","tenant_id":"`+wave6TenantB+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("create job tenant_id body = %d %s", rec.Code, rec.Body.String())
	}
	// Create job idempotently; replay with same due_at returns same job.
	createBody := `{"module_key":"school","due_at":"` + due + `","reason":"retention elapsed"}`
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-jobs", strings.NewReader(createBody)), wave6TenantA, wave6App, wave6Account)
	rec := do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create job = %d %s", rec.Code, rec.Body.String())
	}
	jobBody := wave6Decode(t, rec)
	jobID, _ := jobBody["id"].(string)
	if jobID == "" || jobBody["status"] != "pending" || jobBody["purge_mode"] != "event_v1" {
		t.Fatalf("unexpected job response: %#v", jobBody)
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-jobs", strings.NewReader(createBody)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated || wave6Decode(t, rec)["id"] != jobID {
		t.Fatalf("idempotent create job = %d %s", rec.Code, rec.Body.String())
	}
	var jobCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_jobs WHERE tenant_id::text = $1 AND module_key = 'school'`, wave6TenantA).Scan(&jobCount); err != nil {
		t.Fatal(err)
	}
	if jobCount != 1 {
		t.Fatalf("idempotent create produced %d jobs", jobCount)
	}

	// Dispatch through the port; never writes cross-schema.
	if err := svc.DispatchOnce(ctx); err != nil {
		t.Fatalf("dispatch once: %v", err)
	}
	if len(port.events) != 1 || port.events[0].JobID != jobID || port.events[0].EventType != "auth.module_data.purge_requested" {
		t.Fatalf("dispatch port events = %#v", port.events)
	}
	attemptID := port.events[0].AttemptID
	var jobStatus string
	var attempts int
	if err := pool.QueryRow(ctx, `SELECT status, attempts FROM auth.module_purge_jobs WHERE id::text = $1`, jobID).Scan(&jobStatus, &attempts); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "dispatched" || attempts != 1 {
		t.Fatalf("dispatched job state = %s attempts=%d", jobStatus, attempts)
	}

	// Terminal event with payload authority field is rejected.
	terminalForged := `{"event_id":"evt-forged","job_id":"` + jobID + `","event_type":"auth.module_data.purge_completed","outcome":"completed","tenant_id":"` + wave6TenantB + `"}`
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-events/terminal", strings.NewReader(terminalForged)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("terminal forged tenant = %d %s", rec.Code, rec.Body.String())
	}

	terminalBody := fmt.Sprintf(`{"event_id":"evt-complete-1","job_id":%q,"attempt_id":%q,
		"event_type":"auth.module_data.purge_completed","outcome":"completed",
		"source_module":"school","manifest_version":"v1","manifest_hash":"manifest-hash",
		"result_digest":"result-digest","deleted_rows":3,"anonymized_rows":1,"retained_rows":0,
		"retention_evidence_refs":["ref-1"],"occurred_at":%q}`,
		jobID, attemptID, current.Format(time.RFC3339))
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-events/terminal", strings.NewReader(terminalBody)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("record terminal = %d %s", rec.Code, rec.Body.String())
	}
	if wave6Decode(t, rec)["replay"] != false {
		t.Fatalf("first terminal record reported replay: %s", rec.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.module_purge_jobs WHERE id::text = $1`, jobID).Scan(&jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "completed" {
		t.Fatalf("completed job status = %s", jobStatus)
	}
	var evidenceCount, inboxCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_terminal_evidence WHERE job_id::text = $1`, jobID).Scan(&evidenceCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_event_inbox WHERE event_id = 'evt-complete-1'`).Scan(&inboxCount); err != nil {
		t.Fatal(err)
	}
	if evidenceCount != 1 || inboxCount != 1 {
		t.Fatalf("terminal counts evidence=%d inbox=%d", evidenceCount, inboxCount)
	}
	// Replay of the same event id is idempotent: no duplicate evidence, no state change.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-events/terminal", strings.NewReader(terminalBody)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["replay"] != true {
		t.Fatalf("replay terminal = %d %s", rec.Code, rec.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_terminal_evidence WHERE job_id::text = $1`, jobID).Scan(&evidenceCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_event_inbox WHERE event_id = 'evt-complete-1'`).Scan(&inboxCount); err != nil {
		t.Fatal(err)
	}
	if evidenceCount != 1 || inboxCount != 1 {
		t.Fatalf("replayed terminal counts evidence=%d inbox=%d", evidenceCount, inboxCount)
	}

	// Failed terminal evidence transitions job to failed, then retry/cancel.
	failCreate := `{"module_key":"schoolfail","due_at":"` + due + `"}`
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-jobs", strings.NewReader(failCreate)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create fail job = %d %s", rec.Code, rec.Body.String())
	}
	failJobID, _ := wave6Decode(t, rec)["id"].(string)
	if err := svc.DispatchOnce(ctx); err != nil {
		t.Fatalf("dispatch fail job: %v", err)
	}
	if len(port.events) != 2 {
		t.Fatalf("dispatch events len = %d", len(port.events))
	}
	failAttemptID := port.events[1].AttemptID
	record, err := svc.RecordTerminal(ctx, store.ModulePurgeTerminalEvidence{
		EventID: "evt-fail-1", JobID: failJobID, AttemptID: failAttemptID, Generation: 1,
		EventType: store.ModulePurgeEventTypeFailed, Outcome: "failed",
		TenantID: wave6TenantA, AppID: wave6App, ModuleKey: "schoolfail", SourceModule: "schoolfail",
		FailedStep: "delete_accounts", ErrorCode: "E_DELETE_FAILED", Attempts: 1, OccurredAt: current,
	})
	if err != nil || record.Replay {
		t.Fatalf("record failed terminal: record=%+v err=%v", record, err)
	}
	var lastError string
	if err := pool.QueryRow(ctx, `SELECT status, last_error FROM auth.module_purge_jobs WHERE id::text = $1`, failJobID).Scan(&jobStatus, &lastError); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "failed" || !strings.Contains(lastError, "E_DELETE_FAILED") {
		t.Fatalf("failed job state = %s err=%s", jobStatus, lastError)
	}
	retried, err := svc.RetryJob(ctx, wave6TenantA, failJobID, wave6Account, "retry purge")
	if err != nil {
		t.Fatalf("retry job: %v", err)
	}
	if retried.Status != "pending" || retried.Generation != 2 || retried.Attempts != 0 || retried.AttemptID == "" || retried.AttemptID == failAttemptID {
		t.Fatalf("retried job = %+v", retried)
	}
	cancelled, err := svc.CancelJob(ctx, wave6TenantA, failJobID, wave6Account, "cancel retry")
	if err != nil || cancelled.Status != "cancelled" {
		t.Fatalf("cancel retried job = %+v err=%v", cancelled, err)
	}
	if again, err := svc.CancelJob(ctx, wave6TenantA, failJobID, wave6Account, "cancel again"); err != nil || again.Status != "cancelled" {
		t.Fatalf("idempotent cancel = %+v err=%v", again, err)
	}
	if _, err := svc.RetryJob(ctx, wave6TenantA, failJobID, wave6Account, "retry cancelled"); !errors.Is(err, ceremony.ErrModulePurgeConflict) {
		t.Fatalf("retry cancelled job err = %v", err)
	}

	// purge_mode=none completes locally with inbox evidence and no port event.
	noneCreate := `{"module_key":"schoolnone","due_at":"` + due + `"}`
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/module-purge-jobs", strings.NewReader(noneCreate)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create none job = %d %s", rec.Code, rec.Body.String())
	}
	noneJobID, _ := wave6Decode(t, rec)["id"].(string)
	if err := svc.DispatchOnce(ctx); err != nil {
		t.Fatalf("dispatch none job: %v", err)
	}
	if len(port.events) != 2 {
		t.Fatalf("local completion called dispatch port: %#v", port.events)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.module_purge_jobs WHERE id::text = $1`, noneJobID).Scan(&jobStatus); err != nil {
		t.Fatal(err)
	}
	if jobStatus != "completed" {
		t.Fatalf("none job status = %s", jobStatus)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_event_inbox WHERE event_id = $1`, noneJobID+":completed").Scan(&inboxCount); err != nil {
		t.Fatal(err)
	}
	if inboxCount != 1 {
		t.Fatalf("local completion inbox rows = %d", inboxCount)
	}
}
