package store

// Wave-3a OAuth2/OIDC persistence: clients, redirect URIs, scopes,
// resource-server grants, authorization codes, device codes, consent
// grants, CSRF tokens, and refresh-token scope updates.
//
// Conventions match lookup.go / wave2.go: every query lives in the
// repository layer, SELECTs alias to exact Go field names, nullable
// scalars are COALESCEd, and tenant-scoped helpers take the tenant id
// resolved by the caller from token context — never from a
// client-supplied request payload.

import (
	"context"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	authorizationcodedef "github.com/irovee/irovee/modules/auth/domain/authorizationcode"
	clientdef "github.com/irovee/irovee/modules/auth/domain/client"
	devicecodedef "github.com/irovee/irovee/modules/auth/domain/devicecode"
)

// LookupOAuthClientByID resolves an OAuth client by id (including
// disabled rows so callers can distinguish disabled from missing).
func (s *Store) LookupOAuthClientByID(ctx context.Context, q Querier, id string) (*clientdef.Client, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID",
		access_token_lifetime_seconds AS "AccessTokenLifetimeSeconds",
		access_token_signing_alg AS "AccessTokenSigningAlg",
		allow_refresh AS "AllowRefresh",
		application_id::text AS "ApplicationID",
		application_type AS "ApplicationType",
		authorization_code_lifetime_seconds AS "AuthorizationCodeLifetimeSeconds",
		client_type AS "ClientType",
		confidential AS "Confidential",
		COALESCE(created_by,'') AS "CreatedBy",
		COALESCE(default_scopes,'') AS "DefaultScopes",
		disabled AS "Disabled",
		first_party AS "FirstParty",
		COALESCE(grant_types,'') AS "GrantTypes",
		COALESCE(hmac_secret,'') AS "HmacSecret",
		id_token_lifetime_seconds AS "IDTokenLifetimeSeconds",
		id_token_signing_alg AS "IDTokenSigningAlg",
		idle_session_lifetime_seconds AS "IdleSessionLifetimeSeconds",
		COALESCE(key_id::text,'') AS "KeyID",
		mobile_login_mode AS "MobileLoginMode",
		name AS "Name",
		organization_require_behavior AS "OrganizationRequireBehavior",
		organization_usage AS "OrganizationUsage",
		COALESCE(private_key_pem,'') AS "PrivateKeyPem",
		COALESCE(public_key_pem,'') AS "PublicKeyPem",
		COALESCE(redirect_uris,'') AS "RedirectUris",
		refresh_token_reuse_interval_seconds AS "RefreshTokenReuseIntervalSeconds",
		refresh_token_rotation_type AS "RefreshTokenRotationType",
		require_dpop AS "RequireDpop",
		require_par AS "RequirePar",
		require_pkce AS "RequirePkce",
		secret_hash AS "SecretHash",
		secret_rotated_at AS "SecretRotatedAt",
		session_lifetime_seconds AS "SessionLifetimeSeconds",
		signing_alg AS "SigningAlg",
		status AS "Status",
		token_endpoint_auth_method AS "TokenEndpointAuthMethod",
		COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.clients WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[clientdef.Client])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// OAuthApplication is the tenant/realm projection of an application.
type OAuthApplication struct {
	ID          string
	RealmID     string
	Slug        string
	Name        string
	Status      string
	RealmStatus string
}

