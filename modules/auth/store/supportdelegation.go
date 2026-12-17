package store

// Hand-written support delegation repository for the pilot auth module.
// Queries live here; ceremony code calls this repository and never issues
// SQL directly. Tenant scoping is explicit and always supplied by the
// caller from token context. Evidence rows are written to the wave audit
// table (auth.security_events) inside the same transaction as the state
// mutation.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSupportGrantNotFound        = errors.New("store: support delegation grant not found")
	ErrSupportGrantInactive        = errors.New("store: support delegation grant is inactive or expired")
	ErrSupportGrantPermissionDeny  = errors.New("store: support delegation permission is not granted")
	ErrSupportGrantInvalidPerms    = errors.New("store: support delegation permissions are invalid")
	ErrSupportPartnerNotEligible   = errors.New("store: partner is not eligible for tenant")
	ErrSupportSessionLinkFailed    = errors.New("store: delegated session is not eligible for link")
	ErrSupportDuplicateSessionLink = errors.New("store: delegated session is already linked")
	ErrSupportGrantValidation      = errors.New("store: support delegation request is invalid")
)

// SupportDelegationGrant is one persisted customer-approved support grant.
type SupportDelegationGrant struct {
	ID            string
	TenantID      string
	PartnerID     string
	ApprovedBy    string
	Permissions   []string
	Status        string
	ExpiresAt     time.Time
	RevokedBy     string
	RevokedReason string
	RevokedAt     *time.Time
	CreatedAt     time.Time
}

// SupportDelegationCreateCommand carries normalized grant creation input.
type SupportDelegationCreateCommand struct {
	TenantID    string
	PartnerID   string
	ApprovedBy  string
	Reason      string
	Permissions []string
	ExpiresAt   time.Time
	Now         time.Time
}

// SupportDelegationRevokeResult reports the revoked grant and how many
// linked delegated sessions were terminated in the same transaction.
type SupportDelegationRevokeResult struct {
	Grant           SupportDelegationGrant
	RevokedSessions int64
}

// SupportDelegationRepo owns support delegation persistence. It is a
// package-local repository type (not *Store) so it never shadows generated
// store list methods.
type SupportDelegationRepo struct {
	pool *pgxpool.Pool
}

// NewSupportDelegationRepo constructs the repository from the shared store.
func NewSupportDelegationRepo(st *Store) *SupportDelegationRepo {
	if st == nil {
		return nil
	}
	return &SupportDelegationRepo{pool: st.Pool()}
}

