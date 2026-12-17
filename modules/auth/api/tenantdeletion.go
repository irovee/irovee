package api

// Tenant deletion HTTP routes (plain net/http pilot style): request, get,
// restore/cancel, retry, and execute. Tenant authority comes only from
// authenticated token claims; strict JSON rejects authority body/query
// fields such as tenant_id.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type tenantDeletionHTTP struct {
	service *ceremony.TenantDeletionService
}

type tenantDeletionRequestBody struct {
	Reason      string `json:"reason"`
	ConfirmName string `json:"confirm_name"`
}

type tenantDeletionReasonBody struct {
	Reason string `json:"reason"`
}

func tenantDeletionRegister(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	defer func() { _ = recover() }()
	mux.HandleFunc(pattern, handler)
}

func mountTenantDeletionRoutes(mux *http.ServeMux, h *Handler, svc *ceremony.TenantDeletionService, executor ceremony.TenantDeletionExecutionPort, now func() time.Time) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	if svc == nil {
		serviceOpts := []ceremony.TenantDeletionOption{}
		if now != nil {
			serviceOpts = append(serviceOpts, ceremony.WithTenantDeletionClock(now))
		}
		if executor != nil {
			serviceOpts = append(serviceOpts, ceremony.WithTenantDeletionExecutor(executor))
		}
		built, err := ceremony.NewTenantDeletionService(h.store, serviceOpts...)
		if err != nil {
			return
		}
		svc = built
	}
	th := &tenantDeletionHTTP{service: svc}
	tenantDeletionRegister(mux, "POST /v1/tenant-deletion-requests", requireRoutePermission(
		PermissionTenantDeletionManage, th.request))
	tenantDeletionRegister(mux, "GET /v1/tenant-deletion-request", requireRoutePermission(
		PermissionTenantDeletionRead, th.get))
	tenantDeletionRegister(mux, "POST /v1/tenant-deletion-request/restore", requireRoutePermission(
		PermissionTenantDeletionManage, th.restore))
	tenantDeletionRegister(mux, "POST /v1/tenant-deletion-request/cancel", requireRoutePermission(
		PermissionTenantDeletionManage, th.restore))
	tenantDeletionRegister(mux, "POST /v1/tenant-deletion-request/retry", requireRoutePermission(
		PermissionTenantDeletionManage, th.retry))
	tenantDeletionRegister(mux, "POST /v1/tenant-deletion-request/execute", requireRoutePermission(
		PermissionTenantDeletionManage, th.execute))
}

func tenantDeletionRequireClaims(r *http.Request) (string, string, bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return "", "", false
	}
	subject := strings.TrimSpace(claims.Subject)
	tenantID := strings.TrimSpace(claims.TenantID)
	if subject == "" || tenantID == "" {
		return "", "", false
	}
	if strings.EqualFold(strings.TrimSpace(claims.ScopeType), "app") {
		return "", "", false
	}
	return tenantID, subject, true
}

func tenantDeletionError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrTenantDeletionInvalidRequest):
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrTenantDeletionForbidden):
		partnerWriteError(w, http.StatusForbidden, "auth.tenant_deletion.forbidden", "tenant deletion context is forbidden")
	case errors.Is(err, ceremony.ErrTenantDeletionNotFound):
		partnerWriteError(w, http.StatusNotFound, "auth.tenant_deletion.not_found", "tenant was not found")
	case errors.Is(err, ceremony.ErrTenantDeletionNotReady):
		partnerWriteError(w, http.StatusConflict, "auth.tenant_deletion.not_ready", "tenant deletion is not ready to execute")
	case errors.Is(err, ceremony.ErrTenantDeletionConflict):
		partnerWriteError(w, http.StatusConflict, "auth.tenant_deletion.conflict", err.Error())
	case errors.Is(err, ceremony.ErrTenantDeletionExecution):
		partnerWriteError(w, http.StatusBadGateway, "auth.tenant_deletion.execution_failed", "tenant deletion execution failed")
	default:
		partnerWriteError(w, http.StatusInternalServerError, "internal_error", "tenant deletion operation failed")
	}
}

func (th *tenantDeletionHTTP) forbidden(w http.ResponseWriter, r *http.Request) bool {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return true
	}
	return false
}

func tenantDeletionRequestJSON(req store.TenantDeletionRequest) map[string]any {
	out := map[string]any{
		"id": req.ID, "target_kind": req.TargetKind, "tenant_name": req.TenantName,
		"tenant_slug": req.TenantSlug, "status": req.Status, "retention_days": req.RetentionDays,
		"requested_at": req.RequestedAt, "purge_after": req.PurgeAfter,
		"requested_by": req.RequestedBy, "reason": req.Reason,
	}
	if req.TenantID != "" {
		out["tenant_id"] = req.TenantID
	}
	if req.AppID != "" {
		out["app_id"] = req.AppID
	}
	if req.PurgeStartedAt != nil {
		out["purge_started_at"] = *req.PurgeStartedAt
	}
	if req.CompletedAt != nil {
		out["completed_at"] = *req.CompletedAt
	}
	if req.RestoredAt != nil {
		out["restored_at"] = *req.RestoredAt
	}
	if req.LastError != "" {
		out["last_error"] = req.LastError
	}
	return out
}

func (th *tenantDeletionHTTP) request(w http.ResponseWriter, r *http.Request) {
	if th.forbidden(w, r) {
		return
	}
	tenantID, subject, ok := tenantDeletionRequireClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req tenantDeletionRequestBody
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := th.service.Request(r.Context(), tenantID, subject, req.Reason, req.ConfirmName)
	if err != nil {
		tenantDeletionError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, tenantDeletionRequestJSON(out))
}

func (th *tenantDeletionHTTP) get(w http.ResponseWriter, r *http.Request) {
	if th.forbidden(w, r) {
		return
	}
	tenantID, _, ok := tenantDeletionRequireClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	out, err := th.service.Get(r.Context(), tenantID)
	if err != nil {
		tenantDeletionError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, tenantDeletionRequestJSON(out))
}

func (th *tenantDeletionHTTP) restore(w http.ResponseWriter, r *http.Request) {
	if th.forbidden(w, r) {
		return
	}
	tenantID, subject, ok := tenantDeletionRequireClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req tenantDeletionReasonBody
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := th.service.Restore(r.Context(), tenantID, subject, req.Reason)
	if err != nil {
		tenantDeletionError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, tenantDeletionRequestJSON(out))
}

func (th *tenantDeletionHTTP) retry(w http.ResponseWriter, r *http.Request) {
	if th.forbidden(w, r) {
		return
	}
	tenantID, subject, ok := tenantDeletionRequireClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req tenantDeletionReasonBody
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := th.service.Retry(r.Context(), tenantID, subject, req.Reason)
	if err != nil {
		tenantDeletionError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, tenantDeletionRequestJSON(out))
}

func (th *tenantDeletionHTTP) execute(w http.ResponseWriter, r *http.Request) {
	if th.forbidden(w, r) {
		return
	}
	tenantID, subject, ok := tenantDeletionRequireClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req tenantDeletionReasonBody
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := th.service.ExecuteTenantDeletion(r.Context(), tenantID, subject, req.Reason)
	if err != nil {
		tenantDeletionError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, tenantDeletionRequestJSON(out))
}