// LookupOAuthApplication loads an application and (when present) its
// realm status. Deleted applications fail closed (nil, nil).
func (s *Store) LookupOAuthApplication(ctx context.Context, q Querier, id string) (*OAuthApplication, error) {
	rows, err := q.Query(ctx, `SELECT a.id::text AS "ID", a.realm_id::text AS "RealmID",
		a.slug AS "Slug", a.name AS "Name", a.status AS "Status",
		COALESCE(ir.status,'') AS "RealmStatus"
		FROM auth.applications a
		LEFT JOIN auth.identity_realms ir ON ir.id = a.realm_id AND ir.deleted_at IS NULL
		WHERE a.id = $1::uuid AND a.deleted_at IS NULL`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[OAuthApplication])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// OAuthTenant is the tenant projection used by consent and device
// authorization boundaries.
type OAuthTenant struct {
	ID      string
	AppID   string
	Active  bool
	Slug    string
	Name    string
	Deleted bool
}

// LookupOAuthTenant loads one tenant by id.
func (s *Store) LookupOAuthTenant(ctx context.Context, q Querier, id string) (*OAuthTenant, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", app_id::text AS "AppID",
		active AS "Active", slug AS "Slug", name AS "Name",
		(deleted_at IS NOT NULL) AS "Deleted"
		FROM auth.tenants WHERE id = $1::uuid`, id)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[OAuthTenant])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// LookupActiveApplicationMembershipID returns the active application
// membership id for (application, account), or empty when none.
func (s *Store) LookupActiveApplicationMembershipID(ctx context.Context, q Querier, applicationID, accountID string, now time.Time) (string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id::text FROM auth.application_memberships
		WHERE application_id = $1::uuid AND account_id = $2::uuid
		AND status = 'active' AND deleted_at IS NULL AND revoked_at IS NULL
		AND (expires_at IS NULL OR expires_at > $3)
		LIMIT 1`, applicationID, accountID, now).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

// LookupActiveTenantMembershipID returns the active tenant membership
// id for (tenant, account), or empty when none.
func (s *Store) LookupActiveTenantMembershipID(ctx context.Context, q Querier, tenantID, accountID string, now time.Time) (string, error) {
	var id string
	err := q.QueryRow(ctx, `SELECT id::text FROM auth.tenant_memberships
		WHERE tenant_id = $1::uuid AND account_id = $2::uuid
		AND status = 'active' AND deleted_at IS NULL AND revoked_at IS NULL
		AND (expires_at IS NULL OR expires_at > $3)
		LIMIT 1`, tenantID, accountID, now).Scan(&id)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return id, nil
}

// LookupAccountRealmID returns the account's realm id, or empty when
// the account is missing/deleted/inactive.
func (s *Store) LookupAccountRealmID(ctx context.Context, q Querier, accountID string) (string, error) {
	var realmID string
	err := q.QueryRow(ctx, `SELECT realm_id::text FROM auth.accounts
		WHERE id = $1::uuid AND deleted_at IS NULL AND status = 'active'`, accountID).Scan(&realmID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return realmID, nil
}

// ResolveDeviceTenant resolves the tenant a device flow belongs to
// without accepting a client-supplied tenant selector. An explicit
// token-context tenant wins; otherwise a single active client-tenant
// binding, else a single active tenant owned by the client application.
// Missing or ambiguous resolution returns an error (fail closed).
func (s *Store) ResolveDeviceTenant(ctx context.Context, q Querier, clientID, applicationID string, now time.Time) (string, error) {
	var bound []string
	rows, err := q.Query(ctx, `SELECT tenant_id::text FROM auth.client_tenant_bindings
		WHERE client_id = $1::uuid AND application_id = $2::uuid
		AND status = 'active' AND deleted_at IS NULL
		AND (expires_at IS NULL OR expires_at > $3)`, clientID, applicationID, now)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return "", err
		}
		bound = append(bound, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return "", err
	}
	rows.Close()
	if len(bound) == 1 {
		return bound[0], nil
	}
	if len(bound) > 1 {
		return "", pgx.ErrTooManyRows
	}
	var appTenants []string
	rows, err = q.Query(ctx, `SELECT id::text FROM auth.tenants
		WHERE app_id = $1::uuid AND active = true AND deleted_at IS NULL`, applicationID)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return "", err
		}
		appTenants = append(appTenants, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return "", err
	}
	rows.Close()
	if len(appTenants) == 1 {
		return appTenants[0], nil
	}
	if len(appTenants) > 1 {
		return "", pgx.ErrTooManyRows
	}
	return "", pgx.ErrNoRows
}

