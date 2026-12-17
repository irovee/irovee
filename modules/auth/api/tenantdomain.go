package api

// Wave-5 tenant-domain management, public exact-host tenant resolution, and
// strict tenant-discovery cutover routes (plain net/http handlers, pilot
// style). Mounted explicitly via MountTenantDomain; api.gen.go untouched.
//
// Tenant authority for management routes comes only from authenticated
// claims in request context. Payload and query tenant/partner authority
// selectors are rejected; the public resolution endpoint accepts only an
// exact hostname and resolves stored authority fail-closed.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type TenantDomainHTTPOptions struct {
	Service     *ceremony.TenantDomainService
	Branding    *ceremony.BrandingService
	Resolver    ceremony.TenantDomainResolver
	CNAMETarget string
	Registry    ceremony.TenantDomainRegistryPort
	Now         func() time.Time
}

type tenantDomainHTTP struct {
	store    *store.Store
	svc      *ceremony.TenantDomainService
	branding *ceremony.BrandingService
}

// MountTenantDomain registers domain-management, public resolution, and
// discovery routes on mux.
func (h *Handler) MountTenantDomain(mux *http.ServeMux, opts TenantDomainHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	brandingSvc := opts.Branding
	if brandingSvc == nil {
		brandingSvc = ceremony.NewBrandingService(h.store, ceremony.BrandingOptions{Now: opts.Now})
	}
	svc := opts.Service
	if svc == nil {
		svc = ceremony.NewTenantDomainService(h.store, ceremony.TenantDomainOptions{
			Resolver: opts.Resolver, CNAMETarget: opts.CNAMETarget,
			Scopes: brandingSvc, Registry: opts.Registry, Now: opts.Now,
		})
	}
	th := &tenantDomainHTTP{store: h.store, svc: svc, branding: brandingSvc}

	mux.HandleFunc("GET /v1/domain-management/base-domains/effective", requireRoutePermission(PermissionTenantDomainRead, th.effectiveBaseDomains))
	mux.HandleFunc("GET /v1/domain-management/tenant-domains", requireRoutePermission(PermissionTenantDomainRead, th.list))
	mux.HandleFunc("POST /v1/domain-management/tenant-domains/custom", requireRoutePermission(PermissionTenantDomainManage, th.create))
	mux.HandleFunc("POST /v1/domain-management/tenant-domains/{id}/verify", requireRoutePermission(PermissionTenantDomainManage, th.verify))
	mux.HandleFunc("POST /v1/domain-management/tenant-domains/{id}/set-primary", requireRoutePermission(PermissionTenantDomainManage, th.setPrimary))
	mux.HandleFunc("POST /v1/domain-management/tenant-domains/{id}/disable", requireRoutePermission(PermissionTenantDomainManage, th.disable))

	mux.HandleFunc("GET /v1/public/tenant-resolution", th.resolveTenant)
	mux.HandleFunc("POST /v1/public/tenant-discovery", th.discover)
}

func (h *Handler) MountTenantDomains(mux *http.ServeMux, opts TenantDomainHTTPOptions) {
	h.MountTenantDomain(mux, opts)
}

type tenantCustomDomainRequest struct {
	Host string `json:"host"`
}

type tenantDiscoveryRequest struct {
	Login   string `json:"login"`
	SiteKey string `json:"site_key"`
}

type tenantResolutionResponse struct {
	SiteKey    string                    `json:"site_key"`
	TenantID   string                    `json:"tenant_id"`
	TenantSlug string                    `json:"tenant_slug"`
	TenantName string                    `json:"tenant_name"`
	ClientID   string                    `json:"client_id,omitempty"`
	Host       string                    `json:"host,omitempty"`
	MatchType  string                    `json:"match_type"`
	DomainType string                    `json:"domain_type,omitempty"`
	IsPrimary  bool                      `json:"is_primary,omitempty"`
	Status     string                    `json:"status,omitempty"`
	Branding   *ceremony.BrandingProfile `json:"branding,omitempty"`
}

func (th *tenantDomainHTTP) forbidAuthority(w http.ResponseWriter, r *http.Request) bool {
	if field := wave5ForbiddenQueryField(r); field != "" {
		brandingWriteError(w, http.StatusBadRequest, "auth.domain.forbidden_authority_field", field+" is not accepted")
		return true
	}
	return false
}

func (th *tenantDomainHTTP) effectiveBaseDomains(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	items, err := th.svc.EffectiveBaseDomains(r.Context())
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (th *tenantDomainHTTP) list(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	items, err := th.svc.List(r.Context())
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (th *tenantDomainHTTP) create(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	var req tenantCustomDomainRequest
	if err := wave5DecodeJSONBody(r, &req); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.domain.invalid_request", "request body is invalid")
		return
	}
	result, err := th.svc.Create(r.Context(), req.Host)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusCreated, result)
}

func (th *tenantDomainHTTP) verify(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	result, err := th.svc.Verify(r.Context(), r.PathValue("id"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (th *tenantDomainHTTP) setPrimary(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	result, err := th.svc.SetPrimary(r.Context(), r.PathValue("id"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (th *tenantDomainHTTP) disable(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	if err := th.svc.Disable(r.Context(), r.PathValue("id")); err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, map[string]any{"status": "disabled"})
}

func (th *tenantDomainHTTP) resolveTenant(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	host := strings.TrimSpace(r.URL.Query().Get("host"))
	if host == "" {
		brandingWriteError(w, http.StatusBadRequest, "auth.domain.host_required", "host is required")
		return
	}
	ref, err := ceremony.ResolveTenantByHost(r.Context(), th.store, th.store.Pool(), host)
	if err != nil {
		switch {
		case errors.Is(err, ceremony.ErrTenantDomainHostUnknown):
			brandingWriteError(w, http.StatusNotFound, "tenant.host_not_found", "tenant mapping not found")
		case errors.Is(err, ceremony.ErrTenantDomainHostAmbiguous):
			brandingWriteError(w, http.StatusConflict, "tenant.host_ambiguous", "host resolves ambiguously")
		default:
			brandingWriteError(w, http.StatusInternalServerError, "tenant.resolve_failed", "tenant resolution failed")
		}
		return
	}
	resp := tenantResolutionResponse{
		SiteKey: ref.SiteKey, TenantID: ref.TenantID, TenantSlug: ref.TenantSlug,
		TenantName: ref.TenantName, ClientID: ref.ClientID, Host: ref.Host,
		MatchType: "host", DomainType: ref.DomainType, IsPrimary: ref.IsPrimary,
		Status: ref.Status,
	}
	if th.branding != nil {
		if profile, found, resolveErr := th.branding.ResolveEffective(r.Context(), ref.TenantID); resolveErr == nil && found {
			resp.Branding = &profile
		}
	}
	brandingWriteJSON(w, http.StatusOK, resp)
}

func (th *tenantDomainHTTP) discover(w http.ResponseWriter, r *http.Request) {
	if th.forbidAuthority(w, r) {
		return
	}
	var req tenantDiscoveryRequest
	if err := wave5DecodeJSONBody(r, &req); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.domain.invalid_request", "request body is invalid")
		return
	}
	_, err := ceremony.DiscoverTenantOptions(req.Login, req.SiteKey)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteError(w, http.StatusForbidden, "auth.tenant_discovery.removed", "unauthenticated tenant discovery was removed by the strict Auth cutover")
}
