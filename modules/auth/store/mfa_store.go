package store

// Wave-3b MFA + WebAuthn store queries. All tenant-scoped reads and
// writes resolve tenant authority from the caller (token context) and
// join auth.tenant_memberships so a missing/revoked membership fails
// closed. Queries stay in the repository layer; ceremony code never
// issues SQL directly.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// MFAAuthContext is the resolved auth scope for a tenant member.
type MFAAuthContext struct {
	RealmID       string
	ApplicationID string
}

// MFAAuthenticator is the safe persistence projection for one
// auth.authenticators row plus its tenant (from membership join).
type MFAAuthenticator struct {
	ID                  string
	TenantID            string
	AccountID           string
	AuthenticatorType   string
	CredentialIDHash    string
	EncryptedMaterial   string
	KeyReference        string
	LastUsedAt          *time.Time
	ProfileVersion      string
	RealmID             string
	SecretHash          string
	Status              string
	CreatedBy           string
	UpdatedBy           string
	DeletedAt           *time.Time
	ForceChangeRequired bool
	ExpiresAt           *time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// MFAChallenge is one auth.authentication_challenges row scoped to a
// tenant through the owning tenant/application join.
type MFAChallenge struct {
	ID                string
	TenantID          string
	RealmID           string
	ApplicationID     string
	AccountID         string
	SubjectRef        string
	CeremonyKind      string
	ChallengeHash     string
	BindingDigest     string
	EncryptedMaterial string
	Status            string
	AssuranceLevel    string
	AttemptCount      int
	ExpiresAt         time.Time
	ConsumedAt        *time.Time
	VerifiedAt        *time.Time
	StepUpExpiresAt   *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

// PasskeyChallengeRow is the locked challenge row used by the passkey
// ceremony consume step.
type PasskeyChallengeRow struct {
	ID                string
	TenantID          string
	AccountID         string
	CeremonyKind      string
	BindingDigest     string
	EncryptedMaterial string
	ExpiresAt         time.Time
	ConsumedAt        *time.Time
	AttemptCount      int
}

// MFAPolicyRow mirrors auth.mfa_policies.
type MFAPolicyRow struct {
	ID                 string
	TenantID           string
	Required           bool
	AllowedFactorsJSON string
	StepUpActionsJSON  string
	CreatedBy          string
	UpdatedBy          string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

// ResolveMFAAuthContext resolves an active tenant membership + account
// into its (realm, application) scope. Any missing/inactive/deleted
// link fails closed (ok=false).
func (s *Store) ResolveMFAAuthContext(ctx context.Context, q Querier, tenantID, accountID string) (*MFAAuthContext, bool, error) {
	if tenantID == "" || accountID == "" {
		return nil, false, nil
	}
	var out MFAAuthContext
	err := q.QueryRow(ctx, `SELECT app.realm_id::text, app.id::text
		FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.accounts a ON a.id = tm.account_id AND a.realm_id = app.realm_id
			AND a.status = 'active' AND a.deleted_at IS NULL
		WHERE tm.tenant_id = $1::uuid AND tm.account_id = $2::uuid
			AND tm.status = 'active' AND tm.deleted_at IS NULL
		LIMIT 1`, tenantID, accountID).Scan(&out.RealmID, &out.ApplicationID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &out, true, nil
}

// ResolveTenantApplicationContext resolves an active tenant + active
// application without requiring a membership (discoverable passkey
// login challenge creation still requires a live tenant context).
func (s *Store) ResolveTenantApplicationContext(ctx context.Context, q Querier, tenantID string) (*MFAAuthContext, bool, error) {
	if tenantID == "" {
		return nil, false, nil
	}
	var out MFAAuthContext
	err := q.QueryRow(ctx, `SELECT app.realm_id::text, app.id::text
		FROM auth.tenants t
		JOIN auth.applications app ON app.id = t.app_id AND app.status = 'active' AND app.deleted_at IS NULL
		WHERE t.id = $1::uuid AND t.active = true AND t.deleted_at IS NULL
		LIMIT 1`, tenantID).Scan(&out.RealmID, &out.ApplicationID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &out, true, nil
}

// CountMFAAuthenticators counts non-deleted authenticators for a
// tenant member filtered by kinds/statuses. Empty statuses means any.
func (s *Store) CountMFAAuthenticators(ctx context.Context, q Querier, tenantID, accountID string, kinds, statuses []string) (int, error) {
	if tenantID == "" || accountID == "" || len(kinds) == 0 {
		return 0, nil
	}
	var n int
	err := q.QueryRow(ctx, `SELECT COUNT(*)
		FROM auth.authenticators au
		JOIN auth.tenant_memberships tm ON tm.account_id = au.account_id
			AND tm.tenant_id = $1::uuid AND tm.status = 'active' AND tm.deleted_at IS NULL
		WHERE au.account_id = $2::uuid AND au.authenticator_type = ANY($3)
			AND au.deleted_at IS NULL
			AND (COALESCE(cardinality($4::text[]),0) = 0 OR au.status = ANY($4))`,
		tenantID, accountID, kinds, statuses).Scan(&n)
	return n, err
}

// CreateMFAAuthenticator inserts one explicit-id authenticator row.
func (s *Store) CreateMFAAuthenticator(ctx context.Context, ex Querier, rec *MFAAuthenticator) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, credential_id_hash, encrypted_material,
		 expires_at, key_reference, last_used_at, profile_version, realm_id, secret_hash,
		 status, created_by, updated_by, deleted_at, force_change_required, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, NULLIF($4,''), NULLIF($5,''),
		 $6, NULLIF($7,''), $8, $9, $10::uuid, NULLIF($11,''),
		 $12, $13::uuid, $14::uuid, $15, $16, $17, $18)`,
		rec.ID, rec.AccountID, rec.AuthenticatorType, rec.CredentialIDHash, rec.EncryptedMaterial,
		rec.ExpiresAt, rec.KeyReference, rec.LastUsedAt, rec.ProfileVersion, rec.RealmID, rec.SecretHash,
		rec.Status, rec.CreatedBy, rec.UpdatedBy, rec.DeletedAt, rec.ForceChangeRequired, rec.CreatedAt, rec.UpdatedAt)
	return err
}

const mfaAuthenticatorSelect = `SELECT au.id::text, tm.tenant_id::text, au.account_id::text,
	au.authenticator_type, COALESCE(au.credential_id_hash,''), COALESCE(au.encrypted_material,''),
	COALESCE(au.key_reference,''), au.last_used_at, au.profile_version, au.realm_id::text,
	COALESCE(au.secret_hash,''), au.status, COALESCE(au.created_by::text,''),
	COALESCE(au.updated_by::text,''), au.deleted_at, au.force_change_required,
	au.expires_at, au.created_at, au.updated_at
	FROM auth.authenticators au
	JOIN auth.tenant_memberships tm ON tm.account_id = au.account_id
		AND tm.tenant_id = $1::uuid AND tm.status = 'active' AND tm.deleted_at IS NULL`

func scanMFAAuthenticator(rows pgx.Rows) (*MFAAuthenticator, error) {
	var r MFAAuthenticator
	err := rows.Scan(&r.ID, &r.TenantID, &r.AccountID, &r.AuthenticatorType,
		&r.CredentialIDHash, &r.EncryptedMaterial, &r.KeyReference, &r.LastUsedAt,
		&r.ProfileVersion, &r.RealmID, &r.SecretHash, &r.Status, &r.CreatedBy,
		&r.UpdatedBy, &r.DeletedAt, &r.ForceChangeRequired, &r.ExpiresAt,
		&r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &r, nil
}

func (s *Store) collectMFAAuthenticators(ctx context.Context, q Querier, sql string, args ...any) ([]MFAAuthenticator, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]MFAAuthenticator, 0)
	for rows.Next() {
		r, err := scanMFAAuthenticator(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// ListMFAAuthenticators lists a tenant member's non-deleted
// authenticators filtered by kinds/statuses (empty filters = all).
func (s *Store) ListMFAAuthenticators(ctx context.Context, q Querier, tenantID, accountID string, kinds, statuses []string) ([]MFAAuthenticator, error) {
	if tenantID == "" || accountID == "" {
		return nil, nil
	}
	sql := mfaAuthenticatorSelect + `
		WHERE au.account_id = $2::uuid AND au.deleted_at IS NULL
		AND (COALESCE(cardinality($3::text[]),0) = 0 OR au.authenticator_type = ANY($3))
		AND (COALESCE(cardinality($4::text[]),0) = 0 OR au.status = ANY($4))
		ORDER BY au.created_at DESC`
	return s.collectMFAAuthenticators(ctx, q, sql, tenantID, accountID, kinds, statuses)
}

// LookupMFAAuthenticator resolves one tenant-scoped authenticator by id
// for an account, optionally filtered by kinds/statuses.
func (s *Store) LookupMFAAuthenticator(ctx context.Context, q Querier, tenantID, accountID, id string, kinds, statuses []string) (*MFAAuthenticator, bool, error) {
	if tenantID == "" || id == "" {
		return nil, false, nil
	}
	sql := mfaAuthenticatorSelect + `
		WHERE au.id = $2::uuid AND au.deleted_at IS NULL
		AND ($3 = '' OR au.account_id = $3::uuid)
		AND (COALESCE(cardinality($4::text[]),0) = 0 OR au.authenticator_type = ANY($4))
		AND (COALESCE(cardinality($5::text[]),0) = 0 OR au.status = ANY($5))
		LIMIT 1`
	rows, err := q.Query(ctx, sql, tenantID, id, accountID, kinds, statuses)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	rec, err := scanMFAAuthenticator(rows)
	if err != nil {
		return nil, false, err
	}
	return rec, true, rows.Err()
}

// UpdateMFAAuthenticatorMaterial persists a rotated sealed material
// payload (TOTP last-used step / display name, passkey counter /
// nickname) and optionally marks a pending TOTP factor active + used.
func (s *Store) UpdateMFAAuthenticatorMaterial(ctx context.Context, ex Querier, id, encryptedMaterial string, markUsed, activate bool, now time.Time) (int64, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authenticators SET encrypted_material = $2,
		last_used_at = CASE WHEN $3 THEN $4 ELSE last_used_at END,
		status = CASE WHEN $5 AND status = 'pending' THEN 'active' ELSE status END,
		updated_at = $4
		WHERE id = $1::uuid AND deleted_at IS NULL`, id, encryptedMaterial, markUsed, now, activate)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// SetMFAAuthenticatorStatus transitions a tenant-scoped authenticator
// to a new status (revoke/suspend) and stamps actor/time.
func (s *Store) SetMFAAuthenticatorStatus(ctx context.Context, ex Querier, tenantID, accountID, id string, kinds []string, fromStatuses []string, status, actorID string, now time.Time) (int64, error) {
	if tenantID == "" || id == "" {
		return 0, nil
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.authenticators au SET status = $4,
		updated_by = COALESCE(NULLIF($5,'')::uuid, au.updated_by), updated_at = $6
		WHERE au.id = $1::uuid AND au.deleted_at IS NULL
		AND ($2 = '' OR au.account_id = $2::uuid)
		AND (COALESCE(cardinality($7::text[]),0) = 0 OR au.authenticator_type = ANY($7))
		AND (COALESCE(cardinality($8::text[]),0) = 0 OR au.status = ANY($8))
		AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
			WHERE tm.tenant_id = $3::uuid AND tm.account_id = au.account_id
			AND tm.status = 'active' AND tm.deleted_at IS NULL)`,
		id, accountID, tenantID, status, actorID, now, kinds, fromStatuses)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// UpdateMFAAuthenticatorDisplay persists a renamed TOTP payload.
func (s *Store) UpdateMFAAuthenticatorDisplay(ctx context.Context, ex Querier, tenantID, accountID, id string, kinds []string, encryptedMaterial, actorID string, now time.Time) (int64, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authenticators au SET encrypted_material = $4,
		updated_by = COALESCE(NULLIF($5,'')::uuid, au.updated_by), updated_at = $6
		WHERE au.id = $1::uuid AND au.deleted_at IS NULL
		AND au.account_id = $2::uuid AND au.status = 'active'
		AND (COALESCE(cardinality($7::text[]),0) = 0 OR au.authenticator_type = ANY($7))
		AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
			WHERE tm.tenant_id = $3::uuid AND tm.account_id = au.account_id
			AND tm.status = 'active' AND tm.deleted_at IS NULL)`,
		id, accountID, tenantID, encryptedMaterial, actorID, now, kinds)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ConsumeMFARecoveryCode atomically retires an active recovery code.
// RowsAffected == 0 means it was already consumed or belongs elsewhere.
func (s *Store) ConsumeMFARecoveryCode(ctx context.Context, ex Querier, id string, now time.Time) (bool, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authenticators SET status = 'retired',
		last_used_at = $2, updated_at = $2
		WHERE id = $1::uuid AND authenticator_type = 'recovery'
		AND status = 'active' AND deleted_at IS NULL`, id, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// RevokeActiveMFARecoveryCodes revokes all active recovery codes for a
// tenant member before re-issuing a fresh set.
func (s *Store) RevokeActiveMFARecoveryCodes(ctx context.Context, ex Querier, tenantID, accountID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authenticators au SET status = 'revoked', updated_at = $3
		WHERE au.account_id = $2::uuid AND au.authenticator_type = 'recovery'
		AND au.status = 'active' AND au.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
			WHERE tm.tenant_id = $1::uuid AND tm.account_id = au.account_id
			AND tm.status = 'active' AND tm.deleted_at IS NULL)`, tenantID, accountID, now)
	return err
}

// CreateMFAChallenge inserts an authentication challenge row.
func (s *Store) CreateMFAChallenge(ctx context.Context, ex Querier, ch *MFAChallenge) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.authentication_challenges
		(id, realm_id, application_id, account_id, purpose, ceremony_kind, challenge_hash,
		 subject_ref, binding_digest, encrypted_material, status, attempt_count, expires_at,
		 created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, NULLIF($4,'')::uuid, 'mfa', $5, $6,
		 NULLIF($7,''), NULLIF($8,''), NULLIF($9,''), $10, $11, $12,
		 NULLIF($13,''), NULLIF($13,''), $14, $14)`,
		ch.ID, ch.RealmID, ch.ApplicationID, ch.AccountID, ch.CeremonyKind, ch.ChallengeHash,
		ch.SubjectRef, ch.BindingDigest, ch.EncryptedMaterial, ch.Status, ch.AttemptCount, ch.ExpiresAt,
		ch.AccountID, ch.CreatedAt)
	return err
}

// CreatePasskeyChallenge is CreateMFAChallenge with explicit realm and
// application IDs (the passkey flow resolves them separately).
func (s *Store) CreatePasskeyChallenge(ctx context.Context, ex Querier, id, realmID, applicationID, accountID, ceremonyKind, challengeHash, bindingDigest, encryptedMaterial, actorID string, expiresAt, now time.Time) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.authentication_challenges
		(id, realm_id, application_id, account_id, purpose, ceremony_kind, challenge_hash,
		 subject_ref, binding_digest, encrypted_material, status, attempt_count, expires_at,
		 created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, NULLIF($4,'')::uuid, 'passkey', $5, $6,
		 NULL, NULLIF($7,''), NULLIF($8,''), 'pending', 0, $9,
		 NULLIF($10,''), NULLIF($10,''), $11, $11)`,
		id, realmID, applicationID, accountID, ceremonyKind, challengeHash, bindingDigest,
		encryptedMaterial, expiresAt, actorID, now)
	return err
}

