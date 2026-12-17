package store

// Hand-written repository queries for the login ceremonies. Generated
// files (*.gen.go) own bulk List/Create; this file owns the targeted
// lookups and state transitions ceremonies need (by-hash, by-account,
// consume/revoke paths). Queries stay in the repository layer —
// ceremony code calls these, never SQL directly.
//
// Every SELECT aliases columns to exact Go field names (AS "Field")
// and COALESCEs nullable scalars: pgx struct mapping is name-based,
// and NULL never reaches a non-pointer Go value.

import (
	"context"
	"time"

	accountdef "github.com/irovee/irovee/modules/auth/domain/account"
	authenticatordef "github.com/irovee/irovee/modules/auth/domain/authenticator"
	mobilecodedef "github.com/irovee/irovee/modules/auth/domain/mobilecode"
	passwordresettokendef "github.com/irovee/irovee/modules/auth/domain/passwordresettoken"
	refreshtokendef "github.com/irovee/irovee/modules/auth/domain/refreshtoken"
	sessiondef "github.com/irovee/irovee/modules/auth/domain/session"
	verificationcodedef "github.com/irovee/irovee/modules/auth/domain/verificationcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// LookupAccount returns one account by id, or nil (no error) when absent.
func (s *Store) LookupAccount(ctx context.Context, q Querier, id string) (*accountdef.Account, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		authorization_version AS "AuthorizationVersion", created_by::text AS "CreatedBy",
		updated_by::text AS "UpdatedBy", deleted_at AS "DeletedAt",
		COALESCE(display_name_encrypted,'') AS "DisplayNameEncrypted",
		failed_attempts AS "FailedAttempts", first_authenticated_at AS "FirstAuthenticatedAt",
		last_authenticated_at AS "LastAuthenticatedAt", last_failed_at AS "LastFailedAt",
		locked_until AS "LockedUntil", principal_type AS "PrincipalType",
		realm_id::text AS "RealmID", security_version AS "SecurityVersion",
		status AS "Status", created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.accounts WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	acc, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[accountdef.Account])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return acc, nil
}

// LookupActivePasswordAuthenticator returns the account's usable password
// credential: type password, status active, not expired, not soft-deleted.
func (s *Store) LookupActivePasswordAuthenticator(ctx context.Context, q Querier, accountID string) (*authenticatordef.Authenticator, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", account_id::text AS "AccountID",
		authenticator_type AS "AuthenticatorType",
		COALESCE(credential_id_hash,'') AS "CredentialIDHash",
		COALESCE(encrypted_material,'') AS "EncryptedMaterial",
		expires_at AS "ExpiresAt", COALESCE(key_reference,'') AS "KeyReference",
		last_used_at AS "LastUsedAt", profile_version AS "ProfileVersion",
		realm_id::text AS "RealmID", COALESCE(secret_hash,'') AS "SecretHash",
		status AS "Status", created_by::text AS "CreatedBy", updated_by::text AS "UpdatedBy",
		deleted_at AS "DeletedAt", force_change_required AS "ForceChangeRequired",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.authenticators
		WHERE account_id = $1::uuid AND authenticator_type = 'password' AND status = 'active'
		AND deleted_at IS NULL AND (expires_at IS NULL OR expires_at > now())
		ORDER BY created_at DESC LIMIT 1`, accountID)
	if err != nil {
		return nil, err
	}
	authn, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[authenticatordef.Authenticator])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return authn, nil
}

// MarkAuthenticatorUsed stamps last_used_at after a successful verification.
func (s *Store) MarkAuthenticatorUsed(ctx context.Context, ex Querier, id string, at time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authenticators SET last_used_at = $2, updated_at = $2 WHERE id = $1::uuid`, id, at)
	return err
}

// RecordAccountFailure increments failed attempts; locks the account when
// failures reach the threshold within a live lock window.
func (s *Store) RecordAccountFailure(ctx context.Context, ex Querier, id string, now time.Time, threshold int, lockFor time.Duration) (locked bool, err error) {
	var failed int
	var lockedUntil *time.Time
	err = ex.QueryRow(ctx, `UPDATE auth.accounts SET failed_attempts = failed_attempts + 1,
		last_failed_at = $2, updated_at = $2,
		locked_until = CASE WHEN failed_attempts + 1 >= $3 THEN $4 ELSE locked_until END
		WHERE id = $1::uuid RETURNING failed_attempts, locked_until`, id, now, threshold, now.Add(lockFor)).Scan(&failed, &lockedUntil)
	if err != nil {
		return false, err
	}
	return lockedUntil != nil && now.Before(*lockedUntil), nil
}

