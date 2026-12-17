package api_test

// Partner onboarding lifecycle HTTP proofs: platform-admin draft/list/get/
// update/submit/cancel routes, service-identity readiness and control-plane
// routes with permission + caller-module checks, optimistic version
// conflicts, strict payload/query authority rejection, and participant port
// wiring through MountPartnerOnboarding options.

import (
	"context"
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

type partnerLifecycleControlPlaneStub struct {
	receipt ceremony.PartnerControlPlaneReceipt
	calls   int
}

func (s *partnerLifecycleControlPlaneStub) ProvisionPartnerControlPlane(_ context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
	s.calls++
	out := s.receipt
	out.OnboardingRef = req.OnboardingRef
	out.OnboardingDigest = req.OnboardingDigest
	return out, nil
}

func partnerLifecycleClaims(req *http.Request, subject, tenantID, scopeType string, platformAdmin bool, permissions []string, callerModule string) *http.Request {
	claims := &httpx.Claims{
		TenantID: tenantID, AppID: paApp, RealmID: paRealm,
		ScopeType: scopeType, PlatformAdmin: platformAdmin,
		Permissions: append([]string(nil), permissions...), CallerModule: callerModule,
	}
	claims.Subject = subject
	if platformAdmin {
		claims.ID = "partner-lifecycle-test-jti"
	}
	return req.WithContext(httpx.WithClaims(req.Context(), claims))
}

func partnerLifecycleTestPool(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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

func TestPartnerOnboardingLifecycleHTTPRoutes(t *testing.T) {
	ctx, pool, st := partnerLifecycleTestPool(t)
	seedPartnerAPIBase(t, ctx, pool)
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	appTarget := partnerAPIUUID(t)
	stub := &partnerLifecycleControlPlaneStub{receipt: ceremony.PartnerControlPlaneReceipt{
		ApplicationID: appTarget, OAuthClientID: "customer-web",
		ERPHostname: "console.new.test", AdminHostname: "admin.new.test", Status: "provisioning",
	}}
	h := api.New(st)
	mux := http.NewServeMux()
	h.MountPartnerOnboarding(mux, api.PartnerOnboardingHTTPOptions{
		Now: func() time.Time { return now }, ControlPlane: stub,
	})
	do := func(req *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		return rec
	}
	platform := func(method, path, body string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		return partnerLifecycleClaims(req, paAccount, "", "platform", true, nil, "")
	}
	service := func(method, path, body, module string, perms ...string) *http.Request {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Idempotency-Key", "idem-control-1")
		return partnerLifecycleClaims(req, "service:"+module, "", "service", false, perms, module)
	}

	onboardBody := `{"partner_name":"New Partner","partner_slug":"new-lifecycle-partner","erp_module_key":"school","admin_name":"Admin","admin_email":"admin@new.test","package_versions":[{"package_version_ref":"school-v1","package_key":"school","snapshot_digest":"` + strings.Repeat("a", 64) + `","module_keys":["school"],"currency":"INR"}],"site_theme_version_id":"0198f1a4-7c0e-7f10-8000-000000000999","branding":{"company_name":"New"},"domains":[{"hostname":"partners.new.test","purpose":"marketing","primary":true,"ownership_evidence_ref":"ev-1"}]}`

	// Unauthenticated collection fails closed 401.
	if rec := do(httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(onboardBody))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("unauth create status=%d", rec.Code)
	}
	// Non-platform caller forbidden.
	nonPlatform := httptest.NewRequest(http.MethodPost, "/v1/platform/partner-onboardings", strings.NewReader(onboardBody))
	nonPlatform = partnerLifecycleClaims(nonPlatform, paAccount, paSeller, "tenant", false, nil, "")
	if rec := do(nonPlatform); rec.Code != http.StatusForbidden {
		t.Fatalf("non-platform create status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Create draft.
	rec := do(platform(http.MethodPost, "/v1/platform/partner-onboardings", onboardBody))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", rec.Code, rec.Body.String())
	}
	created := partnerAPIDecode(t, rec)
	runID, _ := created["id"].(string)
	if runID == "" || created["status"] != "draft" || created["version"].(float64) != 1 {
		t.Fatalf("create response mismatch: %s", rec.Body.String())
	}
	// List/get routes.
	if rec := do(platform(http.MethodGet, "/v1/platform/partner-onboardings", "")); rec.Code != http.StatusOK {
		t.Fatalf("list status=%d body=%s", rec.Code, rec.Body.String())
	}
	if rec := do(platform(http.MethodGet, "/v1/platform/partner-onboardings/"+runID, "")); rec.Code != http.StatusOK {
		t.Fatalf("get status=%d body=%s", rec.Code, rec.Body.String())
	}
	// List rejects authority query selectors.
	if rec := do(platform(http.MethodGet, "/v1/platform/partner-onboardings?partner_id="+paOtherPartner, "")); rec.Code != http.StatusBadRequest {
		t.Fatalf("list authority query status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Update with stale version conflicts; valid update advances version.
	updateBody := `{"expected_version":99,"partner_name":"Renamed Partner",` + strings.TrimPrefix(onboardBody, `{"partner_name":"New Partner",`)
	if rec := do(platform(http.MethodPatch, "/v1/platform/partner-onboardings/"+runID, updateBody)); rec.Code != http.StatusConflict {
		t.Fatalf("stale update status=%d body=%s", rec.Code, rec.Body.String())
	}
	updateBody = strings.Replace(updateBody, `"expected_version":99`, `"expected_version":1`, 1)
	rec = do(platform(http.MethodPatch, "/v1/platform/partner-onboardings/"+runID, updateBody))
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["version"].(float64) != 2 {
		t.Fatalf("update status=%d body=%s", rec.Code, rec.Body.String())
	}
	var digest string
	if err := pool.QueryRow(ctx, `SELECT request_digest FROM auth.partner_onboarding_runs WHERE id = $1::uuid`, runID).Scan(&digest); err != nil {
		t.Fatal(err)
	}
	// Payload authority fields rejected by strict decoding.
	badUpdate := strings.TrimSuffix(updateBody, "}") + `,"tenant_id":"` + paCustomer + `"}`
	if rec := do(platform(http.MethodPatch, "/v1/platform/partner-onboardings/"+runID, badUpdate)); rec.Code != http.StatusBadRequest {
		t.Fatalf("payload tenant_id status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Submit advances to pending_approval.
	rec = do(platform(http.MethodPost, "/v1/platform/partner-onboardings/"+runID+"/submit", `{"expected_version":2}`))
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["status"] != "pending_approval" {
		t.Fatalf("submit status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Internal readiness requires service identity with permission + caller module.
	if rec := do(httptest.NewRequest(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/readiness", strings.NewReader(`{}`))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("readiness missing claims status=%d", rec.Code)
	}
	noPermission := service(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/readiness", `{}`, "workflow")
	if rec := do(noPermission); rec.Code != http.StatusForbidden {
		t.Fatalf("readiness missing permission status=%d body=%s", rec.Code, rec.Body.String())
	}
	workflowID := partnerAPIUUID(t)
	readinessBody := `{"expected_version":3,"gate":"workflow_approved","ready":true,"receipt":{"issuer":"workflow","onboarding_ref":"` + runID + `","onboarding_digest":"` + digest + `","workflow_instance_id":"` + workflowID + `","outcome":"approved"}}`
	if rec := do(service(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/readiness", readinessBody, "workflow", "auth.partner_onboarding.execute")); rec.Code != http.StatusOK {
		t.Fatalf("readiness status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Authority payload rejected on internal readiness.
	badReadiness := strings.TrimSuffix(readinessBody, "}") + `,"partner_id":"` + paOtherPartner + `"}`
	if rec := do(service(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/readiness", badReadiness, "workflow", "auth.partner_onboarding.execute")); rec.Code != http.StatusBadRequest {
		t.Fatalf("readiness payload authority status=%d body=%s", rec.Code, rec.Body.String())
	}
	catalogBody := `{"expected_version":4,"gate":"catalog_packages","ready":true,"receipt":{"issuer":"catalog","onboarding_ref":"` + runID + `","onboarding_digest":"` + digest + `","package_snapshot_refs":[{"package_version_ref":"school-v1","snapshot_digest":"` + strings.Repeat("a", 64) + `","status":"published"}]}}`
	if rec := do(service(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/readiness", catalogBody, "catalog", "auth.partner_onboarding.execute")); rec.Code != http.StatusOK {
		t.Fatalf("catalog readiness status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Control plane requires service permission and pins the run receipt.
	controlBody := `{"expected_version":5}`
	controlReq := service(http.MethodPost, "/v1/internal/partner-onboardings/"+runID+"/control-plane", controlBody, "auth", "auth.partner_onboarding.execute")
	rec = do(controlReq)
	if rec.Code != http.StatusCreated {
		t.Fatalf("control plane status=%d body=%s", rec.Code, rec.Body.String())
	}
	controlResp := partnerAPIDecode(t, rec)
	if controlResp["application_id"] != appTarget || stub.calls != 1 {
		t.Fatalf("control-plane response mismatch: %v calls=%d", controlResp, stub.calls)
	}
	// Get now exposes the attached application reference.
	rec = do(platform(http.MethodGet, "/v1/platform/partner-onboardings/"+runID, ""))
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["application_id"] != appTarget {
		t.Fatalf("get after control plane status=%d body=%s", rec.Code, rec.Body.String())
	}
	// Cancel via platform admin archives the partner and is terminal.
	rec = do(platform(http.MethodPost, "/v1/platform/partner-onboardings/"+runID+"/cancel", `{"expected_version":5,"reason":"withdrawn"}`))
	if rec.Code != http.StatusOK || partnerAPIDecode(t, rec)["status"] != "cancelled" {
		t.Fatalf("cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
	var partnerStatus string
	var partnerID string
	if err := pool.QueryRow(ctx, `SELECT partner_id::text FROM auth.partner_onboarding_runs WHERE id = $1::uuid`, runID).Scan(&partnerID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.partners WHERE id = $1::uuid`, partnerID).Scan(&partnerStatus); err != nil || partnerStatus != "archived" {
		t.Fatalf("partner status=%q err=%v, want archived", partnerStatus, err)
	}
	if rec := do(platform(http.MethodPost, "/v1/platform/partner-onboardings/"+runID+"/cancel", `{"expected_version":6,"reason":"again"}`)); rec.Code != http.StatusConflict {
		t.Fatalf("replayed cancel status=%d body=%s", rec.Code, rec.Body.String())
	}
}