// ListClientAllowedScopes returns explicit client_scopes names joined
// through auth.scopes (exact, application-scoped).
func (s *Store) ListClientAllowedScopes(ctx context.Context, q Querier, applicationID, clientID string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT s.name
		FROM auth.client_scopes cs
		JOIN auth.scopes s ON s.id = cs.scope_id AND s.application_id = cs.application_id
		WHERE cs.application_id = $1::uuid AND cs.client_id = $2::uuid
		ORDER BY s.name ASC`, applicationID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

// LookupOAuthClientSettingsJSON returns the latest client_settings
// JSON for a client (empty when none).
func (s *Store) LookupOAuthClientSettingsJSON(ctx context.Context, q Querier, clientID string) (string, error) {
	var settings string
	err := q.QueryRow(ctx, `SELECT COALESCE(settings::text,'{}')
		FROM auth.client_settings WHERE client_id = $1::uuid
		ORDER BY created_at DESC LIMIT 1`, clientID).Scan(&settings)
	if err != nil {
		if err == pgx.ErrNoRows {
			return "", nil
		}
		return "", err
	}
	return settings, nil
}

// ListClientRedirectURIs returns active redirect URI allowlist rows.
func (s *Store) ListClientRedirectURIs(ctx context.Context, q Querier, applicationID, clientID string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT redirect_uri FROM auth.client_redirect_uris
		WHERE application_id = $1::uuid AND client_id = $2::uuid AND status = 'active'
		ORDER BY redirect_uri`, applicationID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var uri string
		if err := rows.Scan(&uri); err != nil {
			return nil, err
		}
		out = append(out, uri)
	}
	return out, rows.Err()
}

