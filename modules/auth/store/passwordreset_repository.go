package store

// Password-reset repository queries ported from the legacy Auth
// recovery flow. Queries live here; ceremony code never issues SQL.
//
// Reset tokens are stored as HMAC digests with explicit UUIDv7 refs,
// expiry, attempt budgets, and single-use lifecycle state. Host
// resolution is exact-match server-side domain resolution (client
// bodies never carry tenant/account selectors). Password history and
// active policy rows are read/written here so the ceremony enforces
// reuse/length/complexity rules against persisted state.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/domain/passwordhistory"
	"github.com/irovee/irovee/modules/auth/domain/passwordpolicy"
	"github.com/irovee/irovee/modules/auth/domain/passwordresettoken"
	"github.com/jackc/pgx/v5"
)

// ErrPasswordResetContextAmbiguous means a request host matched more
// than one active application binding; the caller must fail closed.
var ErrPasswordResetContextAmbiguous = errors.New("store: password reset context ambiguous")

// PasswordResetHostContext is the server-resolved recovery context for
// one exact request host.
type PasswordResetHostContext struct {
	ApplicationID string
	RealmID       string
	AppSlug       string
	TenantID      string
	Host          string
}

// PasswordResetResolveHostContext resolves an exact active host binding
// (app identity domain or tenant domain). When the host has no explicit
// binding and exactly one active application exists in the deployment,
// that application is used; multiple/conflicting bindings fail closed.
func (s *Store) PasswordResetResolveHostContext(ctx context.Context, q Querier, host string) (*PasswordResetHostContext, error) {
	host = normalizeResetHost(host)
	if host == "" {
		return s.passwordResetDefaultContext(ctx, q)
	}
	rows, err := q.Query(ctx, `SELECT app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
		app.slug AS "AppSlug", COALESCE(t.id::text, '') AS "TenantID", d.hostname AS "Host"
		FROM auth.app_identity_domains d
		JOIN auth.applications app ON app.id = d.application_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		LEFT JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE lower(d.hostname) = $1 AND d.status = 'active'
		UNION ALL
		SELECT app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
			app.slug AS "AppSlug", t.id::text AS "TenantID", td.host AS "Host"
		FROM auth.tenant_domains td
		JOIN auth.tenants t ON t.id = td.tenant_ref_id
			AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.applications app ON app.id = t.app_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		WHERE lower(td.host) = $1 AND td.status = 'active'`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]PasswordResetHostContext{}
	for rows.Next() {
		var r PasswordResetHostContext
		if err := rows.Scan(&r.ApplicationID, &r.RealmID, &r.AppSlug, &r.TenantID, &r.Host); err != nil {
			return nil, err
		}
		key := r.ApplicationID + "|" + r.RealmID + "|" + r.TenantID
		seen[key] = r
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(seen) == 0 {
		return s.passwordResetDefaultContext(ctx, q)
	}
	if len(seen) > 1 {
		return nil, ErrPasswordResetContextAmbiguous
	}
	for _, r := range seen {
		out := r
		return &out, nil
	}
	return nil, nil
}

func (s *Store) passwordResetDefaultContext(ctx context.Context, q Querier) (*PasswordResetHostContext, error) {
	rows, err := q.Query(ctx, `SELECT app.id::text AS "ApplicationID", app.realm_id::text AS "RealmID",
		app.slug AS "AppSlug", COALESCE(t.id::text, '') AS "TenantID", '' AS "Host"
		FROM auth.applications app
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		LEFT JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE app.status = 'active' AND app.deleted_at IS NULL
		ORDER BY app.created_at ASC, app.id ASC
		LIMIT 2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PasswordResetHostContext
	for rows.Next() {
		var r PasswordResetHostContext
		if err := rows.Scan(&r.ApplicationID, &r.RealmID, &r.AppSlug, &r.TenantID, &r.Host); err != nil {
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

func normalizeResetHost(host string) string {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return ""
	}
	// Strip an optional port without accepting userinfo/paths/queries.
	if i := strings.LastIndex(host, ":"); i > 0 && strings.Count(host, ":") == 1 {
		host = host[:i]
	}
	if strings.ContainsAny(host, "/:@?#\\ \t\r\n") {
		return ""
	}
	return host
}

// PasswordResetActiveTenantForAccount returns the account's single
// active tenant membership tenant id, or empty when none/ambiguous.
func (s *Store) PasswordResetActiveTenantForAccount(ctx context.Context, q Querier, accountID string, now time.Time) (string, error) {
	accountID = strings.TrimSpace(accountID)
	if !tmemberUUIDLike(accountID) {
		return "", nil
	}
	rows, err := q.Query(ctx, `SELECT DISTINCT tm.tenant_id::text
		FROM auth.tenant_memberships tm
		JOIN auth.tenants t ON t.id = tm.tenant_id AND t.active = true AND t.deleted_at IS NULL
		WHERE tm.account_id = $1::uuid AND tm.status = 'active'
			AND tm.deleted_at IS NULL AND tm.revoked_at IS NULL
			AND (tm.expires_at IS NULL OR tm.expires_at > $2)
		LIMIT 2`, accountID, now)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return "", err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return "", err
	}
	if len(ids) != 1 {
		return "", nil
	}
	return ids[0], nil
}

// AnyActiveBlockedIdentifier reports any live identifier block covering
// the normalized hash across tenants. Used when a flow has no
// tenant-scoped context (never to bypass a known tenant block).
func (s *Store) AnyActiveBlockedIdentifier(ctx context.Context, q Querier, identifierType, identifierHash string, now time.Time) (bool, error) {
	var blocked bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.blocked_identifiers
		WHERE identifier_type = $1 AND identifier_hash = $2
			AND unblocked_at IS NULL
			AND (blocked_until IS NULL OR blocked_until > $3)
	)`, identifierType, identifierHash, now).Scan(&blocked)
	return blocked, err
}

// PasswordResetInvalidateActiveTokens supersedes any live reset token
// for the account before a new one is issued.
func (s *Store) PasswordResetInvalidateActiveTokens(ctx context.Context, ex Querier, realmID, accountID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.password_reset_tokens
		SET status = 'invalidated', updated_at = $3
		WHERE realm_id = $1::uuid AND account_id = $2::uuid AND status = 'active'`,
		realmID, accountID, now)
	return err
}

// PasswordResetInsertToken inserts one explicit-id reset token row with
// its recovery host retained in metadata_json.
func (s *Store) PasswordResetInsertToken(ctx context.Context, ex Querier, id, applicationID, realmID, accountID, email, tokenHash, recoveryHost string, expiresAt, now time.Time) error {
	if !tmemberUUIDLike(id) || !tmemberUUIDLike(applicationID) || !tmemberUUIDLike(realmID) || !tmemberUUIDLike(accountID) {
		return errors.New("store: password reset token requires uuid ids")
	}
	if strings.TrimSpace(tokenHash) == "" || strings.TrimSpace(email) == "" {
		return errors.New("store: password reset token requires hash and email")
	}
	metadata, err := json.Marshal(map[string]any{"recovery_host": strings.ToLower(strings.TrimSpace(recoveryHost))})
	if err != nil {
		return err
	}
	_, err = ex.Exec(ctx, `INSERT INTO auth.password_reset_tokens
		(id, application_id, realm_id, account_id, email, token_hash, status,
		 expires_at, attempt_count, metadata_json, created_by, updated_by,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, 'active',
		 $7, 0, $8, 'password_reset', 'password_reset', $9, $9)`,
		id, applicationID, realmID, accountID, strings.ToLower(strings.TrimSpace(email)),
		tokenHash, expiresAt, string(metadata), now)
	return err
}

// PasswordResetLockTokenByRef locks one reset token by its ref id
// regardless of status so replay can be distinguished from unknown.
func (s *Store) PasswordResetLockTokenByRef(ctx context.Context, q Querier, id string) (*passwordresettoken.PasswordResetToken, error) {
	if !tmemberUUIDLike(strings.TrimSpace(id)) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", application_id::text AS "ApplicationID",
		realm_id::text AS "RealmID", account_id::text AS "AccountID", email AS "Email",
		token_hash AS "TokenHash", status AS "Status", expires_at AS "ExpiresAt",
		consumed_at AS "ConsumedAt", attempt_count AS "AttemptCount",
		COALESCE(metadata_json,'{}') AS "MetadataJson",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.password_reset_tokens WHERE id = $1::uuid
		FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[passwordresettoken.PasswordResetToken])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// PasswordResetRecordAttempt atomically increments a reset token's
// attempt budget and invalidates it at the threshold.
func (s *Store) PasswordResetRecordAttempt(ctx context.Context, ex Querier, id string, maxAttempts int, now time.Time) (attempts int, invalidated bool, err error) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}
	err = ex.QueryRow(ctx, `UPDATE auth.password_reset_tokens
		SET attempt_count = attempt_count + 1,
			status = CASE WHEN attempt_count + 1 >= $2 THEN 'invalidated' ELSE status END,
			updated_at = $3
		WHERE id = $1::uuid
		RETURNING attempt_count, status = 'invalidated'`, id, maxAttempts, now).Scan(&attempts, &invalidated)
	return attempts, invalidated, err
}

// PasswordResetActivePolicy loads the tenant's active password policy
// row, or nil when none is configured.
func (s *Store) PasswordResetActivePolicy(ctx context.Context, q Querier, tenantID string) (*passwordpolicy.PasswordPolicy, error) {
	tenantID = strings.TrimSpace(tenantID)
	if !tmemberUUIDLike(tenantID) {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		breached_password_detection_enabled AS "BreachedPasswordDetectionEnabled",
		connection_id::text AS "ConnectionID",
		dictionary_check_enabled AS "DictionaryCheckEnabled",
		lockout_duration_seconds AS "LockoutDurationSeconds",
		lockout_threshold AS "LockoutThreshold",
		COALESCE(maximum_age_days,0) AS "MaximumAgeDays",
		maximum_length AS "MaximumLength",
		minimum_age_minutes AS "MinimumAgeMinutes",
		minimum_length AS "MinimumLength",
		password_history_count AS "PasswordHistoryCount",
		personal_data_check_enabled AS "PersonalDataCheckEnabled",
		require_lowercase AS "RequireLowercase",
		require_number AS "RequireNumber",
		require_symbol AS "RequireSymbol",
		require_uppercase AS "RequireUppercase",
		status AS "Status", tenant_id::text AS "TenantID", version AS "Version",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.password_policies
		WHERE tenant_id = $1::uuid AND status = 'active'
		ORDER BY updated_at DESC, created_at DESC, id DESC
		LIMIT 1`, tenantID)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[passwordpolicy.PasswordPolicy])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// PasswordResetRecentHistory returns the most recent stored password
