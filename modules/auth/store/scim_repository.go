package store

// SCIM 2.0 provisioning persistence.
//
// This file owns all SQL for the inbound SCIM adapter: connection/config and
// credential lifecycle, SCIM resource mappings, governed projection into
// accounts/federated identities/memberships/groups, deprovisioning side
// effects, and append-only audit/outbox evidence. Ceremony/HTTP code never
// issues SQL directly. Connection/tenant/realm/application authority always
// comes from a stored identity_connections row resolved by the service.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSCIMConnectionNotFound       = errors.New("store: scim connection not found")
	ErrSCIMConnectionAmbiguous      = errors.New("store: scim connection resolves ambiguously")
	ErrSCIMConnectionConfigNotFound = errors.New("store: scim connection config not found")
	ErrSCIMConnectionConfigConflict = errors.New("store: scim connection config conflict")
	ErrSCIMResourceNotFound         = errors.New("store: scim resource not found")
	ErrSCIMResourceConflict         = errors.New("store: scim resource conflict")
	ErrSCIMVersionConflict          = errors.New("store: scim resource version conflict")
)

// SCIMConnectionRow is the canonical identity_connections projection used for
// SCIM credential binding. TenantID comes from the connection row when set or
// otherwise from an exact verified connection_domains binding.
type SCIMConnectionRow struct {
	ID                string
	ApplicationID     string
	ClientID          string
	ConfigVersion     int
	ConnectionKey     string
	Issuer            string
	Protocol          string
	RealmID           string
	SecretRef         string
	Status            string
	TenantID          string
	ApplicationStatus string
	RealmStatus       string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

// SCIMConnectionConfigRow is one auth.scim_connection_configs row.
type SCIMConnectionConfigRow struct {
	ID                        string
	TenantID                  string
	ApplicationID             string
	RealmID                   string
	ConnectionID              string
	Enabled                   bool
	CredentialHash            string
	CredentialStatus          string
	CredentialExpiresAt       *time.Time
	CredentialRotatedAt       *time.Time
	CredentialRevokedAt       *time.Time
	GroupRoleMappings         map[string][]string
	AllowPrivilegedGroups     bool
	DeprovisionRevokeSessions bool
	ConfigVersion             int
	CreatedBy                 string
	UpdatedBy                 string
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

// SCIMConnectionConfigCreateInput creates a SCIM connection config and
// initial hashed provisioning credential.
type SCIMConnectionConfigCreateInput struct {
	ID                        string
	TenantID                  string
	ApplicationID             string
	RealmID                   string
	ConnectionID              string
	Enabled                   bool
	CredentialHash            string
	CredentialExpiresAt       *time.Time
	GroupRoleMappings         map[string][]string
	AllowPrivilegedGroups     bool
	DeprovisionRevokeSessions bool
	CreatedBy                 string
	UpdatedBy                 string
	Now                       time.Time
}

// SCIMConnectionConfigUpdateInput updates mutable SCIM config fields while
// keeping the active credential hash unless explicitly rotated elsewhere.
type SCIMConnectionConfigUpdateInput struct {
	ConnectionID              string
	TenantID                  string
	Enabled                   bool
	GroupRoleMappings         map[string][]string
	AllowPrivilegedGroups     bool
	DeprovisionRevokeSessions bool
	UpdatedBy                 string
	ExpectedVersion           int
	Now                       time.Time
}

// SCIMResourceRow is one auth.scim_resources mapping row.
type SCIMResourceRow struct {
	ID                  string
	TenantID            string
	ConnectionID        string
	ApplicationID       string
	RealmID             string
	ResourceType        string
	ExternalID          string
	UserName            string
	DisplayName         string
	GivenName           string
	FamilyName          string
	EmailsJSON          string
	Active              bool
	Status              string
	Version             int64
	FederatedIdentityID string
	LastModified        time.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
}

// SCIMResourceFilter is a closed-attribute conjunction filter. Attribute
// values are validated by the caller/service parser; only attributes mapped
// to fixed SQL expressions below are accepted here.
type SCIMResourceFilter struct {
	Attribute string
	Value     string
	And       []SCIMResourceFilter
}

// SCIMResourceListParams bounds a SCIM resource list query.
type SCIMResourceListParams struct {
	ConnectionID string
	TenantID     string
	ResourceType string
	Filter       *SCIMResourceFilter
	Offset       int
	Limit        int
}

// SCIMUserCreateRecord projects a new SCIM user into Auth's canonical model.
type SCIMUserCreateRecord struct {
	Resource                 SCIMResourceRow
	AccountDisplayNameSecret string
	EmailHash                string
	EmailDisplaySecret       string
	IdentifierID             string
	ProviderSubjectHash      string
	ApplicationMembershipID  string
	TenantMembershipID       string
	ActorID                  string
	Now                      time.Time
}

// SCIMUserUpdateRecord updates one SCIM user projection optimistically.
type SCIMUserUpdateRecord struct {
	Resource                 SCIMResourceRow
	AccountDisplayNameSecret string
	EmailHash                string
	EmailDisplaySecret       string
	EmailClear               bool
	IdentifierID             string
	ProviderSubjectHash      string
	ActorID                  string
	ExpectedVersion          int64
	Now                      time.Time
}

// SCIMUserDeactivationRecord captures governed deprovisioning inputs.
type SCIMUserDeactivationRecord struct {
	AccountID           string
	ConnectionID        string
	TenantID            string
	ApplicationID       string
	RealmID             string
	FederatedIdentityID string
	ActorID             string
	RevokeSessions      bool
	Reason              string
	Now                 time.Time
}

// SCIMUserReactivationRecord captures governed reactivation inputs.
type SCIMUserReactivationRecord struct {
	AccountID           string
	ConnectionID        string
	TenantID            string
	ApplicationID       string
	RealmID             string
	FederatedIdentityID string
	ActorID             string
	Now                 time.Time
}

// SCIMGroupCreateRecord projects a new SCIM group into auth.groups.
type SCIMGroupCreateRecord struct {
	Resource    SCIMResourceRow
	Description string
	ActorID     string
	Now         time.Time
}

// SCIMGroupUpdateRecord updates one SCIM group projection optimistically.
type SCIMGroupUpdateRecord struct {
	Resource        SCIMResourceRow
	Description     string
	ActorID         string
	ExpectedVersion int64
	Now             time.Time
}

// SCIMGroupMemberRow is one projected SCIM group member (SCIM user).
type SCIMGroupMemberRow struct {
	ID          string
	UserName    string
	DisplayName string
}

// SCIMGroupMemberAddRecord inserts one active group membership projection.
type SCIMGroupMemberAddRecord struct {
	ID        string
	TenantID  string
	GroupID   string
	AccountID string
	ActorID   string
	Now       time.Time
}

// SCIMAuditEvent is append-only SCIM provisioning evidence.
type SCIMAuditEvent struct {
	ID           string
	TenantID     string
	EventType    string
	UserID       string
	ClientID     string
	ConnectionID string
	ResourceType string
	ResourceID   string
	Action       string
	Outcome      string
	ActorID      string
	ReasonCodes  []string
	Metadata     map[string]any
	OccurredAt   time.Time
}

// SCIMRepository owns SCIM provisioning SQL.
type SCIMRepository struct {
	pool *pgxpool.Pool
}

// NewSCIMRepository builds the repository from the shared store.
func NewSCIMRepository(st *Store) *SCIMRepository {
	if st == nil {
		return nil
	}
	return &SCIMRepository{pool: st.Pool()}
}

func (r *SCIMRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

func newSCIMUUIDv7(now time.Time) (string, error) {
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

// --- connection + config/credential lifecycle ---

const scimConnectionSelect = `SELECT ic.id::text, ic.application_id::text,
	ic.client_id::text, ic.config_version, ic.connection_key, ic.issuer,
	ic.protocol, ic.realm_id::text, COALESCE(ic.secret_ref, ''), ic.status,
	COALESCE(a.status, ''), COALESCE(ir.status, ''),
	COALESCE(NULLIF(ic.tenant_id::text, ''), COALESCE((
		SELECT cd.tenant_id::text FROM auth.connection_domains cd
		WHERE cd.connection_id = ic.id AND cd.verification_status = 'verified'
		ORDER BY cd.created_at ASC, cd.id ASC LIMIT 1
	), '')),
	ic.created_at, ic.updated_at, ic.deleted_at
	FROM auth.identity_connections ic
	LEFT JOIN auth.applications a ON a.id = ic.application_id
	LEFT JOIN auth.identity_realms ir ON ir.id = ic.realm_id
	WHERE ic.deleted_at IS NULL`

func scanSCIMConnection(row rowScanner) (*SCIMConnectionRow, error) {
	var out SCIMConnectionRow
	if err := row.Scan(
		&out.ID, &out.ApplicationID, &out.ClientID, &out.ConfigVersion,
		&out.ConnectionKey, &out.Issuer, &out.Protocol, &out.RealmID,
		&out.SecretRef, &out.Status, &out.ApplicationStatus, &out.RealmStatus,
		&out.TenantID, &out.CreatedAt, &out.UpdatedAt, &out.DeletedAt,
	); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSCIMConnection resolves an exact connection by platform UUID or exact
// connection_key. Ambiguous key matches fail closed.
func (r *SCIMRepository) GetSCIMConnection(ctx context.Context, q Querier, connectionRef string) (*SCIMConnectionRow, error) {
	q = r.querier(q)
	ref := strings.TrimSpace(connectionRef)
	if q == nil || ref == "" {
		return nil, ErrSCIMConnectionNotFound
	}
	rows, err := q.Query(ctx, scimConnectionSelect+`
		AND (ic.id::text = $1 OR lower(ic.connection_key) = lower($1))
		ORDER BY ic.created_at ASC, ic.id ASC LIMIT 2`, ref)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*SCIMConnectionRow{}
	for rows.Next() {
		rec, err := scanSCIMConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrSCIMConnectionNotFound
	}
	if len(out) > 1 {
		return nil, ErrSCIMConnectionAmbiguous
	}
	return out[0], nil
}

// GetSCIMConnectionByID resolves one connection by its exact platform UUID
// without a connection_key fallback (used for scoped configuration updates).
func (r *SCIMRepository) GetSCIMConnectionByID(ctx context.Context, q Querier, id string) (*SCIMConnectionRow, error) {
	q = r.querier(q)
	id = strings.TrimSpace(id)
	if q == nil || !icUUIDLike(id) {
		return nil, ErrSCIMConnectionNotFound
	}
	out, err := scanSCIMConnection(q.QueryRow(ctx, scimConnectionSelect+` AND ic.id = $1::uuid`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSCIMConnectionNotFound
		}
		return nil, err
	}
	return out, nil
}

const scimConnectionConfigSelect = `SELECT id::text, tenant_id::text, application_id::text,
	realm_id::text, connection_id::text, enabled, credential_hash, credential_status,
	credential_expires_at, credential_rotated_at, credential_revoked_at,
	COALESCE(group_role_mappings::text, '{}'), allow_privileged_groups,
	deprovision_revoke_sessions, config_version, created_by::text, updated_by::text,
	created_at, updated_at
	FROM auth.scim_connection_configs`

func scanSCIMConnectionConfig(row rowScanner) (*SCIMConnectionConfigRow, error) {
	var out SCIMConnectionConfigRow
	var mappingsRaw string
	if err := row.Scan(
		&out.ID, &out.TenantID, &out.ApplicationID, &out.RealmID, &out.ConnectionID,
		&out.Enabled, &out.CredentialHash, &out.CredentialStatus,
		&out.CredentialExpiresAt, &out.CredentialRotatedAt, &out.CredentialRevokedAt,
		&mappingsRaw, &out.AllowPrivilegedGroups, &out.DeprovisionRevokeSessions,
		&out.ConfigVersion, &out.CreatedBy, &out.UpdatedBy, &out.CreatedAt, &out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	out.GroupRoleMappings = map[string][]string{}
	if strings.TrimSpace(mappingsRaw) != "" {
		if err := json.Unmarshal([]byte(mappingsRaw), &out.GroupRoleMappings); err != nil {
			return nil, fmt.Errorf("store: decode scim group_role_mappings: %w", err)
		}
	}
	return &out, nil
}

// GetSCIMConnectionConfig loads the config row for a connection, or nil when
// no per-connection SCIM config exists.
func (r *SCIMRepository) GetSCIMConnectionConfig(ctx context.Context, q Querier, connectionID string) (*SCIMConnectionConfigRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) {
		return nil, nil
	}
	row, err := scanSCIMConnectionConfig(q.QueryRow(ctx,
		scimConnectionConfigSelect+` WHERE connection_id = $1::uuid`, connectionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return row, nil
}

// CreateSCIMConnectionConfig inserts one config row with a hashed credential.
func (r *SCIMRepository) CreateSCIMConnectionConfig(ctx context.Context, q Querier, in SCIMConnectionConfigCreateInput) (*SCIMConnectionConfigRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.ID) || !icUUIDLike(in.ConnectionID) || !icUUIDLike(in.TenantID) ||
		!icUUIDLike(in.ApplicationID) || !icUUIDLike(in.RealmID) || !icUUIDLike(in.UpdatedBy) {
		return nil, errors.New("store: scim connection config requires uuid ids")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	mappings := in.GroupRoleMappings
	if mappings == nil {
		mappings = map[string][]string{}
	}
	rawMappings, err := json.Marshal(mappings)
	if err != nil {
		return nil, fmt.Errorf("store: encode scim group_role_mappings: %w", err)
	}
	createdBy := in.CreatedBy
	if strings.TrimSpace(createdBy) == "" {
		createdBy = in.UpdatedBy
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-connection-config:"+in.ConnectionID); err != nil {
		return nil, err
	}
	var existing int
	if err := q.QueryRow(ctx, `SELECT 1 FROM auth.scim_connection_configs
		WHERE connection_id = $1::uuid LIMIT 1`, in.ConnectionID).Scan(&existing); err == nil {
		return nil, ErrSCIMConnectionConfigConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	_, err = q.Exec(ctx, `INSERT INTO auth.scim_connection_configs
		(id, tenant_id, application_id, realm_id, connection_id, enabled,
		 credential_hash, credential_status, credential_expires_at, credential_rotated_at,
		 group_role_mappings, allow_privileged_groups, deprovision_revoke_sessions,
		 config_version, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6,
		 $7, 'active', $8, $9, $10::jsonb, $11, $12, 1, $13::uuid, $14::uuid, $15, $15)`,
		in.ID, in.TenantID, in.ApplicationID, in.RealmID, in.ConnectionID, in.Enabled,
		strings.TrimSpace(in.CredentialHash), in.CredentialExpiresAt, &now,
		string(rawMappings), in.AllowPrivilegedGroups, in.DeprovisionRevokeSessions,
		createdBy, in.UpdatedBy, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMConnectionConfigConflict
		}
		return nil, fmt.Errorf("store: create scim connection config: %w", err)
	}
	return r.GetSCIMConnectionConfig(ctx, q, in.ConnectionID)
}

// UpdateSCIMConnectionConfig updates mutable config fields and bumps
// config_version. ExpectedVersion > 0 enforces optimistic concurrency.
func (r *SCIMRepository) UpdateSCIMConnectionConfig(ctx context.Context, q Querier, in SCIMConnectionConfigUpdateInput) (*SCIMConnectionConfigRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.ConnectionID) || !icUUIDLike(in.TenantID) || !icUUIDLike(in.UpdatedBy) {
		return nil, errors.New("store: scim connection config update requires uuid ids")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	mappings := in.GroupRoleMappings
	if mappings == nil {
		mappings = map[string][]string{}
	}
	rawMappings, err := json.Marshal(mappings)
	if err != nil {
		return nil, fmt.Errorf("store: encode scim group_role_mappings: %w", err)
	}
	sql := `UPDATE auth.scim_connection_configs SET
		enabled = $3, group_role_mappings = $4::jsonb,
		allow_privileged_groups = $5, deprovision_revoke_sessions = $6,
		updated_by = $7::uuid, config_version = config_version + 1, updated_at = $8
		WHERE connection_id = $1::uuid AND tenant_id = $2::uuid`
	args := []any{in.ConnectionID, in.TenantID, in.Enabled, string(rawMappings),
		in.AllowPrivilegedGroups, in.DeprovisionRevokeSessions, in.UpdatedBy, now}
	if in.ExpectedVersion > 0 {
		args = append(args, in.ExpectedVersion)
		sql += fmt.Sprintf(` AND config_version = $%d`, len(args))
	}
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMConnectionConfigConflict
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		current, getErr := r.GetSCIMConnectionConfig(ctx, q, in.ConnectionID)
		if getErr != nil {
			return nil, getErr
		}
		if current == nil {
			return nil, ErrSCIMConnectionConfigNotFound
		}
		return nil, ErrSCIMConnectionConfigConflict
	}
	return r.GetSCIMConnectionConfig(ctx, q, in.ConnectionID)
}

// RotateSCIMCredential replaces the connection credential hash and returns
// the updated config row.
func (r *SCIMRepository) RotateSCIMCredential(ctx context.Context, q Querier, connectionID, tenantID, credentialHash, actorID string, expiresAt *time.Time, now time.Time) (*SCIMConnectionConfigRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || !icUUIDLike(tenantID) || !icUUIDLike(actorID) ||
		strings.TrimSpace(credentialHash) == "" {
		return nil, errors.New("store: scim credential rotation requires ids and hash")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_connection_configs SET
		credential_hash = $3, credential_status = 'active', credential_expires_at = $4,
		credential_rotated_at = $5, credential_revoked_at = NULL,
		updated_by = $6::uuid, config_version = config_version + 1, updated_at = $5
		WHERE connection_id = $1::uuid AND tenant_id = $2::uuid`,
		connectionID, tenantID, strings.TrimSpace(credentialHash), expiresAt, now, actorID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrSCIMConnectionConfigNotFound
	}
	return r.GetSCIMConnectionConfig(ctx, q, connectionID)
}

// RevokeSCIMCredential marks the connection credential revoked. Constant-time
// verification still runs in the service and fails closed on status.
func (r *SCIMRepository) RevokeSCIMCredential(ctx context.Context, q Querier, connectionID, tenantID, actorID string, now time.Time) (*SCIMConnectionConfigRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || !icUUIDLike(tenantID) || !icUUIDLike(actorID) {
		return nil, errors.New("store: scim credential revoke requires uuid ids")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_connection_configs SET
		credential_status = 'revoked', credential_revoked_at = $3,
		updated_by = $4::uuid, config_version = config_version + 1, updated_at = $3
		WHERE connection_id = $1::uuid AND tenant_id = $2::uuid`,
		connectionID, tenantID, now, actorID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrSCIMConnectionConfigNotFound
	}
	return r.GetSCIMConnectionConfig(ctx, q, connectionID)
}

// --- SCIM resource mappings ---

const scimResourceSelect = `SELECT id::text, tenant_id::text, connection_id::text,
	application_id::text, realm_id::text, resource_type, COALESCE(external_id, ''),
	COALESCE(user_name, ''), COALESCE(display_name, ''), COALESCE(given_name, ''),
	COALESCE(family_name, ''), COALESCE(emails::text, '[]'), active, status, version,
	COALESCE(federated_identity_id::text, ''), last_modified, created_at, updated_at, deleted_at
	FROM auth.scim_resources`

func scanSCIMResource(row rowScanner) (*SCIMResourceRow, error) {
	var out SCIMResourceRow
	if err := row.Scan(
		&out.ID, &out.TenantID, &out.ConnectionID, &out.ApplicationID, &out.RealmID,
		&out.ResourceType, &out.ExternalID, &out.UserName, &out.DisplayName,
		&out.GivenName, &out.FamilyName, &out.EmailsJSON, &out.Active, &out.Status,
		&out.Version, &out.FederatedIdentityID, &out.LastModified, &out.CreatedAt,
		&out.UpdatedAt, &out.DeletedAt,
	); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSCIMResource loads one live mapping row scoped by connection and tenant.
func (r *SCIMRepository) GetSCIMResource(ctx context.Context, q Querier, connectionID, tenantID, resourceType, id string, forUpdate bool) (*SCIMResourceRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || !icUUIDLike(tenantID) || !icUUIDLike(id) {
		return nil, ErrSCIMResourceNotFound
	}
	sql := scimResourceSelect + ` WHERE connection_id = $1::uuid AND tenant_id = $2::uuid
		AND resource_type = $3 AND id = $4::uuid AND deleted_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	out, err := scanSCIMResource(q.QueryRow(ctx, sql, connectionID, tenantID, resourceType, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSCIMResourceNotFound
		}
		return nil, err
	}
	return out, nil
}

// LookupSCIMConflict returns the conflicting field name ("externalId",
// "userName", or "displayName") for an active mapping, or "" when none.
func (r *SCIMRepository) LookupSCIMConflict(ctx context.Context, q Querier, connectionID, resourceType, externalID, userName, displayName, excludeID string) (string, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) {
		return "", errors.New("store: scim conflict lookup requires connection id")
	}
	excludeID = strings.TrimSpace(excludeID)
	if strings.TrimSpace(externalID) != "" {
		var one int
		err := q.QueryRow(ctx, `SELECT 1 FROM auth.scim_resources
			WHERE connection_id = $1::uuid AND resource_type = $2
				AND external_id = $3 AND deleted_at IS NULL
				AND ($4 = '' OR id::text <> $4) LIMIT 1`,
			connectionID, resourceType, strings.TrimSpace(externalID), excludeID).Scan(&one)
		if err == nil {
			return "externalId", nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	if resourceType == "user" && strings.TrimSpace(userName) != "" {
		var one int
		err := q.QueryRow(ctx, `SELECT 1 FROM auth.scim_resources
			WHERE connection_id = $1::uuid AND resource_type = 'user'
				AND lower(user_name) = lower($2) AND deleted_at IS NULL
				AND ($3 = '' OR id::text <> $3) LIMIT 1`,
			connectionID, strings.TrimSpace(userName), excludeID).Scan(&one)
		if err == nil {
			return "userName", nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	if resourceType == "group" && strings.TrimSpace(displayName) != "" {
		var one int
		err := q.QueryRow(ctx, `SELECT 1 FROM auth.scim_resources
			WHERE connection_id = $1::uuid AND resource_type = 'group'
				AND lower(display_name) = lower($2) AND deleted_at IS NULL
				AND ($3 = '' OR id::text <> $3) LIMIT 1`,
			connectionID, strings.TrimSpace(displayName), excludeID).Scan(&one)
		if err == nil {
			return "displayName", nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", err
		}
	}
	return "", nil
}

func buildSCIMFilterSQL(filter *SCIMResourceFilter, args *[]any) (string, error) {
	if filter == nil {
		return "", nil
	}
	clauseFor := func(attr, value string) (string, error) {
		*args = append(*args, value)
		placeholder := fmt.Sprintf("$%d", len(*args))
		switch attr {
		case "id":
			return "id::text = " + placeholder, nil
		case "userName":
			return "lower(user_name) = lower(" + placeholder + ")", nil
		case "externalId":
			return "external_id = " + placeholder, nil
		case "displayName":
			return "lower(display_name) = lower(" + placeholder + ")", nil
		case "active":
			lower := strings.ToLower(strings.TrimSpace(value))
			if lower != "true" && lower != "false" {
				return "", errors.New("store: scim active filter must be true or false")
			}
			return "active = " + placeholder + "::boolean", nil
		default:
			return "", fmt.Errorf("store: unsupported scim filter attribute %q", attr)
		}
	}
	if len(filter.And) > 0 {
		parts := make([]string, 0, len(filter.And))
		for i := range filter.And {
			sub, err := buildSCIMFilterSQL(&filter.And[i], args)
			if err != nil {
				return "", err
			}
			if sub != "" {
				parts = append(parts, "("+sub+")")
			}
		}
		return strings.Join(parts, " AND "), nil
	}
	if strings.TrimSpace(filter.Attribute) == "" {
		return "", errors.New("store: scim filter attribute is required")
	}
	return clauseFor(filter.Attribute, filter.Value)
}

// ListSCIMResources returns total + bounded page for one scoped resource type.
func (r *SCIMRepository) ListSCIMResources(ctx context.Context, q Querier, params SCIMResourceListParams) ([]SCIMResourceRow, int, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(params.ConnectionID) || !icUUIDLike(params.TenantID) ||
		(params.ResourceType != "user" && params.ResourceType != "group") {
		return []SCIMResourceRow{}, 0, errors.New("store: scim list requires scoped ids and type")
	}
	args := []any{params.ConnectionID, params.TenantID, params.ResourceType}
	where := ` WHERE connection_id = $1::uuid AND tenant_id = $2::uuid
		AND resource_type = $3 AND deleted_at IS NULL`
	if params.Filter != nil {
		clause, err := buildSCIMFilterSQL(params.Filter, &args)
		if err != nil {
			return nil, 0, err
		}
		if clause != "" {
			where += ` AND (` + clause + `)`
		}
	}
	var total int
	if err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.scim_resources`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	if params.Limit <= 0 {
		return []SCIMResourceRow{}, total, nil
	}
	offset := params.Offset
	if offset < 0 {
		offset = 0
	}
	limit := params.Limit
	args = append(args, limit, offset)
	sql := scimResourceSelect + where +
		fmt.Sprintf(` ORDER BY created_at ASC, id ASC LIMIT $%d OFFSET $%d`, len(args)-1, len(args))
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []SCIMResourceRow{}
	for rows.Next() {
		rec, err := scanSCIMResource(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, *rec)
	}
	return out, total, rows.Err()
}

func scimUserStatus(active bool) string {
	if active {
		return "active"
	}
	return "suspended"
}

func scimMembershipStatus(active bool) string {
	if active {
		return "active"
	}
	return "suspended"
}

// CreateSCIMUser inserts the canonical account, optional verified email
// identifier, federated identity link, application/tenant memberships, and
// SCIM resource mapping in the caller transaction.
func (r *SCIMRepository) CreateSCIMUser(ctx context.Context, q Querier, in SCIMUserCreateRecord) (*SCIMResourceRow, error) {
	q = r.querier(q)
	res := in.Resource
	if q == nil || !icUUIDLike(res.ID) || !icUUIDLike(res.TenantID) || !icUUIDLike(res.ConnectionID) ||
		!icUUIDLike(res.ApplicationID) || !icUUIDLike(res.RealmID) || !icUUIDLike(res.FederatedIdentityID) ||
		!icUUIDLike(in.ActorID) || strings.TrimSpace(in.ProviderSubjectHash) == "" {
		return nil, errors.New("store: scim user create requires uuid ids and subject hash")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	accountStatus := scimUserStatus(res.Active)
	fedStatus := scimUserStatus(res.Active)
	membershipStatus := scimMembershipStatus(res.Active)
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-subject:"+res.ConnectionID+":"+in.ProviderSubjectHash); err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.accounts
		(id, realm_id, principal_type, status, display_name_encrypted,
		 authorization_version, security_version, created_by, updated_by,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, 'human', $3, NULLIF($4, ''), 1, 1,
		 $1::uuid, $1::uuid, $5, $5)`,
		res.ID, res.RealmID, accountStatus, in.AccountDisplayNameSecret, now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, fmt.Errorf("store: insert scim account: %w", err)
	}
	if strings.TrimSpace(in.EmailHash) != "" {
		if !icUUIDLike(in.IdentifierID) {
			return nil, errors.New("store: scim email identifier id is invalid")
		}
		if _, err := q.Exec(ctx, `INSERT INTO auth.account_identifiers
			(id, account_id, realm_id, identifier_type, normalized_hash,
			 display_value_encrypted, status, verified_at, created_by, updated_by,
			 created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, $5, 'verified',
			 $6, $2::uuid, $2::uuid, $6, $6)`,
			in.IdentifierID, res.ID, res.RealmID, in.EmailHash,
			in.EmailDisplaySecret, now); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSCIMResourceConflict
			}
			return nil, fmt.Errorf("store: insert scim email identifier: %w", err)
		}
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.federated_identities
		(id, account_id, connection_id, provider_subject_hash, realm_id,
		 status, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5::uuid, $6,
		 $2::uuid, $2::uuid, $7, $7)`,
		res.FederatedIdentityID, res.ID, res.ConnectionID, in.ProviderSubjectHash,
		res.RealmID, fedStatus, now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, fmt.Errorf("store: insert scim federated identity: %w", err)
	}
	var suspendedAt *time.Time
	if membershipStatus != "active" {
		suspendedAt = &now
	}
	if icUUIDLike(in.ApplicationMembershipID) && icUUIDLike(res.ApplicationID) {
		if _, err := q.Exec(ctx, `INSERT INTO auth.application_memberships
			(id, application_id, account_id, status, membership_version,
			 accepted_at, suspended_at, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 1, $5,
			 $6, $3::uuid, $3::uuid, $5, $5)`,
			in.ApplicationMembershipID, res.ApplicationID, res.ID,
			membershipStatus, now, suspendedAt); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSCIMResourceConflict
			}
			return nil, fmt.Errorf("store: insert scim application membership: %w", err)
		}
	}
	if icUUIDLike(in.TenantMembershipID) && icUUIDLike(res.TenantID) {
		if _, err := q.Exec(ctx, `INSERT INTO auth.tenant_memberships
			(id, tenant_id, account_id, status, membership_version,
			 accepted_at, suspended_at, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 1, $5,
			 $6, $3::uuid, $3::uuid, $5, $5)`,
			in.TenantMembershipID, res.TenantID, res.ID,
			membershipStatus, now, suspendedAt); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSCIMResourceConflict
			}
			return nil, fmt.Errorf("store: insert scim tenant membership: %w", err)
		}
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.scim_resources
		(id, tenant_id, connection_id, application_id, realm_id, resource_type,
		 external_id, user_name, display_name, given_name, family_name, emails,
		 active, status, version, federated_identity_id, last_modified,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'user',
		 NULLIF($6, ''), $7, NULLIF($8, ''), $9, $10, $11::jsonb,
		 $12, $13, 1, $14::uuid, $15, $15, $15)`,
		res.ID, res.TenantID, res.ConnectionID, res.ApplicationID, res.RealmID,
		strings.TrimSpace(res.ExternalID), strings.TrimSpace(res.UserName),
		strings.TrimSpace(res.DisplayName), res.GivenName, res.FamilyName,
		res.EmailsJSON, res.Active, res.Status, res.FederatedIdentityID, now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, fmt.Errorf("store: insert scim user mapping: %w", err)
	}
	return r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "user", res.ID, false)
}

// UpdateSCIMUser updates one SCIM user projection with optimistic version
// enforcement and keeps account/identity/email projections in sync.
func (r *SCIMRepository) UpdateSCIMUser(ctx context.Context, q Querier, in SCIMUserUpdateRecord) (*SCIMResourceRow, error) {
	q = r.querier(q)
	res := in.Resource
	if q == nil || !icUUIDLike(res.ID) || !icUUIDLike(res.TenantID) || !icUUIDLike(res.ConnectionID) ||
		!icUUIDLike(res.RealmID) || !icUUIDLike(in.ActorID) || in.ExpectedVersion <= 0 {
		return nil, errors.New("store: scim user update requires ids and expected version")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-subject:"+res.ConnectionID+":"+in.ProviderSubjectHash); err != nil {
		return nil, err
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_resources SET
		external_id = NULLIF($5, ''), user_name = $6, display_name = NULLIF($7, ''),
		given_name = $8, family_name = $9, emails = $10::jsonb, active = $11,
		status = $12, version = version + 1, last_modified = $13, updated_at = $13
		WHERE id = $1::uuid AND connection_id = $2::uuid AND tenant_id = $3::uuid
			AND resource_type = 'user' AND deleted_at IS NULL AND version = $4`,
		res.ID, res.ConnectionID, res.TenantID, in.ExpectedVersion,
		strings.TrimSpace(res.ExternalID), strings.TrimSpace(res.UserName),
		strings.TrimSpace(res.DisplayName), res.GivenName, res.FamilyName,
		res.EmailsJSON, res.Active, res.Status, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		current, getErr := r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "user", res.ID, false)
		if getErr != nil {
			return nil, getErr
		}
		if current.Version != in.ExpectedVersion {
			return nil, ErrSCIMVersionConflict
		}
		return nil, ErrSCIMResourceNotFound
	}
	accountStatus := scimUserStatus(res.Active)
	if _, err := q.Exec(ctx, `UPDATE auth.accounts SET
		display_name_encrypted = NULLIF($3, ''), status = $4,
		updated_by = $5::uuid, updated_at = $6
		WHERE id = $1::uuid AND realm_id = $2::uuid AND deleted_at IS NULL`,
		res.ID, res.RealmID, in.AccountDisplayNameSecret, accountStatus, in.ActorID, now); err != nil {
		return nil, err
	}
	if strings.TrimSpace(res.FederatedIdentityID) != "" {
		if _, err := q.Exec(ctx, `UPDATE auth.federated_identities SET
			provider_subject_hash = $4, status = $5, updated_by = $6::uuid, updated_at = $7
			WHERE id = $1::uuid AND connection_id = $2::uuid AND realm_id = $3::uuid
				AND deleted_at IS NULL`,
			res.FederatedIdentityID, res.ConnectionID, res.RealmID,
			in.ProviderSubjectHash, scimUserStatus(res.Active), in.ActorID, now); err != nil {
			return nil, err
		}
	}
	// Keep the primary email identifier in sync when an email is present.
	if strings.TrimSpace(in.EmailHash) != "" {
		tag, err := q.Exec(ctx, `UPDATE auth.account_identifiers SET
			normalized_hash = $3, display_value_encrypted = $4, status = 'verified',
			verified_at = $5, updated_by = $6::uuid, updated_at = $5
			WHERE id = (
				SELECT id FROM auth.account_identifiers
				WHERE account_id = $1::uuid AND realm_id = $2::uuid
					AND identifier_type = 'email' AND deleted_at IS NULL
				ORDER BY created_at ASC, id ASC LIMIT 1
			)`, res.ID, res.RealmID, in.EmailHash, in.EmailDisplaySecret, now, in.ActorID)
		if err != nil {
			if isUniqueViolation(err) {
				return nil, ErrSCIMResourceConflict
			}
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			if !icUUIDLike(in.IdentifierID) {
				return nil, errors.New("store: scim email identifier id is invalid")
			}
			if _, err := q.Exec(ctx, `INSERT INTO auth.account_identifiers
				(id, account_id, realm_id, identifier_type, normalized_hash,
				 display_value_encrypted, status, verified_at, created_by, updated_by,
				 created_at, updated_at)
				VALUES ($1::uuid, $2::uuid, $3::uuid, 'email', $4, $5, 'verified',
				 $6, $2::uuid, $2::uuid, $6, $6)`,
				in.IdentifierID, res.ID, res.RealmID, in.EmailHash,
				in.EmailDisplaySecret, now); err != nil {
				if isUniqueViolation(err) {
					return nil, ErrSCIMResourceConflict
				}
				return nil, err
			}
		}
	} else if in.EmailClear {
		if _, err := q.Exec(ctx, `UPDATE auth.account_identifiers SET
			status = 'retired', deleted_at = $3, updated_by = $4::uuid, updated_at = $3
			WHERE account_id = $1::uuid AND realm_id = $2::uuid
				AND identifier_type = 'email' AND deleted_at IS NULL`,
			res.ID, res.RealmID, now, in.ActorID); err != nil {
			return nil, err
		}
	}
	return r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "user", res.ID, false)
}

// ApplySCIMUserDeactivation suspends the account and connection-bound
// federated identity, suspends managed memberships, revokes group
// memberships, and (per policy) revokes sessions/refresh tokens/families.
func (r *SCIMRepository) ApplySCIMUserDeactivation(ctx context.Context, q Querier, in SCIMUserDeactivationRecord) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.AccountID) || !icUUIDLike(in.ConnectionID) || !icUUIDLike(in.TenantID) ||
		!icUUIDLike(in.ApplicationID) || !icUUIDLike(in.RealmID) || !icUUIDLike(in.ActorID) {
		return errors.New("store: scim deactivation requires uuid ids")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" {
		reason = "scim_deprovisioned"
	}
	if _, err := q.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended',
		updated_by = $3::uuid, updated_at = $4
		WHERE id = $1::uuid AND realm_id = $2::uuid AND deleted_at IS NULL`,
		in.AccountID, in.RealmID, in.ActorID, now); err != nil {
		return err
	}
	if strings.TrimSpace(in.FederatedIdentityID) != "" {
		if _, err := q.Exec(ctx, `UPDATE auth.federated_identities SET status = 'suspended',
			updated_by = $5::uuid, updated_at = $6
			WHERE id = $1::uuid AND connection_id = $2::uuid AND realm_id = $3::uuid
				AND account_id = $4::uuid AND deleted_at IS NULL`,
			in.FederatedIdentityID, in.ConnectionID, in.RealmID, in.AccountID, in.ActorID, now); err != nil {
			return err
		}
	}
	if _, err := q.Exec(ctx, `UPDATE auth.application_memberships SET
		status = 'suspended', suspended_at = $3, membership_version = membership_version + 1,
		updated_by = $4::uuid, updated_at = $3
		WHERE account_id = $1::uuid AND application_id = $2::uuid
			AND status = 'active' AND deleted_at IS NULL`,
		in.AccountID, in.ApplicationID, now, in.ActorID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.tenant_memberships SET
		status = 'suspended', suspended_at = $3, membership_version = membership_version + 1,
		updated_by = $4::uuid, updated_at = $3
		WHERE account_id = $1::uuid AND tenant_id = $2::uuid
			AND status = 'active' AND deleted_at IS NULL`,
		in.AccountID, in.TenantID, now, in.ActorID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.group_memberships SET
		status = 'revoked', deleted_at = $3, updated_by = $4::uuid, updated_at = $3
		WHERE tenant_id = $1::uuid AND membership_id = $2::uuid
			AND status = 'active' AND deleted_at IS NULL`,
		in.TenantID, in.AccountID, now, in.ActorID); err != nil {
		return err
	}
	if !in.RevokeSessions {
		return nil
	}
	if _, err := q.Exec(ctx, `UPDATE auth.sessions SET status = 'revoked',
		revoked_at = $2, revoked_reason = $3, updated_at = $2
		WHERE account_id = $1::uuid AND status = 'active' AND revoked_at IS NULL AND deleted_at IS NULL`,
		in.AccountID, now, reason); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.refresh_tokens SET status = 'revoked',
		revoked_at = $2, revocation_reason = $3, updated_at = $2
		WHERE account_id = $1::uuid AND status IN ('active', 'consumed')
			AND revoked_at IS NULL AND deleted_at IS NULL`,
		in.AccountID, now, reason); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.refresh_families SET status = 'revoked',
		revoked_at = $2, updated_at = $2
		WHERE account_id = $1::uuid AND status = 'active' AND revoked_at IS NULL AND deleted_at IS NULL`,
		in.AccountID, now); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.access_tokens SET revoked_at = $2, updated_at = $2
		WHERE account_id = $1::uuid AND revoked_at IS NULL AND deleted_at IS NULL`,
		in.AccountID, now); err != nil {
		return err
	}
	return nil
}

