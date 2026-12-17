package api

// Module purge-lite HTTP routes (plain net/http pilot style): create/list/
// get/cancel/retry jobs, terminal evidence submission with idempotent
// replay, inbox diagnostics, and the tenant deletion lifecycle routes.
// Mounted explicitly through MountModulePurge; api.gen.go is untouched.
//
// Tenant authority comes only from authenticated token claims in request
// context. Strict JSON decoding rejects authority fields such as tenant_id/
// app_id in bodies, and query authority selectors are refused.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type ModulePurgeHTTPOptions struct {
	Service                *ceremony.ModulePurgeService
	TenantDeletionService  *ceremony.TenantDeletionService
	TenantDeletionExecutor ceremony.TenantDeletionExecutionPort
	DispatchPort           ceremony.ModulePurgeDispatchPort
	Lease                  time.Duration
	MaxAttempts            int
	Now                    func() time.Time
}

type modulePurgeHTTP struct {
	service *ceremony.ModulePurgeService
}

func (h *Handler) MountModulePurge(mux *http.ServeMux, options ...ModulePurgeHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts ModulePurgeHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	svc := opts.Service
	if svc == nil {
		serviceOpts := []ceremony.ModulePurgeOption{}
		if opts.Now != nil {
			serviceOpts = append(serviceOpts, ceremony.WithModulePurgeClock(opts.Now))
		}
		if opts.DispatchPort != nil {
			serviceOpts = append(serviceOpts, ceremony.WithModulePurgeDispatchPort(opts.DispatchPort))
		}
		if opts.Lease > 0 {
			serviceOpts = append(serviceOpts, ceremony.WithModulePurgeLease(opts.Lease))
		}
		if opts.MaxAttempts > 0 {
			serviceOpts = append(serviceOpts, ceremony.WithModulePurgeMaxAttempts(opts.MaxAttempts))
		}
		built, err := ceremony.NewModulePurgeService(h.store, serviceOpts...)
		if err != nil {
			return
		}
		svc = built
	}
	ph := &modulePurgeHTTP{service: svc}
	mux.HandleFunc("POST /v1/module-purge-jobs", requireRoutePermission(
		PermissionModulePurgeManage, ph.createJob))
	mux.HandleFunc("GET /v1/module-purge-jobs", requireRoutePermission(
		PermissionModulePurgeRead, ph.listJobs))
	mux.HandleFunc("GET /v1/module-purge-jobs/{id}", requireRoutePermission(
		PermissionModulePurgeRead, ph.getJob))
	mux.HandleFunc("POST /v1/module-purge-jobs/{id}/cancel", requireRoutePermission(
		PermissionModulePurgeManage, ph.cancelJob))
	mux.HandleFunc("POST /v1/module-purge-jobs/{id}/retry", requireRoutePermission(
		PermissionModulePurgeManage, ph.retryJob))
	mux.HandleFunc("GET /v1/module-purge-jobs/{id}/events", requireRoutePermission(
		PermissionModulePurgeRead, ph.listEvents))
	mux.HandleFunc("GET /v1/module-purge-jobs/{id}/terminal-evidence", requireRoutePermission(
		PermissionModulePurgeRead, ph.listTerminalEvidence))
	mux.HandleFunc("POST /v1/module-purge-events", requireRoutePermission(
		PermissionModulePurgeManage, ph.recordTerminal))
	mux.HandleFunc("POST /v1/module-purge-events/terminal", requireRoutePermission(
		PermissionModulePurgeManage, ph.recordTerminal))
	mux.HandleFunc("POST /v1/module-purge-events/inbox", requireRoutePermission(
		PermissionModulePurgeManage, ph.recordInbox))
	mountTenantDeletionRoutes(mux, h, opts.TenantDeletionService, opts.TenantDeletionExecutor, opts.Now)
}

type modulePurgeCreateJobRequest struct {
	ModuleKey string    `json:"module_key"`
	DueAt     time.Time `json:"due_at,omitempty"`
	Reason    string    `json:"reason"`
}

type modulePurgeReasonRequest struct {
	Reason string `json:"reason"`
}

type modulePurgeTerminalRequest struct {
	EventID               string    `json:"event_id"`
	JobID                 string    `json:"job_id"`
	AttemptID             string    `json:"attempt_id"`
	EventType             string    `json:"event_type"`
	Outcome               string    `json:"outcome"`
	SourceModule          string    `json:"source_module"`
	ManifestVersion       string    `json:"manifest_version"`
	ManifestHash          string    `json:"manifest_hash"`
	ResultDigest          string    `json:"result_digest"`
	DeletedRows           int64     `json:"deleted_rows"`
	AnonymizedRows        int64     `json:"anonymized_rows"`
	RetainedRows          int64     `json:"retained_rows"`
	RetentionEvidenceRefs []string  `json:"retention_evidence_refs"`
	FailedStep            string    `json:"failed_step"`
	ErrorCode             string    `json:"error_code"`
	Attempts              int       `json:"attempt_count"`
	OccurredAt            time.Time `json:"occurred_at"`
}

type modulePurgeInboxRequest struct {
	EventID   string `json:"event_id"`
	JobID     string `json:"job_id"`
	EventType string `json:"event_type"`
}