// LoadPendingMFAChallengeForUpdate locks the latest pending MFA
// challenge for the tenant member, optionally narrowed by id/factor.
func (s *Store) LoadPendingMFAChallengeForUpdate(ctx context.Context, tx Querier, tenantID, accountID, challengeID, factorID string) (*MFAChallenge, bool, error) {
	rows, err := tx.Query(ctx, `SELECT ac.id::text, t.id::text, ac.account_id::text,
		COALESCE(ac.subject_ref,''), ac.ceremony_kind, ac.challenge_hash,
		COALESCE(ac.binding_digest,''), COALESCE(ac.encrypted_material,''), ac.status,
		ac.assurance_level, ac.attempt_count, ac.expires_at, ac.consumed_at,
		ac.verified_at, ac.step_up_expires_at, ac.created_at, ac.updated_at
		FROM auth.authentication_challenges ac
		JOIN auth.tenants t ON t.app_id = ac.application_id AND t.id = $1::uuid
			AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.tenant_memberships tm ON tm.tenant_id = t.id AND tm.account_id = ac.account_id
			AND tm.status = 'active' AND tm.deleted_at IS NULL
		WHERE ac.account_id = $2::uuid AND ac.purpose = 'mfa'
			AND ac.status = 'pending' AND ac.deleted_at IS NULL
			AND ($3 = '' OR ac.id = $3::uuid)
			AND ($4 = '' OR ac.subject_ref = $4)
		ORDER BY ac.created_at DESC LIMIT 1 FOR UPDATE OF ac`, tenantID, accountID, challengeID, factorID)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	var c MFAChallenge
	if err := rows.Scan(&c.ID, &c.TenantID, &c.AccountID, &c.SubjectRef, &c.CeremonyKind,
		&c.ChallengeHash, &c.BindingDigest, &c.EncryptedMaterial, &c.Status,
		&c.AssuranceLevel, &c.AttemptCount, &c.ExpiresAt, &c.ConsumedAt,
		&c.VerifiedAt, &c.StepUpExpiresAt, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, false, err
	}
	return &c, true, rows.Err()
}

