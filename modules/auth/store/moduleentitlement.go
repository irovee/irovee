package store

// Hand-written module entitlement repository for the pilot auth module:
// App module ceilings, tenant module entitlements, dependency checks,
// append-only entitlement history, purge job scheduling, and effective
// entitlement/permission computation. All tenant authority is supplied by
// callers from token context; request payloads never select a tenant.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	ModuleDefaultRetentionDays = 15
	ModuleMinimumRetentionDays = 7
	ModuleMaximumRetentionDays = 90
)

var (
	ErrModuleNotFound            = errors.New("store: module not found")
	ErrModuleTenantNotFound      = errors.New("store: tenant context not found")
	ErrModuleAppNotFound         = errors.New("store: application not found")
	ErrModuleTenantAppMismatch   = errors.New("store: tenant does not belong to application")
	ErrModulePurgeNotVerified    = errors.New("store: module purge integration must be verified before enablement")
	ErrModuleFoundational        = errors.New("store: foundational module cannot be disabled or removed")
	ErrModuleDependencyConflict  = errors.New("store: module dependency prevents this change")
	ErrModuleInstalledConflict   = errors.New("store: module is installed for one or more tenants")
	ErrModuleNotEnabledForApp    = errors.New("store: module is not enabled for this app")
	ErrModuleNotEnabled          = errors.New("store: only an enabled module can be removed")
	ErrModuleEntitlementNotFound = errors.New("store: module entitlement not found")
	ErrModuleRestoreConflict     = errors.New("store: module can no longer be restored")
	ErrModulePurgeRetryConflict  = errors.New("store: module has no failed standalone purge job")
	ErrModuleRetentionBounds     = errors.New("store: deletion retention is outside supported bounds")
	ErrModuleValidation          = errors.New("store: module entitlement request is invalid")
)

type ModuleDependency struct {
	ModuleKey string `json:"module_key"`
	Required  bool   `json:"required"`
}

type ModuleDefinition struct {
	Key                   string             `json:"key"`
	DisplayName           string             `json:"display_name"`
	Description           string             `json:"description"`
	ManifestVersion       string             `json:"manifest_version"`
	Status                string             `json:"status"`
	Origin                string             `json:"origin"`
	OwnerAppID            string             `json:"owner_app_id,omitempty"`
	PurgeMode             string             `json:"purge_mode"`
	PurgeReadiness        string             `json:"purge_readiness"`
	Removable             bool               `json:"removable"`
	Permissions           []string           `json:"permissions"`
	DeprecatedPermissions []string           `json:"deprecated_permissions"`
	Dependencies          []ModuleDependency `json:"dependencies"`
}

type ModuleEntitlement struct {
	ModuleKey          string     `json:"module_key"`
	DisplayName        string     `json:"display_name"`
	Description        string     `json:"description"`
	ManifestVersion    string     `json:"manifest_version"`
	Status             string     `json:"status"`
	Origin             string     `json:"origin"`
	PurgeMode          string     `json:"purge_mode"`
	PurgeReadiness     string     `json:"purge_readiness"`
	Removable          bool       `json:"removable"`
	AppEnabled         bool       `json:"app_enabled"`
	Effective          bool       `json:"effective"`
	Permissions        []string   `json:"permissions,omitempty"`
	EnabledAt          *time.Time `json:"enabled_at,omitempty"`
	RemovalRequestedAt *time.Time `json:"removal_requested_at,omitempty"`
	PurgeAfter         *time.Time `json:"purge_after,omitempty"`
	PurgedAt           *time.Time `json:"purged_at,omitempty"`
	PurgeJobStatus     string     `json:"purge_job_status,omitempty"`
	PurgeLastError     string     `json:"purge_last_error,omitempty"`
}

type ModuleEntitlementEffective struct {
	TenantID     string              `json:"tenant_id,omitempty"`
	AppID        string              `json:"app_id,omitempty"`
	Entitlements []ModuleEntitlement `json:"entitlements"`
	Permissions  []string            `json:"permissions"`
}

// ModuleEntitlementRepo owns module entitlement persistence.
type ModuleEntitlementRepo struct {
	pool *pgxpool.Pool
}

func NewModuleEntitlementRepo(st *Store) *ModuleEntitlementRepo {
	if st == nil {
		return nil
	}
	return &ModuleEntitlementRepo{pool: st.Pool()}
}

type moduleQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func moduleAudit(ctx context.Context, tx pgx.Tx, tenantID, eventType string, metadata map[string]any, now time.Time) error {
	id, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth.security_events
		(id, tenant_id, event_type, decision, occurred_at, metadata)
		VALUES ($1::uuid, $2::uuid, $3, 'allow', $4, $5::jsonb)`,
		id, tenantID, eventType, now, string(payload))
	if err != nil {
		return fmt.Errorf("record %s audit: %w", eventType, err)
	}
	return nil
}

func actorOrSystemModule(actorID string) string {
	if trimmed := strings.TrimSpace(actorID); trimmed != "" {
		return trimmed
	}
	return "system"
}

// ResolveTenantAppID resolves the active tenant row to its owning App.
func (r *ModuleEntitlementRepo) ResolveTenantAppID(ctx context.Context, tenantID string) (string, error) {
	if r == nil || r.pool == nil {
		return "", errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return "", ErrModuleTenantNotFound
	}
	var appID string
	err := r.pool.QueryRow(ctx, `SELECT app_id::text FROM auth.tenants
		WHERE id::text = $1 AND active = true AND deleted_at IS NULL`, tenantID).Scan(&appID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrModuleTenantNotFound
		}
		return "", fmt.Errorf("resolve tenant app: %w", err)
	}
	return appID, nil
}

// ListModuleCatalog lists active, non-archived modules visible to an App.
func (r *ModuleEntitlementRepo) ListModuleCatalog(ctx context.Context, appID string) ([]ModuleDefinition, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module entitlement repository is not configured")
	}
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return []ModuleDefinition{}, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT m.module_key, m.display_name, m.description, m.manifest_version,
		m.status, m.origin, COALESCE(m.owner_app_id::text, ''), m.purge_mode, m.purge_readiness, m.removable,
		COALESCE(jsonb_agg(DISTINCT mp.permission) FILTER (WHERE mp.permission IS NOT NULL), '[]'::jsonb),
		COALESCE(jsonb_agg(DISTINCT mp.permission) FILTER (WHERE mp.status = 'deprecated'), '[]'::jsonb),
		COALESCE(jsonb_agg(DISTINCT jsonb_build_object('module_key', md.depends_on_module_key, 'required', true))
			FILTER (WHERE md.depends_on_module_key IS NOT NULL), '[]'::jsonb)
		FROM auth.platform_modules m
		LEFT JOIN auth.module_permission_definitions mp ON mp.module_key = m.module_key
		LEFT JOIN auth.module_dependencies md ON md.module_key = m.module_key
		WHERE m.module_key <> 'auth' AND m.status = 'active' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id::text = $1)
		GROUP BY m.module_key, m.display_name, m.description, m.manifest_version, m.status,
			m.origin, m.owner_app_id, m.purge_mode, m.purge_readiness, m.removable
		ORDER BY m.display_name, m.module_key`, appID)
	if err != nil {
		return nil, fmt.Errorf("list module catalog: %w", err)
	}
	defer rows.Close()
	out := make([]ModuleDefinition, 0)
	for rows.Next() {
		var item ModuleDefinition
		var permsRaw, deprecatedRaw, depsRaw []byte
		if err := rows.Scan(&item.Key, &item.DisplayName, &item.Description, &item.ManifestVersion,
			&item.Status, &item.Origin, &item.OwnerAppID, &item.PurgeMode, &item.PurgeReadiness,
			&item.Removable, &permsRaw, &deprecatedRaw, &depsRaw); err != nil {
			return nil, fmt.Errorf("scan module catalog: %w", err)
		}
		if err := json.Unmarshal(permsRaw, &item.Permissions); err != nil {
			return nil, fmt.Errorf("decode module permissions: %w", err)
		}
		if err := json.Unmarshal(deprecatedRaw, &item.DeprecatedPermissions); err != nil {
			return nil, fmt.Errorf("decode module deprecated permissions: %w", err)
		}
		if err := json.Unmarshal(depsRaw, &item.Dependencies); err != nil {
			return nil, fmt.Errorf("decode module dependencies: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// GetModuleDefinition reads one module definition visible to the App.
func (r *ModuleEntitlementRepo) GetModuleDefinition(ctx context.Context, moduleKey, appID string) (ModuleDefinition, error) {
	if r == nil || r.pool == nil {
		return ModuleDefinition{}, errors.New("store: module entitlement repository is not configured")
	}
	moduleKey = strings.TrimSpace(moduleKey)
	appID = strings.TrimSpace(appID)
	if moduleKey == "" {
		return ModuleDefinition{}, ErrModuleValidation
	}
	var item ModuleDefinition
	var permsRaw, deprecatedRaw, depsRaw []byte
	err := r.pool.QueryRow(ctx, `SELECT m.module_key, m.display_name, m.description, m.manifest_version,
		m.status, m.origin, COALESCE(m.owner_app_id::text, ''), m.purge_mode, m.purge_readiness, m.removable,
		COALESCE(jsonb_agg(DISTINCT mp.permission) FILTER (WHERE mp.permission IS NOT NULL), '[]'::jsonb),
		COALESCE(jsonb_agg(DISTINCT mp.permission) FILTER (WHERE mp.status = 'deprecated'), '[]'::jsonb),
		COALESCE(jsonb_agg(DISTINCT jsonb_build_object('module_key', md.depends_on_module_key, 'required', true))
			FILTER (WHERE md.depends_on_module_key IS NOT NULL), '[]'::jsonb)
		FROM auth.platform_modules m
		LEFT JOIN auth.module_permission_definitions mp ON mp.module_key = m.module_key
		LEFT JOIN auth.module_dependencies md ON md.module_key = m.module_key
		WHERE m.module_key = $1 AND m.module_key <> 'auth' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id::text = $2)
		GROUP BY m.module_key, m.display_name, m.description, m.manifest_version, m.status,
			m.origin, m.owner_app_id, m.purge_mode, m.purge_readiness, m.removable`, moduleKey, appID).Scan(
		&item.Key, &item.DisplayName, &item.Description, &item.ManifestVersion,
		&item.Status, &item.Origin, &item.OwnerAppID, &item.PurgeMode, &item.PurgeReadiness,
		&item.Removable, &permsRaw, &deprecatedRaw, &depsRaw)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ModuleDefinition{}, ErrModuleNotFound
		}
		return ModuleDefinition{}, fmt.Errorf("load module definition: %w", err)
	}
	if err := json.Unmarshal(permsRaw, &item.Permissions); err != nil {
		return ModuleDefinition{}, err
	}
	if err := json.Unmarshal(deprecatedRaw, &item.DeprecatedPermissions); err != nil {
		return ModuleDefinition{}, err
	}
	if err := json.Unmarshal(depsRaw, &item.Dependencies); err != nil {
		return ModuleDefinition{}, err
	}
	return item, nil
}

func loadModulePermissions(ctx context.Context, q moduleQueryer, moduleKey string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT permission FROM auth.module_permission_definitions
		WHERE module_key = $1 AND status IN ('active', 'deprecated') ORDER BY permission`, moduleKey)
	if err != nil {
		return nil, fmt.Errorf("load module permissions: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var permission string
		if err := rows.Scan(&permission); err != nil {
			return nil, err
		}
		out = append(out, permission)
	}
	return out, rows.Err()
}

func loadModuleDependencyKeys(ctx context.Context, q moduleQueryer, moduleKey string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT depends_on_module_key FROM auth.module_dependencies
		WHERE module_key = $1 ORDER BY depends_on_module_key`, moduleKey)
	if err != nil {
		return nil, fmt.Errorf("load module dependencies: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var dependency string
		if err := rows.Scan(&dependency); err != nil {
			return nil, err
		}
		out = append(out, dependency)
	}
	return out, rows.Err()
}

// ListTenantModuleEntitlements lists the tenant's module entitlement state
// (App ceiling + tenant enabling + latest purge job) with effective state
// computed from the tenant row's owning App.
func (r *ModuleEntitlementRepo) ListTenantModuleEntitlements(ctx context.Context, tenantID string) ([]ModuleEntitlement, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModuleTenantNotFound
	}
	rows, err := r.pool.Query(ctx, `SELECT m.module_key, m.display_name, m.description, m.manifest_version,
		COALESCE(tme.status, 'disabled') AS status, m.origin, m.purge_mode, m.purge_readiness, m.removable,
		(COALESCE(ame.status, '') = 'enabled') AS app_enabled,
		tme.enabled_at, tme.removal_requested_at, tme.purge_after, tme.purged_at,
		COALESCE(pj.status, ''), COALESCE(pj.last_error, '')
		FROM auth.platform_modules m
		JOIN auth.tenants t ON t.id::text = $1 AND t.active = true AND t.deleted_at IS NULL
		LEFT JOIN auth.app_module_entitlements ame
		  ON ame.app_id = t.app_id AND ame.module_key = m.module_key
		LEFT JOIN auth.tenant_module_entitlements tme
		  ON tme.tenant_id = t.id AND tme.module_key = m.module_key
		LEFT JOIN LATERAL (
			SELECT status, last_error FROM auth.module_purge_jobs
			WHERE tenant_id = t.id AND module_key = m.module_key
			ORDER BY created_at DESC LIMIT 1
		) pj ON true
		WHERE m.module_key <> 'auth' AND m.status = 'active' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id = t.app_id)
		ORDER BY m.display_name, m.module_key`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list tenant module entitlements: %w", err)
	}
	defer rows.Close()
	out := make([]ModuleEntitlement, 0)
	for rows.Next() {
		var item ModuleEntitlement
		if err := rows.Scan(&item.ModuleKey, &item.DisplayName, &item.Description, &item.ManifestVersion,
			&item.Status, &item.Origin, &item.PurgeMode, &item.PurgeReadiness, &item.Removable,
			&item.AppEnabled, &item.EnabledAt, &item.RemovalRequestedAt, &item.PurgeAfter, &item.PurgedAt,
			&item.PurgeJobStatus, &item.PurgeLastError); err != nil {
			return nil, fmt.Errorf("scan tenant module entitlement: %w", err)
		}
		item.Effective = item.AppEnabled && item.Status == "enabled"
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ListAppModuleEntitlements lists the App module ceiling state.
func (r *ModuleEntitlementRepo) ListAppModuleEntitlements(ctx context.Context, appID string) ([]ModuleEntitlement, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: module entitlement repository is not configured")
	}
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, ErrModuleAppNotFound
	}
	rows, err := r.pool.Query(ctx, `SELECT m.module_key, m.display_name, m.description, m.manifest_version,
		COALESCE(ame.status, 'disabled'), m.origin, m.purge_mode, m.purge_readiness, m.removable,
		(COALESCE(ame.status, '') = 'enabled'), ame.enabled_at
		FROM auth.platform_modules m
		LEFT JOIN auth.app_module_entitlements ame
		  ON ame.app_id::text = $1 AND ame.module_key = m.module_key
		WHERE m.module_key <> 'auth' AND m.status = 'active' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id::text = $1)
		ORDER BY m.display_name, m.module_key`, appID)
	if err != nil {
		return nil, fmt.Errorf("list app module entitlements: %w", err)
	}
	defer rows.Close()
	out := make([]ModuleEntitlement, 0)
	for rows.Next() {
		var item ModuleEntitlement
		if err := rows.Scan(&item.ModuleKey, &item.DisplayName, &item.Description, &item.ManifestVersion,
			&item.Status, &item.Origin, &item.PurgeMode, &item.PurgeReadiness, &item.Removable,
			&item.AppEnabled, &item.EnabledAt); err != nil {
			return nil, fmt.Errorf("scan app module entitlement: %w", err)
		}
		item.Effective = item.AppEnabled
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SetAppModuleEnabled updates the App module ceiling.
func (r *ModuleEntitlementRepo) SetAppModuleEnabled(ctx context.Context, appID, moduleKey, actorID, reason string, enabled bool, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if appID == "" || moduleKey == "" {
		return ErrModuleValidation
	}
	now = now.UTC()
	status := "disabled"
	if enabled {
		status = "enabled"
	}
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
	var purgeMode, purgeReadiness string
	var removable bool
	err = tx.QueryRow(ctx, `SELECT purge_mode, purge_readiness, removable
		FROM auth.platform_modules
		WHERE module_key = $1 AND status = 'active' AND archived_at IS NULL
		  AND (origin = 'platform' OR owner_app_id::text = $2)
		FOR UPDATE`, moduleKey, appID).Scan(&purgeMode, &purgeReadiness, &removable)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleNotFound
		}
		return fmt.Errorf("lock app module definition: %w", err)
	}
	if enabled && purgeMode != "none" && purgeReadiness != "verified" {
		return ErrModulePurgeNotVerified
	}
	if !enabled && !removable {
		return ErrModuleFoundational
	}
	id, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth.app_module_entitlements
		(id, app_id, module_key, status, enabled_at, disabled_at, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4,
			CASE WHEN $4 = 'enabled' THEN $5::timestamptz ELSE NULL END,
			CASE WHEN $4 = 'disabled' THEN $5::timestamptz ELSE NULL END,
			$6, $5, $5)
		ON CONFLICT (app_id, module_key) DO UPDATE SET
			status = EXCLUDED.status,
			enabled_at = CASE WHEN EXCLUDED.status = 'enabled' THEN EXCLUDED.updated_at ELSE auth.app_module_entitlements.enabled_at END,
			disabled_at = CASE WHEN EXCLUDED.status = 'disabled' THEN EXCLUDED.updated_at ELSE NULL END,
			updated_at = EXCLUDED.updated_at,
			updated_by = EXCLUDED.updated_by`,
		id, appID, moduleKey, status, now, actorOrSystemModule(actorID))
	if err != nil {
		return fmt.Errorf("update app module entitlement: %w", err)
	}
	if !enabled {
		dependants, err := enabledModuleDependants(ctx, tx, appID, "", moduleKey)
		if err != nil {
			return err
		}
		if len(dependants) > 0 {
			return fmt.Errorf("%w: disable dependent modules first: %s", ErrModuleDependencyConflict, strings.Join(dependants, ", "))
		}
		var installed int64
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.tenant_module_entitlements
			WHERE app_id::text = $1 AND module_key = $2 AND status IN ('enabled', 'pending_purge', 'purging')`,
			appID, moduleKey).Scan(&installed); err != nil {
			return fmt.Errorf("check tenant module installations: %w", err)
		}
		if installed > 0 {
			return ErrModuleInstalledConflict
		}
	}
	if err := moduleAudit(ctx, tx, appID, "auth.module.app_entitlement_updated", map[string]any{
		"app_id": appID, "module_key": moduleKey, "actor_id": actorOrSystemModule(actorID),
		"reason": strings.TrimSpace(reason), "enabled": enabled,
	}, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func enabledModuleDependants(ctx context.Context, tx pgx.Tx, appID, tenantID, moduleKey string) ([]string, error) {
	var rows pgx.Rows
	var err error
	if tenantID == "" {
		rows, err = tx.Query(ctx, `SELECT md.module_key FROM auth.module_dependencies md
			WHERE md.depends_on_module_key = $1 AND EXISTS (
				SELECT 1 FROM auth.app_module_entitlements e
				WHERE e.app_id::text = $2 AND e.module_key = md.module_key AND e.status = 'enabled')
			ORDER BY md.module_key`, moduleKey, appID)
	} else {
		rows, err = tx.Query(ctx, `SELECT md.module_key FROM auth.module_dependencies md
			WHERE md.depends_on_module_key = $1 AND EXISTS (
				SELECT 1 FROM auth.tenant_module_entitlements e
				WHERE e.tenant_id::text = $2 AND e.module_key = md.module_key AND e.status = 'enabled')
			ORDER BY md.module_key`, moduleKey, tenantID)
	}
	if err != nil {
		return nil, fmt.Errorf("check dependent modules: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return nil, err
		}
		out = append(out, key)
	}
	return out, rows.Err()
}

func loadDeletionRetentionDays(ctx context.Context, q moduleQueryer, appID string) (int, error) {
	days := ModuleDefaultRetentionDays
	err := q.QueryRow(ctx, `SELECT deletion_retention_days FROM auth.tenants
		WHERE app_id::text = $1 AND active = true AND deleted_at IS NULL
		ORDER BY created_at ASC LIMIT 1`, strings.TrimSpace(appID)).Scan(&days)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("load app deletion retention: %w", err)
	}
	if days < ModuleMinimumRetentionDays || days > ModuleMaximumRetentionDays {
		return 0, ErrModuleRetentionBounds
	}
	return days, nil
}