func modulePurgeClaims(r *http.Request) (tenantID, appID, subject string, ok bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return "", "", "", false
	}
	subject = strings.TrimSpace(claims.Subject)
	tenantID = strings.TrimSpace(claims.TenantID)
	if subject == "" || tenantID == "" {
		return "", "", "", false
	}
	if strings.EqualFold(strings.TrimSpace(claims.ScopeType), "app") {
		return "", "", "", false
	}
	return tenantID, strings.TrimSpace(claims.AppID), subject, true
}

func modulePurgeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrModulePurgeInvalidRequest):
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrModulePurgeForbidden):
		partnerWriteError(w, http.StatusForbidden, "auth.module_purge.forbidden", "module purge context is forbidden")
	case errors.Is(err, ceremony.ErrModulePurgeNotFound):
		partnerWriteError(w, http.StatusNotFound, "auth.module_purge.not_found", "module purge job was not found")
	case errors.Is(err, ceremony.ErrModulePurgeConflict):
		partnerWriteError(w, http.StatusConflict, "auth.module_purge.conflict", err.Error())
	case errors.Is(err, ceremony.ErrModulePurgePortMissing):
		partnerWriteError(w, http.StatusServiceUnavailable, "auth.module_purge.dispatch_unavailable", "module purge dispatch port is not configured")
	default:
		partnerWriteError(w, http.StatusInternalServerError, "internal_error", "module purge operation failed")
	}
}

func modulePurgeJobJSON(job store.ModulePurgeJob) map[string]any {
	out := map[string]any{
		"id": job.ID, "attempt_id": job.AttemptID, "generation": job.Generation,
		"tenant_id": job.TenantID, "app_id": job.AppID, "module_key": job.ModuleKey,
		"purge_mode": job.PurgeMode, "status": job.Status, "due_at": job.DueAt,
		"attempts": job.Attempts, "last_error": job.LastError,
		"created_at": job.CreatedAt, "updated_at": job.UpdatedAt,
	}
	if job.DeletionRequestID != "" {
		out["deletion_request_id"] = job.DeletionRequestID
	}
	if job.CompletedAt != nil {
		out["completed_at"] = *job.CompletedAt
	}
	return out
}

func (ph *modulePurgeHTTP) forbidden(w http.ResponseWriter, r *http.Request) bool {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return true
	}
	return false
}

func (ph *modulePurgeHTTP) requireClaims(w http.ResponseWriter, r *http.Request) (string, string, string, bool) {
	tenantID, appID, subject, ok := modulePurgeClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return "", "", "", false
	}
	return tenantID, appID, subject, true
}

func (ph *modulePurgeHTTP) createJob(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, appID, subject, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	var req modulePurgeCreateJobRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	job, err := ph.service.CreateJob(r.Context(), tenantID, appID, req.ModuleKey, subject, req.Reason, req.DueAt)
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, modulePurgeJobJSON(job))
}

func (ph *modulePurgeHTTP) listJobs(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	jobs, err := ph.service.ListJobs(r.Context(), tenantID)
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(jobs))
	for _, job := range jobs {
		items = append(items, modulePurgeJobJSON(job))
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ph *modulePurgeHTTP) getJob(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	job, err := ph.service.GetJob(r.Context(), tenantID, r.PathValue("id"))
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, modulePurgeJobJSON(job))
}

func (ph *modulePurgeHTTP) cancelJob(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, subject, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	var req modulePurgeReasonRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	job, err := ph.service.CancelJob(r.Context(), tenantID, r.PathValue("id"), subject, req.Reason)
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, modulePurgeJobJSON(job))
}

func (ph *modulePurgeHTTP) retryJob(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, subject, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	var req modulePurgeReasonRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	job, err := ph.service.RetryJob(r.Context(), tenantID, r.PathValue("id"), subject, req.Reason)
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, modulePurgeJobJSON(job))
}

func (ph *modulePurgeHTTP) listEvents(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	items, err := ph.service.ListInboxEvents(r.Context(), tenantID, r.PathValue("id"))
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ph *modulePurgeHTTP) listTerminalEvidence(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	items, err := ph.service.ListTerminalEvidence(r.Context(), tenantID, r.PathValue("id"))
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (ph *modulePurgeHTTP) recordTerminal(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	tenantID, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	var req modulePurgeTerminalRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	record, err := ph.service.RecordTerminalForTenant(r.Context(), tenantID, ceremony.ModulePurgeTerminalInput{
		EventID: req.EventID, JobID: req.JobID, AttemptID: req.AttemptID,
		EventType: req.EventType, Outcome: req.Outcome, SourceModule: req.SourceModule,
		ManifestVersion: req.ManifestVersion, ManifestHash: req.ManifestHash,
		ResultDigest: req.ResultDigest, DeletedRows: req.DeletedRows,
		AnonymizedRows: req.AnonymizedRows, RetainedRows: req.RetainedRows,
		RetentionEvidenceRefs: req.RetentionEvidenceRefs, FailedStep: req.FailedStep,
		ErrorCode: req.ErrorCode, Attempts: req.Attempts, OccurredAt: req.OccurredAt,
	})
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{
		"replay": record.Replay, "evidence": record.Evidence,
	})
}

func (ph *modulePurgeHTTP) recordInbox(w http.ResponseWriter, r *http.Request) {
	if ph.forbidden(w, r) {
		return
	}
	_, _, _, ok := ph.requireClaims(w, r)
	if !ok {
		return
	}
	var req modulePurgeInboxRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	replay, err := ph.service.RecordInboxEvent(r.Context(), req.EventID, req.JobID, req.EventType)
	if err != nil {
		modulePurgeError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"replay": replay})
}