// LoadPasskeyChallengeForUpdate locks a pending passkey challenge.
func (s *Store) LoadPasskeyChallengeForUpdate(ctx context.Context, tx Querier, tenantID, id string) (*PasskeyChallengeRow, bool, error) {
	rows, err := tx.Query(ctx, `SELECT ac.id::text, t.id::text, COALESCE(ac.account_id::text,''),
		ac.ceremony_kind, COALESCE(ac.binding_digest,''), COALESCE(ac.encrypted_material,''),
		ac.expires_at, ac.consumed_at, ac.attempt_count
		FROM auth.authentication_challenges ac
		JOIN auth.tenants t ON t.app_id = ac.application_id AND t.id = $1::uuid
			AND t.active = true AND t.deleted_at IS NULL
		WHERE ac.id = $2::uuid AND ac.purpose = 'passkey'
			AND ac.status = 'pending' AND ac.deleted_at IS NULL
		LIMIT 1 FOR UPDATE OF ac`, tenantID, id)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	var c PasskeyChallengeRow
	if err := rows.Scan(&c.ID, &c.TenantID, &c.AccountID, &c.CeremonyKind, &c.BindingDigest,
		&c.EncryptedMaterial, &c.ExpiresAt, &c.ConsumedAt, &c.AttemptCount); err != nil {
		return nil, false, err
	}
	return &c, true, rows.Err()
}