// ResetAccountFailures clears the failure counters after a good login.
func (s *Store) ResetAccountFailures(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.accounts SET failed_attempts = 0, locked_until = NULL,
		last_authenticated_at = $2, updated_at = $2 WHERE id = $1::uuid`, id, now)
	return err
}

// UpdateAuthenticatorSecret rotates a password credential and clears the
// force-change flag in the same write.
func (s *Store) UpdateAuthenticatorSecret(ctx context.Context, ex Querier, id, secretHash string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.authenticators SET secret_hash = $2, force_change_required = false,
		updated_at = $3 WHERE id = $1::uuid`, id, secretHash, now)
	return err
}

// LookupSessionByHash resolves a bearer session token hash to its row.
func (s *Store) LookupSessionByHash(ctx context.Context, q Querier, sessionHash string) (*sessiondef.Session, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		COALESCE(tenant_id::text,'') AS "TenantID", COALESCE(user_id::text,'') AS "UserID",
		COALESCE(client_id::text,'') AS "ClientID", COALESCE(ip_address,'') AS "IPAddress",
		COALESCE(user_agent,'') AS "UserAgent", expires_at AS "ExpiresAt",
		revoked_at AS "RevokedAt", session_hash AS "SessionHash", status AS "Status",
		COALESCE(mfa_level,'') AS "MFALevel", mfa_verified_at AS "MFAVerifiedAt",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		COALESCE(connection_id::text,'') AS "ConnectionID",
		COALESCE(organization_id::text,'') AS "OrganizationID",
		authentication_time AS "AuthenticationTime", last_activity_at AS "LastActivityAt",
		idle_expires_at AS "IdleExpiresAt", absolute_expires_at AS "AbsoluteExpiresAt",
		COALESCE(acr,'') AS "ACR", COALESCE(amr,'{}') AS "AMR",
		COALESCE(ip_hash,'') AS "IPHash", COALESCE(user_agent_hash,'') AS "UserAgentHash",
		credentials_version AS "CredentialsVersion", account_id::text AS "AccountID",
		application_id::text AS "ApplicationID", assurance_level AS "AssuranceLevel",
		COALESCE(auth_methods,'[]') AS "AuthMethods", auth_time AS "AuthTime",
		context_type AS "ContextType", last_seen_at AS "LastSeenAt",
		COALESCE(membership_id::text,'') AS "MembershipID",
		COALESCE(application_membership_id::text,'') AS "ApplicationMembershipID",
		realm_id::text AS "RealmID", deleted_at AS "DeletedAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.sessions WHERE session_hash = $1 AND deleted_at IS NULL`, sessionHash)
	if err != nil {
		return nil, err
	}
	sess, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[sessiondef.Session])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return sess, nil
}

// RevokeSession marks one session revoked with a reason.
func (s *Store) RevokeSession(ctx context.Context, ex Querier, id, reason string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.sessions SET status = 'revoked', revoked_at = $2,
		revoked_reason = $3, updated_at = $2 WHERE id = $1::uuid`, id, now, reason)
	return err
}

// TouchSession updates last-seen/activity on a validated session.
func (s *Store) TouchSession(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.sessions SET last_seen_at = $2, last_activity_at = $2,
		updated_at = $2 WHERE id = $1::uuid`, id, now)
	return err
}

// LookupRefreshTokenByHash resolves a bearer refresh token hash.
func (s *Store) LookupRefreshTokenByHash(ctx context.Context, q Querier, tokenHash string) (*refreshtokendef.RefreshToken, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		COALESCE(tenant_id::text,'') AS "TenantID", client_id::text AS "ClientID",
		token_hash AS "TokenHash", COALESCE(scope,'') AS "Scope",
		expires_at AS "ExpiresAt", revoked_at AS "RevokedAt",
		COALESCE(audience,'') AS "Audience", subject_type AS "SubjectType",
		COALESCE(subject_id::text,'') AS "SubjectID", COALESCE(session_id::text,'') AS "SessionID",
		refresh_family_id::text AS "RefreshFamilyID", status AS "Status",
		COALESCE(mfa_level,'') AS "MFALevel", issued_at AS "IssuedAt",
		consumed_at AS "ConsumedAt", reuse_detected_at AS "ReuseDetectedAt",
		COALESCE(replaced_by_token_id::text,'') AS "ReplacedByTokenID",
		COALESCE(parent_token_id::text,'') AS "ParentTokenID",
		generation AS "Generation", absolute_expires_at AS "AbsoluteExpiresAt",
		idle_expires_at AS "IdleExpiresAt", last_used_at AS "LastUsedAt",
		COALESCE(last_used_ip_hash,'') AS "LastUsedIPHash",
		COALESCE(sender_constraint_type,'') AS "SenderConstraintType",
		COALESCE(sender_constraint_value_hash,'') AS "SenderConstraintValueHash",
		COALESCE(revocation_reason,'') AS "RevocationReason",
		account_id::text AS "AccountID", application_id::text AS "ApplicationID",
		assurance_level AS "AssuranceLevel", authorization_version AS "AuthorizationVersion",
		context_type AS "ContextType", COALESCE(membership_id::text,'') AS "MembershipID",
		COALESCE(application_membership_id::text,'') AS "ApplicationMembershipID",
		realm_id::text AS "RealmID", deleted_at AS "DeletedAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.refresh_tokens WHERE token_hash = $1 AND deleted_at IS NULL`, tokenHash)
	if err != nil {
		return nil, err
	}
	tok, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[refreshtokendef.RefreshToken])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return tok, nil
}