// EnableTenantModule enables a module for a tenant after checking the App
// ceiling and module dependency ordering. Entitlement history and audit are
// appended atomically.
func (r *ModuleEntitlementRepo) EnableTenantModule(ctx context.Context, tenantID, appID, moduleKey, actorID, reason string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if tenantID == "" || appID == "" || moduleKey == "" {
		return ErrModuleValidation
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
	var lockedForUpdate int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM auth.tenants
		WHERE id::text = $1 AND app_id::text = $2 AND active = true AND deleted_at IS NULL
		FOR UPDATE`, tenantID, appID).Scan(&lockedForUpdate); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleTenantNotFound
		}
		return fmt.Errorf("lock tenant for module enable: %w", err)
	}
	var allowed bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.app_module_entitlements ame
		JOIN auth.platform_modules m ON m.module_key = ame.module_key
		WHERE ame.app_id::text = $1 AND ame.module_key = $2 AND ame.status = 'enabled'
		  AND m.status = 'active' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id::text = $1)
		  AND (m.purge_mode = 'none' OR m.purge_readiness = 'verified')
	)`, appID, moduleKey).Scan(&allowed); err != nil {
		return fmt.Errorf("check app module ceiling: %w", err)
	}
	if !allowed {
		return ErrModuleNotEnabledForApp
	}
	rows, err := tx.Query(ctx, `SELECT md.depends_on_module_key FROM auth.module_dependencies md
		WHERE md.module_key = $1 AND NOT EXISTS (
			SELECT 1 FROM auth.tenant_module_entitlements tme
			WHERE tme.tenant_id::text = $2 AND tme.module_key = md.depends_on_module_key AND tme.status = 'enabled')
		ORDER BY md.depends_on_module_key`, moduleKey, tenantID)
	if err != nil {
		return fmt.Errorf("check module dependencies: %w", err)
	}
	defer rows.Close()
	missing := []string{}
	for rows.Next() {
		var key string
		if err := rows.Scan(&key); err != nil {
			return err
		}
		missing = append(missing, key)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: required modules must be enabled first: %s", ErrModuleDependencyConflict, strings.Join(missing, ", "))
	}
	if err := r.changeTenantModuleStatusTx(ctx, tx, tenantID, appID, moduleKey, actorOrSystemModule(actorID), strings.TrimSpace(reason), "enabled", 0, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// RequestTenantModuleRemoval transitions an enabled tenant module to
// pending_purge, schedules a purge job after the App retention policy, and
// appends entitlement history.
func (r *ModuleEntitlementRepo) RequestTenantModuleRemoval(ctx context.Context, tenantID, appID, moduleKey, actorID, reason string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if tenantID == "" || appID == "" || moduleKey == "" {
		return ErrModuleValidation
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
	var lockedForUpdate int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM auth.tenants
		WHERE id::text = $1 AND app_id::text = $2 AND active = true AND deleted_at IS NULL
		FOR UPDATE`, tenantID, appID).Scan(&lockedForUpdate); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleTenantNotFound
		}
		return fmt.Errorf("lock tenant for module removal: %w", err)
	}
	var removable bool
	var currentStatus string
	err = tx.QueryRow(ctx, `SELECT m.removable, COALESCE(tme.status, 'disabled')
		FROM auth.platform_modules m
		LEFT JOIN auth.tenant_module_entitlements tme
		  ON tme.tenant_id::text = $1 AND tme.module_key = m.module_key
		WHERE m.module_key = $2 AND m.status = 'active' AND m.archived_at IS NULL
		  AND (m.origin = 'platform' OR m.owner_app_id::text = $3)
		FOR UPDATE OF m`, tenantID, moduleKey, appID).Scan(&removable, &currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleNotFound
		}
		return fmt.Errorf("load module lifecycle policy: %w", err)
	}
	if !removable {
		return ErrModuleFoundational
	}
	if currentStatus != "enabled" {
		return ErrModuleNotEnabled
	}
	dependants, err := enabledModuleDependants(ctx, tx, appID, tenantID, moduleKey)
	if err != nil {
		return err
	}
	if len(dependants) > 0 {
		return fmt.Errorf("%w: disable dependent modules first: %s", ErrModuleDependencyConflict, strings.Join(dependants, ", "))
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'cancelled', updated_at = $3
		WHERE tenant_id::text = $1 AND module_key = $2 AND status = 'pending'`,
		tenantID, moduleKey, now); err != nil {
		return fmt.Errorf("reset pending module purge: %w", err)
	}
	retentionDays, err := loadDeletionRetentionDays(ctx, tx, appID)
	if err != nil {
		return err
	}
	if err := r.changeTenantModuleStatusTx(ctx, tx, tenantID, appID, moduleKey, actorOrSystemModule(actorID), strings.TrimSpace(reason), "pending_purge", retentionDays, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// RestoreTenantModule restores a pending_purge module before purge starts.
func (r *ModuleEntitlementRepo) RestoreTenantModule(ctx context.Context, tenantID, appID, moduleKey, actorID, reason string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if tenantID == "" || appID == "" || moduleKey == "" {
		return ErrModuleValidation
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
	var lockedForUpdate int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM auth.tenants
		WHERE id::text = $1 AND app_id::text = $2 AND active = true AND deleted_at IS NULL
		FOR UPDATE`, tenantID, appID).Scan(&lockedForUpdate); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleTenantNotFound
		}
		return fmt.Errorf("lock tenant for module restore: %w", err)
	}
	var status string
	var purgeAfter *time.Time
	err = tx.QueryRow(ctx, `SELECT status, purge_after FROM auth.tenant_module_entitlements
		WHERE tenant_id::text = $1 AND module_key = $2 FOR UPDATE`, tenantID, moduleKey).Scan(&status, &purgeAfter)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleEntitlementNotFound
		}
		return fmt.Errorf("lock tenant module entitlement: %w", err)
	}
	if status != "pending_purge" || purgeAfter == nil || !now.Before(*purgeAfter) {
		return ErrModuleRestoreConflict
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs SET status = 'cancelled', updated_at = $3
		WHERE tenant_id::text = $1 AND module_key = $2 AND status = 'pending'`,
		tenantID, moduleKey, now); err != nil {
		return fmt.Errorf("cancel pending module purge: %w", err)
	}
	if err := r.changeTenantModuleStatusTx(ctx, tx, tenantID, appID, moduleKey, actorOrSystemModule(actorID), strings.TrimSpace(reason), "enabled", 0, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// RetryTenantModulePurge resets the latest failed standalone purge job for
// this tenant/app/module with a new generation and attempt id.
func (r *ModuleEntitlementRepo) RetryTenantModulePurge(ctx context.Context, tenantID, appID, moduleKey, actorID, reason string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	appID = strings.TrimSpace(appID)
	moduleKey = strings.TrimSpace(moduleKey)
	if tenantID == "" || appID == "" || moduleKey == "" {
		return ErrModuleValidation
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
	var lockedForUpdate int
	if err := tx.QueryRow(ctx, `SELECT 1 FROM auth.tenants
		WHERE id::text = $1 AND app_id::text = $2 AND active = true AND deleted_at IS NULL
		FOR UPDATE`, tenantID, appID).Scan(&lockedForUpdate); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModuleTenantNotFound
		}
		return fmt.Errorf("lock tenant for purge retry: %w", err)
	}
	var jobID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM auth.module_purge_jobs
		WHERE tenant_id::text = $1 AND app_id::text = $2 AND module_key = $3
		  AND status = 'failed' AND deletion_request_id IS NULL
		ORDER BY created_at DESC LIMIT 1 FOR UPDATE`, tenantID, appID, moduleKey).Scan(&jobID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrModulePurgeRetryConflict
		}
		return fmt.Errorf("lock failed module purge job: %w", err)
	}
	attemptID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.module_purge_jobs
		SET status = 'pending', attempts = 0, generation = generation + 1,
		    current_attempt_id = $2::uuid, due_at = $3, last_error = '', updated_at = $3
		WHERE id::text = $1`, jobID, attemptID, now); err != nil {
		return fmt.Errorf("retry module purge job: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.module.purge_retried", map[string]any{
		"actor_id": actorOrSystemModule(actorID), "reason": strings.TrimSpace(reason),
		"module_key": moduleKey, "job_id": jobID,
	}, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

func (r *ModuleEntitlementRepo) changeTenantModuleStatusTx(ctx context.Context, tx pgx.Tx, tenantID, appID, moduleKey, actorID, reason, status string, retentionDays int, now time.Time) error {
	current := ""
	if err := tx.QueryRow(ctx, `SELECT status FROM auth.tenant_module_entitlements
		WHERE tenant_id::text = $1 AND module_key = $2`, tenantID, moduleKey).Scan(&current); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("load current tenant module status: %w", err)
	}
	var purgeAfter any
	if status == "pending_purge" {
		purgeAfter = now.Add(time.Duration(retentionDays) * 24 * time.Hour)
	}
	id, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth.tenant_module_entitlements
		(id, tenant_id, app_id, module_key, status, enabled_at, removal_requested_at, purge_after, purged_at, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5,
			CASE WHEN $5 = 'enabled' THEN $6::timestamptz ELSE NULL END,
			CASE WHEN $5 = 'pending_purge' THEN $6::timestamptz ELSE NULL END,
			$7::timestamptz, NULL, $8, $6, $6)
		ON CONFLICT (tenant_id, module_key) DO UPDATE SET
			app_id = EXCLUDED.app_id,
			status = EXCLUDED.status,
			enabled_at = CASE WHEN EXCLUDED.status = 'enabled' THEN EXCLUDED.updated_at ELSE auth.tenant_module_entitlements.enabled_at END,
			removal_requested_at = CASE WHEN EXCLUDED.status = 'pending_purge' THEN EXCLUDED.updated_at ELSE NULL END,
			purge_after = EXCLUDED.purge_after,
			purged_at = NULL,
			updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at`,
		id, tenantID, appID, moduleKey, status, now, purgeAfter, actorID); err != nil {
		return fmt.Errorf("update tenant module entitlement: %w", err)
	}
	if status == "pending_purge" {
		due := purgeAfter.(time.Time)
		jobID, err := newSupportDelegationUUIDv7(now)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth.module_purge_jobs
			(id, tenant_id, app_id, module_key, status, due_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'pending', $5, $6, $6)
			ON CONFLICT (tenant_id, module_key, due_at) DO UPDATE SET
				app_id = EXCLUDED.app_id,
				status = 'pending',
				attempts = 0,
				generation = auth.module_purge_jobs.generation + 1,
				current_attempt_id = NULL,
				last_error = '',
				completed_at = NULL,
				updated_at = EXCLUDED.updated_at
			WHERE auth.module_purge_jobs.status <> 'pending'`,
			jobID, tenantID, appID, moduleKey, due, now); err != nil {
			return fmt.Errorf("schedule module purge: %w", err)
		}
	}
	historyID, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth.module_entitlement_history
		(id, tenant_id, app_id, module_key, from_status, to_status, reason, actor_id, occurred_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9)`,
		historyID, tenantID, appID, moduleKey, current, status, reason, actorID, now); err != nil {
		return fmt.Errorf("record module entitlement history: %w", err)
	}
	if err := moduleAudit(ctx, tx, tenantID, "auth.module.tenant_entitlement_updated", map[string]any{
		"module_key": moduleKey, "from_status": current, "to_status": status,
		"reason": reason, "actor_id": actorID, "purge_after": purgeAfter,
	}, now); err != nil {
		return err
	}
	return nil
}

// EffectiveModuleEntitlements computes effective module permission state:
// a module is effective only when it is enabled for both App and tenant and
// all of its enabled dependencies are also effective.
func (r *ModuleEntitlementRepo) EffectiveModuleEntitlements(ctx context.Context, tenantID string) (ModuleEntitlementEffective, error) {
	if r == nil || r.pool == nil {
		return ModuleEntitlementEffective{}, errors.New("store: module entitlement repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return ModuleEntitlementEffective{}, ErrModuleTenantNotFound
	}
	appID, err := r.ResolveTenantAppID(ctx, tenantID)
	if err != nil {
		return ModuleEntitlementEffective{}, err
	}
	items, err := r.ListTenantModuleEntitlements(ctx, tenantID)
	if err != nil {
		return ModuleEntitlementEffective{}, err
	}
	candidates := make(map[string]bool, len(items))
	depsByKey := make(map[string][]string, len(items))
	for i := range items {
		perms, err := loadModulePermissions(ctx, r.pool, items[i].ModuleKey)
		if err != nil {
			return ModuleEntitlementEffective{}, err
		}
		items[i].Permissions = perms
		if items[i].AppEnabled && items[i].Status == "enabled" {
			candidates[items[i].ModuleKey] = true
		}
		deps, err := loadModuleDependencyKeys(ctx, r.pool, items[i].ModuleKey)
		if err != nil {
			return ModuleEntitlementEffective{}, err
		}
		depsByKey[items[i].ModuleKey] = deps
	}
	for changed := true; changed; {
		changed = false
		for key := range candidates {
			for _, dep := range depsByKey[key] {
				if !candidates[dep] {
					delete(candidates, key)
					changed = true
					break
				}
			}
		}
	}
	permissionSet := map[string]struct{}{}
	for i := range items {
		effective := candidates[items[i].ModuleKey]
		items[i].Effective = effective
		if effective {
			for _, permission := range items[i].Permissions {
				permissionSet[permission] = struct{}{}
			}
		}
	}
	permissions := make([]string, 0, len(permissionSet))
	for permission := range permissionSet {
		permissions = append(permissions, permission)
	}
	sort.Strings(permissions)
	return ModuleEntitlementEffective{
		TenantID: tenantID, AppID: appID, Entitlements: items, Permissions: permissions,
	}, nil
}

// GetDeletionRetentionDays returns the App's snapshotted deletion retention
// policy (7-90 days, default 15).
func (r *ModuleEntitlementRepo) GetDeletionRetentionDays(ctx context.Context, appID string) (int, error) {
	if r == nil || r.pool == nil {
		return 0, errors.New("store: module entitlement repository is not configured")
	}
	return loadDeletionRetentionDays(ctx, r.pool, appID)
}

// SetDeletionRetentionDays updates the tenant snapshot for the App.
func (r *ModuleEntitlementRepo) SetDeletionRetentionDays(ctx context.Context, appID string, days int, actorID, reason string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: module entitlement repository is not configured")
	}
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return ErrModuleAppNotFound
	}
	if days < ModuleMinimumRetentionDays || days > ModuleMaximumRetentionDays {
		return ErrModuleRetentionBounds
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
	tag, err := tx.Exec(ctx, `UPDATE auth.tenants
		SET deletion_retention_days = $2, updated_at = $3, updated_by = $4
		WHERE app_id::text = $1 AND active = true AND deleted_at IS NULL`,
		appID, days, now, actorOrSystemModule(actorID))
	if err != nil {
		return fmt.Errorf("set deletion retention days: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrModuleTenantNotFound
	}
	if err := moduleAudit(ctx, tx, appID, "auth.app.deletion_retention_updated", map[string]any{
		"app_id": appID, "retention_days": days, "actor_id": actorOrSystemModule(actorID),
		"reason": strings.TrimSpace(reason),
	}, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}
