package api

// Wave-5 partner onboarding-draft and customer-continuity routes. Plain
// net/http handlers mounted via MountPartnerOnboarding / MountPartnerContinuity.
// Authority discipline: onboarding actor is the authenticated platform-admin
// subject; continuity tenant/partner come only from authenticated token
// context claims. Payload tenant/partner selectors are rejected by strict
// JSON decoding and query filtering.

import (
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// PartnerOnboardingHTTPOptions configures the mounted partner onboarding
// routes.
type PartnerOnboardingHTTPOptions struct {
	Now          func() time.Time
	AuditHook    ceremony.PartnerLifecycleAuditHook
	Billing      ceremony.PartnerBillingParticipant
	Site         ceremony.PartnerSiteParticipant
	ControlPlane ceremony.PartnerControlPlaneProvisioner
}

type partnerOnboardingPackageRequest struct {
	PackageVersionRef string         `json:"package_version_ref"`
	PackageKey        string         `json:"package_key"`
	SnapshotDigest    string         `json:"snapshot_digest"`
	ModuleKeys        []string       `json:"module_keys"`
	Currency          string         `json:"currency"`
	Capabilities      []string       `json:"capabilities"`
	LimitCeilings     map[string]any `json:"limit_ceilings"`
	SiteTemplateRef   string         `json:"site_template_ref"`
	Marketing         map[string]any `json:"marketing"`
}

type partnerOnboardingDomainRequest struct {
	Hostname             string `json:"hostname"`
	Purpose              string `json:"purpose"`
	Primary              bool   `json:"primary"`
	OwnershipEvidenceRef string `json:"ownership_evidence_ref"`
}

type partnerOnboardingCreateRequest struct {
	PartnerName        string                            `json:"partner_name"`
	PartnerSlug        string                            `json:"partner_slug"`
	ERPModuleKey       string                            `json:"erp_module_key"`
	AdminName          string                            `json:"admin_name"`
	AdminEmail         string                            `json:"admin_email"`
	PackageVersions    []partnerOnboardingPackageRequest `json:"package_versions"`
	SiteThemeVersionID string                            `json:"site_theme_version_id"`
	Branding           map[string]any                    `json:"branding"`
	Domains            []partnerOnboardingDomainRequest  `json:"domains"`
	AgreementReference string                            `json:"agreement_reference"`
}

type partnerContinuityRequest struct {
	CommandID        string `json:"command_id"`
	CustomerRef      string `json:"customer_ref"`
	Action           string `json:"action"`
	TargetPartnerRef string `json:"target_partner_ref"`
	EvidenceRef      string `json:"evidence_ref"`
	Reason           string `json:"reason"`
}

type partnerOnboardingUpdateRequest struct {
	ExpectedVersion int `json:"expected_version"`
	partnerOnboardingCreateRequest
}

type partnerOnboardingCommandRequest struct {
	ExpectedVersion int    `json:"expected_version"`
	Reason          string `json:"reason"`
}

type partnerOnboardingReadinessRequest struct {
	ExpectedVersion int            `json:"expected_version"`
	Gate            string         `json:"gate"`
	Ready           bool           `json:"ready"`
	Receipt         map[string]any `json:"receipt"`
}

type partnerOnboardingControlPlaneRequest struct {
	ExpectedVersion int `json:"expected_version"`
}

// MountPartnerOnboarding registers partner onboarding lifecycle routes.
func (h *Handler) MountPartnerOnboarding(mux *http.ServeMux, opts PartnerOnboardingHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	svcOpts := []ceremony.PartnerOnboardingOption{ceremony.WithPartnerOnboardingClock(now)}
	if opts.AuditHook != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerOnboardingAuditHook(opts.AuditHook))
	}
	if opts.Billing != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerOnboardingBilling(opts.Billing))
	}
	if opts.Site != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerOnboardingSite(opts.Site))
	}
	if opts.ControlPlane != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerOnboardingControlPlane(opts.ControlPlane))
	}
	svc, err := ceremony.NewPartnerOnboardingService(h.store, svcOpts...)
	if err != nil {
		return
	}
	po := &partnerOnboardingHTTP{svc: svc, now: now}
	mux.HandleFunc("/v1/platform/partner-onboardings", requireRoutePermissionByMethod(
		PermissionPartnerOnboardingRead, PermissionPartnerOnboardingManage, po.collection))
	mux.HandleFunc("/v1/platform/partner-onboardings/", requireRoutePermissionByMethod(
		PermissionPartnerOnboardingRead, PermissionPartnerOnboardingManage, po.item))
	mux.HandleFunc("/v1/internal/partner-onboardings/", requireRoutePermission(
		PermissionPartnerOnboardingExecute, po.internalItem))
}

