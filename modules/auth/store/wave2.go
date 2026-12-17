package store

// Wave-2 token/session core: refresh-family reuse tracking, session
// admin list/revoke, API-key and client-secret lookups and lifecycle
// transitions, identifier resolution (account_identifiers,
// federated_identities, blocked/breached checks, IP risk), and JWKS
// key reads.
//
// Conventions (same as lookup.go): queries live here, never in
// ceremony code; SELECTs alias to exact Go field names and COALESCE
// nullable scalars. Tenant scoping is explicit: every tenant-bound
// helper takes the tenant ID resolved by the caller from token
// context — never from client-supplied request bodies.

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	apikeydef "github.com/irovee/irovee/modules/auth/domain/apikey"
	blockedidentifierdef "github.com/irovee/irovee/modules/auth/domain/blockedidentifier"
	breachedcredentialeventdef "github.com/irovee/irovee/modules/auth/domain/breachedcredentialevent"
	clientsecretdef "github.com/irovee/irovee/modules/auth/domain/clientsecret"
	federatedidentitydef "github.com/irovee/irovee/modules/auth/domain/federatedidentity"
	ipriskstatedef "github.com/irovee/irovee/modules/auth/domain/ipriskstate"
	sessiondef "github.com/irovee/irovee/modules/auth/domain/session"
)

// LookupAPIKeyByHash resolves an API key by its stored lookup hash.
// Tenant authority comes from the returned record (global lookup by
// unique key_hash), exactly like the carried reference behavior.
func (s *Store) LookupAPIKeyByHash(ctx context.Context, q Querier, keyHash string) (*apikeydef.ApiKey, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		tenant_id::text AS "TenantID",
		COALESCE(owner_type,'') AS "OwnerType", COALESCE(owner_id,'') AS "OwnerID",
		key_prefix AS "KeyPrefix", key_hash AS "KeyHash",
		COALESCE(name,'') AS "Name", COALESCE(status,'') AS "Status",
		COALESCE(scope,'') AS "Scope", COALESCE(allowed_scopes,'') AS "AllowedScopes",
		COALESCE(allowed_permissions_json,'[]') AS "AllowedPermissionsJson",
		COALESCE(allowed_audiences_json,'[]') AS "AllowedAudiencesJson",
		expires_at AS "ExpiresAt", revoked_at AS "RevokedAt",
		COALESCE(revoked_by,'') AS "RevokedBy",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		last_used_at AS "LastUsedAt",
		COALESCE(last_used_ip_hash,'') AS "LastUsedIpHash",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.api_keys WHERE key_hash = $1`, keyHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[apikeydef.ApiKey])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// MarkAPIKeyUsed stamps last use after a successful validation.
func (s *Store) MarkAPIKeyUsed(ctx context.Context, ex Querier, id, ipHash string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.api_keys SET last_used_at = $2,
		last_used_ip_hash = $3, updated_at = $2 WHERE id = $1::uuid`, id, now, ipHash)
	return err
}

