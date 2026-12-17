package api

// Module entitlement HTTP routes (plain net/http pilot style). Mounted
// explicitly through MountModuleEntitlement; api.gen.go is untouched.
//
// Tenant/App authority comes only from authenticated token claims in
// request context. Strict JSON decoding rejects unknown/authority fields
// such as tenant_id/app_id, and query authority selectors are refused.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type ModuleEntitlementHTTPOptions struct {
	Service                *ceremony.ModuleEntitlementService
	TenantDeletionService  *ceremony.TenantDeletionService
	TenantDeletionExecutor ceremony.TenantDeletionExecutionPort
	Now                    func() time.Time
}

type moduleEntitlementHTTP struct {
	service *ceremony.ModuleEntitlementService
}

func (h *Handler) MountModuleEntitlement(mux *http.ServeMux, options ...ModuleEntitlementHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts ModuleEntitlementHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	svc := opts.Service
	if svc == nil {
		serviceOpts := []ceremony.ModuleEntitlementOption{}
		if opts.Now != nil {
			serviceOpts = append(serviceOpts, ceremony.WithModuleEntitlementClock(opts.Now))
		}
		built, err := ceremony.NewModuleEntitlementService(h.store, serviceOpts...)
		if err != nil {
			return
		}
		svc = built
	}
	mh := &moduleEntitlementHTTP{service: svc}
	mux.HandleFunc("GET /v1/modules/catalog", requireRoutePermission(
		PermissionModuleEntitlementRead, mh.catalog))
	mux.HandleFunc("GET /v1/modules/effective", requireRoutePermission(
		PermissionModuleEntitlementRead, mh.effective))
	mux.HandleFunc("GET /v1/modules", requireRoutePermission(
		PermissionModuleEntitlementRead, mh.list))
	mux.HandleFunc("POST /v1/modules/{moduleKey}/{action}", requireRoutePermission(
		PermissionModuleEntitlementManage, mh.changeTenant))
	mux.HandleFunc("GET /v1/app/modules", requireRoutePermission(
		PermissionModuleEntitlementRead, mh.listApp))
	mux.HandleFunc("PUT /v1/app/modules/{moduleKey}", requireRoutePermission(
		PermissionModuleEntitlementManage, mh.setApp))
	mux.HandleFunc("GET /v1/app/deletion-policy", requireRoutePermission(
		PermissionModuleEntitlementRead, mh.getDeletionPolicy))
	mux.HandleFunc("PUT /v1/app/deletion-policy", requireRoutePermission(
		PermissionModuleEntitlementManage, mh.setDeletionPolicy))
	// Tenant deletion routes are part of the module entitlement lifecycle in
	// the legacy surface; mount them here too (idempotently) so either mount
	// point exposes the complete lifecycle.
	mountTenantDeletionRoutes(mux, h, opts.TenantDeletionService, opts.TenantDeletionExecutor, opts.Now)
}

type moduleEntitlementAppRequest struct {
	Enabled bool   `json:"enabled"`
	Reason  string `json:"reason"`
}

type moduleEntitlementTenantChangeRequest struct {
	Reason string `json:"reason"`
}

type moduleEntitlementDeletionPolicyRequest struct {
	RetentionDays int    `json:"retention_days"`
	Reason        string `json:"reason"`
}

func moduleEntitlementClaims(r *http.Request) (tenantID, appID, subject string, ok bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return "", "", "", false
	}
	subject = strings.TrimSpace(claims.Subject)
	if subject == "" {
		return "", "", "", false
	}
	tenantID = strings.TrimSpace(claims.TenantID)
	appID = strings.TrimSpace(claims.AppID)
	return tenantID, appID, subject, true
}

func moduleEntitlementError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrModuleEntitlementInvalidRequest):
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrModuleEntitlementForbidden):
		partnerWriteError(w, http.StatusForbidden, "auth.module.forbidden", "module entitlement context is forbidden")
	case errors.Is(err, ceremony.ErrModuleEntitlementNotFound):
		partnerWriteError(w, http.StatusNotFound, "auth.module.not_found", "module or entitlement was not found")
	case errors.Is(err, ceremony.ErrModuleEntitlementPurgeUnverified):
		partnerWriteError(w, http.StatusConflict, "auth.module.purge_not_verified", "module purge integration must be verified before enablement")
	case errors.Is(err, ceremony.ErrModuleEntitlementFoundational):
		partnerWriteError(w, http.StatusConflict, "auth.module.foundational", "foundational module cannot be disabled or removed")
	case errors.Is(err, ceremony.ErrModuleEntitlementDependency):
		partnerWriteError(w, http.StatusConflict, "auth.module.dependency_conflict", err.Error())
	case errors.Is(err, ceremony.ErrModuleEntitlementAppNotEnabled):
		partnerWriteError(w, http.StatusForbidden, "auth.module.not_enabled_for_app", "module is not enabled for this app")
	case errors.Is(err, ceremony.ErrModuleEntitlementRestore):
		partnerWriteError(w, http.StatusConflict, "auth.module.restore_conflict", "module can no longer be restored")
	case errors.Is(err, ceremony.ErrModuleEntitlementRetry):
		partnerWriteError(w, http.StatusConflict, "auth.module.purge_retry_conflict", "module has no failed standalone purge job")
	case errors.Is(err, ceremony.ErrModuleEntitlementConflict):
		partnerWriteError(w, http.StatusConflict, "auth.module.conflict", err.Error())
	default:
		partnerWriteError(w, http.StatusInternalServerError, "internal_error", "module entitlement operation failed")
	}
}

