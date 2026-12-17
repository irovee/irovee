package store

// Mobile phone-OTP auth repository queries. Queries stay in the
// repository layer; ceremony code never issues SQL.
//
// mobile_codes carries only code_hash, epoch-second expiry/consumption,
// and jsonb metadata; attempt budgets are tracked in metadata
// (attempt_count) and exhaustion consumes the code fail-closed. Context
// resolution (verified phone identifier -> active tenant/application
// membership) never accepts client-supplied tenant/account authority.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/domain/mobilecode"
	"github.com/jackc/pgx/v5"
)

// MobileAuthPhoneAccount is one verified phone identifier joined to its
// account/realm projection.
type MobileAuthPhoneAccount struct {
	IdentifierID     string
	AccountID        string
	AccountStatus    string
	PrincipalType    string
	IdentifierStatus string
	RealmID          string
	VerifiedAt       *time.Time
}

// MobileAuthTenantContext is an active tenant membership resolved for
// an account.
type MobileAuthTenantContext struct {
	TenantID      string
	MembershipID  string
	ApplicationID string
	RealmID       string
	AppSlug       string
	TenantSlug    string
}

// MobileAuthApplicationContext is an active application membership
// resolved for an account.
type MobileAuthApplicationContext struct {
	ApplicationID string
	MembershipID  string
	RealmID       string
	AppSlug       string
}