// ListClientWebOrigins returns exact web origins registered for a client.
func (s *Store) ListOAuthClientWebOrigins(ctx context.Context, q Querier, applicationID, clientID string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT origin FROM auth.client_web_origins
		WHERE application_id = $1::uuid AND client_id = $2::uuid
		ORDER BY origin`, applicationID, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var origin string
		if err := rows.Scan(&origin); err != nil {
			return nil, err
		}
		out = append(out, origin)
	}
	return out, rows.Err()
}

// ListClientGrantTypes returns explicit client_grant_types rows.
func (s *Store) ListOAuthClientGrantTypes(ctx context.Context, q Querier, clientID string) ([]string, error) {
	rows, err := q.Query(ctx, `SELECT grant_type FROM auth.client_grant_types
		WHERE client_id = $1::uuid ORDER BY grant_type`, clientID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var grant string
		if err := rows.Scan(&grant); err != nil {
			return nil, err
		}
		out = append(out, grant)
	}
	return out, rows.Err()
}

// ResourceServerGrant is the resolved active client grant for one
// resource-server audience, including its exact allowed scopes.
type ResourceServerGrant struct {
	ResourceServerID          string
	Audience                  string
	TokenLifetimeSeconds      int
	AllowOfflineAccess        bool
	EnforceRBAC               bool
	IncludePermissionsInToken bool
	AllowedScopes             []string
}

// ResolveResourceServerGrant resolves the active client grant for an
// audience exactly as the carried reference: exact application/client
// + resource server identifier, active grant, active server/scopes.
func (s *Store) ResolveResourceServerGrant(ctx context.Context, q Querier, applicationID, clientID, audience string) (*ResourceServerGrant, error) {
	rows, err := q.Query(ctx, `SELECT rs.id::text AS "ResourceServerID",
		rs.identifier AS "Audience",
		rs.token_lifetime_seconds AS "TokenLifetimeSeconds",
		rs.allow_offline_access AS "AllowOfflineAccess",
		rs.enforce_rbac AS "EnforceRBAC",
		rs.include_permissions_in_token AS "IncludePermissionsInToken",
		COALESCE(jsonb_agg(rss.scope_key ORDER BY rss.scope_key)
			FILTER (WHERE rss.id IS NOT NULL), '[]'::jsonb)::text AS "AllowedScopesJSON"
		FROM auth.client_grants cg
		JOIN auth.resource_servers rs
			ON rs.id = cg.resource_server_id AND rs.application_id = cg.application_id
		LEFT JOIN auth.client_grant_scopes cgs
			ON cgs.client_grant_id = cg.id AND cgs.application_id = cg.application_id
		LEFT JOIN auth.resource_server_scopes rss
			ON rss.id = cgs.resource_server_scope_id
			AND rss.application_id = cgs.application_id
			AND rss.status IN ('active', 'deprecated')
			AND rss.deleted_at IS NULL
		WHERE cg.application_id = $1::uuid
			AND cg.client_id = $2::uuid
			AND rs.identifier = $3
			AND cg.status = 'active'
			AND cg.revoked_at IS NULL
			AND rs.status = 'active'
			AND rs.deleted_at IS NULL
		GROUP BY rs.id, rs.identifier, rs.token_lifetime_seconds,
			rs.allow_offline_access, rs.enforce_rbac,
			rs.include_permissions_in_token`,
		strings.TrimSpace(applicationID), strings.TrimSpace(clientID), strings.TrimSpace(audience))
	if err != nil {
		return nil, err
	}
	var row struct {
		ResourceServerID          string
		Audience                  string
		TokenLifetimeSeconds      int
		AllowOfflineAccess        bool
		EnforceRBAC               bool
		IncludePermissionsInToken bool
		AllowedScopesJSON         string
	}
	found := false
	if rows.Next() {
		found = true
		if err := rows.Scan(&row.ResourceServerID, &row.Audience, &row.TokenLifetimeSeconds,
			&row.AllowOfflineAccess, &row.EnforceRBAC, &row.IncludePermissionsInToken, &row.AllowedScopesJSON); err != nil {
			rows.Close()
			return nil, err
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()
	if !found || row.ResourceServerID == "" {
		return nil, nil
	}
	var scopes []string
	if err := json.Unmarshal([]byte(row.AllowedScopesJSON), &scopes); err != nil {
		return nil, err
	}
	return &ResourceServerGrant{
		ResourceServerID:          row.ResourceServerID,
		Audience:                  row.Audience,
		TokenLifetimeSeconds:      row.TokenLifetimeSeconds,
		AllowOfflineAccess:        row.AllowOfflineAccess,
		EnforceRBAC:               row.EnforceRBAC,
		IncludePermissionsInToken: row.IncludePermissionsInToken,
		AllowedScopes:             scopes,
	}, nil
}

// OAuthAuthorizationCode is the insert payload used by the OAuth
// ceremony (id is a client-minted UUIDv7).
type OAuthAuthorizationCode struct {
	ID                      string
	TenantID                string
	ClientID                string
	CodeHash                string
	RedirectURI             string
	Scope                   string
	Nonce                   string
	CodeChallenge           string
	CodeChallengeMethod     string
	ExpiresAt               time.Time
	Audience                string
	RealmID                 string
	ApplicationID           string
	AccountID               string
	ContextType             string
	MembershipID            string
	ApplicationMembershipID string
	CreatedBy               string
	UpdatedBy               string
	Now                     time.Time
}

// InsertOAuthAuthorizationCode creates a code row with a caller-minted
// UUIDv7 id (generated creates mint v4, forbidden for new identifiers).
func (s *Store) InsertOAuthAuthorizationCode(ctx context.Context, ex Querier, c OAuthAuthorizationCode) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.authorization_codes
		(id, tenant_id, client_id, code_hash, redirect_uri, scope, nonce,
		 code_challenge, code_challenge_method, expires_at, audience, realm_id,
		 application_id, account_id, context_type, membership_id,
		 application_membership_id, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, NULLIF($2,'')::uuid, $3::uuid, $4, $5, $6, NULLIF($7,''),
		 NULLIF($8,''), $9, $10, $11, $12::uuid,
		 $13::uuid, $14::uuid, $15, NULLIF($16,'')::uuid,
		 NULLIF($17,'')::uuid, $18, $19, $20, $20)`,
		c.ID, c.TenantID, c.ClientID, c.CodeHash, c.RedirectURI, c.Scope, c.Nonce,
		c.CodeChallenge, c.CodeChallengeMethod, c.ExpiresAt, c.Audience, c.RealmID,
		c.ApplicationID, c.AccountID, c.ContextType, c.MembershipID,
		c.ApplicationMembershipID, c.CreatedBy, c.UpdatedBy, c.Now)
	return err
}