// ApplySCIMUserReactivation restores account/federated identity and suspended
// managed memberships. Revoked group memberships require explicit re-add.
func (r *SCIMRepository) ApplySCIMUserReactivation(ctx context.Context, q Querier, in SCIMUserReactivationRecord) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.AccountID) || !icUUIDLike(in.ConnectionID) || !icUUIDLike(in.TenantID) ||
		!icUUIDLike(in.ApplicationID) || !icUUIDLike(in.RealmID) || !icUUIDLike(in.ActorID) {
		return errors.New("store: scim reactivation requires uuid ids")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `UPDATE auth.accounts SET status = 'active',
		updated_by = $3::uuid, updated_at = $4
		WHERE id = $1::uuid AND realm_id = $2::uuid AND deleted_at IS NULL`,
		in.AccountID, in.RealmID, in.ActorID, now); err != nil {
		return err
	}
	if strings.TrimSpace(in.FederatedIdentityID) != "" {
		if _, err := q.Exec(ctx, `UPDATE auth.federated_identities SET status = 'active',
			updated_by = $5::uuid, updated_at = $6
			WHERE id = $1::uuid AND connection_id = $2::uuid AND realm_id = $3::uuid
				AND account_id = $4::uuid AND deleted_at IS NULL`,
			in.FederatedIdentityID, in.ConnectionID, in.RealmID, in.AccountID, in.ActorID, now); err != nil {
			return err
		}
	}
	if _, err := q.Exec(ctx, `UPDATE auth.application_memberships SET
		status = 'active', suspended_at = NULL, accepted_at = COALESCE(accepted_at, $3),
		membership_version = membership_version + 1, updated_by = $4::uuid, updated_at = $3
		WHERE account_id = $1::uuid AND application_id = $2::uuid
			AND status = 'suspended' AND deleted_at IS NULL`,
		in.AccountID, in.ApplicationID, now, in.ActorID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.tenant_memberships SET
		status = 'active', suspended_at = NULL, accepted_at = COALESCE(accepted_at, $3),
		membership_version = membership_version + 1, updated_by = $4::uuid, updated_at = $3
		WHERE account_id = $1::uuid AND tenant_id = $2::uuid
			AND status = 'suspended' AND deleted_at IS NULL`,
		in.AccountID, in.TenantID, now, in.ActorID); err != nil {
		return err
	}
	return nil
}

// MarkSCIMResourceDeleted soft-deletes one mapping row and bumps its version.
func (r *SCIMRepository) MarkSCIMResourceDeleted(ctx context.Context, q Querier, connectionID, tenantID, resourceType, id string, expectedVersion int64, now time.Time) (*SCIMResourceRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || !icUUIDLike(tenantID) || !icUUIDLike(id) || expectedVersion <= 0 {
		return nil, ErrSCIMResourceNotFound
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	current, err := r.GetSCIMResource(ctx, q, connectionID, tenantID, resourceType, id, false)
	if err != nil {
		return nil, err
	}
	if current.Version != expectedVersion {
		return nil, ErrSCIMVersionConflict
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_resources SET
		active = false, status = 'deleted', deleted_at = $6, last_modified = $6,
		updated_at = $6, version = version + 1
		WHERE id = $1::uuid AND connection_id = $2::uuid AND tenant_id = $3::uuid
			AND resource_type = $4 AND deleted_at IS NULL AND version = $5`,
		id, connectionID, tenantID, resourceType, expectedVersion, now)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrSCIMVersionConflict
	}
	updated, err := r.GetSCIMResource(ctx, q, connectionID, tenantID, resourceType, id, false)
	if err != nil {
		// Deleted rows are intentionally excluded by GetSCIMResource; return
		// the pre-delete snapshot with version incremented.
		current.Version++
		current.Active = false
		current.Status = "deleted"
		current.DeletedAt = &now
		current.LastModified = now
		current.UpdatedAt = now
		return current, nil
	}
	return updated, nil
}

