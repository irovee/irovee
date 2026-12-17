package store

// Hand-written tenant deletion state-machine repository for the pilot auth
// module: request (with exact name confirmation), cancel/restore, retry, and
// execute/completion. Request and retry only mutate Auth-owned state and
// schedule module purge jobs; execution is driven by the ceremony service
// through a port so cross-schema destructive actions stay outside the
// repository. Auth-owned data purge runs only at completion.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrTenantDeletionTenantNotFound  = errors.New("store: tenant not found")
	ErrTenantDeletionConfirmMismatch = errors.New("store: confirm_name must exactly match the tenant name")
	ErrTenantDeletionConflict        = errors.New("store: tenant already has an active deletion request or is inactive")
	ErrTenantDeletionRestoreConflict = errors.New("store: tenant deletion can no longer be restored")
	ErrTenantDeletionRetryConflict   = errors.New("store: tenant deletion has no failed purge to retry")
	ErrTenantDeletionNotReady        = errors.New("store: tenant deletion is not ready to execute")
	ErrTenantDeletionValidation      = errors.New("store: tenant deletion request is invalid")
)

type TenantDeletionRequest struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id,omitempty"`
	AppID          string     `json:"app_id,omitempty"`
	TargetKind     string     `json:"target_kind"`
	TenantName     string     `json:"tenant_name"`
	TenantSlug     string     `json:"tenant_slug"`
	Status         string     `json:"status"`
	RetentionDays  int        `json:"retention_days"`
	RequestedAt    time.Time  `json:"requested_at"`
	PurgeAfter     time.Time  `json:"purge_after"`
	PurgeStartedAt *time.Time `json:"purge_started_at,omitempty"`
	CompletedAt    *time.Time `json:"completed_at,omitempty"`
	RestoredAt     *time.Time `json:"restored_at,omitempty"`
	RequestedBy    string     `json:"requested_by"`
	Reason         string     `json:"reason"`
	LastError      string     `json:"last_error,omitempty"`
}

// TenantDeletionRepo owns tenant deletion persistence.
type TenantDeletionRepo struct {
	pool *pgxpool.Pool
}

func NewTenantDeletionRepo(st *Store) *TenantDeletionRepo {
	if st == nil {
		return nil
	}
	return &TenantDeletionRepo{pool: st.Pool()}
}

func tenantDeletionIsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

const tenantDeletionSelect = `SELECT id::text, tenant_id::text, app_id::text, target_kind,
	tenant_name, tenant_slug, status, retention_days, requested_at, purge_after,
	purge_started_at, completed_at, restored_at, requested_by, reason, last_error
	FROM auth.tenant_deletion_requests`

func scanTenantDeletionRequest(row pgx.Row) (TenantDeletionRequest, error) {
	var req TenantDeletionRequest
	if err := row.Scan(&req.ID, &req.TenantID, &req.AppID, &req.TargetKind,
		&req.TenantName, &req.TenantSlug, &req.Status, &req.RetentionDays,
		&req.RequestedAt, &req.PurgeAfter, &req.PurgeStartedAt, &req.CompletedAt,
		&req.RestoredAt, &req.RequestedBy, &req.Reason, &req.LastError); err != nil {
		return TenantDeletionRequest{}, err
	}
	return req, nil
}