// LookupOAuthAuthorizationCodeByHash resolves an authorization code by
// its SHA-256 lookup hash. forUpdate locks the row inside a tx.
func (s *Store) LookupOAuthAuthorizationCodeByHash(ctx context.Context, q Querier, codeHash string, forUpdate bool) (*authorizationcodedef.AuthorizationCode, error) {
	sql := `SELECT id::text AS "ID", account_id::text AS "AccountID", COALESCE(acr,'') AS "Acr",
		COALESCE(amr,'{}'::jsonb) AS "Amr", application_id::text AS "ApplicationID",
		COALESCE(application_membership_id::text,'') AS "ApplicationMembershipID",
		COALESCE(audience,'') AS "Audience", auth_time AS "AuthTime",
		client_id::text AS "ClientID", COALESCE(code_challenge,'') AS "CodeChallenge",
		COALESCE(code_challenge_method,'') AS "CodeChallengeMethod", code_hash AS "CodeHash",
		consumed_at AS "ConsumedAt", context_type AS "ContextType",
		COALESCE(created_by,'') AS "CreatedBy", deleted_at AS "DeletedAt",
		expires_at AS "ExpiresAt", COALESCE(membership_id::text,'') AS "MembershipID",
		COALESCE(nonce,'') AS "Nonce", realm_id::text AS "RealmID",
		COALESCE(redirect_uri,'') AS "RedirectUri", COALESCE(scope,'') AS "Scope",
		COALESCE(scope_snapshot,'{}'::jsonb) AS "ScopeSnapshot",
		COALESCE(tenant_id::text,'') AS "TenantID", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.authorization_codes WHERE code_hash = $1 AND deleted_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	rows, err := q.Query(ctx, sql, codeHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[authorizationcodedef.AuthorizationCode])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// ConsumeOAuthAuthorizationCode marks a code consumed exactly once.
// Returns false if another exchange consumed it first.
func (s *Store) ConsumeOAuthAuthorizationCode(ctx context.Context, ex Querier, id string, now time.Time) (bool, error) {
	tag, err := ex.Exec(ctx, `UPDATE auth.authorization_codes
		SET consumed_at = $2, updated_at = $2
		WHERE id = $1::uuid AND consumed_at IS NULL AND deleted_at IS NULL`, id, now)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// OAuthDeviceCode is the insert payload for a device authorization.
type OAuthDeviceCode struct {
	ID          string
	TenantID    string
	ClientID    string
	DeviceHash  string
	UserCode    string
	Scope       string
	Audience    string
	IntervalSec int
	ExpiresAt   time.Time
	Status      string
	Now         time.Time
}

// InsertOAuthDeviceCode inserts a device code row with a caller-minted
// UUIDv7 id. user_code stores the hash of the normalized user code.
func (s *Store) InsertOAuthDeviceCode(ctx context.Context, ex Querier, d OAuthDeviceCode) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.device_codes
		(id, tenant_id, client_id, device_hash, user_code, scope, audience,
		 interval_sec, expires_at, status, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6, $7, $8, $9, $10, $11, $11)`,
		d.ID, d.TenantID, d.ClientID, d.DeviceHash, d.UserCode, d.Scope, d.Audience,
		d.IntervalSec, d.ExpiresAt, d.Status, d.Now)
	return err
}

func (s *Store) lookupOAuthDeviceCode(ctx context.Context, q Querier, where string, arg any, forUpdate bool) (*devicecodedef.DeviceCode, error) {
	sql := `SELECT id::text AS "ID", approved_at AS "ApprovedAt",
		COALESCE(audience,'') AS "Audience", client_id::text AS "ClientID",
		COALESCE(created_by,'') AS "CreatedBy", denied_at AS "DeniedAt",
		device_hash AS "DeviceHash", expires_at AS "ExpiresAt",
		interval_sec AS "IntervalSec", last_polled_at AS "LastPolledAt",
		COALESCE(scope,'') AS "Scope", status AS "Status",
		tenant_id::text AS "TenantID", COALESCE(updated_by,'') AS "UpdatedBy",
		user_code AS "UserCode", COALESCE(user_id::text,'') AS "UserID",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.device_codes WHERE ` + where
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	rows, err := q.Query(ctx, sql, arg)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[devicecodedef.DeviceCode])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// LookupOAuthDeviceCodeByHash resolves by device_hash (raw device code
// SHA-256 lookup hash).
func (s *Store) LookupOAuthDeviceCodeByHash(ctx context.Context, q Querier, deviceHash string, forUpdate bool) (*devicecodedef.DeviceCode, error) {
	return s.lookupOAuthDeviceCode(ctx, q, `device_hash = $1`, deviceHash, forUpdate)
}