// --- groups + memberships ---

// CreateSCIMGroup inserts auth.groups plus the SCIM mapping row.
func (r *SCIMRepository) CreateSCIMGroup(ctx context.Context, q Querier, in SCIMGroupCreateRecord) (*SCIMResourceRow, error) {
	q = r.querier(q)
	res := in.Resource
	if q == nil || !icUUIDLike(res.ID) || !icUUIDLike(res.TenantID) || !icUUIDLike(res.ConnectionID) ||
		!icUUIDLike(res.ApplicationID) || !icUUIDLike(res.RealmID) || !icUUIDLike(in.ActorID) ||
		strings.TrimSpace(res.DisplayName) == "" {
		return nil, errors.New("store: scim group create requires ids and display name")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-group-name:"+res.ConnectionID+":"+strings.ToLower(strings.TrimSpace(res.DisplayName))); err != nil {
		return nil, err
	}
	description := strings.TrimSpace(in.Description)
	if len(description) > 500 {
		description = description[:500]
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.groups
		(id, tenant_id, description, name, status, version, created_by, updated_by,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, NULLIF($3, ''), $4, 'active', 1,
		 $5::uuid, $5::uuid, $6, $6)`,
		res.ID, res.TenantID, description, strings.TrimSpace(res.DisplayName), in.ActorID, now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, fmt.Errorf("store: insert scim auth group: %w", err)
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.scim_resources
		(id, tenant_id, connection_id, application_id, realm_id, resource_type,
		 external_id, display_name, active, status, version, last_modified,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, 'group',
		 NULLIF($6, ''), $7, true, 'active', 1, $8, $8, $8)`,
		res.ID, res.TenantID, res.ConnectionID, res.ApplicationID, res.RealmID,
		strings.TrimSpace(res.ExternalID), strings.TrimSpace(res.DisplayName), now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, fmt.Errorf("store: insert scim group mapping: %w", err)
	}
	return r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "group", res.ID, false)
}

