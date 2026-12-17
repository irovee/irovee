package store

// Pilot tenant invitation persistence: hashed single-use invites stored in
// auth.tenant_user_invites with expiry, role, idempotency metadata, and
// pending/accepted/revoked/expired lifecycle state.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type TenantInvite struct {
	ID            string
	TenantID      string
	Email         string
	Role          string
	TokenHash     string
	Status        string
	InvitedBy     string
	AcceptedBy    string
	ExpiresAt     time.Time
	AcceptedAt    *time.Time
	RevokedAt     *time.Time
	RevokedBy     string
	RevokedReason string
	Metadata      map[string]any
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

const tenantInviteSelect = `SELECT id::text, tenant_id::text, email, role, token_hash,
	status, invited_by, COALESCE(accepted_by, ''), expires_at, accepted_at,
	revoked_at, COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''),
	COALESCE(metadata_json::text, '{}'), created_at, updated_at
	FROM auth.tenant_user_invites`

func scanTenantInvite(row interface{ Scan(...any) error }) (*TenantInvite, error) {
	var out TenantInvite
	var metadataRaw string
	if err := row.Scan(&out.ID, &out.TenantID, &out.Email, &out.Role, &out.TokenHash,
		&out.Status, &out.InvitedBy, &out.AcceptedBy, &out.ExpiresAt, &out.AcceptedAt,
		&out.RevokedAt, &out.RevokedBy, &out.RevokedReason, &metadataRaw,
		&out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	out.Metadata = map[string]any{}
	if strings.TrimSpace(metadataRaw) != "" {
		_ = json.Unmarshal([]byte(metadataRaw), &out.Metadata)
	}
	return &out, nil
}

// TenantInviteCreate inserts one pending tenant user invite.
func (s *Store) TenantInviteCreate(ctx context.Context, ex Querier, in TenantInvite, now time.Time) error {
	if !tmemberUUIDLike(in.ID) || !tmemberUUIDLike(in.TenantID) {
		return errors.New("store: tenant invite requires uuid id and tenant id")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	metadata := in.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = ex.Exec(ctx, `INSERT INTO auth.tenant_user_invites
		(id, tenant_id, email, role, token_hash, status, invited_by,
		 expires_at, metadata_json, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, 'pending', $6, $7, CAST($8 AS jsonb), $9, $9)`,
		in.ID, in.TenantID, strings.ToLower(strings.TrimSpace(in.Email)),
		strings.ToLower(strings.TrimSpace(in.Role)), in.TokenHash,
		strings.TrimSpace(in.InvitedBy), in.ExpiresAt, string(raw), now)
	return err
}

// TenantInviteLoadByTokenHashForUpdate locks an invite by token hash.
func (s *Store) TenantInviteLoadByTokenHashForUpdate(ctx context.Context, q Querier, tokenHash string) (*TenantInvite, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil, nil
	}
	row := q.QueryRow(ctx, tenantInviteSelect+` WHERE token_hash = $1 FOR UPDATE`, tokenHash)
	out, err := scanTenantInvite(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantInviteLoadByIDForUpdate locks an invite by id.
func (s *Store) TenantInviteLoadByIDForUpdate(ctx context.Context, q Querier, id string) (*TenantInvite, error) {
	id = strings.TrimSpace(id)
	if !tmemberUUIDLike(id) {
		return nil, nil
	}
	row := q.QueryRow(ctx, tenantInviteSelect+` WHERE id = $1::uuid FOR UPDATE`, id)
	out, err := scanTenantInvite(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantInviteList lists every invite for one tenant newest first.
func (s *Store) TenantInviteList(ctx context.Context, q Querier, tenantID string) ([]TenantInvite, error) {
	tenantID = strings.TrimSpace(tenantID)
	if !tmemberUUIDLike(tenantID) {
		return []TenantInvite{}, nil
	}
	rows, err := q.Query(ctx, tenantInviteSelect+`
		WHERE tenant_id = $1::uuid ORDER BY created_at DESC, id DESC`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TenantInvite{}
	for rows.Next() {
		item, err := scanTenantInvite(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *item)
	}
	return out, rows.Err()
}

// TenantInviteFindByIdempotencyHash finds the invite created for an
// idempotency key hash within one tenant.
func (s *Store) TenantInviteFindByIdempotencyHash(ctx context.Context, q Querier, tenantID, keyHash string) (*TenantInvite, error) {
	tenantID, keyHash = strings.TrimSpace(tenantID), strings.TrimSpace(keyHash)
	if !tmemberUUIDLike(tenantID) || keyHash == "" {
		return nil, nil
	}
	row := q.QueryRow(ctx, tenantInviteSelect+`
		WHERE tenant_id = $1::uuid AND metadata_json->>'idempotency_key_hash' = $2
		ORDER BY created_at DESC, id DESC LIMIT 1`, tenantID, keyHash)
	out, err := scanTenantInvite(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantInviteFindPendingForEmail finds a live pending invite for the exact
// tenant + normalized email.
func (s *Store) TenantInviteFindPendingForEmail(ctx context.Context, q Querier, tenantID, email string, now time.Time) (*TenantInvite, error) {
	tenantID, email = strings.TrimSpace(tenantID), strings.ToLower(strings.TrimSpace(email))
	if !tmemberUUIDLike(tenantID) || email == "" {
		return nil, nil
	}
	row := q.QueryRow(ctx, tenantInviteSelect+`
		WHERE tenant_id = $1::uuid AND lower(email) = $2
			AND status = 'pending' AND expires_at > $3
		ORDER BY created_at DESC, id DESC LIMIT 1`, tenantID, email, now)
	out, err := scanTenantInvite(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// TenantInviteTenantExists reports whether tenantID is a live tenant.
func (s *Store) TenantInviteTenantExists(ctx context.Context, q Querier, tenantID string) (bool, error) {
	tenantID = strings.TrimSpace(tenantID)
	if !tmemberUUIDLike(tenantID) {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.tenants WHERE id = $1::uuid AND deleted_at IS NULL
	)`, tenantID).Scan(&ok)
	return ok, err
}

// TenantInviteActiveMemberForEmail reports whether the verified email
// identifier hash already belongs to an active tenant member in the tenant
// realm.
func (s *Store) TenantInviteActiveMemberForEmail(ctx context.Context, q Querier, tenantID, identifierHash string, now time.Time) (bool, error) {
	tenantID, identifierHash = strings.TrimSpace(tenantID), strings.TrimSpace(identifierHash)
	if !tmemberUUIDLike(tenantID) || identifierHash == "" {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.accounts a ON a.id = tm.account_id
			AND a.realm_id = app.realm_id AND a.principal_type = 'human'
			AND a.status = 'active' AND a.deleted_at IS NULL
		JOIN auth.account_identifiers ai ON ai.account_id = a.id
			AND ai.realm_id = a.realm_id AND ai.identifier_type = 'email'
			AND ai.normalized_hash = $2 AND ai.status = 'verified'
			AND ai.deleted_at IS NULL
		WHERE tm.tenant_id = $1::uuid AND tm.status = 'active'
			AND tm.deleted_at IS NULL AND tm.revoked_at IS NULL
			AND (tm.expires_at IS NULL OR tm.expires_at > $3)
	)`, tenantID, identifierHash, now).Scan(&ok)
	return ok, err
}

// TenantInviteAccountMatches verifies that accountID is an active human
// account in the tenant's application realm carrying the exact verified
// email identifier hash.
func (s *Store) TenantInviteAccountMatches(ctx context.Context, q Querier, tenantID, accountID, identifierHash string) (bool, error) {
	tenantID, accountID, identifierHash = strings.TrimSpace(tenantID), strings.TrimSpace(accountID), strings.TrimSpace(identifierHash)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) || identifierHash == "" {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id AND a.realm_id = ai.realm_id
			AND a.principal_type = 'human' AND a.status = 'active' AND a.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = $1::uuid AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id AND app.realm_id = a.realm_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		WHERE ai.account_id = $2::uuid AND ai.identifier_type = 'email'
			AND ai.normalized_hash = $3 AND ai.status = 'verified'
			AND ai.deleted_at IS NULL
	)`, tenantID, accountID, identifierHash).Scan(&ok)
	return ok, err
}

// TenantInviteAccept transitions a pending invite to accepted.
func (s *Store) TenantInviteAccept(ctx context.Context, ex Querier, id, acceptedBy string, now time.Time) error {
	if !tmemberUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.tenant_user_invites
		SET status = 'accepted', accepted_by = $2, accepted_at = $3, updated_at = $3
		WHERE id = $1::uuid AND status = 'pending'`, id, strings.TrimSpace(acceptedBy), now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// TenantInviteRevoke transitions a pending invite to revoked.
func (s *Store) TenantInviteRevoke(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	if !tmemberUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.tenant_user_invites
		SET status = 'revoked', revoked_at = $2, revoked_by = $3,
			revoked_reason = $4, updated_at = $2
		WHERE id = $1::uuid AND status = 'pending'`,
		id, now, strings.TrimSpace(actorID), strings.TrimSpace(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}

// TenantInviteExpire marks a pending expired invite as expired.
func (s *Store) TenantInviteExpire(ctx context.Context, ex Querier, id string, now time.Time) error {
	if !tmemberUUIDLike(id) {
		return pgx.ErrNoRows
	}
	_, err := ex.Exec(ctx, `UPDATE auth.tenant_user_invites
		SET status = 'expired', updated_at = $2
		WHERE id = $1::uuid AND status = 'pending'`, id, now)
	return err
}