// LookupOAuthDeviceCodeByUserCodeHash resolves by hashed user code.
func (s *Store) LookupOAuthDeviceCodeByUserCodeHash(ctx context.Context, q Querier, userCodeHash string, forUpdate bool) (*devicecodedef.DeviceCode, error) {
	return s.lookupOAuthDeviceCode(ctx, q, `user_code = $1`, userCodeHash, forUpdate)
}

// UpdateOAuthDeviceCodePoll persists last_polled_at and interval_sec
// (slow_down increments the interval).
func (s *Store) UpdateOAuthDeviceCodePoll(ctx context.Context, ex Querier, id string, intervalSec int, lastPolled, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.device_codes SET interval_sec = $2,
		last_polled_at = $3, updated_at = $4 WHERE id = $1::uuid`,
		id, intervalSec, lastPolled, now)
	return err
}

// UpdateOAuthDeviceCodeStatus transitions approved/denied/expired and
// records the approving user when applicable.
func (s *Store) UpdateOAuthDeviceCodeStatus(ctx context.Context, ex Querier, id, status string, approvedAt, deniedAt *time.Time, userID string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.device_codes SET status = $2,
		approved_at = COALESCE($3, approved_at), denied_at = COALESCE($4, denied_at),
		user_id = COALESCE(NULLIF($5,'')::uuid, user_id), updated_at = $6
		WHERE id = $1::uuid`, id, status, approvedAt, deniedAt, userID, now)
	return err
}

// OAuthConsentGrant is a consent_grants row with decoded scopes.
type OAuthConsentGrant struct {
	ID            string
	TenantID      string
	UserID        string
	ClientID      string
	ClientName    string
	Audience      string
	ScopeHash     string
	Scopes        []string
	ScopesJSON    string
	Status        string
	GrantedAt     time.Time
	RevokedAt     *time.Time
	RevokedReason string
	CreatedBy     string
	UpdatedBy     string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// HasActiveOAuthConsentGrant reports whether an active grant covers the
// exact (tenant, user, client, audience, scope_hash) tuple.
func (s *Store) HasActiveOAuthConsentGrant(ctx context.Context, q Querier, tenantID, userID, clientID, audience, scopeHash string) (bool, error) {
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.consent_grants
		WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND client_id = $3::uuid
		AND audience = $4 AND scope_hash = $5 AND status = 'active'
		LIMIT 1`, tenantID, userID, clientID, audience, scopeHash).Scan(&one)
	if err != nil {
		if err == pgx.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// LookupActiveOAuthConsentGrantForUpdate locks an existing active grant.
func (s *Store) LookupActiveOAuthConsentGrantForUpdate(ctx context.Context, q Querier, tenantID, userID, clientID, audience, scopeHash string) (*OAuthConsentGrant, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", tenant_id::text AS "TenantID",
		user_id::text AS "UserID", client_id::text AS "ClientID",
		'' AS "ClientName", COALESCE(audience,'') AS "Audience",
		scope_hash AS "ScopeHash", scopes_json::text AS "ScopesJSON", ARRAY[]::text[] AS "Scopes",
		status AS "Status", granted_at AS "GrantedAt", revoked_at AS "RevokedAt",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.consent_grants
		WHERE tenant_id = $1::uuid AND user_id = $2::uuid AND client_id = $3::uuid
		AND audience = $4 AND scope_hash = $5 AND status = 'active'
		FOR UPDATE`, tenantID, userID, clientID, audience, scopeHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[OAuthConsentGrant])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	rec.Scopes = decodeStringList(rec.ScopesJSON)
	return rec, nil
}