func newSupportDelegationUUIDv7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func supportDelegationAudit(ctx context.Context, tx pgx.Tx, tenantID, eventType string, metadata map[string]any, now time.Time) error {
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

func scanSupportDelegationGrant(row pgx.Row, now time.Time) (SupportDelegationGrant, error) {
	var grant SupportDelegationGrant
	var permissionsRaw []byte
	if err := row.Scan(
		&grant.ID, &grant.TenantID, &grant.PartnerID, &grant.ApprovedBy,
		&permissionsRaw, &grant.Status, &grant.ExpiresAt, &grant.RevokedBy,
		&grant.RevokedReason, &grant.RevokedAt, &grant.CreatedAt,
	); err != nil {
		return SupportDelegationGrant{}, err
	}
	if len(permissionsRaw) > 0 {
		if err := json.Unmarshal(permissionsRaw, &grant.Permissions); err != nil {
			return SupportDelegationGrant{}, fmt.Errorf("decode support grant permissions: %w", err)
		}
	}
	if grant.Permissions == nil {
		grant.Permissions = []string{}
	}
	if grant.Status == "active" && !grant.ExpiresAt.After(now) {
		grant.Status = "expired"
	}
	return grant, nil
}

const supportGrantColumns = `id::text, tenant_id::text, partner_id::text, approved_by,
	permissions_json, status, expires_at, COALESCE(revoked_by, ''),
	COALESCE(revoked_reason, ''), revoked_at, created_at`

// IsSupportPartnerEligible reports whether the partner is active and the
// tenant is active and currently assigned to that partner.
func (r *SupportDelegationRepo) IsSupportPartnerEligible(ctx context.Context, tenantID, partnerID string) (bool, error) {
	if r == nil || r.pool == nil {
		return false, errors.New("store: support delegation repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	partnerID = strings.TrimSpace(partnerID)
	if tenantID == "" || partnerID == "" {
		return false, nil
	}
	var eligible bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.tenants t
		JOIN auth.partners p ON p.id = t.partner_id AND p.status = 'active'
		WHERE t.id::text = $1 AND t.partner_id::text = $2
		  AND t.active = true AND t.deleted_at IS NULL
	)`, tenantID, partnerID).Scan(&eligible)
	if err != nil {
		return false, fmt.Errorf("validate tenant partner assignment: %w", err)
	}
	return eligible, nil
}

// CreateSupportGrant persists an approved active grant and its audit
// evidence atomically.
func (r *SupportDelegationRepo) CreateSupportGrant(ctx context.Context, command SupportDelegationCreateCommand) (SupportDelegationGrant, error) {
	if r == nil || r.pool == nil {
		return SupportDelegationGrant{}, errors.New("store: support delegation repository is not configured")
	}
	tenantID := strings.TrimSpace(command.TenantID)
	partnerID := strings.TrimSpace(command.PartnerID)
	approvedBy := strings.TrimSpace(command.ApprovedBy)
	if tenantID == "" || partnerID == "" || approvedBy == "" || !command.ExpiresAt.After(command.Now) || len(command.Permissions) == 0 {
		return SupportDelegationGrant{}, ErrSupportGrantValidation
	}
	now := command.Now.UTC()
	id, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return SupportDelegationGrant{}, err
	}
	permissions := append([]string(nil), command.Permissions...)
	sort.Strings(permissions)
	payload, err := json.Marshal(permissions)
	if err != nil {
		return SupportDelegationGrant{}, err
	}
	grant := SupportDelegationGrant{
		ID: id, TenantID: tenantID, PartnerID: partnerID, ApprovedBy: approvedBy,
		Permissions: permissions, Status: "active", ExpiresAt: command.ExpiresAt.UTC(), CreatedAt: now,
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return SupportDelegationGrant{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if _, err := tx.Exec(ctx, `INSERT INTO auth.support_delegation_grants
		(id, tenant_id, partner_id, approved_by, permissions_json, status, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5::jsonb, 'active', $6, $7, $7)`,
		grant.ID, grant.TenantID, grant.PartnerID, grant.ApprovedBy, string(payload), grant.ExpiresAt, now); err != nil {
		return SupportDelegationGrant{}, fmt.Errorf("create support delegation grant: %w", err)
	}
	if err := supportDelegationAudit(ctx, tx, grant.TenantID, "auth.support_delegation.approved", map[string]any{
		"grant_id": grant.ID, "partner_id": grant.PartnerID, "approved_by": grant.ApprovedBy,
		"permissions": grant.Permissions, "reason": strings.TrimSpace(command.Reason),
		"expires_at": grant.ExpiresAt.UTC().Format(time.RFC3339Nano),
	}, now); err != nil {
		return SupportDelegationGrant{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return SupportDelegationGrant{}, err
	}
	committed = true
	return grant, nil
}

// GetSupportGrant returns one grant scoped to the supplied tenant.
func (r *SupportDelegationRepo) GetSupportGrant(ctx context.Context, tenantID, grantID string, now time.Time) (SupportDelegationGrant, error) {
	if r == nil || r.pool == nil {
		return SupportDelegationGrant{}, errors.New("store: support delegation repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	grantID = strings.TrimSpace(grantID)
	if tenantID == "" || grantID == "" {
		return SupportDelegationGrant{}, ErrSupportGrantNotFound
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	row := r.pool.QueryRow(ctx, `SELECT `+supportGrantColumns+`
		FROM auth.support_delegation_grants
		WHERE tenant_id::text = $1 AND id::text = $2`, tenantID, grantID)
	grant, err := scanSupportDelegationGrant(row, now.UTC())
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SupportDelegationGrant{}, ErrSupportGrantNotFound
		}
		return SupportDelegationGrant{}, fmt.Errorf("load support delegation grant: %w", err)
	}
	return grant, nil
}

// ListSupportGrants lists all grants for the trusted tenant.
func (r *SupportDelegationRepo) ListSupportGrants(ctx context.Context, tenantID string, now time.Time) ([]SupportDelegationGrant, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: support delegation repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return []SupportDelegationGrant{}, nil
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	rows, err := r.pool.Query(ctx, `SELECT `+supportGrantColumns+`
		FROM auth.support_delegation_grants
		WHERE tenant_id::text = $1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("list support delegation grants: %w", err)
	}
	defer rows.Close()
	out := make([]SupportDelegationGrant, 0)
	for rows.Next() {
		grant, err := scanSupportDelegationGrant(rows, now.UTC())
		if err != nil {
			return nil, fmt.Errorf("scan support delegation grant: %w", err)
		}
		out = append(out, grant)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// ValidateSupportGrantActive fails closed unless the grant belongs to the
// tenant, is active and unexpired, its partner is active, and every
// requested exact permission is present on the grant.
func (r *SupportDelegationRepo) ValidateSupportGrantActive(ctx context.Context, tenantID, grantID string, permissions []string, now time.Time) (SupportDelegationGrant, error) {
	grant, err := r.GetSupportGrant(ctx, tenantID, grantID, now)
	if err != nil {
		return SupportDelegationGrant{}, err
	}
	if grant.Status != "active" || grant.RevokedAt != nil || !grant.ExpiresAt.After(now) {
		return SupportDelegationGrant{}, ErrSupportGrantInactive
	}
	var partnerActive bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth.partners WHERE id::text = $1 AND status = 'active')`, grant.PartnerID).Scan(&partnerActive); err != nil {
		return SupportDelegationGrant{}, fmt.Errorf("validate support partner status: %w", err)
	}
	if !partnerActive {
		return SupportDelegationGrant{}, ErrSupportGrantInactive
	}
	allowed := make(map[string]struct{}, len(grant.Permissions))
	for _, permission := range grant.Permissions {
		allowed[permission] = struct{}{}
	}
	seen := make(map[string]struct{}, len(permissions))
	for _, raw := range permissions {
		permission := strings.TrimSpace(raw)
		if permission == "" {
			return SupportDelegationGrant{}, ErrSupportGrantInvalidPerms
		}
		if _, ok := allowed[permission]; !ok {
			return SupportDelegationGrant{}, ErrSupportGrantPermissionDeny
		}
		if _, duplicate := seen[permission]; duplicate {
			return SupportDelegationGrant{}, ErrSupportGrantInvalidPerms
		}
		seen[permission] = struct{}{}
	}
	if len(seen) == 0 {
		return SupportDelegationGrant{}, ErrSupportGrantInvalidPerms
	}
	return grant, nil
}

// LinkSupportDelegatedSession links one active tenant session to an active
// grant. The grant is locked, expiry and status are rechecked, session
// ownership/status/expiry are verified, and a session can only be linked
// once (single-use).
func (r *SupportDelegationRepo) LinkSupportDelegatedSession(ctx context.Context, tenantID, grantID, sessionID string, now time.Time) error {
	if r == nil || r.pool == nil {
		return errors.New("store: support delegation repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	grantID = strings.TrimSpace(grantID)
	sessionID = strings.TrimSpace(sessionID)
	if tenantID == "" || grantID == "" || sessionID == "" {
		return ErrSupportSessionLinkFailed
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
	var status string
	var expiresAt time.Time
	var revokedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT status, expires_at, revoked_at
		FROM auth.support_delegation_grants
		WHERE tenant_id::text = $1 AND id::text = $2 FOR UPDATE`, tenantID, grantID).Scan(&status, &expiresAt, &revokedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSupportGrantNotFound
		}
		return fmt.Errorf("lock support delegation grant: %w", err)
	}
	if status != "active" || revokedAt != nil || !expiresAt.After(now) {
		return ErrSupportGrantInactive
	}
	var sessionStatus string
	var sessionExpires time.Time
	var sessionRevoked *time.Time
	var sessionDeleted *time.Time
	var sessionTenant string
	err = tx.QueryRow(ctx, `SELECT status, expires_at, revoked_at, deleted_at, COALESCE(tenant_id::text, '')
		FROM auth.sessions WHERE id::text = $1 FOR UPDATE`, sessionID).Scan(
		&sessionStatus, &sessionExpires, &sessionRevoked, &sessionDeleted, &sessionTenant)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSupportSessionLinkFailed
		}
		return fmt.Errorf("validate delegated session: %w", err)
	}
	if sessionTenant != tenantID || sessionStatus != "active" || sessionRevoked != nil || sessionDeleted != nil || !sessionExpires.After(now) {
		return ErrSupportSessionLinkFailed
	}
	var alreadyLinked bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth.support_delegated_sessions WHERE session_id::text = $1)`, sessionID).Scan(&alreadyLinked); err != nil {
		return fmt.Errorf("check delegated session link: %w", err)
	}
	if alreadyLinked {
		return ErrSupportDuplicateSessionLink
	}
	id, err := newSupportDelegationUUIDv7(now)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth.support_delegated_sessions
		(id, grant_id, session_id, tenant_id, linked_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5)`,
		id, grantID, sessionID, tenantID, now); err != nil {
		return fmt.Errorf("link delegated session: %w", err)
	}
	if err := supportDelegationAudit(ctx, tx, tenantID, "auth.support_delegation.session_linked", map[string]any{
		"grant_id": grantID, "session_id": sessionID, "linked_at": now.Format(time.RFC3339Nano),
	}, now); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// RevokeSupportGrant revokes one grant scoped to the tenant, terminates all