// MobileAuthListPhoneAccounts lists live phone identifier rows for a
// normalized phone hash (any identifier status so callers can fail
// closed with the exact reason).
func (s *Store) MobileAuthListPhoneAccounts(ctx context.Context, q Querier, normalizedHash string) ([]MobileAuthPhoneAccount, error) {
	normalizedHash = strings.TrimSpace(normalizedHash)
	if normalizedHash == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT ai.id::text AS "IdentifierID",
		ai.account_id::text AS "AccountID", a.status AS "AccountStatus",
		a.principal_type AS "PrincipalType", ai.status AS "IdentifierStatus",
		ai.realm_id::text AS "RealmID", ai.verified_at AS "VerifiedAt"
		FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id AND a.deleted_at IS NULL
		WHERE ai.identifier_type = 'phone' AND ai.normalized_hash = $1
			AND ai.deleted_at IS NULL
		ORDER BY ai.created_at ASC, ai.id ASC`, normalizedHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MobileAuthPhoneAccount
	for rows.Next() {
		var r MobileAuthPhoneAccount
		if err := rows.Scan(&r.IdentifierID, &r.AccountID, &r.AccountStatus,
			&r.PrincipalType, &r.IdentifierStatus, &r.RealmID, &r.VerifiedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// MobileAuthListActiveTenantMemberships returns active tenant
// memberships (joined to live tenant/application/realm) for an account,
// optionally filtered to one signed-token tenant.
func (s *Store) MobileAuthListActiveTenantMemberships(ctx context.Context, q Querier, accountID, tenantID string, now time.Time) ([]MobileAuthTenantContext, error) {
	accountID = strings.TrimSpace(accountID)
	tenantID = strings.TrimSpace(tenantID)
	if !tmemberUUIDLike(accountID) {
		return nil, nil
	}
	if tenantID != "" && !tmemberUUIDLike(tenantID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT tm.tenant_id::text AS "TenantID", tm.id::text AS "MembershipID",
		app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
		app.slug AS "AppSlug", t.slug AS "TenantSlug"
		FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		WHERE tm.account_id = $1::uuid AND tm.status = 'active'
			AND tm.deleted_at IS NULL AND tm.revoked_at IS NULL
			AND (tm.expires_at IS NULL OR tm.expires_at > $3)
			AND ($2 = '' OR tm.tenant_id = $2::uuid)
		ORDER BY tm.created_at ASC, tm.id ASC
		LIMIT 3`, accountID, tenantID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MobileAuthTenantContext
	for rows.Next() {
		var r MobileAuthTenantContext
		if err := rows.Scan(&r.TenantID, &r.MembershipID, &r.ApplicationID,
			&r.RealmID, &r.AppSlug, &r.TenantSlug); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// MobileAuthListActiveApplicationMemberships returns active application
// memberships for an account, optionally constrained to the signed
// token's application/realm hints.
func (s *Store) MobileAuthListActiveApplicationMemberships(ctx context.Context, q Querier, accountID, applicationID, realmID string, now time.Time) ([]MobileAuthApplicationContext, error) {
	accountID = strings.TrimSpace(accountID)
	applicationID = strings.TrimSpace(applicationID)
	realmID = strings.TrimSpace(realmID)
	if !tmemberUUIDLike(accountID) {
		return nil, nil
	}
	if applicationID != "" && !tmemberUUIDLike(applicationID) {
		return nil, nil
	}
	if realmID != "" && !tmemberUUIDLike(realmID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT app.id::text AS "ApplicationID", am.id::text AS "MembershipID",
		app.realm_id::text AS "RealmID", app.slug AS "AppSlug"
		FROM auth.application_memberships am
		JOIN auth.applications app ON app.id = am.application_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		WHERE am.account_id = $1::uuid AND am.status = 'active'
			AND am.deleted_at IS NULL AND am.revoked_at IS NULL
			AND (am.expires_at IS NULL OR am.expires_at > $4)
			AND ($2 = '' OR app.id = $2::uuid)
			AND ($3 = '' OR app.realm_id = $3::uuid)
		ORDER BY am.created_at ASC, am.id ASC
		LIMIT 3`, accountID, applicationID, realmID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MobileAuthApplicationContext
	for rows.Next() {
		var r MobileAuthApplicationContext
		if err := rows.Scan(&r.ApplicationID, &r.MembershipID, &r.RealmID, &r.AppSlug); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// MobileAuthResolveClient validates an explicitly supplied public
// client id for the resolved application or resolves the application's
// ready mobile client (falling back to its first active enabled client).
func (s *Store) MobileAuthResolveClient(ctx context.Context, q Querier, applicationID, clientID string) (string, error) {
	applicationID = strings.TrimSpace(applicationID)
	clientID = strings.TrimSpace(clientID)
	if !tmemberUUIDLike(applicationID) {
		return "", nil
	}
	if clientID != "" {
		if !tmemberUUIDLike(clientID) {
			return "", nil
		}
		var id string
		err := q.QueryRow(ctx, `SELECT id::text FROM auth.clients
			WHERE id = $1::uuid AND application_id = $2::uuid
				AND disabled = false AND status = 'active'
			LIMIT 1`, clientID, applicationID).Scan(&id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return "", nil
			}
			return "", err
		}
		return id, nil
	}
	var id string
	err := q.QueryRow(ctx, `SELECT c.id::text
		FROM auth.app_identities ai
		JOIN auth.clients c ON c.id = ai.mobile_client_id AND c.application_id = ai.application_id
		WHERE ai.application_id = $1::uuid AND ai.status = 'ready'
			AND c.disabled = false AND c.status = 'active'
		ORDER BY ai.updated_at DESC, ai.id DESC
		LIMIT 1`, applicationID).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return "", err
	}
	err = q.QueryRow(ctx, `SELECT id::text FROM auth.clients
		WHERE application_id = $1::uuid AND disabled = false AND status = 'active'
		ORDER BY created_at ASC, id ASC LIMIT 1`, applicationID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

// MobileAuthInvalidateActiveCodes consumes any previously live code for
// the phone before a new OTP is issued.
func (s *Store) MobileAuthInvalidateActiveCodes(ctx context.Context, ex Querier, tenantID, clientID, phone string, nowEpoch int64) error {
	_, err := ex.Exec(ctx, `UPDATE auth.mobile_codes
		SET consumed_at = $4, updated_at = now()
		WHERE tenant_id = $1::uuid AND client_id = $2::uuid AND phone = $3
			AND (consumed_at IS NULL OR consumed_at = 0)`,
		tenantID, clientID, phone, nowEpoch)
	return err
}

// MobileAuthInsertCode inserts one explicit-id mobile code row with
// attempt metadata initialized to zero.
func (s *Store) MobileAuthInsertCode(ctx context.Context, ex Querier, rec *mobilecode.MobileCode) error {
	if rec == nil || !tmemberUUIDLike(rec.ID) || !tmemberUUIDLike(rec.TenantID) ||
		!tmemberUUIDLike(rec.ClientID) || strings.TrimSpace(rec.Phone) == "" ||
		strings.TrimSpace(rec.CodeHash) == "" {
		return fmt.Errorf("store: mobile code requires uuid ids, phone, and hash")
	}
	metadata := rec.Metadata
	if metadata == nil {
		metadata = map[string]any{"attempt_count": 0}
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.mobile_codes
		(id, tenant_id, client_id, user_id, phone, code_hash, expires_at,
		 consumed_at, metadata, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, NULLIF($4,'')::uuid, $5, $6, $7,
		 $8, $9, $10, $11, $12, $13)`,
		rec.ID, rec.TenantID, rec.ClientID, rec.UserID, rec.Phone, rec.CodeHash,
		rec.ExpiresAt, rec.ConsumedAt, metadata, rec.CreatedBy, rec.UpdatedBy,
		rec.CreatedAt, rec.UpdatedAt)
	return err
}

// MobileAuthLockLatestCodeForUpdate locks the newest code row for the
// (tenant, client, phone) triple regardless of lifecycle state so replay
// and lockout are distinguishable from unknown.
func (s *Store) MobileAuthLockLatestCodeForUpdate(ctx context.Context, q Querier, tenantID, clientID, phone string) (*mobilecode.MobileCode, error) {
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(clientID) || strings.TrimSpace(phone) == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", tenant_id::text AS "TenantID",
		client_id::text AS "ClientID", COALESCE(user_id::text,'') AS "UserID",
		phone AS "Phone", code_hash AS "CodeHash",
		COALESCE(expires_at,0) AS "ExpiresAt", COALESCE(consumed_at,0) AS "ConsumedAt",
		COALESCE(metadata,'{}') AS "Metadata",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.mobile_codes
		WHERE tenant_id = $1::uuid AND client_id = $2::uuid AND phone = $3
		ORDER BY CASE WHEN consumed_at IS NULL OR consumed_at = 0 THEN 0 ELSE 1 END,
			updated_at DESC, created_at DESC, id DESC
		LIMIT 1 FOR UPDATE`, tenantID, clientID, phone)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[mobilecode.MobileCode])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// MobileAuthCountRecentCodes counts codes sent since a cutoff (send
// rate-limit input).
func (s *Store) MobileAuthCountRecentCodes(ctx context.Context, q Querier, tenantID, clientID, phone string, since time.Time) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.mobile_codes
		WHERE tenant_id = $1::uuid AND client_id = $2::uuid AND phone = $3
			AND created_at >= $4`, tenantID, clientID, phone, since).Scan(&n)
	return n, err
}

// MobileAuthBumpAttempt atomically increments attempt_count metadata
// and consumes the code when the attempt budget is exhausted.
func (s *Store) MobileAuthBumpAttempt(ctx context.Context, ex Querier, id string, maxAttempts int, nowEpoch int64) (attempts int, locked bool, err error) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	err = ex.QueryRow(ctx, `UPDATE auth.mobile_codes
		SET metadata = jsonb_set(COALESCE(metadata, '{}'::jsonb), '{attempt_count}',
				to_jsonb(COALESCE((metadata->>'attempt_count')::int, 0) + 1), true),
			consumed_at = CASE
				WHEN COALESCE((metadata->>'attempt_count')::int, 0) + 1 >= $2 THEN $3
				ELSE consumed_at END,
			updated_at = now()
		WHERE id = $1::uuid
		RETURNING COALESCE((metadata->>'attempt_count')::int, 0)`,
		id, maxAttempts, nowEpoch).Scan(&attempts)
	if err != nil {
		return 0, false, err
	}
	return attempts, attempts >= maxAttempts, nil
}

// MobileAuthConsumeCode stamps consumption and updated_at.
func (s *Store) MobileAuthConsumeCode(ctx context.Context, ex Querier, id string, nowEpoch int64) error {
	_, err := ex.Exec(ctx, `UPDATE auth.mobile_codes
		SET consumed_at = $2, updated_at = now() WHERE id = $1::uuid`, id, nowEpoch)
	return err
}