// RevokeAPIKey revokes an API key inside its tenant. Idempotent: a
// missing row reports no rows; an already-revoked key stays revoked.
func (s *Store) RevokeAPIKey(ctx context.Context, ex Querier, tenantID, id, actorID, reason string, now time.Time) error {
	if tenantID == "" {
		return pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.api_keys SET status = 'revoked',
		revoked_at = $3, revoked_by = $4, revoked_reason = $5, updated_at = $3
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, id, now, actorID, reason)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// LookupClientSecretsForValidation loads candidate secrets for client
// authentication: status active or retiring, never revoked, unexpired.
// A retiring secret past its overlap window is NOT filtered here —
// carried reference behavior accepts it until a rotation sweeper
// revokes it, so cutover validation must not fail closed early.
func (s *Store) LookupClientSecretsForValidation(ctx context.Context, q Querier, applicationID, clientID string, now time.Time) ([]clientsecretdef.ClientSecret, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		application_id::text AS "ApplicationID", client_id::text AS "ClientID",
		secret_prefix AS "SecretPrefix", secret_hash AS "SecretHash",
		COALESCE(status,'') AS "Status", activated_at AS "ActivatedAt",
		retiring_at AS "RetiringAt", revoked_at AS "RevokedAt",
		expires_at AS "ExpiresAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(revoked_by,'') AS "RevokedBy",
		COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.client_secrets
		WHERE application_id = $1::uuid AND client_id = $2::uuid
		AND status IN ('active', 'retiring') AND revoked_at IS NULL
		AND (expires_at IS NULL OR expires_at > $3)
		ORDER BY created_at DESC`, applicationID, clientID, now)
	if err != nil {
		return nil, err
	}
	ptrs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[clientsecretdef.ClientSecret])
	if err != nil {
		return nil, err
	}
	out := make([]clientsecretdef.ClientSecret, 0, len(ptrs))
	for _, ptr := range ptrs {
		if ptr != nil {
			out = append(out, *ptr)
		}
	}
	return out, nil
}

// LookupClientSecretByHash resolves a client secret by its unique
// stored verifier hash (used to return the server-minted row after
// issuance).
func (s *Store) LookupClientSecretByHash(ctx context.Context, q Querier, secretHash string) (*clientsecretdef.ClientSecret, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		application_id::text AS "ApplicationID", client_id::text AS "ClientID",
		secret_prefix AS "SecretPrefix", secret_hash AS "SecretHash",
		COALESCE(status,'') AS "Status", activated_at AS "ActivatedAt",
		retiring_at AS "RetiringAt", revoked_at AS "RevokedAt",
		expires_at AS "ExpiresAt",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(revoked_by,'') AS "RevokedBy",
		COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.client_secrets WHERE secret_hash = $1`, secretHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[clientsecretdef.ClientSecret])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// RetireActiveClientSecrets moves active secrets to retiring with an
// overlap deadline (rotation grace window).
func (s *Store) RetireActiveClientSecrets(ctx context.Context, ex Querier, applicationID, clientID string, retiringAt, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.client_secrets SET status = 'retiring',
		retiring_at = $3, updated_at = $4
		WHERE application_id = $1::uuid AND client_id = $2::uuid AND status = 'active'`,
		applicationID, clientID, retiringAt, now)
	return err
}

// RevokeClientSecrets revokes secrets in the given statuses.
func (s *Store) RevokeClientSecrets(ctx context.Context, ex Querier, applicationID, clientID, actorID string, statuses []string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.client_secrets SET status = 'revoked',
		revoked_at = $4, revoked_by = $5, updated_at = $4
		WHERE application_id = $1::uuid AND client_id = $2::uuid AND status = ANY($3)`,
		applicationID, clientID, statuses, now, actorID)
	return err
}

// TenantSession is the admin-safe session projection: everything an
// operator needs except bearer token material (session_hash is never
// selected).
type TenantSession struct {
	ID             string
	TenantID       string
	UserID         string
	ClientID       string
	IPAddress      string
	UserAgent      string
	ExpiresAt      time.Time
	RevokedAt      *time.Time
	Status         string
	MFALevel       string
	MFAVerifiedAt  *time.Time
	RevokedReason  string
	ConnectionID   string
	OrganizationID string
	LastSeenAt     time.Time
	LastActivityAt *time.Time
	AccountID      string
	ApplicationID  string
	AssuranceLevel string
	ContextType    string
	RealmID        string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// ListTenantSessions lists tenant-scoped sessions for admin views.
// The bearer session_hash column is never selected: admin views must
// not see token material. Tenant comes from token context (caller).
func (s *Store) ListTenantSessions(ctx context.Context, q Querier, tenantID, status, userID string, limit int) ([]TenantSession, error) {
	if limit <= 0 {
		limit = 100
	}
	args := []any{tenantID}
	sql := `SELECT id::text AS "ID",
		COALESCE(tenant_id::text,'') AS "TenantID", COALESCE(user_id::text,'') AS "UserID",
		COALESCE(client_id::text,'') AS "ClientID", COALESCE(ip_address,'') AS "IPAddress",
		COALESCE(user_agent,'') AS "UserAgent", expires_at AS "ExpiresAt",
		revoked_at AS "RevokedAt", COALESCE(status,'') AS "Status",
		COALESCE(mfa_level,'') AS "MFALevel", mfa_verified_at AS "MFAVerifiedAt",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		COALESCE(connection_id::text,'') AS "ConnectionID",
		COALESCE(organization_id::text,'') AS "OrganizationID",
		last_seen_at AS "LastSeenAt", last_activity_at AS "LastActivityAt",
		account_id::text AS "AccountID", application_id::text AS "ApplicationID",
		COALESCE(assurance_level,'') AS "AssuranceLevel",
		COALESCE(context_type,'') AS "ContextType",
		realm_id::text AS "RealmID",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.sessions WHERE tenant_id = $1::uuid`
	if status != "" {
		args = append(args, status)
		sql += ` AND status = $` + itoa(len(args))
	}
	if userID != "" {
		args = append(args, userID)
		sql += ` AND user_id = $` + itoa(len(args)) + `::uuid`
	}
	args = append(args, limit)
	sql += ` ORDER BY created_at DESC LIMIT $` + itoa(len(args))
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	ptrs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[TenantSession])
	if err != nil {
		return nil, err
	}
	out := make([]TenantSession, 0, len(ptrs))
	for _, ptr := range ptrs {
		if ptr != nil {
			out = append(out, *ptr)
		}
	}
	return out, nil
}

