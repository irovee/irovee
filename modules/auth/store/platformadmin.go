package store

// Pilot platform-administration persistence: platform administrator invites
// and memberships. Every query lives in the repository layer; ceremony code
// calls these helpers inside one auth transaction.
//
// Schema notes:
//   - platform_memberships.principal_type is constrained to
//     ('user', 'service_client'); human accounts use 'user'.
//   - platform_admin_invites carries the HMAC token hash, expiry, and
//     pending/accepted/revoked/expired lifecycle state.

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type PlatformAdminInvite struct {
	ID            string
	Email         string
	TokenHash     string
	Status        string
	InvitedBy     string
	AcceptedBy    string
	ExpiresAt     time.Time
	AcceptedAt    *time.Time
	RevokedAt     *time.Time
	RevokedBy     string
	RevokedReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type PlatformAdminMembership struct {
	ID            string
	PrincipalType string
	PrincipalID   string
	Email         string
	Status        string
	CreatedAt     time.Time
	ActivatedAt   *time.Time
	RevokedAt     *time.Time
	RevokedBy     string
	RevokedReason string
	UpdatedAt     time.Time
}

func padminUUIDLike(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func padminNewUUIDv7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("store: platform admin uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

const platformAdminInviteSelect = `SELECT id::text, email, token_hash, status,
	invited_by, COALESCE(accepted_by, ''), expires_at, accepted_at, revoked_at,
	COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''), created_at, updated_at
	FROM auth.platform_admin_invites`

func scanPlatformAdminInvite(rows pgx.Rows) (*PlatformAdminInvite, error) {
	if !rows.Next() {
		return nil, rows.Err()
	}
	var out PlatformAdminInvite
	if err := rows.Scan(&out.ID, &out.Email, &out.TokenHash, &out.Status,
		&out.InvitedBy, &out.AcceptedBy, &out.ExpiresAt, &out.AcceptedAt,
		&out.RevokedAt, &out.RevokedBy, &out.RevokedReason,
		&out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// PlatformAdminListInvites lists every platform admin invite newest first.
func (s *Store) PlatformAdminListInvites(ctx context.Context, q Querier) ([]PlatformAdminInvite, error) {
	rows, err := q.Query(ctx, platformAdminInviteSelect+` ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PlatformAdminInvite{}
	for rows.Next() {
		var item PlatformAdminInvite
		if err := rows.Scan(&item.ID, &item.Email, &item.TokenHash, &item.Status,
			&item.InvitedBy, &item.AcceptedBy, &item.ExpiresAt, &item.AcceptedAt,
			&item.RevokedAt, &item.RevokedBy, &item.RevokedReason,
			&item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// PlatformAdminListMemberships lists every platform membership newest first.
func (s *Store) PlatformAdminListMemberships(ctx context.Context, q Querier) ([]PlatformAdminMembership, error) {
	rows, err := q.Query(ctx, `SELECT id::text, principal_type, principal_id::text,
		COALESCE(email, ''), status, created_at, activated_at, revoked_at,
		COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''), updated_at
		FROM auth.platform_memberships ORDER BY created_at DESC, id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PlatformAdminMembership{}
	for rows.Next() {
		var item PlatformAdminMembership
		if err := rows.Scan(&item.ID, &item.PrincipalType, &item.PrincipalID,
			&item.Email, &item.Status, &item.CreatedAt, &item.ActivatedAt,
			&item.RevokedAt, &item.RevokedBy, &item.RevokedReason, &item.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// PlatformAdminCreateInvite inserts one pending platform admin invite.
func (s *Store) PlatformAdminCreateInvite(ctx context.Context, ex Querier, in PlatformAdminInvite, now time.Time) error {
	if !padminUUIDLike(in.ID) {
		return errors.New("store: platform admin invite requires a uuid id")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.platform_admin_invites
		(id, email, token_hash, status, invited_by, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, 'pending', $4, $5, $6, $6)`,
		in.ID, strings.ToLower(strings.TrimSpace(in.Email)), in.TokenHash,
		in.InvitedBy, in.ExpiresAt, now)
	return err
}

// PlatformAdminLoadInviteByTokenHashForUpdate locks an invite by token hash.
func (s *Store) PlatformAdminLoadInviteByTokenHashForUpdate(ctx context.Context, q Querier, tokenHash string) (*PlatformAdminInvite, error) {
	tokenHash = strings.TrimSpace(tokenHash)
	if tokenHash == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, platformAdminInviteSelect+` WHERE token_hash = $1 FOR UPDATE`, tokenHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPlatformAdminInvite(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// PlatformAdminLoadInviteByIDForUpdate locks an invite by id.
func (s *Store) PlatformAdminLoadInviteByIDForUpdate(ctx context.Context, q Querier, id string) (*PlatformAdminInvite, error) {
	id = strings.TrimSpace(id)
	if !padminUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, platformAdminInviteSelect+` WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out, err := scanPlatformAdminInvite(rows)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return out, err
}

// PlatformAdminAcceptInvite transitions a pending invite to accepted.
func (s *Store) PlatformAdminAcceptInvite(ctx context.Context, ex Querier, id, acceptedBy string, now time.Time) error {
	if !padminUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.platform_admin_invites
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

// PlatformAdminRevokeInvite transitions a pending invite to revoked.
func (s *Store) PlatformAdminRevokeInvite(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	if !padminUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.platform_admin_invites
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

// PlatformAdminExpireInvite marks a pending expired invite as expired.
func (s *Store) PlatformAdminExpireInvite(ctx context.Context, ex Querier, id string, now time.Time) error {
	if !padminUUIDLike(id) {
		return pgx.ErrNoRows
	}
	_, err := ex.Exec(ctx, `UPDATE auth.platform_admin_invites
		SET status = 'expired', updated_at = $2
		WHERE id = $1::uuid AND status = 'pending'`, id, now)
	return err
}

// PlatformAdminAccountHasVerifiedEmail reports whether accountID is an
// active, non-deleted human account carrying a verified email identifier
// matching identifierHash in its own realm.
func (s *Store) PlatformAdminAccountHasVerifiedEmail(ctx context.Context, q Querier, accountID, identifierHash string) (bool, error) {
	accountID, identifierHash = strings.TrimSpace(accountID), strings.TrimSpace(identifierHash)
	if !padminUUIDLike(accountID) || identifierHash == "" {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.account_identifiers identifier
		JOIN auth.accounts account ON account.id = identifier.account_id
			AND account.realm_id = identifier.realm_id
			AND account.principal_type = 'human'
			AND account.status = 'active' AND account.deleted_at IS NULL
		WHERE identifier.account_id = $1::uuid AND identifier.identifier_type = 'email'
			AND identifier.normalized_hash = $2 AND identifier.status = 'verified'
			AND identifier.deleted_at IS NULL
	)`, accountID, identifierHash).Scan(&ok)
	return ok, err
}

// PlatformAdminAccountIsActiveHuman reports whether accountID is an active,
// non-deleted human account.
func (s *Store) PlatformAdminAccountIsActiveHuman(ctx context.Context, q Querier, accountID string) (bool, error) {
	accountID = strings.TrimSpace(accountID)
	if !padminUUIDLike(accountID) {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.accounts
		WHERE id = $1::uuid AND principal_type = 'human'
			AND status = 'active' AND deleted_at IS NULL
	)`, accountID).Scan(&ok)
	return ok, err
}

// PlatformAdminHasActiveUserMembership reports whether accountID holds a
// live platform membership with the schema-valid 'user' principal type.
func (s *Store) PlatformAdminHasActiveUserMembership(ctx context.Context, q Querier, accountID string) (bool, error) {
	accountID = strings.TrimSpace(accountID)
	if !padminUUIDLike(accountID) {
		return false, nil
	}
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.platform_memberships
		WHERE principal_id = $1::uuid AND principal_type = 'user'
			AND status = 'active' AND revoked_at IS NULL
	)`, accountID).Scan(&ok)
	return ok, err
}

func (s *Store) loadActivePlatformAdminMembership(ctx context.Context, q Querier, principalType, principalID string) (*PlatformAdminMembership, error) {
	rows, err := q.Query(ctx, `SELECT id::text, principal_type, principal_id::text,
		COALESCE(email, ''), status, created_at, activated_at, revoked_at,
		COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''), updated_at
		FROM auth.platform_memberships
		WHERE principal_type = $1 AND principal_id = $2::uuid AND status = 'active'
		ORDER BY created_at DESC, id DESC LIMIT 1`, principalType, principalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, errors.New("store: platform membership not created")
	}
	var out PlatformAdminMembership
	if err := rows.Scan(&out.ID, &out.PrincipalType, &out.PrincipalID,
		&out.Email, &out.Status, &out.CreatedAt, &out.ActivatedAt,
		&out.RevokedAt, &out.RevokedBy, &out.RevokedReason, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// PlatformAdminUpsertActiveMembership reactivates an existing non-active
// membership for (principal_type, principal_id) when no active row exists,
// or inserts a new active membership. Only the schema-valid 'user' principal
// type is accepted for human platform administrators.
func (s *Store) PlatformAdminUpsertActiveMembership(ctx context.Context, ex Querier, principalType, principalID, email, actorID string, now time.Time) (*PlatformAdminMembership, error) {
	principalType = strings.TrimSpace(principalType)
	principalID = strings.TrimSpace(principalID)
	email = strings.ToLower(strings.TrimSpace(email))
	actorID = strings.TrimSpace(actorID)
	if principalType != "user" {
		return nil, fmt.Errorf("store: unsupported platform membership principal type %q", principalType)
	}
	if !padminUUIDLike(principalID) {
		return nil, errors.New("store: platform membership requires a uuid principal id")
	}
	var existingID string
	err := ex.QueryRow(ctx, `SELECT id::text FROM auth.platform_memberships
		WHERE principal_type = $1 AND principal_id = $2::uuid AND status = 'active'
		FOR UPDATE`, principalType, principalID).Scan(&existingID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if errors.Is(err, pgx.ErrNoRows) {
		tag, err := ex.Exec(ctx, `UPDATE auth.platform_memberships
			SET status = 'active', email = $3, activated_at = $4,
				revoked_at = NULL, revoked_by = NULL, revoked_reason = NULL,
				updated_at = $4, updated_by = $5
			WHERE id = (
				SELECT id FROM auth.platform_memberships
				WHERE principal_type = $1 AND principal_id = $2::uuid AND status <> 'active'
				ORDER BY created_at DESC, id DESC LIMIT 1
			)`, principalType, principalID, email, now, actorID)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			id, err := padminNewUUIDv7(now)
			if err != nil {
				return nil, err
			}
			if _, err := ex.Exec(ctx, `INSERT INTO auth.platform_memberships
				(id, principal_type, principal_id, email, status, activated_at,
				 created_at, updated_at, created_by, updated_by)
				VALUES ($1::uuid, $2, $3::uuid, $4, 'active', $5, $5, $5, $6, $6)`,
				id, principalType, principalID, email, now, actorID); err != nil {
				return nil, err
			}
		}
	}
	return s.loadActivePlatformAdminMembership(ctx, ex, principalType, principalID)
}

// PlatformAdminLoadMembershipForUpdate locks one platform membership by id.
func (s *Store) PlatformAdminLoadMembershipForUpdate(ctx context.Context, q Querier, id string) (*PlatformAdminMembership, error) {
	id = strings.TrimSpace(id)
	if !padminUUIDLike(id) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text, principal_type, principal_id::text,
		COALESCE(email, ''), status, created_at, activated_at, revoked_at,
		COALESCE(revoked_by, ''), COALESCE(revoked_reason, ''), updated_at
		FROM auth.platform_memberships WHERE id = $1::uuid FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	}
	var out PlatformAdminMembership
	if err := rows.Scan(&out.ID, &out.PrincipalType, &out.PrincipalID,
		&out.Email, &out.Status, &out.CreatedAt, &out.ActivatedAt,
		&out.RevokedAt, &out.RevokedBy, &out.RevokedReason, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, rows.Err()
}

// PlatformAdminRevokeMembership transitions a membership to revoked. Repeat
// revocations are idempotent and preserve the original revocation evidence.
func (s *Store) PlatformAdminRevokeMembership(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	if !padminUUIDLike(id) {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.platform_memberships
		SET status = 'revoked',
			revoked_at = COALESCE(revoked_at, $2),
			revoked_by = COALESCE(revoked_by, $3),
			revoked_reason = COALESCE(NULLIF(revoked_reason, ''), $4),
			updated_at = $2, updated_by = $3
		WHERE id = $1::uuid`,
		id, now, strings.TrimSpace(actorID), strings.TrimSpace(reason))
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return pgx.ErrNoRows
	}
	return nil
}
