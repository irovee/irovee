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
	Now func() time.Time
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

// MountPartnerOnboarding registers partner onboarding draft routes.
func (h *Handler) MountPartnerOnboarding(mux *http.ServeMux, opts PartnerOnboardingHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	po := &partnerOnboardingHTTP{store: h.store, now: now}
	mux.HandleFunc("/v1/platform/partner-onboardings", po.createDraft)
}

type partnerOnboardingHTTP struct {
	store *store.Store
	now   func() time.Time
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
	mux.HandleFunc("/v1/internal/partner-customers/continuity", pc.apply)
	mux.HandleFunc("/v1/internal/partner-customers/continuity/", pc.verify)
}

type partnerContinuityHTTP struct {
	store *store.Store
	now   func() time.Time
}

func (po *partnerOnboardingHTTP) createDraft(w http.ResponseWriter, r *http.Request) {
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
	if !claims.PlatformAdmin {
		partnerWriteError(w, http.StatusForbidden, "forbidden", "platform administrator is required")
		return
	}
	var body partnerOnboardingCreateRequest
	if err := partnerDecodeJSON(r, &body); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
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
	run, err := ceremony.CreatePartnerOnboardingDraft(r.Context(), po.store, strings.TrimSpace(claims.Subject), input, po.now().UTC())
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, map[string]any{
		"id": run.ID, "partner_id": run.PartnerID, "status": run.Status,
		"version": run.Version, "draft": run.Draft, "readiness": run.Readiness,
		"created_at": run.CreatedAt.UTC().Format(time.RFC3339Nano),
		"updated_at": run.UpdatedAt.UTC().Format(time.RFC3339Nano),
	})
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