// MarkPasskeyChallengeConsumed atomically consumes a pending passkey
// challenge (rows affected = 0 means a concurrent consumer won).
func (s *Store) MarkPasskeyChallengeConsumed(ctx context.Context, ex Querier, id string, now time.Time) (int64, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges SET status = 'consumed',
		consumed_at = $2, attempt_count = attempt_count + 1, updated_at = $2
		WHERE id = $1::uuid AND purpose = 'passkey' AND status = 'pending' AND consumed_at IS NULL`, id, now)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ExpireMFAChallenge marks a pending MFA challenge expired.
func (s *Store) ExpireMFAChallenge(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges SET status = 'expired', updated_at = $2
		WHERE id = $1::uuid AND purpose = 'mfa'`, id, now)
	return err
}

// FailMFAChallenge marks a pending MFA challenge failed.
func (s *Store) FailMFAChallenge(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges SET status = 'failed', updated_at = $2
		WHERE id = $1::uuid AND purpose = 'mfa'`, id, now)
	return err
}

// IncrementMFAChallengeAttempt bumps the failed attempt counter.
func (s *Store) IncrementMFAChallengeAttempt(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges
		SET attempt_count = attempt_count + 1, updated_at = $2
		WHERE id = $1::uuid AND purpose = 'mfa'`, id, now)
	return err
}