func (mh *moduleEntitlementHTTP) forbidden(w http.ResponseWriter, r *http.Request) bool {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return true
	}
	return false
}

func (mh *moduleEntitlementHTTP) requireTenant(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	tenantID, claimAppID, subject, ok := moduleEntitlementClaims(r)
	if !ok || tenantID == "" {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return "", "", false
	}
	if claims, has := httpx.ClaimsFromContext(r.Context()); has && claims != nil && strings.EqualFold(strings.TrimSpace(claims.ScopeType), "app") {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "tenant-scoped token is required")
		return "", "", false
	}
	if _, err := mh.service.ResolveTenantApp(r.Context(), tenantID, claimAppID); err != nil {
		moduleEntitlementError(w, err)
		return "", "", false
	}
	return tenantID, subject, true
}

func (mh *moduleEntitlementHTTP) requireApp(w http.ResponseWriter, r *http.Request) (string, string, string, bool) {
	tenantID, appID, subject, ok := moduleEntitlementClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated application user is required")
		return "", "", "", false
	}
	if appID == "" && tenantID != "" {
		resolved, err := mh.service.ResolveTenantApp(r.Context(), tenantID, "")
		if err != nil {
			moduleEntitlementError(w, err)
			return "", "", "", false
		}
		appID = resolved
	}
	if appID == "" {
		partnerWriteError(w, http.StatusForbidden, "auth.module.app_context_required", "app context is required")
		return "", "", "", false
	}
	if tenantID != "" {
		if _, err := mh.service.ResolveTenantApp(r.Context(), tenantID, appID); err != nil {
			moduleEntitlementError(w, err)
			return "", "", "", false
		}
	}
	return tenantID, appID, subject, true
}

func (mh *moduleEntitlementHTTP) catalog(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := mh.requireTenant(w, r)
	if !ok {
		return
	}
	items, err := mh.service.Catalog(r.Context(), tenantID)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (mh *moduleEntitlementHTTP) list(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := mh.requireTenant(w, r)
	if !ok {
		return
	}
	items, err := mh.service.List(r.Context(), tenantID)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (mh *moduleEntitlementHTTP) listApp(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	_, appID, _, ok := mh.requireApp(w, r)
	if !ok {
		return
	}
	items, err := mh.service.ListApp(r.Context(), appID)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (mh *moduleEntitlementHTTP) setApp(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	_, appID, subject, ok := mh.requireApp(w, r)
	if !ok {
		return
	}
	var req moduleEntitlementAppRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	items, err := mh.service.SetApp(r.Context(), appID, r.PathValue("moduleKey"), subject, req.Reason, req.Enabled)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (mh *moduleEntitlementHTTP) changeTenant(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	tenantID, subject, ok := mh.requireTenant(w, r)
	if !ok {
		return
	}
	var req moduleEntitlementTenantChangeRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	items, err := mh.service.ChangeTenant(r.Context(), tenantID, r.PathValue("moduleKey"), r.PathValue("action"), subject, req.Reason)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (mh *moduleEntitlementHTTP) effective(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := mh.requireTenant(w, r)
	if !ok {
		return
	}
	result, err := mh.service.Effective(r.Context(), tenantID)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, result)
}

func (mh *moduleEntitlementHTTP) getDeletionPolicy(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	_, appID, _, ok := mh.requireApp(w, r)
	if !ok {
		return
	}
	days, err := mh.service.GetDeletionPolicy(r.Context(), appID)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"retention_days": days})
}

func (mh *moduleEntitlementHTTP) setDeletionPolicy(w http.ResponseWriter, r *http.Request) {
	if mh.forbidden(w, r) {
		return
	}
	_, appID, subject, ok := mh.requireApp(w, r)
	if !ok {
		return
	}
	var req moduleEntitlementDeletionPolicyRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	days, err := mh.service.SetDeletionPolicy(r.Context(), appID, req.RetentionDays, subject, req.Reason)
	if err != nil {
		moduleEntitlementError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"retention_days": days})
}
