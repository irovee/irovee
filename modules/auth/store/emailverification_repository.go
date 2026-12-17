package store

// Email-verification repository queries ported from the legacy Auth
// email-verification flow. All queries stay in the repository layer;
// ceremony code calls these helpers and never issues SQL directly.
//
// Verification codes store only HMAC digests (never raw codes), carry
// explicit UUIDv7 ids, enforce single-use lifecycle transitions, and
// track attempt budgets. Email identifiers are matched on the carried
// normalized-hash construction (HashAccountIdentifier).

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/domain/verificationcode"
	"github.com/jackc/pgx/v5"
)

// EmailVerificationIdentifier is the account-identifier projection used
// by the authenticated resend and verify flows.
type EmailVerificationIdentifier struct {
	ID            string
	AccountID     string
	RealmID       string
	Status        string
	VerifiedAt    *time.Time
	AccountStatus string
}

// EmailVerificationApplicationContext is the server-resolved application
// scope for an email flow (never derived from client body selectors).
type EmailVerificationApplicationContext struct {
	ApplicationID string
	RealmID       string
	AppSlug       string
	TenantID      string
}

// EmailVerificationLookupIdentifier resolves an email identifier for an
// authenticated account. Only pending/verified live identifiers are
// eligible; the joined account must still exist.
func (s *Store) EmailVerificationLookupIdentifier(ctx context.Context, q Querier, realmID, accountID, normalizedHash string) (*EmailVerificationIdentifier, error) {
	if !tmemberUUIDLike(strings.TrimSpace(realmID)) || !tmemberUUIDLike(strings.TrimSpace(accountID)) || strings.TrimSpace(normalizedHash) == "" {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT ai.id::text AS "ID", ai.account_id::text AS "AccountID",
		ai.realm_id::text AS "RealmID", ai.status AS "Status", ai.verified_at AS "VerifiedAt",
		a.status AS "AccountStatus"
		FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id AND a.deleted_at IS NULL
		WHERE ai.realm_id = $1::uuid AND ai.account_id = $2::uuid
			AND ai.identifier_type = 'email' AND ai.normalized_hash = $3
			AND ai.status IN ('pending', 'verified') AND ai.deleted_at IS NULL
		LIMIT 1`, realmID, accountID, normalizedHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[EmailVerificationIdentifier])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// EmailVerificationLookupIdentifierByID locks an identifier row by id
// for the verification transition. Suspended/retired/deleted rows do
// not resolve.
func (s *Store) EmailVerificationLookupIdentifierByID(ctx context.Context, q Querier, id string) (*EmailVerificationIdentifier, error) {
	if !tmemberUUIDLike(strings.TrimSpace(id)) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT ai.id::text AS "ID", ai.account_id::text AS "AccountID",
		ai.realm_id::text AS "RealmID", ai.status AS "Status", ai.verified_at AS "VerifiedAt",
		a.status AS "AccountStatus"
		FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id AND a.deleted_at IS NULL
		WHERE ai.id = $1::uuid AND ai.identifier_type = 'email'
			AND ai.status IN ('pending', 'verified') AND ai.deleted_at IS NULL
		FOR UPDATE OF ai`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[EmailVerificationIdentifier])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// EmailVerificationInvalidateActiveCodes supersedes any live code for
// the account before a new resend is issued.
func (s *Store) EmailVerificationInvalidateActiveCodes(ctx context.Context, ex Querier, realmID, accountID, purpose string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.verification_codes
		SET status = 'invalidated', updated_at = $4
		WHERE realm_id = $1::uuid AND account_id = $2::uuid
			AND purpose = $3 AND status = 'active'`, realmID, accountID, purpose, now)
	return err
}

// EmailVerificationInsertCode inserts one explicit-id verification code
// row. The caller supplies the UUIDv7 id so the verification reference
// is durable before insert.
func (s *Store) EmailVerificationInsertCode(ctx context.Context, ex Querier, rec *verificationcode.VerificationCode) error {
	if rec == nil || !tmemberUUIDLike(rec.ID) || strings.TrimSpace(rec.CodeHash) == "" || strings.TrimSpace(rec.Destination) == "" {
		return fmt.Errorf("store: email verification code requires id, hash, and destination")
	}
	metadata := rec.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.verification_codes
		(id, application_id, realm_id, account_id, identifier_id, channel, destination,
		 purpose, code_hash, expires_at, status, attempt_count, metadata,
		 created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6, $7,
		 $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)`,
		rec.ID, rec.ApplicationID, rec.RealmID, rec.AccountID, rec.IdentifierID,
		rec.Channel, rec.Destination, rec.Purpose, rec.CodeHash, rec.ExpiresAt,
		rec.Status, rec.AttemptCount, metadata, rec.CreatedBy, rec.UpdatedBy,
		rec.CreatedAt, rec.UpdatedAt)
	return err
}