// linked active sessions and their refresh tokens in the same transaction,
// and writes audit evidence. Repeating revoke is idempotent.
func (r *SupportDelegationRepo) RevokeSupportGrant(ctx context.Context, tenantID, actorID, grantID, reason string, now time.Time) (SupportDelegationRevokeResult, error) {
	if r == nil || r.pool == nil {
		return SupportDelegationRevokeResult{}, errors.New("store: support delegation repository is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	actorID = strings.TrimSpace(actorID)
	grantID = strings.TrimSpace(grantID)
	reason = strings.TrimSpace(reason)
	if tenantID == "" || actorID == "" || grantID == "" {
		return SupportDelegationRevokeResult{}, ErrSupportGrantValidation
	}
	now = now.UTC()
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return SupportDelegationRevokeResult{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	var grant SupportDelegationGrant
	var permissionsRaw []byte
	err = tx.QueryRow(ctx, `SELECT id::text, tenant_id::text, partner_id::text, approved_by,
		permissions_json, status, expires_at, COALESCE(revoked_by, ''),
		COALESCE(revoked_reason, ''), revoked_at, created_at
		FROM auth.support_delegation_grants
		WHERE tenant_id::text = $1 AND id::text = $2 FOR UPDATE`, tenantID, grantID).Scan(
		&grant.ID, &grant.TenantID, &grant.PartnerID, &grant.ApprovedBy,
		&permissionsRaw, &grant.Status, &grant.ExpiresAt, &grant.RevokedBy,
		&grant.RevokedReason, &grant.RevokedAt, &grant.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return SupportDelegationRevokeResult{}, ErrSupportGrantNotFound
		}
		return SupportDelegationRevokeResult{}, fmt.Errorf("lock support delegation grant: %w", err)
	}
	if len(permissionsRaw) > 0 {
		if err := json.Unmarshal(permissionsRaw, &grant.Permissions); err != nil {
			return SupportDelegationRevokeResult{}, fmt.Errorf("decode support grant permissions: %w", err)
		}
	}
	if grant.Permissions == nil {
		grant.Permissions = []string{}
	}
	if grant.Status == "revoked" {
		return SupportDelegationRevokeResult{Grant: grant}, nil
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.support_delegation_grants
		SET status = 'revoked', revoked_at = $3, revoked_by = $4, revoked_reason = $5, updated_at = $3
		WHERE tenant_id::text = $1 AND id::text = $2`,
		tenantID, grantID, now, actorID, reason); err != nil {
		return SupportDelegationRevokeResult{}, fmt.Errorf("revoke support delegation grant: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE auth.sessions
		SET status = 'revoked', revoked_at = $3, revoked_reason = 'support_grant_revoked', updated_at = $3
		WHERE tenant_id::text = $1 AND status = 'active'
		  AND id IN (SELECT session_id FROM auth.support_delegated_sessions
		             WHERE grant_id::text = $2 AND tenant_id::text = $1)`,
		tenantID, grantID, now)
	if err != nil {
		return SupportDelegationRevokeResult{}, fmt.Errorf("revoke delegated sessions: %w", err)
	}
	revokedSessions := tag.RowsAffected()
	if _, err := tx.Exec(ctx, `UPDATE auth.refresh_tokens
		SET status = 'revoked', revoked_at = $3, updated_at = $3, revocation_reason = 'support_grant_revoked'
		WHERE tenant_id::text = $1 AND revoked_at IS NULL
		  AND session_id IN (SELECT session_id FROM auth.support_delegated_sessions
		                     WHERE grant_id::text = $2 AND tenant_id::text = $1)`,
		tenantID, grantID, now); err != nil {
		return SupportDelegationRevokeResult{}, fmt.Errorf("revoke delegated refresh tokens: %w", err)
	}
	if err := supportDelegationAudit(ctx, tx, tenantID, "auth.support_delegation.revoked", map[string]any{
		"grant_id": grantID, "actor_id": actorID, "reason": reason,
		"revoked_sessions": revokedSessions, "revoked_at": now.Format(time.RFC3339Nano),
	}, now); err != nil {
		return SupportDelegationRevokeResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return SupportDelegationRevokeResult{}, err
	}
	committed = true
	grant.Status = "revoked"
	grant.RevokedAt = &now
	grant.RevokedBy = actorID
	grant.RevokedReason = reason
	return SupportDelegationRevokeResult{Grant: grant, RevokedSessions: revokedSessions}, nil
}

// ListSupportDelegatedSessions returns session ids currently linked to a
// grant scoped to the tenant (used by tests/diagnostics).
func (r *SupportDelegationRepo) ListSupportDelegatedSessions(ctx context.Context, tenantID, grantID string) ([]string, error) {
	if r == nil || r.pool == nil {
		return nil, errors.New("store: support delegation repository is not configured")
	}
	rows, err := r.pool.Query(ctx, `SELECT session_id::text FROM auth.support_delegated_sessions
		WHERE tenant_id::text = $1 AND grant_id::text = $2 ORDER BY linked_at`, strings.TrimSpace(tenantID), strings.TrimSpace(grantID))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