// ConsumeRefreshToken marks a refresh token consumed and links its replacement.
func (s *Store) ConsumeRefreshToken(ctx context.Context, ex Querier, id, replacementID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET status = 'consumed', consumed_at = $2,
		replaced_by_token_id = $3::uuid, updated_at = $2 WHERE id = $1::uuid`, id, now, replacementID)
	return err
}

// FlagRefreshReuse marks a consumed token presented again (replay attack
// signal) and revokes its whole family plus the affected sessions.
//
// Carried reference parity (modules/auth refreshtoken_repo): every
// non-revoked family token is revoked — consumed ones included, so a
// stolen chain cannot be resumed from any link — and all live sessions
// bound to the token's (realm, account, application, client) scope go
// down with it, not just the single bound session. The presented token
// keeps reuse_detected_at as the forensic marker.
func (s *Store) FlagRefreshReuse(ctx context.Context, ex Querier, tokenID string, now time.Time) error {
	var realmID, accountID, applicationID, clientID, sessionID string
	if err := ex.QueryRow(ctx, `SELECT COALESCE(realm_id::text,''),
		COALESCE(account_id::text,''), COALESCE(application_id::text,''),
		COALESCE(client_id::text,''), COALESCE(session_id::text,'')
		FROM auth.refresh_tokens WHERE id = $1::uuid`,
		tokenID).Scan(&realmID, &accountID, &applicationID, &clientID, &sessionID); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET status = 'revoked',
		revocation_reason = 'family_reuse', revoked_at = $2, updated_at = $2
		WHERE refresh_family_id = (SELECT refresh_family_id FROM auth.refresh_tokens WHERE id = $1::uuid)
		AND status <> 'revoked'`, tokenID, now); err != nil {
		return err
	}
	if _, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET reuse_detected_at = $2,
		revocation_reason = 'reuse_detected', updated_at = $2 WHERE id = $1::uuid`, tokenID, now); err != nil {
		return err
	}
	// NOTE: auth.refresh_families rows are deliberately untouched:
	// nothing in the carried reference writes them on rotation or
	// reuse, and the minimal 0001 schema does not carry the table.
	// Family revocation lives at token level (above), which is the
	// cutover-relevant behavior.
	if _, err := ex.Exec(ctx, `UPDATE auth.sessions SET status = 'revoked', revoked_at = $1,
		revoked_reason = 'refresh_reuse', updated_at = $1
		WHERE revoked_at IS NULL
		AND realm_id = $2::uuid AND account_id = $3::uuid
		AND application_id = $4::uuid AND client_id = $5::uuid`,
		now, realmID, accountID, applicationID, clientID); err != nil {
		return err
	}
	// The bound session is inside the scope above, but revoke it by
	// id as well so a scope mismatch can never leave it live.
	if sessionID == "" {
		return nil
	}
	_, err := ex.Exec(ctx, `UPDATE auth.sessions SET status = 'revoked', revoked_at = $2,
		revoked_reason = 'refresh_reuse', updated_at = $2
		WHERE id = $1::uuid AND revoked_at IS NULL`,
		sessionID, now)
	return err
}

// LookupVerificationCodeByHash resolves an email verification code hash.
func (s *Store) LookupVerificationCodeByHash(ctx context.Context, q Querier, codeHash string) (*verificationcodedef.VerificationCode, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", application_id::text AS "ApplicationID",
		realm_id::text AS "RealmID", account_id::text AS "AccountID",
		identifier_id::text AS "IdentifierID", channel AS "Channel",
		destination AS "Destination", purpose AS "Purpose", code_hash AS "CodeHash",
		expires_at AS "ExpiresAt", consumed_at AS "ConsumedAt",
		COALESCE(metadata,'{}') AS "Metadata", status AS "Status",
		attempt_count AS "AttemptCount", deleted_at AS "DeletedAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.verification_codes WHERE code_hash = $1 AND deleted_at IS NULL`, codeHash)
	if err != nil {
		return nil, err
	}
	code, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[verificationcodedef.VerificationCode])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return code, nil
}