// UpdateSCIMGroup updates auth.groups and the SCIM mapping optimistically.
func (r *SCIMRepository) UpdateSCIMGroup(ctx context.Context, q Querier, in SCIMGroupUpdateRecord) (*SCIMResourceRow, error) {
	q = r.querier(q)
	res := in.Resource
	if q == nil || !icUUIDLike(res.ID) || !icUUIDLike(res.TenantID) || !icUUIDLike(res.ConnectionID) ||
		!icUUIDLike(in.ActorID) || in.ExpectedVersion <= 0 || strings.TrimSpace(res.DisplayName) == "" {
		return nil, errors.New("store: scim group update requires ids, version, display name")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-group-name:"+res.ConnectionID+":"+strings.ToLower(strings.TrimSpace(res.DisplayName))); err != nil {
		return nil, err
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_resources SET
		external_id = NULLIF($5, ''), display_name = $6, version = version + 1,
		last_modified = $7, updated_at = $7
		WHERE id = $1::uuid AND connection_id = $2::uuid AND tenant_id = $3::uuid
			AND resource_type = 'group' AND deleted_at IS NULL AND version = $4`,
		res.ID, res.ConnectionID, res.TenantID, in.ExpectedVersion,
		strings.TrimSpace(res.ExternalID), strings.TrimSpace(res.DisplayName), now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrSCIMResourceConflict
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		current, getErr := r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "group", res.ID, false)
		if getErr != nil {
			return nil, getErr
		}
		if current.Version != in.ExpectedVersion {
			return nil, ErrSCIMVersionConflict
		}
		return nil, ErrSCIMResourceNotFound
	}
	description := strings.TrimSpace(in.Description)
	if len(description) > 500 {
		description = description[:500]
	}
	if _, err := q.Exec(ctx, `UPDATE auth.groups SET
		name = $3, description = NULLIF($4, ''), version = version + 1,
		updated_by = $5::uuid, updated_at = $6
		WHERE id = $1::uuid AND tenant_id = $2::uuid AND deleted_at IS NULL`,
		res.ID, res.TenantID, strings.TrimSpace(res.DisplayName), description, in.ActorID, now); err != nil {
		return nil, err
	}
	return r.GetSCIMResource(ctx, q, res.ConnectionID, res.TenantID, "group", res.ID, false)
}

// DeleteSCIMGroup soft-deletes the mapping/group and revokes active
// group memberships.
func (r *SCIMRepository) DeleteSCIMGroup(ctx context.Context, q Querier, connectionID, tenantID, groupID, actorID string, expectedVersion int64, now time.Time) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || !icUUIDLike(tenantID) || !icUUIDLike(groupID) ||
		!icUUIDLike(actorID) || expectedVersion <= 0 {
		return ErrSCIMResourceNotFound
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	current, err := r.GetSCIMResource(ctx, q, connectionID, tenantID, "group", groupID, false)
	if err != nil {
		return err
	}
	if current.Version != expectedVersion {
		return ErrSCIMVersionConflict
	}
	tag, err := q.Exec(ctx, `UPDATE auth.scim_resources SET
		active = false, status = 'deleted', deleted_at = $5, last_modified = $5,
		updated_at = $5, version = version + 1
		WHERE id = $1::uuid AND connection_id = $2::uuid AND tenant_id = $3::uuid
			AND resource_type = 'group' AND deleted_at IS NULL AND version = $4`,
		groupID, connectionID, tenantID, expectedVersion, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrSCIMVersionConflict
	}
	if _, err := q.Exec(ctx, `UPDATE auth.groups SET status = 'retired', deleted_at = $3,
		version = version + 1, updated_by = $4::uuid, updated_at = $3
		WHERE id = $1::uuid AND tenant_id = $2::uuid AND deleted_at IS NULL`,
		groupID, tenantID, now, actorID); err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `UPDATE auth.group_memberships SET status = 'revoked',
		deleted_at = $3, updated_by = $4::uuid, updated_at = $3
		WHERE tenant_id = $1::uuid AND group_id = $2::uuid
			AND status = 'active' AND deleted_at IS NULL`,
		tenantID, groupID, now, actorID); err != nil {
		return err
	}
	return nil
}

// ListSCIMGroupMembers lists active user members projected in
// auth.group_memberships for this group/connection.
func (r *SCIMRepository) ListSCIMGroupMembers(ctx context.Context, q Querier, tenantID, connectionID, groupID string) ([]SCIMGroupMemberRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(connectionID) || !icUUIDLike(groupID) {
		return []SCIMGroupMemberRow{}, nil
	}
	rows, err := q.Query(ctx, `SELECT ur.id::text, COALESCE(ur.user_name, ''),
		COALESCE(ur.display_name, '')
		FROM auth.group_memberships gm
		JOIN auth.scim_resources ur ON ur.id = gm.membership_id
			AND ur.resource_type = 'user' AND ur.connection_id = $2::uuid
			AND ur.tenant_id = $1::uuid AND ur.deleted_at IS NULL
		WHERE gm.group_id = $3::uuid AND gm.tenant_id = $1::uuid
			AND gm.status = 'active' AND gm.deleted_at IS NULL
		ORDER BY lower(COALESCE(ur.user_name, '')), ur.id ASC`, tenantID, connectionID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SCIMGroupMemberRow{}
	for rows.Next() {
		var rec SCIMGroupMemberRow
		if err := rows.Scan(&rec.ID, &rec.UserName, &rec.DisplayName); err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// AddSCIMGroupMember idempotently creates an active membership projection.
func (r *SCIMRepository) AddSCIMGroupMember(ctx context.Context, q Querier, in SCIMGroupMemberAddRecord) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(in.ID) || !icUUIDLike(in.TenantID) || !icUUIDLike(in.GroupID) ||
		!icUUIDLike(in.AccountID) || !icUUIDLike(in.ActorID) {
		return errors.New("store: scim group member add requires uuid ids")
	}
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"scim-group-member:"+in.GroupID+":"+in.AccountID); err != nil {
		return err
	}
	var existing int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.group_memberships
		WHERE tenant_id = $1::uuid AND group_id = $2::uuid AND membership_id = $3::uuid
			AND status = 'active' AND deleted_at IS NULL LIMIT 1`,
		in.TenantID, in.GroupID, in.AccountID).Scan(&existing)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	_, err = q.Exec(ctx, `INSERT INTO auth.group_memberships
		(id, tenant_id, group_id, membership_id, status, created_by, updated_by,
		 created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 'active',
		 $5::uuid, $5::uuid, $6, $6)`,
		in.ID, in.TenantID, in.GroupID, in.AccountID, in.ActorID, now)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrSCIMResourceConflict
		}
		return fmt.Errorf("store: insert scim group member: %w", err)
	}
	return nil
}