type partnerOnboardingHTTP struct {
	svc *ceremony.PartnerOnboardingService
	now func() time.Time
}

// MountPartnerContinuity registers internal partner customer continuity
// routes.
func (h *Handler) MountPartnerContinuity(mux *http.ServeMux, opts PartnerOnboardingHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	pc := &partnerContinuityHTTP{store: h.store, now: now}
	mux.HandleFunc("/v1/internal/partner-customers/continuity", requireRoutePermission(
		PermissionPartnerOnboardingManage, pc.apply))
	mux.HandleFunc("/v1/internal/partner-customers/continuity/", requireRoutePermission(
		PermissionPartnerOnboardingRead, pc.verify))
}

type partnerContinuityHTTP struct {
	store *store.Store
	now   func() time.Time
}

func partnerOnboardingDraftInput(body partnerOnboardingCreateRequest) ceremony.PartnerOnboardingDraft {
	input := ceremony.PartnerOnboardingDraft{
		PartnerName: body.PartnerName, PartnerSlug: body.PartnerSlug,
		ERPModuleKey: body.ERPModuleKey, AdminName: body.AdminName,
		AdminEmail: body.AdminEmail, SiteThemeVersionID: body.SiteThemeVersionID,
		Branding: body.Branding, AgreementReference: body.AgreementReference,
	}
	for _, pkg := range body.PackageVersions {
		input.PackageVersions = append(input.PackageVersions, ceremony.PartnerOnboardingPackageSelection{
			PackageVersionRef: pkg.PackageVersionRef, PackageKey: pkg.PackageKey,
			SnapshotDigest: pkg.SnapshotDigest, ModuleKeys: append([]string(nil), pkg.ModuleKeys...),
			Currency: pkg.Currency, Capabilities: append([]string(nil), pkg.Capabilities...),
			LimitCeilings: pkg.LimitCeilings, SiteTemplateRef: pkg.SiteTemplateRef,
			Marketing: pkg.Marketing,
		})
	}
	for _, d := range body.Domains {
		input.Domains = append(input.Domains, ceremony.PartnerOnboardingDomainSelection{
			Hostname: d.Hostname, Purpose: d.Purpose, Primary: d.Primary,
			OwnershipEvidenceRef: d.OwnershipEvidenceRef,
		})
	}
	return input
}

func partnerOnboardingRunJSON(run *ceremony.PartnerOnboardingRun) map[string]any {
	if run == nil {
		return map[string]any{}
	}
	out := map[string]any{
		"id": run.ID, "partner_id": run.PartnerID, "status": run.Status,
		"version": run.Version, "draft": run.Draft, "readiness": run.Readiness,
		"created_at": run.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at": run.UpdatedAt.UTC().Format(time.RFC3339Nano),
	}
	if run.WorkflowInstanceID != "" {
		out["workflow_instance_id"] = run.WorkflowInstanceID
	}
	if run.OnboardingJourneyID != "" {
		out["onboarding_journey_id"] = run.OnboardingJourneyID
	}
	if run.ApplicationID != "" {
		out["application_id"] = run.ApplicationID
	}
	if run.SiteID != "" {
		out["site_id"] = run.SiteID
	}
	if run.FailureCode != "" {
		out["failure_code"] = run.FailureCode
	}
	if run.FailureMessage != "" {
		out["failure_message"] = run.FailureMessage
	}
	return out
}