// EmailVerificationLockCodeByRef locks one verification code by its
// verification reference (row id), regardless of lifecycle state so
// replay can be reported distinctly from unknown references.
func (s *Store) EmailVerificationLockCodeByRef(ctx context.Context, q Querier, id string) (*verificationcode.VerificationCode, error) {
	if !tmemberUUIDLike(strings.TrimSpace(id)) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", application_id::text AS "ApplicationID",
		realm_id::text AS "RealmID", account_id::text AS "AccountID",
		identifier_id::text AS "IdentifierID", channel AS "Channel",
		destination AS "Destination", purpose AS "Purpose", code_hash AS "CodeHash",
		expires_at AS "ExpiresAt", consumed_at AS "ConsumedAt",
		COALESCE(metadata,'{}') AS "Metadata", status AS "Status",
		attempt_count AS "AttemptCount", deleted_at AS "DeletedAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.verification_codes WHERE id = $1::uuid AND deleted_at IS NULL
		FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[verificationcode.VerificationCode])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// EmailVerificationCountRecentCodes counts codes issued for an account
// since a cutoff; the resend rate-limit input.
func (s *Store) EmailVerificationCountRecentCodes(ctx context.Context, q Querier, realmID, accountID string, since time.Time) (int, error) {
	var n int
	err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.verification_codes
		WHERE realm_id = $1::uuid AND account_id = $2::uuid AND created_at >= $3`,
		realmID, accountID, since).Scan(&n)
	return n, err
}

// EmailVerificationRecordAttempt atomically increments a code's attempt
// budget and invalidates it when the budget is exhausted.
func (s *Store) EmailVerificationRecordAttempt(ctx context.Context, ex Querier, id string, maxAttempts int, now time.Time) (attempts int, invalidated bool, err error) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	err = ex.QueryRow(ctx, `UPDATE auth.verification_codes
		SET attempt_count = attempt_count + 1,
			status = CASE WHEN attempt_count + 1 >= $2 THEN 'invalidated' ELSE status END,
			updated_at = $3
		WHERE id = $1::uuid
		RETURNING attempt_count, status = 'invalidated'`, id, maxAttempts, now).Scan(&attempts, &invalidated)
	return attempts, invalidated, err
}

// EmailVerificationMarkIdentifierVerified marks the account identifier
// verified. It fails closed (ok=false) when the identifier changed,
// was suspended/retired, or no longer belongs to the account/realm.
func (s *Store) EmailVerificationMarkIdentifierVerified(ctx context.Context, ex Querier, realmID, accountID, identifierID string, now time.Time) (bool, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.account_identifiers
		SET status = 'verified', verified_at = $4, updated_at = $4
		WHERE id = $3::uuid AND account_id = $2::uuid AND realm_id = $1::uuid
			AND identifier_type = 'email' AND status IN ('pending', 'verified')
			AND deleted_at IS NULL`, realmID, accountID, identifierID, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// EmailVerificationResolveApplication resolves the active application
// context server-side from the authenticated realm/app claims (or the
// single active application in the realm when appID is empty). Ambiguous
// or inactive applications fail closed (nil, nil).
func (s *Store) EmailVerificationResolveApplication(ctx context.Context, q Querier, realmID, applicationID string) (*EmailVerificationApplicationContext, error) {
	realmID = strings.TrimSpace(realmID)
	applicationID = strings.TrimSpace(applicationID)
	if realmID != "" && !tmemberUUIDLike(realmID) {
		return nil, nil
	}
	if applicationID != "" && !tmemberUUIDLike(applicationID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
		app.slug AS "AppSlug", COALESCE(t.id::text, '') AS "TenantID"
		FROM auth.applications app
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		LEFT JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE app.status = 'active' AND app.deleted_at IS NULL
			AND ($1 = '' OR app.realm_id = $1::uuid)
			AND ($2 = '' OR app.id = $2::uuid)
		ORDER BY app.created_at ASC, app.id ASC
		LIMIT 2`, realmID, applicationID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EmailVerificationApplicationContext
	for rows.Next() {
		var r EmailVerificationApplicationContext
		if err := rows.Scan(&r.ApplicationID, &r.RealmID, &r.AppSlug, &r.TenantID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) != 1 {
		return nil, nil
	}
	return &out[0], nil
}

// EmailVerificationResolveTenantApplication resolves an active tenant's
// owning active application (and realm) without accepting a client
// supplied tenant selector (tenant comes from signed token claims).
func (s *Store) EmailVerificationResolveTenantApplication(ctx context.Context, q Querier, tenantID, realmID string) (*EmailVerificationApplicationContext, error) {
	tenantID = strings.TrimSpace(tenantID)
	realmID = strings.TrimSpace(realmID)
	if !tmemberUUIDLike(tenantID) {
		return nil, nil
	}
	if realmID != "" && !tmemberUUIDLike(realmID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
		app.slug AS "AppSlug", t.id::text AS "TenantID"
		FROM auth.tenants t
		JOIN auth.applications app ON app.id = t.app_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		WHERE t.id = $1::uuid AND t.active = true AND t.deleted_at IS NULL
			AND ($2 = '' OR app.realm_id = $2::uuid)
		LIMIT 2`, tenantID, realmID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []EmailVerificationApplicationContext
	for rows.Next() {
		var r EmailVerificationApplicationContext
		if err := rows.Scan(&r.ApplicationID, &r.RealmID, &r.AppSlug, &r.TenantID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) != 1 {
		return nil, nil
	}
	return &out[0], nil
}