// InsertOAuthConsentGrant creates an active consent grant with a
// caller-minted UUIDv7 id.
func (s *Store) InsertOAuthConsentGrant(ctx context.Context, ex Querier, g OAuthConsentGrant) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.consent_grants
		(id, tenant_id, user_id, client_id, audience, scope_hash, scopes_json,
		 status, granted_at, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, $6, $7::jsonb,
		 $8, $9, $10, $11, $12, $12)`,
		g.ID, g.TenantID, g.UserID, g.ClientID, g.Audience, g.ScopeHash, g.ScopesJSON,
		g.Status, g.GrantedAt, g.CreatedBy, g.UpdatedBy, g.CreatedAt)
	return err
}

// LookupOAuthConsentGrantForUpdate locks a grant scoped to owner+tenant.
func (s *Store) LookupOAuthConsentGrantForUpdate(ctx context.Context, q Querier, id, tenantID, userID string) (*OAuthConsentGrant, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", tenant_id::text AS "TenantID",
		user_id::text AS "UserID", client_id::text AS "ClientID",
		'' AS "ClientName", COALESCE(audience,'') AS "Audience",
		scope_hash AS "ScopeHash", scopes_json::text AS "ScopesJSON", ARRAY[]::text[] AS "Scopes",
		status AS "Status", granted_at AS "GrantedAt", revoked_at AS "RevokedAt",
		COALESCE(revoked_reason,'') AS "RevokedReason",
		COALESCE(created_by,'') AS "CreatedBy", COALESCE(updated_by,'') AS "UpdatedBy",
		created_at AS "CreatedAt", updated_at AS "UpdatedAt"
		FROM auth.consent_grants
		WHERE id = $1::uuid AND tenant_id = $2::uuid AND user_id = $3::uuid
		FOR UPDATE`, id, tenantID, userID)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[OAuthConsentGrant])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	rec.Scopes = decodeStringList(rec.ScopesJSON)
	return rec, nil
}

// RevokeOAuthConsentGrant transitions a grant to revoked.
func (s *Store) RevokeOAuthConsentGrant(ctx context.Context, ex Querier, id, actorID, reason string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.consent_grants SET status = 'revoked',
		revoked_at = $2, revoked_reason = $3, updated_by = $4, updated_at = $2
		WHERE id = $1::uuid AND status <> 'revoked'`, id, now, strings.TrimSpace(reason), actorID)
	return err
}

// RevokeOAuthConsentCoveredRefreshTokens revokes active refresh tokens
// for the grant's (tenant, account, client, audience) whose exact scope
// set matches the grant scopes (order-independent).
func (s *Store) RevokeOAuthConsentCoveredRefreshTokens(ctx context.Context, ex Querier, tenantID, accountID, clientID, audience string, scopes []string, now time.Time) error {
	canonical := append([]string(nil), scopes...)
	sort.Strings(canonical)
	_, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET status = 'revoked',
		revoked_at = $5, revocation_reason = 'consent_revoked', updated_at = $5
		WHERE tenant_id = $1::uuid AND account_id = $2::uuid AND client_id = $3::uuid
		AND COALESCE(audience,'') = $4 AND revoked_at IS NULL
		AND (SELECT COALESCE(array_agg(DISTINCT s ORDER BY s), ARRAY[]::text[])
			 FROM unnest(string_to_array(COALESCE(scope,''), ' ')) AS s WHERE s <> '') = $6::text[]`,
		tenantID, accountID, clientID, strings.TrimSpace(audience), now, canonical)
	return err
}

// ListOAuthConsentGrants lists a principal's grants (tenant+user scoped).
func (s *Store) ListOAuthConsentGrants(ctx context.Context, q Querier, tenantID, userID, clientID, audience, status string, limit int) ([]OAuthConsentGrant, error) {
	if limit <= 0 {
		limit = 100
	}
	args := []any{tenantID, userID}
	sql := `SELECT cg.id::text AS "ID", cg.tenant_id::text AS "TenantID",
		cg.user_id::text AS "UserID", cg.client_id::text AS "ClientID",
		COALESCE(c.name,'') AS "ClientName", COALESCE(cg.audience,'') AS "Audience",
		cg.scope_hash AS "ScopeHash", cg.scopes_json::text AS "ScopesJSON", ARRAY[]::text[] AS "Scopes",
		cg.status AS "Status", cg.granted_at AS "GrantedAt", cg.revoked_at AS "RevokedAt",
		COALESCE(cg.revoked_reason,'') AS "RevokedReason",
		COALESCE(cg.created_by,'') AS "CreatedBy", COALESCE(cg.updated_by,'') AS "UpdatedBy",
		cg.created_at AS "CreatedAt", cg.updated_at AS "UpdatedAt"
		FROM auth.consent_grants cg
		LEFT JOIN auth.clients c ON c.id = cg.client_id
		WHERE cg.tenant_id = $1::uuid AND cg.user_id = $2::uuid`
	if strings.TrimSpace(clientID) != "" {
		args = append(args, strings.TrimSpace(clientID))
		sql += ` AND cg.client_id = $` + itoa(len(args)) + `::uuid`
	}
	if strings.TrimSpace(audience) != "" {
		args = append(args, strings.TrimSpace(audience))
		sql += ` AND cg.audience = $` + itoa(len(args))
	}
	if strings.TrimSpace(status) != "" {
		args = append(args, strings.TrimSpace(status))
		sql += ` AND cg.status = $` + itoa(len(args))
	}
	args = append(args, limit)
	sql += ` ORDER BY cg.created_at DESC LIMIT $` + itoa(len(args))
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	ptrs, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[OAuthConsentGrant])
	if err != nil {
		return nil, err
	}
	out := make([]OAuthConsentGrant, 0, len(ptrs))
	for _, ptr := range ptrs {
		if ptr == nil {
			continue
		}
		ptr.Scopes = decodeStringList(ptr.ScopesJSON)
		out = append(out, *ptr)
	}
	return out, nil
}