// hashes for an account under its tenant scope.
func (s *Store) PasswordResetRecentHistory(ctx context.Context, q Querier, tenantID, accountID string, limit int) ([]passwordhistory.PasswordHistory, error) {
	tenantID = strings.TrimSpace(tenantID)
	accountID = strings.TrimSpace(accountID)
	if !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) || limit <= 0 {
		return nil, nil
	}
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", tenant_id::text AS "TenantID",
		user_id::text AS "UserID", password_hash AS "PasswordHash",
		algorithm AS "Algorithm", expires_at AS "ExpiresAt",
		created_at AS "CreatedAt"
		FROM auth.password_history
		WHERE tenant_id = $1::uuid AND user_id = $2::uuid
		ORDER BY created_at DESC, id DESC
		LIMIT $3`, tenantID, accountID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]passwordhistory.PasswordHistory, 0, limit)
	for rows.Next() {
		var rec passwordhistory.PasswordHistory
		if err := rows.Scan(&rec.ID, &rec.TenantID, &rec.UserID, &rec.PasswordHash,
			&rec.Algorithm, &rec.ExpiresAt, &rec.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// PasswordResetInsertHistory inserts one explicit-id password history
// row (tenant scope is required by the legacy schema).
func (s *Store) PasswordResetInsertHistory(ctx context.Context, ex Querier, id, tenantID, accountID, passwordHash string, now time.Time) error {
	if !tmemberUUIDLike(id) || !tmemberUUIDLike(tenantID) || !tmemberUUIDLike(accountID) {
		return errors.New("store: password history requires uuid ids")
	}
	if strings.TrimSpace(passwordHash) == "" {
		return errors.New("store: password history requires hash")
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.password_history
		(id, tenant_id, user_id, password_hash, algorithm, created_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'argon2id-v19', $5)`,
		id, tenantID, accountID, passwordHash, now)
	return err
}