// RequestTenantDeletion creates a pending deletion request, revokes Auth
// credentials for the tenant, and schedules module purge jobs for enabled
// tenant module entitlements. ConfirmName must exactly match the tenant name.
func (r *TenantDeletionRepo) RequestTenantDeletion(ctx context.Context, tenantID, actorID, reason, confirmName string, now time.Time) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	reason = strings.TrimSpace(reason)
	confirmName = strings.TrimSpace(confirmName)
	if tenantID == "" || confirmName == "" {
		return TenantDeletionRequest{}, ErrTenantDeletionValidation
	}
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var targetID, appID, name, slug string
	var active bool
	var deletedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT id::text, app_id::text, name, slug, active, deleted_at
		FROM auth.tenants WHERE id::text = $1 FOR UPDATE`, tenantID).Scan(
		&targetID, &appID, &name, &slug, &active, &deletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, ErrTenantDeletionTenantNotFound
		}
		return TenantDeletionRequest{}, fmt.Errorf("lock tenant for deletion: %w", err)
	}
	if !active || deletedAt != nil {
		return TenantDeletionRequest{}, ErrTenantDeletionConflict
	}
	if confirmName != name {
		return TenantDeletionRequest{}, ErrTenantDeletionConfirmMismatch
	}
	retentionDays, err := loadDeletionRetentionDays(ctx, tx, appID)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	requestID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	actor := actorOrSystemModule(actorID)
	purgeAfter := now.Add(time.Duration(retentionDays) * 24 * time.Hour)
	request := TenantDeletionRequest{
		ID: requestID, TenantID: targetID, AppID: appID, TargetKind: "tenant",
		TenantName: name, TenantSlug: slug, Status: "pending", RetentionDays: retentionDays,
		RequestedAt: now, PurgeAfter: purgeAfter, RequestedBy: actor, Reason: reason,
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth.tenant_deletion_requests
		(id, tenant_id, app_id, target_kind, tenant_name, tenant_slug, status,
		 retention_days, requested_at, purge_after, requested_by, reason, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'tenant', $4, $5, 'pending',
		 $6, $7, $8, $9, $10, $7, $7)`,
		request.ID, request.TenantID, request.AppID, request.TenantName, request.TenantSlug,
		request.RetentionDays, now, purgeAfter, actor, reason)
	if err != nil {
		if tenantDeletionIsUniqueViolation(err) {
			return TenantDeletionRequest{}, ErrTenantDeletionConflict
		}
		return TenantDeletionRequest{}, fmt.Errorf("create tenant deletion request: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.refresh_tokens
		SET status = 'revoked', revoked_at = $2, updated_at = $2, revocation_reason = 'tenant_deletion_requested'
		WHERE tenant_id::text = $1 AND status = 'active' AND revoked_at IS NULL`, tenantID, now); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("revoke tenant refresh tokens: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.sessions
		SET status = 'revoked', revoked_at = $2, revoked_reason = 'tenant_deletion_requested', updated_at = $2
		WHERE tenant_id::text = $1 AND status = 'active' AND revoked_at IS NULL`, tenantID, now); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("revoke tenant sessions: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.api_keys
		SET status = 'revoked', revoked_at = $2, revoked_by = $3, revoked_reason = 'tenant_deletion_requested', updated_at = $2
		WHERE tenant_id::text = $1 AND status = 'active'`, tenantID, now, actor); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("revoke tenant api keys: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT app_id::text, module_key FROM auth.tenant_module_entitlements
		WHERE tenant_id::text = $1 AND status = 'enabled' ORDER BY module_key`, tenantID)
	if err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("list enabled tenant modules for deletion: %w", err)
	}
	type moduleRef struct{ appID, moduleKey string }
	refs := make([]moduleRef, 0)
	for rows.Next() {
		var ref moduleRef
		if err := rows.Scan(&ref.appID, &ref.moduleKey); err != nil {
			rows.Close()
			return TenantDeletionRequest{}, err
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return TenantDeletionRequest{}, err
	}
	rows.Close()
	for _, ref := range refs {
		if ref.appID == "" {
			ref.appID = appID
		}
		jobID, err := newSupportDelegationUUIDv7(now)
		if err != nil {
			return TenantDeletionRequest{}, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth.module_purge_jobs
			(id, tenant_id, app_id, module_key, status, due_at, deletion_request_id, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'pending', $5, $6::uuid, $7, $7)
			ON CONFLICT (tenant_id, module_key, due_at) DO UPDATE SET
				app_id = EXCLUDED.app_id,
				status = 'pending',
				attempts = 0,
				generation = auth.module_purge_jobs.generation + 1,
				current_attempt_id = NULL,
				last_error = '',
				completed_at = NULL,
				deletion_request_id = EXCLUDED.deletion_request_id,
				updated_at = EXCLUDED.updated_at
			WHERE auth.module_purge_jobs.status <> 'pending'`,
			jobID, tenantID, ref.appID, ref.moduleKey, purgeAfter, request.ID, now); err != nil {
			return TenantDeletionRequest{}, fmt.Errorf("schedule tenant module purge jobs: %w", err)
		}
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.tenant.deletion_requested", map[string]any{
		"deletion_request_id": request.ID, "retention_days": retentionDays,
		"purge_after": purgeAfter.Format(time.RFC3339Nano), "reason": reason,
		"requested_by": actor,
	}, now); err != nil {
		return TenantDeletionRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantDeletionRequest{}, err
	}
	committed = true
	return request, nil
}

// GetTenantDeletion returns the latest deletion request for the tenant or a
// zero request when none exists (legacy behavior).
func (r *TenantDeletionRepo) GetTenantDeletion(ctx context.Context, tenantID string) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	req, err := scanTenantDeletionRequest(r.pool.QueryRow(ctx, tenantDeletionSelect+`
		WHERE tenant_id::text = $1 ORDER BY requested_at DESC LIMIT 1`, strings.TrimSpace(tenantID)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, nil
		}
		return TenantDeletionRequest{}, fmt.Errorf("load tenant deletion request: %w", err)
	}
	return req, nil
}

// RestoreTenantDeletion cancels a pending request before purge_after and
// cancels its pending module purge jobs.
func (r *TenantDeletionRepo) RestoreTenantDeletion(ctx context.Context, tenantID, actorID, reason string, now time.Time) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	req, err := scanTenantDeletionRequest(tx.QueryRow(ctx, tenantDeletionSelect+`
		WHERE tenant_id::text = $1 AND status = 'pending'
		ORDER BY requested_at DESC LIMIT 1 FOR UPDATE`, tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, ErrTenantDeletionRestoreConflict
		}
		return TenantDeletionRequest{}, fmt.Errorf("lock pending tenant deletion request: %w", err)
	}
	if !now.Before(req.PurgeAfter) {
		return TenantDeletionRequest{}, ErrTenantDeletionRestoreConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'cancelled', updated_at = $2
		WHERE deletion_request_id::text = $1 AND status = 'pending'`, req.ID, now); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("cancel tenant purge jobs: %w", err)
	}
	reason = strings.TrimSpace(reason)
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests
		SET status = 'restored', restored_at = $2, updated_at = $2, last_error = $3
		WHERE id::text = $1 AND status = 'pending'`, req.ID, now, reason); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("restore tenant deletion request: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.tenant.deletion_restored", map[string]any{
		"deletion_request_id": req.ID, "actor_id": actorOrSystemModule(actorID), "reason": reason,
	}, now); err != nil {
		return TenantDeletionRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantDeletionRequest{}, err
	}
	committed = true
	req.Status = "restored"
	req.RestoredAt = &now
	req.LastError = reason
	return req, nil
}

// RetryTenantDeletion resets a failed deletion request and its failed
// module purge jobs to pending with new generations and attempt ids.
func (r *TenantDeletionRepo) RetryTenantDeletion(ctx context.Context, tenantID, actorID, reason string, now time.Time) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	req, err := scanTenantDeletionRequest(tx.QueryRow(ctx, tenantDeletionSelect+`
		WHERE tenant_id::text = $1 AND status = 'failed'
		ORDER BY requested_at DESC LIMIT 1 FOR UPDATE`, tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, ErrTenantDeletionRetryConflict
		}
		return TenantDeletionRequest{}, fmt.Errorf("lock failed tenant deletion request: %w", err)
	}
	rows, err := tx.Query(ctx, `SELECT id::text FROM auth.module_purge_jobs
		WHERE deletion_request_id::text = $1 AND status = 'failed'
		ORDER BY created_at FOR UPDATE`, req.ID)
	if err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("list failed tenant purge jobs: %w", err)
	}
	jobIDs := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return TenantDeletionRequest{}, err
		}
		jobIDs = append(jobIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return TenantDeletionRequest{}, err
	}
	rows.Close()
	if len(jobIDs) == 0 {
		return TenantDeletionRequest{}, ErrTenantDeletionRetryConflict
	}
	for _, jobID := range jobIDs {
		attemptID, err := newSupportDelegationUUIDv7(now)
		if err != nil {
			return TenantDeletionRequest{}, err
		}
		if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
			SET status = 'pending', attempts = 0, generation = generation + 1,
			    current_attempt_id = $2::uuid, due_at = $3, last_error = '', updated_at = $3
			WHERE id::text = $1 AND status = 'failed'`, jobID, attemptID, now); err != nil {
			return TenantDeletionRequest{}, fmt.Errorf("retry tenant purge job: %w", err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests
		SET status = 'pending', last_error = '', updated_at = $2
		WHERE id::text = $1 AND status = 'failed'`, req.ID, now); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("retry tenant deletion request: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.tenant.deletion_retried", map[string]any{
		"deletion_request_id": req.ID, "failed_jobs": len(jobIDs),
		"actor_id": actorOrSystemModule(actorID), "reason": strings.TrimSpace(reason),
	}, now); err != nil {
		return TenantDeletionRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantDeletionRequest{}, err
	}
	committed = true
	req.Status = "pending"
	req.LastError = ""
	return req, nil
}

// ListReadyTenantDeletions lists due requests whose module purge jobs are all
// completed.
func (r *TenantDeletionRepo) ListReadyTenantDeletions(ctx context.Context, now time.Time) ([]TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: tenant deletion repository is not configured")
	}
	now = now.UTC()
	rows, err := r.pool.Query(ctx, tenantDeletionSelect+`
		WHERE status IN ('pending', 'purging') AND purge_after <= $1
		  AND NOT EXISTS (
			SELECT 1 FROM auth.module_purge_jobs j
			WHERE j.deletion_request_id = auth.tenant_deletion_requests.id AND j.status <> 'completed')
		ORDER BY purge_after LIMIT 20`, now)
	if err != nil {
		return nil, fmt.Errorf("list ready tenant deletions: %w", err)
	}
	defer rows.Close()
	out := make([]TenantDeletionRequest, 0)
	for rows.Next() {
		req, err := scanTenantDeletionRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, req)
	}
	return out, rows.Err()
}

// GetReadyTenantDeletion returns the latest due, fully acknowledged request
// for one tenant.
func (r *TenantDeletionRepo) GetReadyTenantDeletion(ctx context.Context, tenantID string, now time.Time) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	now = now.UTC()
	req, err := scanTenantDeletionRequest(r.pool.QueryRow(ctx, tenantDeletionSelect+`
		WHERE tenant_id::text = $1 AND status IN ('pending', 'purging') AND purge_after <= $2
		  AND NOT EXISTS (
			SELECT 1 FROM auth.module_purge_jobs j
			WHERE j.deletion_request_id = auth.tenant_deletion_requests.id AND j.status <> 'completed')
		ORDER BY requested_at DESC LIMIT 1`, strings.TrimSpace(tenantID), now))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, ErrTenantDeletionNotReady
		}
		return TenantDeletionRequest{}, fmt.Errorf("load ready tenant deletion: %w", err)
	}
	return req, nil
}

// MarkTenantDeletionFailed records a failed execution attempt.
func (r *TenantDeletionRepo) MarkTenantDeletionFailed(ctx context.Context, requestID string, cause error, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: tenant deletion repository is not configured")
	}
	message := "tenant deletion execution failed"
	if cause != nil {
		message = cause.Error()
	}
	message = truncateModulePurgeMessage(message, 1000)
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
	var tenantID string
	err = tx.QueryRow(ctx, `UPDATE auth.tenant_deletion_requests
		SET status = 'failed', last_error = $2, updated_at = $3
		WHERE id::text = $1 AND status IN ('pending', 'purging')
		RETURNING tenant_id::text`, strings.TrimSpace(requestID), message, now).Scan(&tenantID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrTenantDeletionNotReady
		}
		return fmt.Errorf("mark tenant deletion failed: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.tenant.deletion_failed", map[string]any{
		"deletion_request_id": requestID, "error": message,
	}, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// CompleteTenantDeletion marks a due, fully acknowledged request completed
// and purges Auth-owned tenant rows while retaining the governed deletion
// proof tables and an anonymized tenant tombstone.
func (r *TenantDeletionRepo) CompleteTenantDeletion(ctx context.Context, requestID string, now time.Time) (TenantDeletionRequest, error) {
	if r == nil || r.pool == nil {
		return TenantDeletionRequest{}, errors.New("store: tenant deletion repository is not configured")
	}
	now = now.UTC()
	requestID = strings.TrimSpace(requestID)
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return TenantDeletionRequest{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	req, err := scanTenantDeletionRequest(tx.QueryRow(ctx, tenantDeletionSelect+`
		WHERE id::text = $1 AND status IN ('pending', 'purging') FOR UPDATE`, requestID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantDeletionRequest{}, ErrTenantDeletionNotReady
		}
		return TenantDeletionRequest{}, fmt.Errorf("lock ready tenant deletion request: %w", err)
	}
	if now.Before(req.PurgeAfter) {
		return TenantDeletionRequest{}, ErrTenantDeletionNotReady
	}
	var outstanding int64
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.module_purge_jobs
		WHERE deletion_request_id::text = $1 AND status <> 'completed'`, req.ID).Scan(&outstanding); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("check tenant deletion purge completion: %w", err)
	}
	if outstanding > 0 {
		return TenantDeletionRequest{}, ErrTenantDeletionNotReady
	}
	if err := purgeAuthTenantOwnedRows(ctx, tx, req.TenantID, now); err != nil {
		return TenantDeletionRequest{}, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_deletion_requests
		SET status = 'completed', completed_at = $2, updated_at = $2, last_error = ''
		WHERE id::text = $1`, req.ID, now); err != nil {
		return TenantDeletionRequest{}, fmt.Errorf("complete tenant deletion request: %w", err)
	}
	if err := moduleAudit(ctx, tx, req.TenantID, "auth.tenant.deletion_completed", map[string]any{
		"deletion_request_id": req.ID, "completed_at": now.Format(time.RFC3339Nano),
	}, now); err != nil {
		return TenantDeletionRequest{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantDeletionRequest{}, err
	}
	committed = true
	req.Status = "completed"
	req.CompletedAt = &now
	req.LastError = ""
	return req, nil
}

// authTenantPurgeTables is the Auth-owned deletion manifest. Proof tables
// (tenant_deletion_requests, module_purge_jobs, module_purge_terminal_evidence,
// module_purge_event_inbox) are deliberately absent and survive as governed
// deletion evidence.
var authTenantPurgeTables = []string{
	"access_tokens",
	"api_keys",
	"data_sharing_policy_definitions",
	"legal_entities",
	"organization_unit_relationships",
	"organizational_units",
	"organizations",
	"scope_hierarchy_closure",
	"scope_nodes",
	"tenant_regional_settings",
	"authorization_codes",
	"authorization_scope_versions",
	"blocked_identifiers",
	"breached_credential_events",
	"client_tenant_bindings",
	"connection_clients",
	"connection_domains",
	"connections",
	"consent_grants",
	"csrf_tokens",
	"custom_field_registry_definitions",
	"custom_field_registry_versions",
	"custom_lookup_option_registry",
	"device_codes",
	"ip_risk_states",
	"login_attempts",
	"mfa_policies",
	"mobile_codes",
	"module_entitlement_history",
	"organization_connections",
	"organization_invitations",
	"organization_member_roles",
	"organization_members",
	"password_history",
	"password_policies",
	"principal_role_scope_assignments",
	"provisioning_runs",
	"refresh_families",
	"refresh_tokens",
	"role_permission_grants",
	"security_events",
	"session_clients",
	"sessions",
	"support_delegated_sessions",
	"support_delegation_grants",
	"tenant_domains",
	"tenant_memberships",
	"tenant_module_entitlements",
	"tenant_user_invites",
	"authorization_transactions",
	"group_memberships",
	"groups",
	"membership_invitations",
	"roles",
	"partner_customer_continuity_operations",
	"provisioning_step_receipts",
	"data_sharing_policy_definitions",
}

func purgeAuthTenantOwnedRows(ctx context.Context, tx pgx.Tx, tenantID string, now time.Time) error {
	seen := map[string]struct{}{}
	for _, table := range authTenantPurgeTables {
		if table == "" || strings.ContainsAny(table, "\x00\"") {
			return fmt.Errorf("unsafe tenant-owned relation name %q", table)
		}
		if _, duplicate := seen[table]; duplicate {
			continue
		}
		seen[table] = struct{}{}
		if _, err := tx.Exec(ctx, `DELETE FROM auth."`+table+`" WHERE tenant_id = $1::uuid`, tenantID); err != nil {
			return fmt.Errorf("delete tenant-owned rows from %s: %w", table, err)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenants SET
		name = 'Deleted tenant', slug = 'deleted-' || id, description = NULL,
		active = false, access_state = 'retired', sales_blocked = true,
		updated_by = NULL, updated_at = $2
		WHERE id::text = $1`, tenantID, now); err != nil {
		return fmt.Errorf("anonymize retained tenant tombstone: %w", err)
	}
	return nil
}
