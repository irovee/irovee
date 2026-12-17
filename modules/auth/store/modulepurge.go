package store

// Hand-written module purge-lite repository for the pilot auth module:
// idempotent job creation, leased claim/dispatch state transitions,
// cancellation/retry, immutable terminal evidence, and an idempotent event
// inbox. No cross-schema writes occur here; external dispatch/execution is
// behind ceremony ports.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ModulePurgeEventTypeCompleted = "auth.module_data.purge_completed"
	ModulePurgeEventTypeFailed    = "auth.module_data.purge_failed"
)

var (
	ErrModulePurgeJobNotFound        = errors.New("store: module purge job not found")
	ErrModulePurgeJobConflict        = errors.New("store: module purge job state transition is not allowed")
	ErrModulePurgeLeaseInactive      = errors.New("store: module purge lease is no longer active")
	ErrModulePurgeNotAwaitingTerm    = errors.New("store: module purge job is not awaiting a terminal outcome")
	ErrModulePurgeInvalidEvidence    = errors.New("store: module purge terminal evidence is invalid")
	ErrModulePurgeInvalidEventRecord = errors.New("store: module purge event inbox record is invalid")
)

type ModulePurgeJob struct {
	ID                string     `json:"id"`
	AttemptID         string     `json:"attempt_id,omitempty"`
	Generation        int        `json:"generation"`
	TenantID          string     `json:"tenant_id"`
	AppID             string     `json:"app_id"`
	ModuleKey         string     `json:"module_key"`
	PurgeMode         string     `json:"purge_mode"`
	Status            string     `json:"status"`
	DueAt             time.Time  `json:"due_at"`
	Attempts          int        `json:"attempts"`
	LastError         string     `json:"last_error"`
	DeletionRequestID string     `json:"deletion_request_id,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ModulePurgeEventInbox struct {
	ID         string    `json:"id"`
	EventID    string    `json:"event_id"`
	JobID      string    `json:"job_id"`
	EventType  string    `json:"event_type"`
	ReceivedAt time.Time `json:"received_at"`
}

type ModulePurgeTerminalEvidence struct {
	EventID               string    `json:"event_id"`
	JobID                 string    `json:"job_id"`
	AttemptID             string    `json:"attempt_id"`
	Generation            int       `json:"generation"`
	EventType             string    `json:"event_type"`
	Outcome               string    `json:"outcome"`
	TenantID              string    `json:"tenant_id"`
	AppID                 string    `json:"app_id"`
	ModuleKey             string    `json:"module_key"`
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
	Attempts              int       `json:"attempt_count,omitempty"`
	OccurredAt            time.Time `json:"occurred_at"`
	ReceivedAt            time.Time `json:"received_at,omitempty"`
	PayloadJSON           []byte    `json:"-"`
	PayloadDigest         string    `json:"payload_digest,omitempty"`
}

type ModulePurgeTerminalRecord struct {
	Evidence ModulePurgeTerminalEvidence `json:"evidence"`
	Replay   bool                        `json:"replay"`
}

// ModulePurgeRepo owns module purge persistence.
type ModulePurgeRepo struct {
	pool *pgxpool.Pool
}

func NewModulePurgeRepo(st *Store) *ModulePurgeRepo {
	if st == nil {
		return nil
	}
	return &ModulePurgeRepo{pool: st.Pool()}
}

func validateModulePurgeTerminalEvidence(e ModulePurgeTerminalEvidence) error {
	if strings.TrimSpace(e.EventID) == "" || strings.TrimSpace(e.ModuleKey) == "" {
		return ErrModulePurgeInvalidEvidence
	}
	if !partnerUUIDLike(e.JobID) || !partnerUUIDLike(e.AttemptID) || !partnerUUIDLike(e.TenantID) || !partnerUUIDLike(e.AppID) {
		return ErrModulePurgeInvalidEvidence
	}
	if e.Generation <= 0 {
		return ErrModulePurgeInvalidEvidence
	}
	if e.EventType != ModulePurgeEventTypeCompleted && e.EventType != ModulePurgeEventTypeFailed {
		return ErrModulePurgeInvalidEvidence
	}
	if e.Outcome != "completed" && e.Outcome != "completed_with_retention" && e.Outcome != "failed" {
		return ErrModulePurgeInvalidEvidence
	}
	if e.DeletedRows < 0 || e.AnonymizedRows < 0 || e.RetainedRows < 0 {
		return ErrModulePurgeInvalidEvidence
	}
	if e.EventType == ModulePurgeEventTypeFailed {
		if e.Outcome != "failed" || strings.TrimSpace(e.FailedStep) == "" || strings.TrimSpace(e.ErrorCode) == "" || e.Attempts <= 0 {
			return ErrModulePurgeInvalidEvidence
		}
	} else {
		if e.FailedStep != "" || e.ErrorCode != "" || e.Attempts != 0 {
			return ErrModulePurgeInvalidEvidence
		}
	}
	return nil
}

const modulePurgeJobSelect = `SELECT j.id::text, COALESCE(j.current_attempt_id::text, ''), j.generation,
	j.tenant_id::text, j.app_id::text, j.module_key,
	COALESCE((SELECT purge_mode FROM auth.platform_modules WHERE module_key = j.module_key), ''),
	j.status, j.due_at, j.attempts, j.last_error, COALESCE(j.deletion_request_id::text, ''),
	j.completed_at, j.created_at, j.updated_at
	FROM auth.module_purge_jobs j`

func scanModulePurgeJob(row pgx.Row) (ModulePurgeJob, error) {
	var job ModulePurgeJob
	if err := row.Scan(&job.ID, &job.AttemptID, &job.Generation, &job.TenantID, &job.AppID,
		&job.ModuleKey, &job.PurgeMode, &job.Status, &job.DueAt, &job.Attempts,
		&job.LastError, &job.DeletionRequestID, &job.CompletedAt, &job.CreatedAt, &job.UpdatedAt); err != nil {
		return ModulePurgeJob{}, err
	}
	return job, nil
}

// CreateModulePurgeJob creates a pending job, idempotently keyed by the
// unique (tenant_id, module_key, due_at) constraint.
func (r *ModulePurgeRepo) CreateModulePurgeJob(ctx context.Context, tenantID, appID, moduleKey, actorID, reason string, dueAt time.Time, now time.Time) (ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, errors.New("store: module purge repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if tenantID == "" || appID == "" || moduleKey == "" || moduleKey == "auth" {
		return ModulePurgeJob{}, ErrModuleValidation
	}
	now = now.UTC()
	if dueAt.IsZero() {
		dueAt = now
	}
	dueAt = dueAt.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ModulePurgeJob{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var locked int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM auth.tenants
		WHERE id::text = $1 AND app_id::text = $2 AND active = true AND deleted_at IS NULL
		FOR UPDATE`, tenantID, appID).Scan(&locked); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, ErrModuleTenantNotFound
		}
		return ModulePurgeJob{}, fmt.Errorf("lock tenant for module purge job: %w", err)
	}
	jobID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return ModulePurgeJob{}, err
	}
	var insertedID string
	err = tx.QueryRow(ctx, `INSERT INTO auth.module_purge_jobs
		(id, tenant_id, app_id, module_key, status, due_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'pending', $5, $6, $6)
		ON CONFLICT (tenant_id, module_key, due_at) DO NOTHING
		RETURNING id::text`, jobID, tenantID, appID, moduleKey, dueAt, now).Scan(&insertedID)
	created := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return ModulePurgeJob{}, fmt.Errorf("create module purge job: %w", err)
	}
	job, err := scanModulePurgeJob(tx.QueryRow(ctx, modulePurgeJobSelect+`
		WHERE j.tenant_id::text = $1 AND j.module_key = $2 AND j.due_at = $3`, tenantID, moduleKey, dueAt))
	if err != nil {
		return ModulePurgeJob{}, fmt.Errorf("load module purge job: %w", err)
	}
	if created {
		if err := moduleAudit(ctx, tx, tenantID, "auth.module.purge_job_created", map[string]any{
			"job_id": job.ID, "module_key": moduleKey, "actor_id": actorOrSystemModule(actorID),
			"reason": strings.TrimSpace(reason), "due_at": dueAt.Format(time.RFC3339Nano),
		}, now); err != nil {
			return ModulePurgeJob{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ModulePurgeJob{}, err
	}
	committed = true
	return job, nil
}

// ListModulePurgeJobs lists jobs scoped to the tenant.
func (r *ModulePurgeRepo) ListModulePurgeJobs(ctx context.Context, tenantID string) ([]ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module purge repository is not configured")
	}
	rows, err := r.pool.Query(ctx, modulePurgeJobSelect+`
		WHERE j.tenant_id::text = $1 ORDER BY j.created_at DESC`, strings.TrimSpace(tenantID))
	if err != nil {
		return nil, fmt.Errorf("list module purge jobs: %w", err)
	}
	defer rows.Close()
	out := make([]ModulePurgeJob, 0)
	for rows.Next() {
		job, err := scanModulePurgeJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

// GetModulePurgeJob reads one job scoped to the tenant.
func (r *ModulePurgeRepo) GetModulePurgeJob(ctx context.Context, tenantID, jobID string) (ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, errors.New("store: module purge repository is not configured")
	}
	job, err := scanModulePurgeJob(r.pool.QueryRow(ctx, modulePurgeJobSelect+`
		WHERE j.tenant_id::text = $1 AND j.id::text = $2`, strings.TrimSpace(tenantID), strings.TrimSpace(jobID)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, ErrModulePurgeJobNotFound
		}
		return ModulePurgeJob{}, fmt.Errorf("load module purge job: %w", err)
	}
	return job, nil
}

// CancelModulePurgeJob cancels a pending job (idempotently).
func (r *ModulePurgeRepo) CancelModulePurgeJob(ctx context.Context, tenantID, jobID, actorID, reason string, now time.Time) (ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, errors.New("store: module purge repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ModulePurgeJob{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM auth.module_purge_jobs
		WHERE tenant_id::text = $1 AND id::text = $2 FOR UPDATE`, tenantID, jobID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, ErrModulePurgeJobNotFound
		}
		return ModulePurgeJob{}, fmt.Errorf("lock module purge job: %w", err)
	}
	if status == "pending" {
		if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'cancelled', updated_at = $3
			WHERE tenant_id::text = $1 AND id::text = $2`, tenantID, jobID, now); err != nil {
			return ModulePurgeJob{}, fmt.Errorf("cancel module purge job: %w", err)
		}
		if err := moduleAudit(ctx, tx, tenantID, "auth.module.purge_job_cancelled", map[string]any{
			"job_id": jobID, "actor_id": actorOrSystemModule(actorID), "reason": strings.TrimSpace(reason),
		}, now); err != nil {
			return ModulePurgeJob{}, err
		}
	} else if status != "cancelled" {
		return ModulePurgeJob{}, ErrModulePurgeJobConflict
	}
	job, err := scanModulePurgeJob(tx.QueryRow(ctx, modulePurgeJobSelect+`
		WHERE j.tenant_id::text = $1 AND j.id::text = $2`, tenantID, jobID))
	if err != nil {
		return ModulePurgeJob{}, fmt.Errorf("load cancelled module purge job: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ModulePurgeJob{}, err
	}
	committed = true
	return job, nil
}

// RetryModulePurgeJob resets a failed job to pending with a new generation
// and attempt id.
func (r *ModulePurgeRepo) RetryModulePurgeJob(ctx context.Context, tenantID, jobID, actorID, reason string, now time.Time) (ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, errors.New("store: module purge repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ModulePurgeJob{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM auth.module_purge_jobs
		WHERE tenant_id::text = $1 AND id::text = $2 FOR UPDATE`, tenantID, jobID).Scan(&status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, ErrModulePurgeJobNotFound
		}
		return ModulePurgeJob{}, fmt.Errorf("lock module purge job: %w", err)
	}
	if status != "failed" {
		return ModulePurgeJob{}, ErrModulePurgeJobConflict
	}
	attemptID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return ModulePurgeJob{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = 'pending', attempts = 0, generation = generation + 1,
		    current_attempt_id = $3::uuid, due_at = $4, last_error = '',
		    completed_at = NULL, updated_at = $4
		WHERE tenant_id::text = $1 AND id::text = $2`, tenantID, jobID, attemptID, now); err != nil {
		return ModulePurgeJob{}, fmt.Errorf("retry module purge job: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.module.purge_job_retried", map[string]any{
		"job_id": jobID, "actor_id": actorOrSystemModule(actorID), "reason": strings.TrimSpace(reason),
	}, now); err != nil {
		return ModulePurgeJob{}, err
	}
	job, err := scanModulePurgeJob(tx.QueryRow(ctx, modulePurgeJobSelect+`
		WHERE j.tenant_id::text = $1 AND j.id::text = $2`, tenantID, jobID))
	if err != nil {
		return ModulePurgeJob{}, fmt.Errorf("load retried module purge job: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ModulePurgeJob{}, err
	}
	committed = true
	return job, nil
}

// ClaimDueModulePurgeJob leases one due pending job or stale dispatching
// lease for dispatch, incrementing attempts and preserving or minting the
// attempt id.
func (r *ModulePurgeRepo) ClaimDueModulePurgeJob(ctx context.Context, now time.Time, lease time.Duration) (ModulePurgeJob, bool, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, false, errors.New("store: module purge repository is not configured")
	}
	if lease <= 0 {
		lease = 30 * time.Second
	}
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ModulePurgeJob{}, false, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var jobID, existingAttempt string
	err = tx.QueryRow(ctx, `SELECT id::text, COALESCE(current_attempt_id::text, '')
		FROM auth.module_purge_jobs
		WHERE (status = 'pending' AND due_at <= $1)
		   OR (status = 'dispatching' AND updated_at <= $2)
		ORDER BY due_at, created_at
		FOR UPDATE SKIP LOCKED LIMIT 1`, now, now.Add(-lease)).Scan(&jobID, &existingAttempt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, false, nil
		}
		return ModulePurgeJob{}, false, fmt.Errorf("claim due module purge job: %w", err)
	}
	attemptID := existingAttempt
	if attemptID == "" {
		attemptID, err = newSupportDelegationUUIDv7(now)
		if err != nil {
			return ModulePurgeJob{}, false, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = 'dispatching', attempts = attempts + 1,
		    current_attempt_id = $2::uuid, last_error = '', updated_at = $3
		WHERE id::text = $1`, jobID, attemptID, now); err != nil {
		return ModulePurgeJob{}, false, fmt.Errorf("lease module purge job: %w", err)
	}
	job, err := scanModulePurgeJob(tx.QueryRow(ctx, modulePurgeJobSelect+` WHERE j.id::text = $1`, jobID))
	if err != nil {
		return ModulePurgeJob{}, false, fmt.Errorf("load claimed module purge job: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return ModulePurgeJob{}, false, err
	}
	committed = true
	return job, true, nil
}

// MarkModulePurgeDispatched records a successful dispatch publication and
// advances the linked entitlement/deletion states.
func (r *ModulePurgeRepo) MarkModulePurgeDispatched(ctx context.Context, jobID string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module purge repository is not configured")
	}
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	tag, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = 'dispatched', updated_at = $2
		WHERE id::text = $1 AND status = 'dispatching'`, strings.TrimSpace(jobID), now)
	if err != nil {
		return fmt.Errorf("mark module purge dispatched: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return ErrModulePurgeLeaseInactive
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_module_entitlements e
		SET status = 'purging', updated_at = $2
		FROM auth.module_purge_jobs j
		WHERE j.id::text = $1
		  AND e.tenant_id = j.tenant_id AND e.app_id = j.app_id AND e.module_key = j.module_key
		  AND e.status = 'pending_purge'`, strings.TrimSpace(jobID), now); err != nil {
		return fmt.Errorf("mark module entitlement purging: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests r
		SET status = 'purging', purge_started_at = COALESCE(r.purge_started_at, $2), updated_at = $2
		FROM auth.module_purge_jobs j
		WHERE j.id::text = $1 AND r.id = j.deletion_request_id AND r.status = 'pending'`,
		strings.TrimSpace(jobID), now); err != nil {
		return fmt.Errorf("mark tenant deletion purging: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// MarkModulePurgePublishFailed records a dispatch publication failure,
// returning the job to pending for retry or failing it at max attempts.
func (r *ModulePurgeRepo) MarkModulePurgePublishFailed(ctx context.Context, job ModulePurgeJob, cause error, maxAttempts int, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module purge repository is not configured")
	}
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	now = now.UTC()
	status := "pending"
	if job.Attempts >= maxAttempts {
		status = "failed"
	}
	message := "event publication failed"
	if cause != nil {
		message = cause.Error()
	}
	message = truncateModulePurgeMessage(message, 1000)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = $2, last_error = $3, updated_at = $4
		WHERE id::text = $1 AND status = 'dispatching'`, job.ID, status, message, now); err != nil {
		return fmt.Errorf("mark module purge publish failed: %w", err)
	}
	if status == "failed" && strings.TrimSpace(job.DeletionRequestID) != "" {
		if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests
			SET status = 'failed', last_error = $2, updated_at = $3
			WHERE id::text = $1 AND status IN ('pending', 'purging')`,
			job.DeletionRequestID, message, now); err != nil {
			return fmt.Errorf("fail tenant deletion request: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func truncateModulePurgeMessage(message string, limit int) string {
	if len(message) > limit {
		return message[:limit]
	}
	return message
}

// MarkModulePurgeCompletedLocal completes a purge_mode=none job locally and
// records idempotent inbox evidence.
func (r *ModulePurgeRepo) MarkModulePurgeCompletedLocal(ctx context.Context, eventID, jobID, tenantID, appID, moduleKey string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module purge repository is not configured")
	}
	eventID = strings.TrimSpace(eventID)
	jobID = strings.TrimSpace(jobID)
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if eventID == "" || !partnerUUIDLike(jobID) || !partnerUUIDLike(tenantID) || !partnerUUIDLike(appID) || moduleKey == "" {
		return ErrModulePurgeInvalidEventRecord
	}
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	inboxID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx, `INSERT INTO auth.module_purge_event_inbox
		(id, event_id, job_id, event_type, received_at)
		VALUES ($1::uuid, $2, $3::uuid, $4, $5)
		ON CONFLICT (event_id) DO NOTHING`, inboxID, eventID, jobID, ModulePurgeEventTypeCompleted, now)
	if err != nil {
		return fmt.Errorf("record module purge completion inbox: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	jobTag, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = 'completed', completed_at = $5, last_error = '', updated_at = $5
		WHERE id::text = $1 AND tenant_id::text = $2 AND app_id::text = $3 AND module_key = $4
		  AND status IN ('dispatching', 'dispatched')`, jobID, tenantID, appID, moduleKey, now)
	if err != nil {
		return fmt.Errorf("complete local module purge job: %w", err)
	}
	if jobTag.RowsAffected() != 1 {
		return ErrModulePurgeJobConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_module_entitlements
		SET status = 'purged', purged_at = $4, updated_at = $4
		WHERE tenant_id::text = $1 AND app_id::text = $2 AND module_key = $3
		  AND status IN ('pending_purge', 'purging')`, tenantID, appID, moduleKey, now); err != nil {
		return fmt.Errorf("complete local tenant module entitlement: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// RecordModulePurgeInboxEvent records an inbox event idempotently and
// reports whether it was a replay (event_id already present).
func (r *ModulePurgeRepo) RecordModulePurgeInboxEvent(ctx context.Context, eventID, jobID, eventType string, now time.Time) (bool, error) {
	if r == nil || r.pool == nil {
		return false, errors.New("store: module purge repository is not configured")
	}
	eventID = strings.TrimSpace(eventID)
	jobID = strings.TrimSpace(jobID)
	eventType = strings.TrimSpace(eventType)
	if eventID == "" || !partnerUUIDLike(jobID) || eventType == "" {
		return false, ErrModulePurgeInvalidEventRecord
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	id, err := newSupportDelegationUUIDv7(now.UTC())
	if err != nil {
		return false, err
	}
	tag, err := r.pool.Exec(ctx, `INSERT INTO auth.module_purge_event_inbox
		(id, event_id, job_id, event_type, received_at)
		VALUES ($1::uuid, $2, $3::uuid, $4, $5)
		ON CONFLICT (event_id) DO NOTHING`, id, eventID, jobID, eventType, now.UTC())
	if err != nil {
		return false, fmt.Errorf("record module purge inbox event: %w", err)
	}
	return tag.RowsAffected() == 0, nil
}

func scanModulePurgeTerminalEvidence(row pgx.Row) (ModulePurgeTerminalEvidence, error) {
	var e ModulePurgeTerminalEvidence
	var refsRaw, payloadRaw []byte
	var attemptCount *int
	if err := row.Scan(&e.EventID, &e.JobID, &e.AttemptID, &e.Generation, &e.EventType,
		&e.Outcome, &e.TenantID, &e.AppID, &e.ModuleKey, &e.SourceModule,
		&e.ManifestVersion, &e.ManifestHash, &e.ResultDigest, &e.DeletedRows,
		&e.AnonymizedRows, &e.RetainedRows, &refsRaw, &e.FailedStep, &e.ErrorCode,
		&attemptCount, &e.OccurredAt, &e.ReceivedAt, &payloadRaw, &e.PayloadDigest); err != nil {
		return ModulePurgeTerminalEvidence{}, err
	}
	if attemptCount != nil {
		e.Attempts = *attemptCount
	}
	if len(refsRaw) > 0 {
		_ = json.Unmarshal(refsRaw, &e.RetentionEvidenceRefs)
	}
	if e.RetentionEvidenceRefs == nil {
		e.RetentionEvidenceRefs = []string{}
	}
	e.PayloadJSON = payloadRaw
	return e, nil
}

const modulePurgeEvidenceSelect = `SELECT event_id, job_id::text, attempt_id::text, generation, event_type,
	outcome, tenant_id::text, app_id::text, module_key, source_module, manifest_version,
	manifest_hash, result_digest, deleted_rows, anonymized_rows, retained_rows,
	retention_evidence_refs, failed_step, error_code, attempt_count, occurred_at,
	received_at, payload_json, payload_digest
	FROM auth.module_purge_terminal_evidence`

// RecordModulePurgeTerminalEvidence records terminal completion/failure
// evidence and its event inbox row atomically. Replaying the same event_id
// returns the stored evidence with Replay=true and performs no mutation.
func (r *ModulePurgeRepo) RecordModulePurgeTerminalEvidence(ctx context.Context, evidence ModulePurgeTerminalEvidence, now time.Time) (ModulePurgeTerminalRecord, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeTerminalRecord{}, errors.New("store: module purge repository is not configured")
	}
	now = now.UTC()
	if evidence.OccurredAt.IsZero() {
		evidence.OccurredAt = now
	} else {
		evidence.OccurredAt = evidence.OccurredAt.UTC()
	}
	if err := validateModulePurgeTerminalEvidence(evidence); err != nil {
		return ModulePurgeTerminalRecord{}, err
	}
	var err error
	if len(evidence.PayloadJSON) == 0 {
		if evidence.PayloadJSON, err = json.Marshal(evidence); err != nil {
			return ModulePurgeTerminalRecord{}, fmt.Errorf("encode purge terminal payload: %w", err)
		}
	}
	digest := sha256.Sum256(evidence.PayloadJSON)
	evidence.PayloadDigest = hex.EncodeToString(digest[:])
	if evidence.RetentionEvidenceRefs == nil {
		evidence.RetentionEvidenceRefs = []string{}
	}
	refsRaw, err := json.Marshal(evidence.RetentionEvidenceRefs)
	if err != nil {
		return ModulePurgeTerminalRecord{}, fmt.Errorf("encode retention evidence refs: %w", err)
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return ModulePurgeTerminalRecord{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	inboxID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return ModulePurgeTerminalRecord{}, err
	}
	inboxTag, err := tx.Exec(ctx, `INSERT INTO auth.module_purge_event_inbox
		(id, event_id, job_id, event_type, received_at)
		VALUES ($1::uuid, $2, $3::uuid, $4, $5)
		ON CONFLICT (event_id) DO NOTHING`, inboxID, evidence.EventID, evidence.JobID, evidence.EventType, now)
	if err != nil {
		return ModulePurgeTerminalRecord{}, fmt.Errorf("record purge terminal inbox: %w", err)
	}
	if inboxTag.RowsAffected() == 0 {
		stored, loadErr := scanModulePurgeTerminalEvidence(tx.QueryRow(ctx, modulePurgeEvidenceSelect+` WHERE event_id = $1`, evidence.EventID))
		if loadErr != nil {
			if errors.Is(loadErr, pgx.ErrNoRows) {
				if err := tx.Commit(ctx); err != nil {
					return ModulePurgeTerminalRecord{}, err
				}
				committed = true
				return ModulePurgeTerminalRecord{Evidence: evidence, Replay: true}, nil
			}
			return ModulePurgeTerminalRecord{}, fmt.Errorf("load replayed purge terminal evidence: %w", loadErr)
		}
		if err := tx.Commit(ctx); err != nil {
			return ModulePurgeTerminalRecord{}, err
		}
		committed = true
		return ModulePurgeTerminalRecord{Evidence: stored, Replay: true}, nil
	}
	evidenceID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return ModulePurgeTerminalRecord{}, err
	}
	var attemptCount any
	if evidence.Attempts > 0 {
		attemptCount = evidence.Attempts
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth.module_purge_terminal_evidence
		(id, event_id, job_id, attempt_id, generation, event_type, outcome, tenant_id, app_id,
		 module_key, source_module, manifest_version, manifest_hash, result_digest,
		 deleted_rows, anonymized_rows, retained_rows, retention_evidence_refs,
		 failed_step, error_code, attempt_count, occurred_at, received_at, payload_json, payload_digest)
		VALUES ($1::uuid, $2, $3::uuid, $4::uuid, $5, $6, $7, $8::uuid, $9::uuid,
		 $10, $11, $12, $13, $14,
		 $15, $16, $17, $18::jsonb,
		 $19, $20, $21, $22, $23, $24::jsonb, $25)`,
		evidenceID, evidence.EventID, evidence.JobID, evidence.AttemptID, evidence.Generation,
		evidence.EventType, evidence.Outcome, evidence.TenantID, evidence.AppID,
		evidence.ModuleKey, evidence.SourceModule, evidence.ManifestVersion, evidence.ManifestHash, evidence.ResultDigest,
		evidence.DeletedRows, evidence.AnonymizedRows, evidence.RetainedRows, string(refsRaw),
		evidence.FailedStep, evidence.ErrorCode, attemptCount, evidence.OccurredAt, now,
		string(evidence.PayloadJSON), evidence.PayloadDigest); err != nil {
		return ModulePurgeTerminalRecord{}, fmt.Errorf("record immutable purge terminal evidence: %w", err)
	}
	var currentStatus, currentAttempt, deletionRequestID string
	var currentGeneration int
	err = tx.QueryRow(ctx, `SELECT status, COALESCE(current_attempt_id::text, ''), generation,
		COALESCE(deletion_request_id::text, '')
		FROM auth.module_purge_jobs
		WHERE id::text = $1 AND tenant_id::text = $2 AND app_id::text = $3 AND module_key = $4
		FOR UPDATE`, evidence.JobID, evidence.TenantID, evidence.AppID, evidence.ModuleKey).Scan(
		&currentStatus, &currentAttempt, &currentGeneration, &deletionRequestID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeTerminalRecord{}, ErrModulePurgeJobNotFound
		}
		return ModulePurgeTerminalRecord{}, fmt.Errorf("lock module purge job for terminal evidence: %w", err)
	}
	if currentAttempt != evidence.AttemptID || currentGeneration != evidence.Generation {
		if err := tx.Commit(ctx); err != nil {
			return ModulePurgeTerminalRecord{}, err
		}
		committed = true
		return ModulePurgeTerminalRecord{Evidence: evidence, Replay: false}, nil
	}
	if currentStatus != "dispatching" && currentStatus != "dispatched" {
		return ModulePurgeTerminalRecord{}, ErrModulePurgeNotAwaitingTerm
	}
	if evidence.EventType == ModulePurgeEventTypeFailed {
		failure := truncateModulePurgeMessage(fmt.Sprintf("%s at %s after %d attempts", evidence.ErrorCode, evidence.FailedStep, evidence.Attempts), 1000)
		if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
			SET status = 'failed', last_error = $2, updated_at = $3
			WHERE id::text = $1`, evidence.JobID, failure, now); err != nil {
			return ModulePurgeTerminalRecord{}, fmt.Errorf("fail module purge job: %w", err)
		}
		if strings.TrimSpace(deletionRequestID) != "" {
			if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests
				SET status = 'failed', last_error = $2, updated_at = $3
				WHERE id::text = $1 AND status IN ('pending', 'purging')`,
				deletionRequestID, failure, now); err != nil {
				return ModulePurgeTerminalRecord{}, fmt.Errorf("fail tenant deletion request: %w", err)
			}
		}
	} else {
		if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
			SET status = 'completed', completed_at = $2, last_error = '', updated_at = $2
			WHERE id::text = $1`, evidence.JobID, now); err != nil {
			return ModulePurgeTerminalRecord{}, fmt.Errorf("complete module purge job: %w", err)
		}
		if _, err := tx.Exec(ctx, `UPDATE auth.tenant_module_entitlements
			SET status = 'purged', purged_at = $4, updated_at = $4
			WHERE tenant_id::text = $1 AND app_id::text = $2 AND module_key = $3
			  AND status IN ('pending_purge', 'purging')`,
			evidence.TenantID, evidence.AppID, evidence.ModuleKey, now); err != nil {
			return ModulePurgeTerminalRecord{}, fmt.Errorf("complete module entitlement purge: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return ModulePurgeTerminalRecord{}, err
	}
	committed = true
	evidence.ReceivedAt = now
	return ModulePurgeTerminalRecord{Evidence: evidence, Replay: false}, nil
}

// ListModulePurgeTerminalEvidence lists immutable terminal evidence scoped
// to the tenant (and optional job id).
func (r *ModulePurgeRepo) ListModulePurgeTerminalEvidence(ctx context.Context, tenantID, jobID string) ([]ModulePurgeTerminalEvidence, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module purge repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	jobID = strings.TrimSpace(jobID)
	rows, err := r.pool.Query(ctx, modulePurgeEvidenceSelect+`
		WHERE tenant_id::text = $1 AND ($2 = '' OR job_id::text = $2)
		ORDER BY received_at DESC`, tenantID, jobID)
	if err != nil {
		return nil, fmt.Errorf("list module purge terminal evidence: %w", err)
	}
	defer rows.Close()
	out := make([]ModulePurgeTerminalEvidence, 0)
	for rows.Next() {
		evidence, err := scanModulePurgeTerminalEvidence(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, evidence)
	}
	return out, rows.Err()
}

// ListModulePurgeInboxEventsForJob lists inbox event records for a job.
func (r *ModulePurgeRepo) ListModulePurgeInboxEventsForJob(ctx context.Context, jobID string) ([]ModulePurgeEventInbox, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module purge repository is not configured")
	}
	rows, err := r.pool.Query(ctx, `SELECT id::text, event_id, job_id::text, event_type, received_at
		FROM auth.module_purge_event_inbox WHERE job_id::text = $1 ORDER BY received_at DESC`, strings.TrimSpace(jobID))
	if err != nil {
		return nil, fmt.Errorf("list module purge inbox events: %w", err)
	}
	defer rows.Close()
	out := make([]ModulePurgeEventInbox, 0)
	for rows.Next() {
		var item ModulePurgeEventInbox
		if err := rows.Scan(&item.ID, &item.EventID, &item.JobID, &item.EventType, &item.ReceivedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// GetModulePurgeJobByID reads a job by id without tenant scoping (internal
// worker use only; HTTP callers always use GetModulePurgeJob with token
// tenant context).
func (r *ModulePurgeRepo) GetModulePurgeJobByID(ctx context.Context, jobID string) (ModulePurgeJob, error) {
	if r == nil || r.pool == nil {
		return ModulePurgeJob{}, errors.New("store: module purge repository is not configured")
	}
	job, err := scanModulePurgeJob(r.pool.QueryRow(ctx, modulePurgeJobSelect+` WHERE j.id::text = $1`, strings.TrimSpace(jobID)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModulePurgeJob{}, ErrModulePurgeJobNotFound
		}
		return ModulePurgeJob{}, fmt.Errorf("load module purge job: %w", err)
	}
	return job, nil
}
