package store

// Pilot tenant membership persistence: listing, add/reactivate, role change,
// suspend, and remove. Tenant authority is resolved by ceremony code from
// authenticated token claims; repository helpers always take the resolved
// tenant ID as an argument and never infer it from payloads.

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrTenantMemberNotFound        = errors.New("store: tenant member not found")
	ErrTenantMemberNotActive       = errors.New("store: tenant member is not active")
	ErrTenantMemberRoleUnavailable = errors.New("store: tenant membership role is not configured")
)

type TenantMember struct {
	ID                string
	TenantID          string
	AccountID         string
	Role              string
	Status            string
	MembershipVersion int
	AcceptedAt        *time.Time
	SuspendedAt       *time.Time
	RevokedAt         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func tmemberUUIDLike(value string) bool { return padminUUIDLike(value) }

func tmemberNewUUIDv7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("store: tenant member uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

const tenantMemberSelect = `SELECT tm.id::text, tm.tenant_id::text, tm.account_id::text,
	tm.status, tm.membership_version, tm.accepted_at, tm.suspended_at, tm.revoked_at,
	tm.created_at, tm.updated_at,
	COALESCE((
		SELECT r.name FROM auth.principal_role_scope_assignments prsa
		JOIN auth.roles r ON r.id = prsa.role_id AND r.tenant_id = prsa.tenant_id
		WHERE prsa.tenant_id = tm.tenant_id
			AND prsa.principal_type IN ('account', 'user')
			AND prsa.principal_id = tm.account_id
			AND prsa.scope_type = 'tenant' AND prsa.scope_node_id = tm.tenant_id
			AND prsa.status = 'active' AND prsa.deleted_at IS NULL
		ORDER BY prsa.created_at DESC, prsa.id DESC LIMIT 1
	), '') AS role
	FROM auth.tenant_memberships tm`

func scanTenantMember(row interface{ Scan(...any) error }) (*TenantMember, error) {
	var out TenantMember
	if err := row.Scan(&out.ID, &out.TenantID, &out.AccountID, &out.Status,
		&out.MembershipVersion, &out.AcceptedAt, &out.SuspendedAt, &out.RevokedAt,
		&out.CreatedAt, &out.UpdatedAt, &out.Role); err != nil {
		return nil, err
	}
	return &out, nil
}

// TenantMemberList lists non-deleted tenant memberships for a tenant.
func (s *Store) TenantMemberList(ctx context.Context, q Querier, tenantID string) ([]TenantMember, error) {
	tenantID = strings.TrimSpace(tenantID)
	if !tmemberUUIDLike(tenantID) {
		return []TenantMember{}, nil
	}
	rows, err := q.Query(ctx, tenantMemberSelect+`
		WHERE tm.tenant_id = $1::uuid AND tm.deleted_at IS NULL
		ORDER BY tm.created_at DESC, tm.id DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TenantMember{}
	for rows.Next() {
		item, err := scanTenantMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

// TenantMemberGet loads one non-deleted membership scoped to a tenant.
func (s *Store) TenantMemberGet(ctx context.Context, q Querier, tenantID, memberID string) (*TenantMember, error) {
	tenantID, memberID = strings.TrimSpace(tenantID), strings.TrimSpace(memberID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(memberID) {
		return nil, ErrTenantMemberNotFound
	}
	row := q.QueryRow(ctx, tenantMemberSelect+`
		WHERE tm.tenant_id = $1::uuid AND tm.id = $2::uuid AND tm.deleted_at IS NULL`,
		tenantID, memberID)
	out, err := scanTenantMember(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTenantMemberNotFound
	}
	return out, err
}

// TenantMemberLoadForUpdate locks one non-deleted membership scoped to a
// tenant. Missing or malformed ids return (nil, nil).
func (s *Store) TenantMemberLoadForUpdate(ctx context.Context, q Querier, tenantID, memberID string) (*TenantMember, error) {
	tenantID, memberID = strings.TrimSpace(tenantID), strings.TrimSpace(memberID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(memberID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, tenantMemberSelect+`
		WHERE tm.tenant_id = $1::uuid AND tm.id = $2::uuid AND tm.deleted_at IS NULL
		FOR UPDATE OF tm`, tenantID, memberID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	out, err := scanTenantMember(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantMemberLoadByAccountForUpdate locks the current membership row for
// (tenant, account), preferring a non-revoked row.
func (s *Store) TenantMemberLoadByAccountForUpdate(ctx context.Context, q Querier, tenantID, accountID string) (*TenantMember, error) {
	tenantID, accountID = strings.TrimSpace(tenantID), strings.TrimSpace(accountID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, tenantMemberSelect+`
		WHERE tm.tenant_id = $1::uuid AND tm.account_id = $2::uuid AND tm.deleted_at IS NULL
		ORDER BY CASE WHEN tm.status IN ('invited','active','suspended','pending_transfer') THEN 0 ELSE 1 END,
			tm.created_at DESC, tm.id DESC
		LIMIT 1
		FOR UPDATE OF tm`, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	out, err := scanTenantMember(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantMemberActorRole resolves the caller's live tenant membership and
// active tenant-scope role name. Missing memberships return active=false.
func (s *Store) TenantMemberActorRole(ctx context.Context, q Querier, tenantID, accountID string, now time.Time) (bool, string, error) {
	tenantID, accountID = strings.TrimSpace(tenantID), strings.TrimSpace(accountID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) {
		return false, "", nil
	}
	var role string
	err := q.QueryRow(ctx, `SELECT COALESCE((
			SELECT r.name FROM auth.principal_role_scope_assignments prsa
			JOIN auth.roles r ON r.id = prsa.role_id AND r.tenant_id = prsa.tenant_id
			WHERE prsa.tenant_id = tm.tenant_id
				AND prsa.principal_type IN ('account', 'user')
				AND prsa.principal_id = tm.account_id
				AND prsa.scope_type = 'tenant' AND prsa.scope_node_id = tm.tenant_id
				AND prsa.status = 'active' AND prsa.deleted_at IS NULL
			ORDER BY prsa.created_at DESC, prsa.id DESC LIMIT 1
		), '')
		FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.active = true AND t.deleted_at IS NULL
		WHERE tm.tenant_id = $1::uuid AND tm.account_id = $2::uuid
			AND tm.status = 'active' AND tm.deleted_at IS NULL AND tm.revoked_at IS NULL
			AND (tm.expires_at IS NULL OR tm.expires_at > $3)
		ORDER BY tm.created_at ASC, tm.id ASC LIMIT 1`, tenantID, accountID, now).Scan(&role)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	return true, strings.ToLower(strings.TrimSpace(role)), nil
}

// TenantMemberResolveRoleID resolves a tenant role by case-insensitive name.
func (s *Store) TenantMemberResolveRoleID(ctx context.Context, q Querier, tenantID, roleName string) (string, bool, error) {
	tenantID, roleName = strings.TrimSpace(tenantID), strings.ToLower(strings.TrimSpace(roleName))
	if !tmemberUUIDLike(tenantID) || roleName == "" {
		return "", false, nil
	}
	var id string
	err := q.QueryRow(ctx, `SELECT id::text FROM auth.roles
		WHERE tenant_id = $1::uuid AND lower(name) = $2
		ORDER BY created_at ASC, id ASC LIMIT 1`, tenantID, roleName).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return id, true, nil
}

// TenantMemberEnsureRole resolves the tenant role or fails closed.
func (s *Store) TenantMemberEnsureRole(ctx context.Context, q Querier, tenantID, roleName string) (string, error) {
	id, ok, err := s.TenantMemberResolveRoleID(ctx, q, tenantID, roleName)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrTenantMemberRoleUnavailable
	}
	return id, nil
}

// TenantMemberAccountInTenantRealm verifies accountID is an active human
// account in the realm of an active application that owns tenantID, and
// returns that application id.
func (s *Store) TenantMemberAccountInTenantRealm(ctx context.Context, q Querier, tenantID, accountID string) (string, error) {
	tenantID, accountID = strings.TrimSpace(tenantID), strings.TrimSpace(accountID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) {
		return "", pgx.ErrNoRows
	}
	var appID string
	err := q.QueryRow(ctx, `SELECT t.app_id::text
		FROM auth.accounts a
		JOIN auth.applications app ON app.realm_id = a.realm_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = $1::uuid AND t.app_id = app.id AND t.deleted_at IS NULL
		WHERE a.id = $2::uuid AND a.principal_type = 'human'
			AND a.status = 'active' AND a.deleted_at IS NULL`,
		tenantID, accountID).Scan(&appID)
	return appID, err
}

func (s *Store) tenantMemberRevokeAssignments(ctx context.Context, ex Querier, tenantID, accountID, actorID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.principal_role_scope_assignments
		SET status = 'revoked', deleted_at = $3, updated_at = $3, updated_by = $4
		WHERE tenant_id = $1::uuid AND principal_type IN ('account', 'user')
			AND principal_id = $2::uuid AND scope_type = 'tenant'
			AND scope_node_id = $1::uuid AND status IN ('active', 'suspended')
			AND deleted_at IS NULL`,
		tenantID, accountID, now, strings.TrimSpace(actorID))
	return err
}

func (s *Store) tenantMemberAssignRole(ctx context.Context, ex Querier, tenantID, appID, accountID, roleID, actorID, reason string, now time.Time) error {
	id, err := tmemberNewUUIDv7(now)
	if err != nil {
		return err
	}
	_, err = ex.Exec(ctx, `INSERT INTO auth.principal_role_scope_assignments
		(id, tenant_id, app_id, principal_type, principal_id, role_id, effect,
		 scope_type, scope_node_id, include_descendants, status, authorization_version,
		 reason, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'account', $4::uuid, $5::uuid, 'allow',
		 'tenant', $2::uuid, false, 'active', 1, NULLIF($6, ''), $7, $7, $8, $8)`,
		id, tenantID, appID, accountID, roleID, strings.TrimSpace(reason), now, strings.TrimSpace(actorID))
	return err
}

func (s *Store) tenantMemberRevokeCredentials(ctx context.Context, ex Querier, tenantID, memberID, actorID, reason string, now time.Time) error {
	reason = strings.TrimSpace(reason)
	actorID = strings.TrimSpace(actorID)
	if _, err := ex.Exec(ctx, `UPDATE auth.sessions
		SET status = 'revoked', revoked_at = $3, revoked_reason = $4,
			updated_at = $3, updated_by = $5
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND context_type = 'tenant' AND status = 'active'
			AND revoked_at IS NULL AND deleted_at IS NULL`,
		tenantID, memberID, now, reason, actorID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.refresh_families
		SET status = 'revoked', revoked_at = $3, updated_at = $3, updated_by = $4::uuid
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND context_type = 'tenant' AND status = 'active'
			AND revoked_at IS NULL AND deleted_at IS NULL`,
		tenantID, memberID, now, actorID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens
		SET status = 'revoked', revoked_at = $3, revocation_reason = $4,
			updated_at = $3, updated_by = $5
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND context_type = 'tenant' AND status IN ('active', 'consumed')
			AND revoked_at IS NULL AND deleted_at IS NULL`,
		tenantID, memberID, now, reason, actorID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.access_tokens
		SET revoked_at = $3, updated_at = $3, updated_by = $4
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND context_type = 'tenant' AND revoked_at IS NULL AND deleted_at IS NULL`,
		tenantID, memberID, now, actorID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.authorization_codes
		SET consumed_at = COALESCE(consumed_at, $3), updated_at = $3, updated_by = $4
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND context_type = 'tenant' AND consumed_at IS NULL AND deleted_at IS NULL`,
		tenantID, memberID, now, actorID); err != nil {
		return err
	}
	return nil
}

// TenantMemberUpsertActive creates or reactivates an active tenant
// membership and assigns the tenant-scope role. Role and realm guards fail
// closed.
func (s *Store) TenantMemberUpsertActive(ctx context.Context, ex Querier, tenantID, accountID, role, actorID, reason string, now time.Time) (*TenantMember, error) {
	tenantID, accountID = strings.TrimSpace(tenantID), strings.TrimSpace(accountID)
	role = strings.ToLower(strings.TrimSpace(role))
	actorID = strings.TrimSpace(actorID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) || !tmemberUUIDLike(actorID) {
		return nil, errors.New("store: tenant membership requires uuid tenant, account, and actor ids")
	}
	if role == "" {
		return nil, ErrTenantMemberRoleUnavailable
	}
	appID, err := s.TenantMemberAccountInTenantRealm(ctx, ex, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	roleID, err := s.TenantMemberEnsureRole(ctx, ex, tenantID, role)
	if err != nil {
		return nil, err
	}
	if _, err := ex.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, tenantID+":"+accountID); err != nil {
		return nil, err
	}
	existing, err := s.TenantMemberLoadByAccountForUpdate(ctx, ex, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	if existing != nil && existing.Status != "revoked" && existing.Status != "expired" {
		if _, err := ex.Exec(ctx, `UPDATE auth.tenant_memberships
			SET status = 'active', accepted_at = COALESCE(accepted_at, $3),
				suspended_at = NULL, revoked_at = NULL,
				membership_version = membership_version + 1,
				updated_at = $3, updated_by = $4::uuid
			WHERE tenant_id = $1::uuid AND id = $2::uuid`,
			tenantID, existing.ID, now, actorID); err != nil {
			return nil, err
		}
	} else {
		id, err := tmemberNewUUIDv7(now)
		if err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.tenant_memberships
			(id, tenant_id, account_id, status, membership_version, accepted_at,
			 created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', 1, $4, $4, $4, $5::uuid, $5::uuid)`,
			id, tenantID, accountID, now, actorID); err != nil {
			return nil, err
		}
	}
	if err := s.tenantMemberRevokeAssignments(ctx, ex, tenantID, accountID, actorID, now); err != nil {
		return nil, err
	}
	if err := s.tenantMemberAssignRole(ctx, ex, tenantID, appID, accountID, roleID, actorID, reason, now); err != nil {
		return nil, err
	}
	rows, err := ex.Query(ctx, tenantMemberSelect+`
		WHERE tm.tenant_id = $1::uuid AND tm.account_id = $2::uuid
			AND tm.status = 'active' AND tm.deleted_at IS NULL
		ORDER BY tm.created_at DESC, tm.id DESC LIMIT 1`, tenantID, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, ErrTenantMemberNotFound
	}
	return scanTenantMember(rows)
}

// TenantMemberChangeRole swaps the active tenant-scope role assignment.
func (s *Store) TenantMemberChangeRole(ctx context.Context, ex Querier, tenantID, memberID, role, actorID, reason string, now time.Time) (*TenantMember, error) {
	tenantID, memberID = strings.TrimSpace(tenantID), strings.TrimSpace(memberID)
	role = strings.ToLower(strings.TrimSpace(role))
	actorID = strings.TrimSpace(actorID)
	record, err := s.TenantMemberLoadForUpdate(ctx, ex, tenantID, memberID)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, ErrTenantMemberNotFound
	}
	if record.Status != "active" {
		return nil, ErrTenantMemberNotActive
	}
	if role == "" {
		return nil, ErrTenantMemberRoleUnavailable
	}
	appID, err := s.TenantMemberAccountInTenantRealm(ctx, ex, tenantID, record.AccountID)
	if err != nil {
		return nil, err
	}
	roleID, err := s.TenantMemberEnsureRole(ctx, ex, tenantID, role)
	if err != nil {
		return nil, err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.tenant_memberships
		SET membership_version = membership_version + 1, updated_at = $3, updated_by = $4::uuid
		WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, memberID, now, actorID); err != nil {
		return nil, err
	}
	if err := s.tenantMemberRevokeAssignments(ctx, ex, tenantID, record.AccountID, actorID, now); err != nil {
		return nil, err
	}
	if err := s.tenantMemberAssignRole(ctx, ex, tenantID, appID, record.AccountID, roleID, actorID, reason, now); err != nil {
		return nil, err
	}
	return s.TenantMemberGet(ctx, ex, tenantID, memberID)
}

// TenantMemberSuspend suspends a member and revokes tenant-scoped sessions,
// refresh tokens, access tokens, and role assignments.
func (s *Store) TenantMemberSuspend(ctx context.Context, ex Querier, tenantID, memberID, actorID, reason string, now time.Time) (*TenantMember, error) {
	tenantID, memberID, actorID = strings.TrimSpace(tenantID), strings.TrimSpace(memberID), strings.TrimSpace(actorID)
	record, err := s.TenantMemberLoadForUpdate(ctx, ex, tenantID, memberID)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, ErrTenantMemberNotFound
	}
	if record.Status == "suspended" {
		return record, nil
	}
	if record.Status != "active" {
		return nil, ErrTenantMemberNotActive
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.tenant_memberships
		SET status = 'suspended', suspended_at = $3,
			membership_version = membership_version + 1, updated_at = $3, updated_by = $4::uuid
		WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, memberID, now, actorID); err != nil {
		return nil, err
	}
	if err := s.tenantMemberRevokeAssignments(ctx, ex, tenantID, record.AccountID, actorID, now); err != nil {
		return nil, err
	}
	if err := s.tenantMemberRevokeCredentials(ctx, ex, tenantID, memberID, actorID, reason, now); err != nil {
		return nil, err
	}
	return s.TenantMemberGet(ctx, ex, tenantID, memberID)
}

// TenantMemberRemove revokes a membership and invalidates tenant-scoped
// credentials and role assignments. Repeat removal is idempotent.
func (s *Store) TenantMemberRemove(ctx context.Context, ex Querier, tenantID, memberID, actorID, reason string, now time.Time) (*TenantMember, error) {
	tenantID, memberID, actorID = strings.TrimSpace(tenantID), strings.TrimSpace(memberID), strings.TrimSpace(actorID)
	record, err := s.TenantMemberLoadForUpdate(ctx, ex, tenantID, memberID)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, ErrTenantMemberNotFound
	}
	if record.Status == "revoked" {
		return record, nil
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.tenant_memberships
		SET status = 'revoked', revoked_at = $3,
			membership_version = membership_version + 1, updated_at = $3, updated_by = $4::uuid
		WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, memberID, now, actorID); err != nil {
		return nil, err
	}
	if err := s.tenantMemberRevokeAssignments(ctx, ex, tenantID, record.AccountID, actorID, now); err != nil {
		return nil, err
	}
	if err := s.tenantMemberRevokeCredentials(ctx, ex, tenantID, memberID, actorID, reason, now); err != nil {
		return nil, err
	}
	return s.TenantMemberGet(ctx, ex, tenantID, memberID)
}