// VerifyMFAChallenge marks an MFA challenge consumed/verified with its
// assurance level and step-up expiry.
func (s *Store) VerifyMFAChallenge(ctx context.Context, ex Querier, id, level string, verifiedAt, stepUpExpiresAt time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges SET status = 'consumed',
		verified_at = $2, consumed_at = $2, assurance_level = $3,
		step_up_expires_at = $4, updated_at = $2
		WHERE id = $1::uuid AND purpose = 'mfa' AND status = 'pending'`,
		id, verifiedAt, level, stepUpExpiresAt)
	return err
}

// InvalidateVerifiedMFAChallenges revokes consumed step-up proofs when
// a factor is revoked/reset.
func (s *Store) InvalidateVerifiedMFAChallenges(ctx context.Context, ex Querier, tenantID, accountID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authentication_challenges ac SET status = 'revoked', updated_at = $3
		WHERE ac.account_id = $2::uuid AND ac.purpose = 'mfa' AND ac.status = 'consumed'
			AND ac.deleted_at IS NULL
			AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
				WHERE tm.tenant_id = $1::uuid AND tm.account_id = ac.account_id
				AND tm.status = 'active' AND tm.deleted_at IS NULL)`, tenantID, accountID, now)
	return err
}

// HasFreshMFAStepUp reports whether a tenant member holds an unexpired
// verified MFA challenge.
func (s *Store) HasFreshMFAStepUp(ctx context.Context, q Querier, tenantID, accountID string, now time.Time) (bool, error) {
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.authentication_challenges ac
		WHERE ac.account_id = $2::uuid AND ac.purpose = 'mfa' AND ac.status = 'consumed'
			AND ac.deleted_at IS NULL AND ac.step_up_expires_at IS NOT NULL
			AND ac.step_up_expires_at > $3
			AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
				WHERE tm.tenant_id = $1::uuid AND tm.account_id = ac.account_id
				AND tm.status = 'active' AND tm.deleted_at IS NULL)
		LIMIT 1`, tenantID, accountID, now).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// LoadMFAPolicy resolves the tenant MFA policy.
func (s *Store) LoadMFAPolicy(ctx context.Context, q Querier, tenantID string) (*MFAPolicyRow, bool, error) {
	if tenantID == "" {
		return nil, false, nil
	}
	var p MFAPolicyRow
	err := q.QueryRow(ctx, `SELECT id::text, tenant_id::text, required, allowed_factors_json,
		step_up_actions_json, COALESCE(created_by,''), COALESCE(updated_by,''), created_at, updated_at
		FROM auth.mfa_policies WHERE tenant_id = $1::uuid`, tenantID).Scan(
		&p.ID, &p.TenantID, &p.Required, &p.AllowedFactorsJSON, &p.StepUpActionsJSON,
		&p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &p, true, nil
}

// UpsertMFAPolicy creates or updates the tenant MFA policy atomically
// and returns the persisted projection.
func (s *Store) UpsertMFAPolicy(ctx context.Context, ex Querier, p *MFAPolicyRow) error {
	rows, err := ex.Query(ctx, `INSERT INTO auth.mfa_policies
		(id, tenant_id, required, allowed_factors_json, step_up_actions_json,
		 created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $6, $7, $7)
		ON CONFLICT (tenant_id) DO UPDATE SET
			required = EXCLUDED.required,
			allowed_factors_json = EXCLUDED.allowed_factors_json,
			step_up_actions_json = EXCLUDED.step_up_actions_json,
			updated_by = EXCLUDED.updated_by,
			updated_at = EXCLUDED.updated_at
		RETURNING id::text, tenant_id::text, required, allowed_factors_json,
			step_up_actions_json, COALESCE(created_by,''), COALESCE(updated_by,''),
			created_at, updated_at`,
		p.ID, p.TenantID, p.Required, p.AllowedFactorsJSON, p.StepUpActionsJSON,
		p.UpdatedBy, p.UpdatedAt)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		return rows.Err()
	}
	if err := rows.Scan(&p.ID, &p.TenantID, &p.Required, &p.AllowedFactorsJSON,
		&p.StepUpActionsJSON, &p.CreatedBy, &p.UpdatedBy, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return err
	}
	return rows.Err()
}

// HasActiveLoginAttemptLockout checks wave-2 login_attempts state for a
// live lockout on the tenant/identifier pair.
func (s *Store) HasActiveLoginAttemptLockout(ctx context.Context, q Querier, tenantID, emailHash string, now time.Time) (bool, error) {
	if tenantID == "" || emailHash == "" {
		return false, nil
	}
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.login_attempts
		WHERE tenant_id = $1::uuid AND email_hash = $2
			AND locked_until IS NOT NULL AND locked_until > $3
		LIMIT 1`, tenantID, emailHash, now).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// LockPasskeyCredentialIDHash serializes duplicate-credential checks for