func partnerPlatformAdminClaims(r *http.Request, w http.ResponseWriter) (*httpx.Claims, bool) {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return nil, false
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return nil, false
	}
	if !claims.PlatformAdmin {
		partnerWriteError(w, http.StatusForbidden, "forbidden", "platform administrator is required")
		return nil, false
	}
	return claims, true
}

func partnerServiceClaims(r *http.Request, w http.ResponseWriter) (*httpx.Claims, bool) {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return nil, false
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return nil, false
	}
	if !strings.EqualFold(strings.TrimSpace(claims.ScopeType), "service") ||
		!httpx.PermissionInList(claims.Permissions, "auth.partner_onboarding.execute") {
		partnerWriteError(w, http.StatusForbidden, "auth.partner_scope_forbidden", "service identity is not authorized for partner onboarding")
		return nil, false
	}
	return claims, true
}

func (po *partnerOnboardingHTTP) collection(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if _, ok := partnerPlatformAdminClaims(r, w); !ok {
			return
		}
		rows, err := po.svc.List(r.Context())
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for i := range rows {
			items = append(items, partnerOnboardingRunJSON(&rows[i]))
		}
		partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		if _, ok := partnerPlatformAdminClaims(r, w); !ok {
			return
		}
		var body partnerOnboardingCreateRequest
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		claims, _ := httpx.ClaimsFromContext(r.Context())
		run, err := po.svc.CreateDraft(r.Context(), strings.TrimSpace(claims.Subject), partnerOnboardingDraftInput(body))
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusCreated, partnerOnboardingRunJSON(run))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (po *partnerOnboardingHTTP) item(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/platform/partner-onboardings/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || strings.TrimSpace(parts[0]) == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	id := strings.TrimSpace(parts[0])
	if len(parts) == 1 {
		if r.Method == http.MethodGet {
			if _, ok := partnerPlatformAdminClaims(r, w); !ok {
				return
			}
			run, err := po.svc.Get(r.Context(), id)
			if err != nil {
				status, code, msg := partnerErrorStatus(err)
				partnerWriteError(w, status, code, msg)
				return
			}
			partnerWriteJSON(w, http.StatusOK, partnerOnboardingRunJSON(run))
			return
		}
		if r.Method == http.MethodPatch {
			claims, ok := partnerPlatformAdminClaims(r, w)
			if !ok {
				return
			}
			var body partnerOnboardingUpdateRequest
			if err := partnerDecodeJSON(r, &body); err != nil {
				partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
				return
			}
			run, err := po.svc.Update(r.Context(), id, strings.TrimSpace(claims.Subject), ceremony.PartnerOnboardingUpdateRequest{
				ExpectedVersion: body.ExpectedVersion,
				Draft:           partnerOnboardingDraftInput(body.partnerOnboardingCreateRequest),
			})
			if err != nil {
				status, code, msg := partnerErrorStatus(err)
				partnerWriteError(w, status, code, msg)
				return
			}
			partnerWriteJSON(w, http.StatusOK, partnerOnboardingRunJSON(run))
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if len(parts) != 2 {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	action := strings.TrimSpace(parts[1])
	switch action {
	case "submit", "retry", "cancel":
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		claims, ok := partnerPlatformAdminClaims(r, w)
		if !ok {
			return
		}
		var body partnerOnboardingCommandRequest
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		req := ceremony.PartnerOnboardingCommandRequest{ExpectedVersion: body.ExpectedVersion, Reason: body.Reason}
		var run *ceremony.PartnerOnboardingRun
		var err error
		actor := strings.TrimSpace(claims.Subject)
		switch action {
		case "submit":
			run, err = po.svc.Submit(r.Context(), id, actor, req)
		case "retry":
			run, err = po.svc.Retry(r.Context(), id, actor, req)
		case "cancel":
			run, err = po.svc.Cancel(r.Context(), id, actor, req)
		}
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusOK, partnerOnboardingRunJSON(run))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (po *partnerOnboardingHTTP) internalItem(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/internal/partner-onboardings/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) != 2 || strings.TrimSpace(parts[0]) == "" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	id := strings.TrimSpace(parts[0])
	action := strings.TrimSpace(parts[1])
	claims, ok := partnerServiceClaims(r, w)
	if !ok {
		return
	}
	actor := strings.TrimSpace(claims.Subject)
	switch action {
	case "readiness":
		var body partnerOnboardingReadinessRequest
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		run, err := po.svc.RecordReadiness(r.Context(), id, actor, strings.TrimSpace(claims.CallerModule), ceremony.PartnerOnboardingReadinessRequest{
			ExpectedVersion: body.ExpectedVersion, Gate: body.Gate, Ready: body.Ready, Receipt: body.Receipt,
		})
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusOK, partnerOnboardingRunJSON(run))
	case "control-plane":
		var body partnerOnboardingControlPlaneRequest
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		receipt, err := po.svc.ProvisionControlPlane(r.Context(), id, actor, r.Header.Get("Idempotency-Key"), body.ExpectedVersion)
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusCreated, map[string]any{
			"onboarding_ref": receipt.OnboardingRef, "onboarding_digest": receipt.OnboardingDigest,
			"application_id": receipt.ApplicationID, "app_id": receipt.ApplicationID,
			"oauth_client_id": receipt.OAuthClientID, "erp_hostname": receipt.ERPHostname,
			"admin_hostname": receipt.AdminHostname, "status": receipt.Status,
		})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func (pc *partnerContinuityHTTP) apply(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	tenantID := strings.TrimSpace(claims.TenantID)
	if tenantID == "" {
		partnerWriteError(w, http.StatusForbidden, "auth.tenant_context_required", "an authenticated tenant context is required")
		return
	}
	partnerID := strings.TrimSpace(claims.PartnerID)
	if partnerID == "" {
		partnerWriteError(w, http.StatusForbidden, "auth.partner_scope_forbidden", "trusted partner context is required")
		return
	}
	var body partnerContinuityRequest
	if err := partnerDecodeJSON(r, &body); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	_ = tenantID
	receipt, err := ceremony.ApplyPartnerCustomerContinuity(r.Context(), pc.store,
		strings.TrimSpace(claims.Subject), partnerID, ceremony.PartnerContinuityRequest{
			CommandID: body.CommandID, CustomerRef: body.CustomerRef,
			Action:           ceremony.PartnerContinuityAction(body.Action),
			TargetPartnerRef: body.TargetPartnerRef, EvidenceRef: body.EvidenceRef,
			Reason: body.Reason,
		}, r.Header.Get("Idempotency-Key"), pc.now().UTC())
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, receipt)
}

func (pc *partnerContinuityHTTP) verify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	tenantID := strings.TrimSpace(claims.TenantID)
	if tenantID == "" {
		partnerWriteError(w, http.StatusForbidden, "auth.tenant_context_required", "an authenticated tenant context is required")
		return
	}
	partnerID := strings.TrimSpace(claims.PartnerID)
	if partnerID == "" {
		partnerWriteError(w, http.StatusForbidden, "auth.partner_scope_forbidden", "trusted partner context is required")
		return
	}
	receiptID := strings.TrimPrefix(r.URL.Path, "/v1/internal/partner-customers/continuity/")
	receiptID = strings.TrimSpace(receiptID)
	if receiptID == "" || strings.Contains(receiptID, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	evidence, err := ceremony.VerifyPartnerCustomerContinuity(r.Context(), pc.store, tenantID, partnerID, receiptID)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, evidence)
}