// RevokeTenantSession revokes one session inside its tenant and
// returns the safe projection (no hash).
func (s *Store) RevokeTenantSession(ctx context.Context, ex Querier, tenantID, sessionID, reason string, now time.Time) (*TenantSession, error) {
	if tenantID == "" || sessionID == "" {
		return nil, pgx.ErrNoRows
	}
	tag, err := ex.Exec(ctx, `UPDATE auth.sessions SET status = 'revoked',
		revoked_at = $3, revoked_reason = $4, updated_at = $3
		WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, sessionID, now, reason)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, nil
	}
	rows, err := ex.Query(ctx, `SELECT id::text AS "ID",
		COALESCE(tenant_id::text,'') AS "TenantID", COALESCE(user_id::text,'') AS "UserID",
		COALESCE(client_id::text,'') AS "ClientID", COALESCE(ip_address,'') AS "IPAddress",
		COALESCE(user_agent,'') AS "UserAgent", expires_at AS "ExpiresAt",
		revoked_at AS "RevokedAt", COALESCE(status,'') AS "Status",
		COALESCE(mfa_level,'') AS "MFALevel", mfa_verified_at AS "MFAVerifiedAt",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		COALESCE(connection_id::text,'') AS "ConnectionID",
		COALESCE(organization_id::text,'') AS "OrganizationID",
		last_seen_at AS "LastSeenAt", last_activity_at AS "LastActivityAt",
		account_id::text AS "AccountID", application_id::text AS "ApplicationID",
		COALESCE(assurance_level,'') AS "AssuranceLevel",
		COALESCE(context_type,'') AS "ContextType",
		realm_id::text AS "RealmID",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.sessions WHERE tenant_id = $1::uuid AND id = $2::uuid`, tenantID, sessionID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[TenantSession])
}

// LookupSessionByID resolves a session row by id (rotation carryover
// of user/client bindings). Hash material is included: callers must
// never project it outward.
func (s *Store) LookupSessionByID(ctx context.Context, q Querier, id string) (*sessiondef.Session, error) {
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
		FROM auth.sessions WHERE id = $1::uuid AND deleted_at IS NULL`, id)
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

// IsTenantMember reports whether an account holds a live tenant
// membership: status active, not soft-deleted, not revoked,
// unexpired. Session-admin and other tenant-scoped workflows call
// this with the token-context tenant and the token subject.
func (s *Store) IsTenantMember(ctx context.Context, q Querier, tenantID, accountID string, now time.Time) (bool, error) {
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.tenant_memberships
		WHERE tenant_id = $1::uuid AND account_id = $2::uuid
		AND status = 'active' AND deleted_at IS NULL AND revoked_at IS NULL
		AND (expires_at IS NULL OR expires_at > $3)`, tenantID, accountID, now).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// ResolvedIdentifier is the account an identifier maps to. It is a
// lookup projection, not an authority grant: callers enforce their
// own status/verification policy on top.
type ResolvedIdentifier struct {
	AccountID          string
	AccountStatus      string
	IdentifierStatus   string
	IdentifierVerified bool
}

// ResolveAccountByIdentifier maps (realm, type, normalized hash) to
// its account, honoring deleted_at on both tables. With no allowed
// statuses the identifier status is unfiltered (login semantics —
// the carried reference joins without a status predicate); pass an
// explicit list for verification ('pending','verified') or reset
// ('verified') flows.
func (s *Store) ResolveAccountByIdentifier(ctx context.Context, q Querier, realmID, identifierType, normalizedHash string, allowed []string) (*ResolvedIdentifier, error) {
	sql := `SELECT ai.account_id::text AS "AccountID",
		a.status AS "AccountStatus", ai.status AS "IdentifierStatus",
		(ai.verified_at IS NOT NULL) AS "IdentifierVerified"
		FROM auth.account_identifiers ai
		JOIN auth.accounts a ON a.id = ai.account_id
		WHERE ai.realm_id = $1::uuid AND ai.identifier_type = $2
		AND ai.normalized_hash = $3 AND ai.deleted_at IS NULL AND a.deleted_at IS NULL`
	args := []any{realmID, identifierType, normalizedHash}
	if len(allowed) > 0 {
		args = append(args, allowed)
		sql += ` AND ai.status = ANY($4)`
	}
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	out, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[ResolvedIdentifier])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return out, nil
}

// LookupFederatedIdentity resolves a federated login to its account:
// exact (realm, connection, subject hash), not soft-deleted, status
// active. Suspended/unlinked identities never resolve.
func (s *Store) LookupFederatedIdentity(ctx context.Context, q Querier, realmID, connectionID, subjectHash string) (*federatedidentitydef.FederatedIdentity, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		account_id::text AS "AccountID", connection_id::text AS "ConnectionID",
		COALESCE(status,'') AS "Status", provider_subject_hash AS "ProviderSubjectHash",
		realm_id::text AS "RealmID", last_authenticated_at AS "LastAuthenticatedAt",
		deleted_at AS "DeletedAt",
		COALESCE(created_by::text,'') AS "CreatedBy",
		COALESCE(updated_by::text,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.federated_identities
		WHERE realm_id = $1::uuid AND connection_id = $2::uuid
		AND provider_subject_hash = $3 AND deleted_at IS NULL AND status = 'active'`,
		realmID, connectionID, subjectHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[federatedidentitydef.FederatedIdentity])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// LookupBlockedIdentifier returns the live block for an identifier
// hash, or nil. A block is live while unblocked_at IS NULL and its
// window is open (NULL blocked_until = indefinite).
func (s *Store) LookupBlockedIdentifier(ctx context.Context, q Querier, tenantID, identifierType, identifierHash string, now time.Time) (*blockedidentifierdef.BlockedIdentifier, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		tenant_id::text AS "TenantID",
		COALESCE(identifier_type,'') AS "IdentifierType",
		identifier_hash AS "IdentifierHash",
		COALESCE(reason,'') AS "Reason", COALESCE(source,'') AS "Source",
		blocked_at AS "BlockedAt", blocked_until AS "BlockedUntil",
		unblocked_at AS "UnblockedAt",
		COALESCE(created_by,'') AS "CreatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.blocked_identifiers
		WHERE tenant_id = $1::uuid AND identifier_type = $2 AND identifier_hash = $3
		AND unblocked_at IS NULL AND (blocked_until IS NULL OR blocked_until > $4)`,
		tenantID, identifierType, identifierHash, now)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[blockedidentifierdef.BlockedIdentifier])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// OpenBreachedEvents lists unresolved breach signals for an account
// (resolution open or notified). Callers decide the response —
// force a rotation, step up, or deny.
func (s *Store) OpenBreachedEvents(ctx context.Context, q Querier, tenantID, userID string) ([]breachedcredentialeventdef.BreachedCredentialEvent, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		tenant_id::text AS "TenantID", user_id::text AS "UserID",
		COALESCE(connection_id::text,'') AS "ConnectionID",
		detected_at AS "DetectedAt",
		COALESCE(provider_reference,'') AS "ProviderReference",
		COALESCE(resolution_status,'') AS "ResolutionStatus",
		resolved_at AS "ResolvedAt",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.breached_credential_events
		WHERE tenant_id = $1::uuid AND user_id = $2::uuid
		AND resolution_status IN ('open', 'notified')
		ORDER BY detected_at DESC`, tenantID, userID)
	if err != nil {
		return nil, err
	}
	ptrs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[breachedcredentialeventdef.BreachedCredentialEvent])
	if err != nil {
		return nil, err
	}
	out := make([]breachedcredentialeventdef.BreachedCredentialEvent, 0, len(ptrs))
	for _, ptr := range ptrs {
		if ptr != nil {
			out = append(out, *ptr)
		}
	}
	return out, nil
}

