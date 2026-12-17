package api_test

// Wave-6 module entitlement HTTP + repository proofs: App ceiling, tenant
// grant/remove/restore, dependency checks, append-only entitlement
// history, effective entitlement computation, deletion retention policy,
// cross-tenant isolation, and payload authority-field rejection.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/api"
)

func wave6SeedModules(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql, args...); err != nil {
			t.Fatalf("seed wave6 modules: %v\n%s", err, sql)
		}
	}
	exec(`INSERT INTO auth.platform_modules
		(id, module_key, display_name, description, manifest_version, status, origin, purge_mode, purge_readiness, removable)
		VALUES (gen_random_uuid(), 'school', 'School', 'School module', 'v1', 'active', 'platform', 'none', 'verified', true),
		       (gen_random_uuid(), 'attendance', 'Attendance', 'Attendance module', 'v1', 'active', 'platform', 'none', 'verified', true)`)
	exec(`INSERT INTO auth.module_permission_definitions (id, module_key, permission, status)
		VALUES (gen_random_uuid(), 'school', 'school.student.read', 'active'),
		       (gen_random_uuid(), 'attendance', 'attendance.student.read', 'active')`)
	exec(`INSERT INTO auth.module_dependencies (id, module_key, depends_on_module_key)
		VALUES (gen_random_uuid(), 'attendance', 'school')`)
}