// OAuthCSRFToken is the lookup projection for CSRF validation.
type OAuthCSRFToken struct {
	ID        string
	TokenHash string
	Status    string
	ExpiresAt time.Time
	UsedAt    *time.Time
}

// InsertOAuthCSRFToken stores a hashed CSRF context/token pair.
func (s *Store) InsertOAuthCSRFToken(ctx context.Context, ex Querier, id, tenantID, contextHash, tokenHash string, expiresAt, now time.Time) error {
	_, err := ex.Exec(ctx, `INSERT INTO auth.csrf_tokens
		(id, tenant_id, context_hash, token_hash, status, expires_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, 'active', $5, $6, $6)`,
		id, tenantID, contextHash, tokenHash, expiresAt, now)
	return err
}

// LookupOAuthCSRFTokenForUpdate locks by context hash. Callers check
// active status, expiry and the constant-time token hash comparison.
func (s *Store) LookupOAuthCSRFTokenForUpdate(ctx context.Context, q Querier, contextHash string) (*OAuthCSRFToken, error) {
	rows, err := q.Query(ctx, `SELECT id::text AS "ID", token_hash AS "TokenHash",
		status AS "Status", expires_at AS "ExpiresAt", used_at AS "UsedAt"
		FROM auth.csrf_tokens WHERE context_hash = $1 FOR UPDATE`, contextHash)
	if err != nil {
		return nil, err
	}
	rec, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByName[OAuthCSRFToken])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return rec, nil
}

// ExpireOAuthCSRFToken marks a stale token expired.
func (s *Store) ExpireOAuthCSRFToken(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.csrf_tokens SET status = 'expired', updated_at = $2
		WHERE id = $1::uuid`, id, now)
	return err
}

// ConsumeOAuthCSRFToken marks a validated token consumed once.
func (s *Store) ConsumeOAuthCSRFToken(ctx context.Context, ex Querier, id string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.csrf_tokens SET status = 'consumed',
		used_at = $2, updated_at = $2 WHERE id = $1::uuid`, id, now)
	return err
}

// UpdateOAuthRefreshTokenScope narrows/carries scope+audience on a
// freshly rotated or issued refresh token.
func (s *Store) UpdateOAuthRefreshTokenScope(ctx context.Context, ex Querier, tokenHash, scope, audience string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET scope = $2, audience = $3,
		updated_at = $4 WHERE token_hash = $1`, tokenHash, scope, audience, now)
	return err
}

// RevokeOAuthRefreshTokenByHash revokes a refresh token by hash.
func (s *Store) RevokeOAuthRefreshTokenByHash(ctx context.Context, ex Querier, tokenHash, reason string, now time.Time) error {
	_, err := ex.Exec(ctx, `UPDATE auth.refresh_tokens SET status = 'revoked',
		revoked_at = $2, revocation_reason = $3, updated_at = $2
		WHERE token_hash = $1 AND status <> 'revoked'`, tokenHash, now, reason)
	return err
}

func decodeStringList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}