// LookupIPRiskState returns the risk row for an IP prefix hash, or
// nil.Blocked enforcement is the caller's job: blocked_until in the
// future denies.
func (s *Store) LookupIPRiskState(ctx context.Context, q Querier, tenantID, prefixHash string) (*ipriskstatedef.IpRiskState, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		tenant_id::text AS "TenantID", ip_prefix_hash AS "IpPrefixHash",
		failure_count AS "FailureCount", risk_score::text AS "RiskScore",
		COALESCE(status,'') AS "Status", window_started_at AS "WindowStartedAt",
		blocked_until AS "BlockedUntil",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.ip_risk_states
		WHERE tenant_id = $1::uuid AND ip_prefix_hash = $2`, tenantID, prefixHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[ipriskstatedef.IpRiskState])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// JWKMaterial is the public half of a signing key for JWKS serving.
type JWKMaterial struct {
	KID          string
	Algorithm    string
	PublicKeyPEM string
}

// ListActiveJWKSKeys returns signing material for statuses that may
// still verify tokens (active + retiring). Private material is never
// selected.
func (s *Store) ListActiveJWKSKeys(ctx context.Context, q Querier, realmID string) ([]JWKMaterial, error) {
	rows, err := q.Query(ctx, `SELECT kid AS "KID", algorithm AS "Algorithm",
		public_key_pem AS "PublicKeyPEM"
		FROM auth.jwt_signing_keys
		WHERE realm_id = $1::uuid AND status IN ('active', 'retiring')
		ORDER BY created_at DESC`, realmID)
	if err != nil {
		return nil, err
	}
	ptrs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[JWKMaterial])
	if err != nil {
		return nil, err
	}
	out := make([]JWKMaterial, 0, len(ptrs))
	for _, ptr := range ptrs {
		if ptr != nil {
			out = append(out, *ptr)
		}
	}
	return out, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