func TestModuleEntitlementDependencyHistoryAndEffectiveComputation(t *testing.T) {
	ctx, pool, st := wave6Pool(t)
	wave6SeedBase(t, ctx, pool)
	wave6SeedModules(t, ctx, pool)
	current := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := func() time.Time { return current }
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountModuleEntitlement(mux, api.ModuleEntitlementHTTPOptions{Now: clock})
	do := func(req *http.Request) *httptest.ResponseRecorder { return wave6Serve(mux, req) }

	// App ceiling: reject authority fields, then enable both modules.
	req := wave6WithClaims(httptest.NewRequest(http.MethodPut, "/v1/app/modules/school",
		strings.NewReader(`{"enabled":true,"tenant_id":"`+wave6TenantA+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("app enable tenant_id body = %d %s", rec.Code, rec.Body.String())
	}
	for _, moduleKey := range []string{"school", "attendance"} {
		req = wave6WithClaims(httptest.NewRequest(http.MethodPut, "/v1/app/modules/"+moduleKey,
			strings.NewReader(`{"enabled":true,"reason":"activate app module"}`)), wave6TenantA, wave6App, wave6Account)
		rec := do(req)
		if rec.Code != http.StatusOK {
			t.Fatalf("enable app module %s = %d %s", moduleKey, rec.Code, rec.Body.String())
		}
		body := wave6Decode(t, rec)
		items, _ := body["items"].([]any)
		found := false
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if item["module_key"] == moduleKey && item["app_enabled"] == true {
				found = true
			}
		}
		if !found {
			t.Fatalf("app entitlement list missing enabled %s: %s", moduleKey, rec.Body.String())
		}
	}

	// Payload authority field is rejected on tenant change.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/attendance/enable",
		strings.NewReader(`{"reason":"try","tenant_id":"`+wave6TenantB+`"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("tenant change tenant_id body = %d %s", rec.Code, rec.Body.String())
	}

	// Enabling dependent before dependency fails closed and appends no history.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/attendance/enable",
		strings.NewReader(`{"reason":"try"}`)), wave6TenantA, wave6App, wave6Account)
	if rec := do(req); rec.Code != http.StatusConflict {
		t.Fatalf("enable dependent before dependency = %d %s", rec.Code, rec.Body.String())
	}
	var historyCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_entitlement_history WHERE tenant_id::text = $1`, wave6TenantA).Scan(&historyCount); err != nil {
		t.Fatal(err)
	}
	if historyCount != 0 {
		t.Fatalf("failed dependency enable appended history: %d", historyCount)
	}

	// Enable dependency then dependent; both effective with computed permissions.
	for _, moduleKey := range []string{"school", "attendance"} {
		req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/"+moduleKey+"/enable",
			strings.NewReader(`{"reason":"go live"}`)), wave6TenantA, wave6App, wave6Account)
		rec := do(req)
		if rec.Code != http.StatusOK {
			t.Fatalf("enable tenant module %s = %d %s", moduleKey, rec.Code, rec.Body.String())
		}
		items, _ := wave6Decode(t, rec)["items"].([]any)
		for _, raw := range items {
			item, _ := raw.(map[string]any)
			if item["module_key"] == moduleKey {
				if item["status"] != "enabled" || item["effective"] != true {
					t.Fatalf("enabled module state = %#v", item)
				}
			}
		}
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/modules/effective", nil), wave6TenantA, wave6App, wave6Account)
	rec := do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("effective = %d %s", rec.Code, rec.Body.String())
	}
	effectiveBody := wave6Decode(t, rec)
	permissions, _ := effectiveBody["permissions"].([]any)
	permissionSet := map[string]bool{}
	for _, raw := range permissions {
		permissionSet[raw.(string)] = true
	}
	if !permissionSet["school.student.read"] || !permissionSet["attendance.student.read"] || len(permissionSet) != 2 {
		t.Fatalf("effective permissions = %#v", permissions)
	}

	// Cross-tenant isolation: tenant B sees no effective permissions, and a
	// mismatched App claim for tenant A is rejected.
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/modules/effective", nil), wave6TenantB, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("tenant B effective = %d %s", rec.Code, rec.Body.String())
	}
	if perms, _ := wave6Decode(t, rec)["permissions"].([]any); len(perms) != 0 {
		t.Fatalf("tenant B inherited tenant A permissions: %#v", perms)
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/modules", nil), wave6TenantA, wave6AppB, wave6Account)
	if rec = do(req); rec.Code != http.StatusForbidden {
		t.Fatalf("mismatched app claim = %d %s", rec.Code, rec.Body.String())
	}

	// Remove is blocked while a dependent module is enabled.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/school/remove",
		strings.NewReader(`{"reason":"cleanup"}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusConflict {
		t.Fatalf("remove with dependent = %d %s", rec.Code, rec.Body.String())
	}
	// Remove attendance succeeds, schedules purge job, and appends history.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/attendance/remove",
		strings.NewReader(`{"reason":"cleanup"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("remove attendance = %d %s", rec.Code, rec.Body.String())
	}
	var purgeJobs int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_jobs
		WHERE tenant_id::text = $1 AND module_key = 'attendance' AND status = 'pending'`, wave6TenantA).Scan(&purgeJobs); err != nil {
		t.Fatal(err)
	}
	if purgeJobs != 1 {
		t.Fatalf("pending purge jobs = %d", purgeJobs)
	}
	// Restore before purge_after cancels the job and re-enables.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPost, "/v1/modules/attendance/restore",
		strings.NewReader(`{"reason":"keep it"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("restore attendance = %d %s", rec.Code, rec.Body.String())
	}
	var cancelledJobs int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_jobs
		WHERE tenant_id::text = $1 AND module_key = 'attendance' AND status = 'cancelled'`, wave6TenantA).Scan(&cancelledJobs); err != nil {
		t.Fatal(err)
	}
	if cancelledJobs != 1 {
		t.Fatalf("cancelled purge jobs = %d", cancelledJobs)
	}
	// History is append-only and records each transition.
	var transitions []string
	rows, err := pool.Query(ctx, `SELECT from_status || '>' || to_status FROM auth.module_entitlement_history
		WHERE tenant_id::text = $1 AND module_key = 'attendance' ORDER BY occurred_at, id`, wave6TenantA)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var transition string
		if err := rows.Scan(&transition); err != nil {
			t.Fatal(err)
		}
		transitions = append(transitions, transition)
	}
	rows.Close()
	if len(transitions) != 3 {
		t.Fatalf("history transitions = %#v", transitions)
	}
	seenTransitions := map[string]bool{}
	for _, transition := range transitions {
		seenTransitions[transition] = true
	}
	for _, want := range []string{">enabled", "enabled>pending_purge", "pending_purge>enabled"} {
		if !seenTransitions[want] {
			t.Fatalf("history missing %q: %#v", want, transitions)
		}
	}

	// Deletion retention policy round-trips and validates bounds.
	req = wave6WithClaims(httptest.NewRequest(http.MethodPut, "/v1/app/deletion-policy",
		strings.NewReader(`{"retention_days":20,"reason":"policy change"}`)), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["retention_days"].(float64) != 20 {
		t.Fatalf("set deletion policy = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodPut, "/v1/app/deletion-policy",
		strings.NewReader(`{"retention_days":3}`)), wave6TenantA, wave6App, wave6Account)
	if rec = do(req); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid retention = %d %s", rec.Code, rec.Body.String())
	}
	req = wave6WithClaims(httptest.NewRequest(http.MethodGet, "/v1/app/deletion-policy", nil), wave6TenantA, wave6App, wave6Account)
	rec = do(req)
	if rec.Code != http.StatusOK || wave6Decode(t, rec)["retention_days"].(float64) != 20 {
		t.Fatalf("get deletion policy = %d %s", rec.Code, rec.Body.String())
	}
}