// BumpVerificationAttempt counts a failed consume attempt.
func (s *Store) BumpVerificationAttempt(ctx context.Context, ex Querier, id string) error {
	_, err := ex.Exec(ctx, `UPDATE auth.verification_codes SET attempt_count = attempt_count + 1,
		updated_at = now() WHERE id = $1::uuid`, id)
	return err
}

// SetVerificationStatus transitions a verification code's lifecycle.
func (s *Store) SetVerificationStatus(ctx context.Context, ex Querier, id, status string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.verification_codes SET status = $2, updated_at = $3,
		consumed_at = CASE WHEN $2 = 'consumed' THEN $3 ELSE consumed_at END WHERE id = $1::uuid`, id, status, now)
	return err
}

// LookupPasswordResetTokenByHash resolves a password-reset token hash.
func (s *Store) LookupPasswordResetTokenByHash(ctx context.Context, q Querier, tokenHash string) (*passwordresettokendef.PasswordResetToken, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", application_id::text AS "ApplicationID",
		realm_id::text AS "RealmID", account_id::text AS "AccountID", email AS "Email",
		token_hash AS "TokenHash", status AS "Status", expires_at AS "ExpiresAt",
		consumed_at AS "ConsumedAt", attempt_count AS "AttemptCount",
		COALESCE(metadata_json,'{}') AS "MetadataJSON",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.password_reset_tokens WHERE token_hash = $1`, tokenHash)
	if err != nil {
		return nil, err
	}
	tok, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[passwordresettokendef.PasswordResetToken])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return tok, nil
}

// BumpPasswordResetAttempt counts a failed consume attempt.
func (s *Store) BumpPasswordResetAttempt(ctx context.Context, ex Querier, id string) error {
	_, err := ex.Exec(ctx, `UPDATE auth.password_reset_tokens SET attempt_count = attempt_count + 1,
		updated_at = now() WHERE id = $1::uuid`, id)
	return err
}

// SetPasswordResetStatus transitions a reset token's lifecycle.
func (s *Store) SetPasswordResetStatus(ctx context.Context, ex Querier, id, status string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.password_reset_tokens SET status = $2, updated_at = $3,
		consumed_at = CASE WHEN $2 = 'consumed' THEN $3 ELSE consumed_at END WHERE id = $1::uuid`, id, status, now)
	return err
}

// LookupMobileCode returns the latest live mobile code for a phone.
// Legacy mobile_codes has no status column: liveness is expiry-only,
// and Go int64 fields cannot scan NULL, so epochs COALESCE to 0.
func (s *Store) LookupMobileCode(ctx context.Context, q Querier, tenantID, clientID, phone string, nowEpoch int64) (*mobilecodedef.MobileCode, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", tenant_id::text AS "TenantID",
		client_id::text AS "ClientID", COALESCE(user_id::text,'') AS "UserID",
		phone AS "Phone", code_hash AS "CodeHash",
		COALESCE(expires_at,0) AS "ExpiresAt", COALESCE(consumed_at,0) AS "ConsumedAt",
		COALESCE(metadata,'{}') AS "Metadata",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.mobile_codes WHERE tenant_id = $1::uuid AND client_id = $2::uuid AND phone = $3
		AND (expires_at IS NULL OR expires_at > $4) AND (consumed_at IS NULL OR consumed_at = 0)
		ORDER BY created_at DESC LIMIT 1`, tenantID, clientID, phone, nowEpoch)
	if err != nil {
		return nil, err
	}
	code, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[mobilecodedef.MobileCode])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return code, nil
}

// ConsumeMobileCode stamps consumption (epoch seconds, legacy shape).
func (s *Store) ConsumeMobileCode(ctx context.Context, ex Querier, id string, nowEpoch int64) error {
	_, err := ex.Exec(ctx, `UPDATE auth.mobile_codes SET consumed_at = $2 WHERE id = $1::uuid`, id, nowEpoch)
	return err
}

// Querier is the store's execution surface: Exec plus Query/QueryRow
// for RETURNING clauses and tx-coupled reads. Both *pgxpool.Pool and
// pgx.Tx satisfy it, so ceremonies run inside coordinator transactions
// or standalone, with reads seeing their own writes.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}