// RemoveSCIMGroupMember revokes one active membership projection.
func (r *SCIMRepository) RemoveSCIMGroupMember(ctx context.Context, q Querier, tenantID, groupID, accountID, actorID string, now time.Time) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(groupID) || !icUUIDLike(accountID) || !icUUIDLike(actorID) {
		return errors.New("store: scim group member remove requires uuid ids")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	_, err := q.Exec(ctx, `UPDATE auth.group_memberships SET
		status = 'revoked', deleted_at = $4, updated_by = $5::uuid, updated_at = $4
		WHERE tenant_id = $1::uuid AND group_id = $2::uuid AND membership_id = $3::uuid
			AND status = 'active' AND deleted_at IS NULL`,
		tenantID, groupID, accountID, now, actorID)
	return err
}

// --- audit + outbox evidence ---

// RecordSCIMAuditEvent appends a security event and, when the canonical
// base.outbox table is provisioned, an idempotent outbox row inside the
// caller transaction.
func (r *SCIMRepository) RecordSCIMAuditEvent(ctx context.Context, q Querier, ev SCIMAuditEvent) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(ev.ID) || !icUUIDLike(ev.TenantID) || !icUUIDLike(ev.ConnectionID) {
		return errors.New("store: scim audit event requires uuid ids")
	}
	now := ev.OccurredAt
	if now.IsZero() {
		now = time.Now().UTC()
	}
	decision := "allow"
	switch strings.ToLower(strings.TrimSpace(ev.Outcome)) {
	case "denied", "failure", "failed":
		decision = "deny"
	}
	reasons := ev.ReasonCodes
	if len(reasons) == 0 && strings.TrimSpace(ev.EventType) != "" {
		reasons = []string{strings.TrimSpace(ev.EventType)}
	}
	reasonsJSON, err := json.Marshal(reasons)
	if err != nil {
		return err
	}
	metadata := map[string]any{}
	for key, value := range ev.Metadata {
		metadata[key] = value
	}
	if strings.TrimSpace(ev.Action) != "" {
		metadata["action"] = strings.TrimSpace(ev.Action)
	}
	if strings.TrimSpace(ev.ResourceType) != "" {
		metadata["resource_type"] = strings.TrimSpace(ev.ResourceType)
	}
	if strings.TrimSpace(ev.ResourceID) != "" {
		metadata["resource_id"] = strings.TrimSpace(ev.ResourceID)
	}
	if strings.TrimSpace(ev.ActorID) != "" {
		metadata["actor_id"] = strings.TrimSpace(ev.ActorID)
	}
	metadata["event_id"] = ev.ID
	metadataJSON, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.security_events
		(id, tenant_id, event_type, user_id, client_id, connection_id,
		 decision, reason_codes, occurred_at, metadata, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, NULLIF($4, '')::uuid, NULLIF($5, '')::uuid,
		 NULLIF($6, '')::uuid, $7, $8::jsonb, $9, $10::jsonb, $9, $9)`,
		ev.ID, ev.TenantID, strings.TrimSpace(ev.EventType), strings.TrimSpace(ev.UserID),
		strings.TrimSpace(ev.ClientID), strings.TrimSpace(ev.ConnectionID), decision,
		string(reasonsJSON), now, string(metadataJSON)); err != nil {
		return fmt.Errorf("store: record scim security event: %w", err)
	}
	var outboxPresent bool
	if err := q.QueryRow(ctx, `SELECT to_regclass('base.outbox') IS NOT NULL`).Scan(&outboxPresent); err != nil {
		return err
	}
	if !outboxPresent {
		return nil
	}
	eventType := strings.TrimSpace(ev.EventType)
	outboxType := "auth." + eventType
	payload := map[string]any{
		"event_id":      ev.ID,
		"event_type":    eventType,
		"tenant_id":     ev.TenantID,
		"connection_id": ev.ConnectionID,
		"resource_type": strings.TrimSpace(ev.ResourceType),
		"resource_id":   strings.TrimSpace(ev.ResourceID),
		"action":        strings.TrimSpace(ev.Action),
		"outcome":       decision,
		"occurred_at":   now.UTC().Format(time.RFC3339Nano),
	}
	if strings.TrimSpace(ev.UserID) != "" {
		payload["user_id"] = strings.TrimSpace(ev.UserID)
	}
	if strings.TrimSpace(ev.ActorID) != "" {
		payload["actor_id"] = strings.TrimSpace(ev.ActorID)
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	aggregate := strings.TrimSpace(ev.ResourceType)
	if aggregate == "" {
		aggregate = "resource"
	}
	if rid := strings.TrimSpace(ev.ResourceID); rid != "" {
		aggregate += ":" + rid
	}
	if _, err := q.Exec(ctx, `INSERT INTO base.outbox
		(id, schema, aggregate, type, payload, idempotency_key, status)
		VALUES ($1::uuid, 'auth', $2, $3, $4::jsonb, $5, 'pending')
		ON CONFLICT (idempotency_key) DO NOTHING`,
		ev.ID, aggregate, outboxType, string(payloadJSON), "auth.scim:"+ev.ID); err != nil {
		return fmt.Errorf("store: record scim outbox event: %w", err)
	}
	return nil
}