// the duration of the caller transaction (advisory xact lock).
func (s *Store) LockPasskeyCredentialIDHash(ctx context.Context, q Querier, credentialIDHash string) error {
	_, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, credentialIDHash)
	return err
}

// PasskeyCredentialExists reports whether a credential id hash is
// already bound to any non-deleted passkey authenticator (global check:
// credential ids must be unique across accounts).
func (s *Store) PasskeyCredentialExists(ctx context.Context, q Querier, credentialIDHash string) (bool, error) {
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.authenticators
		WHERE credential_id_hash = $1 AND authenticator_type = 'passkey'
			AND deleted_at IS NULL LIMIT 1`, credentialIDHash).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// LookupPasskeyByCredentialHash resolves an active passkey credential
// for a live tenant member/account.
func (s *Store) LookupPasskeyByCredentialHash(ctx context.Context, q Querier, tenantID, credentialIDHash string) (*MFAAuthenticator, bool, error) {
	if tenantID == "" || credentialIDHash == "" {
		return nil, false, nil
	}
	rows, err := q.Query(ctx, `SELECT au.id::text, t.id::text, au.account_id::text,
		au.authenticator_type, COALESCE(au.credential_id_hash,''), COALESCE(au.encrypted_material,''),
		COALESCE(au.key_reference,''), au.last_used_at, au.profile_version, au.realm_id::text,
		COALESCE(au.secret_hash,''), au.status, COALESCE(au.created_by::text,''),
		COALESCE(au.updated_by::text,''), au.deleted_at, au.force_change_required,
		au.expires_at, au.created_at, au.updated_at
		FROM auth.authenticators au
		JOIN auth.tenant_memberships tm ON tm.account_id = au.account_id
			AND tm.tenant_id = $1::uuid AND tm.status = 'active' AND tm.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.accounts a ON a.id = au.account_id AND a.status = 'active' AND a.deleted_at IS NULL
		WHERE au.authenticator_type = 'passkey' AND au.credential_id_hash = $2
			AND au.status = 'active' AND au.deleted_at IS NULL
		LIMIT 1`, tenantID, credentialIDHash)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, false, rows.Err()
	}
	rec, err := scanMFAAuthenticator(rows)
	if err != nil {
		return nil, false, err
	}
	return rec, true, rows.Err()
}

// UpdatePasskeyCredentialMaterial persists updated sign count, flags,
// last_used_at for an active tenant-scoped passkey.
func (s *Store) UpdatePasskeyCredentialMaterial(ctx context.Context, ex Querier, tenantID, accountID, id, encryptedMaterial string, now time.Time) (int64, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authenticators au SET encrypted_material = $4,
		last_used_at = $5, updated_by = $2::uuid, updated_at = $5
		WHERE au.id = $1::uuid AND au.account_id = $2::uuid
		AND au.authenticator_type = 'passkey' AND au.status = 'active' AND au.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM auth.tenant_memberships tm
			WHERE tm.tenant_id = $3::uuid AND tm.account_id = au.account_id
			AND tm.status = 'active' AND tm.deleted_at IS NULL)`,
		id, accountID, tenantID, encryptedMaterial, now)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}