// PasswordResetCreatePasswordAuthenticator creates an active password
// authenticator when an account has none yet (first-credential recovery).
func (s *Store) PasswordResetCreatePasswordAuthenticator(ctx context.Context, ex Querier, id, accountID, realmID, secretHash string, now time.Time) error {
	if !tmemberUUIDLike(id) || !tmemberUUIDLike(accountID) || !tmemberUUIDLike(realmID) {
		return errors.New("store: password authenticator requires uuid ids")
	}
	if strings.TrimSpace(secretHash) == "" {
		return errors.New("store: password authenticator requires hash")
	}
	_, err := ex.Exec(ctx, `INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, profile_version, realm_id, secret_hash,
		 status, created_by, updated_by, force_change_required, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, 'password', 'v1', $3::uuid, $4,
		 'active', $2::uuid, $2::uuid, false, $5, $5)`,
		id, accountID, realmID, secretHash, now)
	return err
}

// PasswordResetMarkAccountReset clears failure/lockout state and bumps
// the account security version after a successful password reset.
func (s *Store) PasswordResetMarkAccountReset(ctx context.Context, ex Querier, accountID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.accounts
		SET failed_attempts = 0, locked_until = NULL, last_failed_at = NULL,
			security_version = security_version + 1, updated_at = $2
		WHERE id = $1::uuid`, accountID, now)
	return err
}

// PasswordResetRevokeSessionsAndTokens revokes every live session,
// refresh token, and refresh family for the account in the realm.
func (s *Store) PasswordResetRevokeSessionsAndTokens(ctx context.Context, ex Querier, realmID, accountID string, now time.Time) error {
	if !tmemberUUIDLike(realmID) || !tmemberUUIDLike(accountID) {
		return nil
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens
		SET status = 'revoked', revoked_at = $3, revocation_reason = 'password_reset',
			updated_at = $3
		WHERE realm_id = $1::uuid AND account_id = $2::uuid AND revoked_at IS NULL`,
		realmID, accountID, now); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.sessions
		SET status = 'revoked', revoked_at = $3, revoked_reason = 'password_reset',
			updated_at = $3
		WHERE realm_id = $1::uuid AND account_id = $2::uuid AND revoked_at IS NULL`,
		realmID, accountID, now); err != nil {
		return err
	}
	_, err := ex.Exec(ctx, `UPDATE auth.refresh_families
		SET status = 'revoked', revoked_at = $3, updated_at = $3
		WHERE realm_id = $1::uuid AND account_id = $2::uuid AND revoked_at IS NULL`,
		realmID, accountID, now)
	return err
}
