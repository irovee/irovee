package store

// Federation connection persistence for the pilot auth module.
//
// Two related connection tables are owned here:
//   - auth.connections (tenant scoped provider connection config) with
//     auth.connection_clients and auth.connection_domains child rows;
//   - auth.identity_connections (realm/application scoped canonical
//     federation connection registry).
//
// Repository types are package-local (not methods on *Store) so they never
// shadow generated store.gen.go methods. All SQL stays in this file; ceremony
// and HTTP code call these methods. Tenant/realm/application identifiers are
// always supplied by the caller from authenticated token context or from a
// stored connection row, never from a request body selector.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrProviderConnectionNotFound          = errors.New("store: provider connection not found")
	ErrProviderConnectionNameConflict      = errors.New("store: provider connection name already exists")
	ErrProviderConnectionVersionConflict   = errors.New("store: provider connection version conflict")
	ErrProviderConnectionScopeDenied       = errors.New("store: provider connection tenant/application/realm scope mismatch")
	ErrConnectionClientNotFound            = errors.New("store: connection client not found")
	ErrConnectionClientConflict            = errors.New("store: connection client already exists")
	ErrConnectionClientClientInvalid       = errors.New("store: client is not owned by connection application")
	ErrConnectionDomainNotFound            = errors.New("store: connection domain not found")
	ErrConnectionDomainConflict            = errors.New("store: connection domain already claimed")
	ErrConnectionDomainInvalid             = errors.New("store: connection domain is invalid")
	ErrIdentityConnectionNotFound          = errors.New("store: identity connection not found")
	ErrIdentityConnectionKeyConflict       = errors.New("store: identity connection key already exists")
	ErrIdentityConnectionIssuerConflict    = errors.New("store: identity connection issuer already exists in realm")
	ErrIdentityConnectionScopeDenied       = errors.New("store: identity connection application/realm scope mismatch")
	ErrIdentityConnectionClientInvalid     = errors.New("store: identity connection client is not owned by application")
	ErrIdentityConnectionVersionConflict   = errors.New("store: identity connection version conflict")
	ErrIdentityConnectionAmbiguous         = errors.New("store: identity connection key resolves ambiguously")
	ErrFederationConnectionDomainNotBound  = errors.New("store: connection domain is not verified for connection")
	ErrFederationConnectionDomainAmbiguous = errors.New("store: connection domain is ambiguous")
)

const providerConnectionSelect = `SELECT c.id::text, c.tenant_id::text,
	COALESCE(t.app_id::text, ''), COALESCE(a.realm_id::text, ''),
	c.name, c.strategy, COALESCE(c.display_name, ''), c.status,
	c.is_domain_connection, c.show_as_button,
	COALESCE(c.configuration_encrypted, ''), COALESCE(c.configuration_key_reference, ''),
	COALESCE(c.metadata::text, '{}'), COALESCE(c.created_by, ''), COALESCE(c.updated_by, ''),
	c.version, c.created_at, c.updated_at
	FROM auth.connections c
	LEFT JOIN auth.tenants t ON t.id = c.tenant_id
	LEFT JOIN auth.applications a ON a.id = t.app_id`

// ProviderConnectionRow is the persisted auth.connections projection.
type ProviderConnectionRow struct {
	ID                        string
	TenantID                  string
	ApplicationID             string
	RealmID                   string
	Name                      string
	Strategy                  string
	DisplayName               string
	Status                    string
	IsDomainConnection        bool
	ShowAsButton              bool
	ConfigurationEncrypted    string
	ConfigurationKeyReference string
	Metadata                  map[string]any
	CreatedBy                 string
	UpdatedBy                 string
	Version                   int64
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}

// ProviderConnectionCreateInput carries explicit ids and timestamps for insert.
type ProviderConnectionCreateInput struct {
	ID                        string
	TenantID                  string
	Name                      string
	Strategy                  string
	DisplayName               string
	Status                    string
	IsDomainConnection        bool
	ShowAsButton              bool
	ConfigurationEncrypted    string
	ConfigurationKeyReference string
	MetadataJSON              string
	CreatedBy                 string
	UpdatedBy                 string
	Now                       time.Time
}

// ProviderConnectionUpdateInput carries mutable connection fields.
type ProviderConnectionUpdateInput struct {
	ID                        string
	TenantID                  string
	Name                      string
	DisplayName               string
	IsDomainConnection        bool
	ShowAsButton              bool
	ConfigurationEncrypted    string
	ConfigurationKeyReference string
	MetadataJSON              string
	UpdatedBy                 string
	ExpectedVersion           int64
	Now                       time.Time
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanProviderConnection(row rowScanner) (*ProviderConnectionRow, error) {
	var out ProviderConnectionRow
	var metadataRaw string
	if err := row.Scan(
		&out.ID, &out.TenantID, &out.ApplicationID, &out.RealmID,
		&out.Name, &out.Strategy, &out.DisplayName, &out.Status,
		&out.IsDomainConnection, &out.ShowAsButton,
		&out.ConfigurationEncrypted, &out.ConfigurationKeyReference,
		&metadataRaw, &out.CreatedBy, &out.UpdatedBy,
		&out.Version, &out.CreatedAt, &out.UpdatedAt,
	); err != nil {
		return nil, err
	}
	out.Metadata = map[string]any{}
	if strings.TrimSpace(metadataRaw) != "" {
		if err := json.Unmarshal([]byte(metadataRaw), &out.Metadata); err != nil {
			return nil, fmt.Errorf("store: decode connection metadata: %w", err)
		}
	}
	return &out, nil
}

// ProviderConnectionRepository owns provider connection SQL.
type ProviderConnectionRepository struct {
	pool *pgxpool.Pool
}

// NewProviderConnectionRepository builds the repository from the shared store.
func NewProviderConnectionRepository(st *Store) *ProviderConnectionRepository {
	if st == nil {
		return nil
	}
	return &ProviderConnectionRepository{pool: st.Pool()}
}

func (r *ProviderConnectionRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

// CheckProviderConnectionTenantScope verifies the tenant (and optional
// application/realm claims) all belong together and the tenant is live.
func (r *ProviderConnectionRepository) CheckProviderConnectionTenantScope(ctx context.Context, q Querier, tenantID, applicationID, realmID string) error {
	q = r.querier(q)
	tenantID = strings.TrimSpace(tenantID)
	applicationID = strings.TrimSpace(applicationID)
	realmID = strings.TrimSpace(realmID)
	if q == nil || !icUUIDLike(tenantID) {
		return ErrProviderConnectionScopeDenied
	}
	if applicationID != "" && !icUUIDLike(applicationID) {
		return ErrProviderConnectionScopeDenied
	}
	if realmID != "" && !icUUIDLike(realmID) {
		return ErrProviderConnectionScopeDenied
	}
	var one int
	err := q.QueryRow(ctx, `SELECT 1
		FROM auth.tenants t
		JOIN auth.applications a ON a.id = t.app_id AND a.deleted_at IS NULL
		WHERE t.id = $1::uuid AND t.active = true AND t.deleted_at IS NULL
			AND ($2 = '' OR t.app_id::text = $2)
			AND ($3 = '' OR a.realm_id::text = $3)`, tenantID, applicationID, realmID).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProviderConnectionScopeDenied
		}
		return err
	}
	return nil
}

// CreateProviderConnection inserts one tenant-scoped provider connection.
func (r *ProviderConnectionRepository) CreateProviderConnection(ctx context.Context, q Querier, in ProviderConnectionCreateInput) (*ProviderConnectionRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "active"
	}
	metadata := strings.TrimSpace(in.MetadataJSON)
	if metadata == "" {
		metadata = "{}"
	}
	cfgKey := strings.TrimSpace(in.ConfigurationKeyReference)
	if strings.TrimSpace(in.ConfigurationEncrypted) != "" && cfgKey == "" {
		return nil, errors.New("store: connection configuration key reference is required")
	}
	if strings.TrimSpace(in.ConfigurationEncrypted) == "" {
		cfgKey = ""
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"provider-connection-name:"+in.TenantID+":"+strings.ToLower(strings.TrimSpace(in.Name))); err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `INSERT INTO auth.connections
		(id, tenant_id, name, strategy, display_name, status,
		 is_domain_connection, show_as_button, configuration_encrypted,
		 configuration_key_reference, metadata, created_by, updated_by,
		 version, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, NULLIF($5, ''), $6,
		 $7, $8, NULLIF($9, ''), NULLIF($10, ''), $11::jsonb, NULLIF($12, ''),
		 NULLIF($13, ''), 1, $14, $14)`,
		in.ID, in.TenantID, strings.TrimSpace(in.Name), strings.TrimSpace(in.Strategy),
		strings.TrimSpace(in.DisplayName), status, in.IsDomainConnection,
		in.ShowAsButton, strings.TrimSpace(in.ConfigurationEncrypted), cfgKey,
		metadata, in.CreatedBy, in.UpdatedBy, now); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrProviderConnectionNameConflict
		}
		return nil, fmt.Errorf("store: create provider connection: %w", err)
	}
	return r.GetProviderConnection(ctx, q, in.TenantID, in.ID, "", false)
}

// GetProviderConnection loads one tenant-owned connection. Empty tenantID
// only works for the internal public federation path via the dedicated
// LookupProviderConnectionForFederation method.
func (r *ProviderConnectionRepository) GetProviderConnection(ctx context.Context, q Querier, tenantID, id string, strategy string, forUpdate bool) (*ProviderConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(id) {
		return nil, ErrProviderConnectionNotFound
	}
	sql := providerConnectionSelect + ` WHERE c.tenant_id = $1::uuid AND c.id = $2::uuid AND c.deleted_at IS NULL`
	if strings.TrimSpace(strategy) != "" {
		sql += ` AND c.strategy = $3`
	}
	if forUpdate {
		sql += ` FOR UPDATE OF c`
	}
	row := q.QueryRow(ctx, sql, tenantID, id)
	out, err := scanProviderConnection(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProviderConnectionNotFound
		}
		return nil, err
	}
	return out, nil
}

// LookupProviderConnectionForFederation loads a provider connection by id
// alone for public federation routing. Authority is derived from the stored
// connection's tenant/application/realm rows, never from request selectors.
func (r *ProviderConnectionRepository) LookupProviderConnectionForFederation(ctx context.Context, q Querier, id string, forUpdate bool) (*ProviderConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(id) {
		return nil, ErrProviderConnectionNotFound
	}
	sql := providerConnectionSelect + ` WHERE c.id = $1::uuid AND c.deleted_at IS NULL
		AND EXISTS (SELECT 1 FROM auth.tenants tx WHERE tx.id = c.tenant_id
			AND tx.active = true AND tx.deleted_at IS NULL)
		AND EXISTS (SELECT 1 FROM auth.applications ax
			JOIN auth.tenants tx2 ON tx2.app_id = ax.id AND tx2.id = c.tenant_id
			WHERE ax.deleted_at IS NULL AND ax.id = t.app_id)`
	if forUpdate {
		sql += ` FOR UPDATE OF c`
	}
	out, err := scanProviderConnection(q.QueryRow(ctx, sql, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProviderConnectionNotFound
		}
		return nil, err
	}
	return out, nil
}

// ListProviderConnections lists tenant connections with optional filters.
func (r *ProviderConnectionRepository) ListProviderConnections(ctx context.Context, q Querier, tenantID, strategy, status string) ([]ProviderConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) {
		return []ProviderConnectionRow{}, nil
	}
	args := []any{tenantID}
	sql := providerConnectionSelect + ` WHERE c.tenant_id = $1::uuid AND c.deleted_at IS NULL`
	if strings.TrimSpace(strategy) != "" {
		args = append(args, strings.TrimSpace(strategy))
		sql += fmt.Sprintf(` AND c.strategy = $%d`, len(args))
	}
	if strings.TrimSpace(status) != "" {
		args = append(args, strings.TrimSpace(status))
		sql += fmt.Sprintf(` AND c.status = $%d`, len(args))
	}
	sql += ` ORDER BY c.created_at DESC, c.id DESC`
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProviderConnectionRow{}
	for rows.Next() {
		rec, err := scanProviderConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// UpdateProviderConnection updates mutable fields and increments version.
func (r *ProviderConnectionRepository) UpdateProviderConnection(ctx context.Context, q Querier, in ProviderConnectionUpdateInput) (*ProviderConnectionRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	metadata := strings.TrimSpace(in.MetadataJSON)
	if metadata == "" {
		metadata = "{}"
	}
	cfgKey := strings.TrimSpace(in.ConfigurationKeyReference)
	if strings.TrimSpace(in.ConfigurationEncrypted) != "" && cfgKey == "" {
		return nil, errors.New("store: connection configuration key reference is required")
	}
	if strings.TrimSpace(in.ConfigurationEncrypted) == "" {
		cfgKey = ""
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"provider-connection-name:"+in.TenantID+":"+strings.ToLower(strings.TrimSpace(in.Name))); err != nil {
		return nil, err
	}
	sql := `UPDATE auth.connections SET
		name = $3, display_name = NULLIF($4, ''),
		is_domain_connection = $5, show_as_button = $6,
		configuration_encrypted = NULLIF($7, ''),
		configuration_key_reference = NULLIF($8, ''),
		metadata = $9::jsonb, updated_by = NULLIF($10, ''),
		version = version + 1, updated_at = $11
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL`
	args := []any{in.TenantID, in.ID, strings.TrimSpace(in.Name), strings.TrimSpace(in.DisplayName),
		in.IsDomainConnection, in.ShowAsButton, strings.TrimSpace(in.ConfigurationEncrypted),
		cfgKey, metadata, in.UpdatedBy, now}
	if in.ExpectedVersion > 0 {
		sql += ` AND version = $12`
		args = append(args, in.ExpectedVersion)
	}
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrProviderConnectionNameConflict
		}
		return nil, fmt.Errorf("store: update provider connection: %w", err)
	}
	if tag.RowsAffected() == 0 {
		existing, getErr := r.GetProviderConnection(ctx, q, in.TenantID, in.ID, "", false)
		if getErr != nil {
			return nil, getErr
		}
		if in.ExpectedVersion > 0 && existing.Version != in.ExpectedVersion {
			return nil, ErrProviderConnectionVersionConflict
		}
		return nil, ErrProviderConnectionNotFound
	}
	return r.GetProviderConnection(ctx, q, in.TenantID, in.ID, "", false)
}

// SetProviderConnectionStatus transitions status and bumps version.
func (r *ProviderConnectionRepository) SetProviderConnectionStatus(ctx context.Context, q Querier, tenantID, id, expectedStatus, status, actorID string, now time.Time) (*ProviderConnectionRow, error) {
	q = r.querier(q)
	sql := `UPDATE auth.connections SET status = $3, updated_by = NULLIF($4, ''),
		version = version + 1, updated_at = $5
		WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL`
	args := []any{tenantID, id, status, actorID, now}
	if strings.TrimSpace(expectedStatus) != "" {
		sql += ` AND status = $6`
		args = append(args, expectedStatus)
	}
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrProviderConnectionNotFound
	}
	return r.GetProviderConnection(ctx, q, tenantID, id, "", false)
}

// --- connection_clients ---

// ConnectionClientRow is one connection_clients row.
type ConnectionClientRow struct {
	ID           string
	ConnectionID string
	ClientID     string
	TenantID     string
	IsEnabled    bool
	CreatedBy    string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ConnectionClientCreateInput carries explicit ids for insert.
type ConnectionClientCreateInput struct {
	ID           string
	ConnectionID string
	ClientID     string
	TenantID     string
	IsEnabled    bool
	CreatedBy    string
	Now          time.Time
}

func scanConnectionClient(row rowScanner) (*ConnectionClientRow, error) {
	var out ConnectionClientRow
	if err := row.Scan(&out.ID, &out.ConnectionID, &out.ClientID, &out.TenantID,
		&out.IsEnabled, &out.CreatedBy, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, nil
}

// CheckProviderConnectionClientOwnership verifies client belongs to the
// connection tenant's application.
func (r *ProviderConnectionRepository) CheckProviderConnectionClientOwnership(ctx context.Context, q Querier, tenantID, connectionID, clientID string) error {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(connectionID) || !icUUIDLike(clientID) {
		return ErrConnectionClientClientInvalid
	}
	var one int
	err := q.QueryRow(ctx, `SELECT 1
		FROM auth.connections c
		JOIN auth.tenants t ON t.id = c.tenant_id AND t.active = true AND t.deleted_at IS NULL
		JOIN auth.applications a ON a.id = t.app_id AND a.deleted_at IS NULL
		JOIN auth.clients cl ON cl.id = $3::uuid AND cl.application_id = t.app_id
		WHERE c.id = $1::uuid AND c.tenant_id = $2::uuid AND c.deleted_at IS NULL`,
		connectionID, tenantID, clientID).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrConnectionClientClientInvalid
		}
		return err
	}
	return nil
}

// AddConnectionClient inserts one connection_clients link.
func (r *ProviderConnectionRepository) AddConnectionClient(ctx context.Context, q Querier, in ConnectionClientCreateInput) (*ConnectionClientRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if err := r.CheckProviderConnectionClientOwnership(ctx, q, in.TenantID, in.ConnectionID, in.ClientID); err != nil {
		return nil, err
	}
	_, err := q.Exec(ctx, `INSERT INTO auth.connection_clients
		(id, connection_id, client_id, tenant_id, is_enabled, created_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, NULLIF($6, ''), $7, $7)`,
		in.ID, in.ConnectionID, in.ClientID, in.TenantID, in.IsEnabled, in.CreatedBy, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConnectionClientConflict
		}
		return nil, fmt.Errorf("store: add connection client: %w", err)
	}
	return r.GetConnectionClient(ctx, q, in.TenantID, in.ConnectionID, in.ClientID)
}

// GetConnectionClient loads one link by connection+client.
func (r *ProviderConnectionRepository) GetConnectionClient(ctx context.Context, q Querier, tenantID, connectionID, clientID string) (*ConnectionClientRow, error) {
	q = r.querier(q)
	row := q.QueryRow(ctx, `SELECT id::text, connection_id::text, client_id::text, tenant_id::text,
		is_enabled, COALESCE(created_by, ''), created_at, updated_at
		FROM auth.connection_clients
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND client_id = $3::uuid`,
		tenantID, connectionID, clientID)
	out, err := scanConnectionClient(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionClientNotFound
		}
		return nil, err
	}
	return out, nil
}

// ListConnectionClients lists links for one connection in a tenant.
func (r *ProviderConnectionRepository) ListConnectionClients(ctx context.Context, q Querier, tenantID, connectionID string) ([]ConnectionClientRow, error) {
	q = r.querier(q)
	rows, err := q.Query(ctx, `SELECT id::text, connection_id::text, client_id::text, tenant_id::text,
		is_enabled, COALESCE(created_by, ''), created_at, updated_at
		FROM auth.connection_clients
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid
		ORDER BY created_at DESC, id DESC`, tenantID, connectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConnectionClientRow{}
	for rows.Next() {
		rec, err := scanConnectionClient(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// SetConnectionClientEnabled toggles one link and returns the row.
func (r *ProviderConnectionRepository) SetConnectionClientEnabled(ctx context.Context, q Querier, tenantID, connectionID, clientID string, enabled bool, now time.Time) (*ConnectionClientRow, error) {
	q = r.querier(q)
	tag, err := q.Exec(ctx, `UPDATE auth.connection_clients SET is_enabled = $4, updated_at = $5
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND client_id = $3::uuid`,
		tenantID, connectionID, clientID, enabled, now)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrConnectionClientNotFound
	}
	return r.GetConnectionClient(ctx, q, tenantID, connectionID, clientID)
}

// RemoveConnectionClient deletes one link.
func (r *ProviderConnectionRepository) RemoveConnectionClient(ctx context.Context, q Querier, tenantID, connectionID, clientID string) error {
	q = r.querier(q)
	tag, err := q.Exec(ctx, `DELETE FROM auth.connection_clients
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND client_id = $3::uuid`,
		tenantID, connectionID, clientID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConnectionClientNotFound
	}
	return nil
}

// CheckConnectionClientAllowed enforces the association rule only when the
// connection has explicit client links: no links means app-wide behavior;
// any link rows require a matching enabled row for the caller client.
func (r *ProviderConnectionRepository) CheckConnectionClientAllowed(ctx context.Context, q Querier, tenantID, connectionID, clientID string) (bool, error) {
	q = r.querier(q)
	var total int
	if err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.connection_clients
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid`, tenantID, connectionID).Scan(&total); err != nil {
		return false, err
	}
	if total == 0 {
		return true, nil
	}
	var enabled int
	if err := q.QueryRow(ctx, `SELECT COUNT(*) FROM auth.connection_clients
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid
			AND client_id = $3::uuid AND is_enabled = true`, tenantID, connectionID, clientID).Scan(&enabled); err != nil {
		return false, err
	}
	return enabled > 0, nil
}

// --- connection_domains ---

// ConnectionDomainRow is one connection_domains row.
type ConnectionDomainRow struct {
	ID                    string
	TenantID              string
	ConnectionID          string
	Domain                string
	VerificationStatus    string
	VerificationTokenHash string
	VerifiedAt            *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

// ConnectionDomainCreateInput carries explicit ids/tokens for insert.
type ConnectionDomainCreateInput struct {
	ID           string
	TenantID     string
	ConnectionID string
	Domain       string
	TokenHash    string
	Now          time.Time
}

func scanConnectionDomain(row rowScanner) (*ConnectionDomainRow, error) {
	var out ConnectionDomainRow
	if err := row.Scan(&out.ID, &out.TenantID, &out.ConnectionID, &out.Domain,
		&out.VerificationStatus, &out.VerificationTokenHash, &out.VerifiedAt,
		&out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, nil
}

const connectionDomainSelect = `SELECT id::text, tenant_id::text, connection_id::text, domain,
	verification_status, COALESCE(verification_token_hash, ''), verified_at,
	created_at, updated_at FROM auth.connection_domains`

// AddConnectionDomain inserts a pending normalized domain after enforcing
// global uniqueness among non-revoked domains. The caller supplies the
// normalized exact domain.
func (r *ProviderConnectionRepository) AddConnectionDomain(ctx context.Context, q Querier, in ConnectionDomainCreateInput) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if !icUUIDLike(in.TenantID) || !icUUIDLike(in.ConnectionID) || strings.TrimSpace(in.Domain) == "" {
		return nil, ErrConnectionDomainInvalid
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"connection-domain:"+in.Domain); err != nil {
		return nil, err
	}
	var existingConnection string
	err := q.QueryRow(ctx, `SELECT connection_id::text FROM auth.connection_domains
		WHERE lower(domain) = $1 AND verification_status <> 'revoked'
		LIMIT 1`, in.Domain).Scan(&existingConnection)
	if err == nil {
		return nil, ErrConnectionDomainConflict
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	// Reuse a previously revoked row for same tenant+connection+domain by
	// removing it before insert (unique constraint is on tuple regardless of
	// status).
	if _, err := q.Exec(ctx, `DELETE FROM auth.connection_domains
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND domain = $3
			AND verification_status = 'revoked'`, in.TenantID, in.ConnectionID, in.Domain); err != nil {
		return nil, err
	}
	_, err = q.Exec(ctx, `INSERT INTO auth.connection_domains
		(id, tenant_id, connection_id, domain, verification_status,
		 verification_token_hash, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'pending',
		 NULLIF($5, ''), $6, $6)`,
		in.ID, in.TenantID, in.ConnectionID, in.Domain, in.TokenHash, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrConnectionDomainConflict
		}
		return nil, fmt.Errorf("store: add connection domain: %w", err)
	}
	return r.GetConnectionDomain(ctx, q, in.TenantID, in.ConnectionID, in.ID)
}

// GetConnectionDomain loads one domain row scoped to tenant+connection.
func (r *ProviderConnectionRepository) GetConnectionDomain(ctx context.Context, q Querier, tenantID, connectionID, domainID string) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(connectionID) || !icUUIDLike(domainID) {
		return nil, ErrConnectionDomainNotFound
	}
	out, err := scanConnectionDomain(q.QueryRow(ctx, connectionDomainSelect+`
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND id = $3::uuid`,
		tenantID, connectionID, domainID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionDomainNotFound
		}
		return nil, err
	}
	return out, nil
}

// LockConnectionDomainForUpdate locks one domain row for verification/revoke.
func (r *ProviderConnectionRepository) LockConnectionDomainForUpdate(ctx context.Context, q Querier, tenantID, connectionID, domainID string) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(tenantID) || !icUUIDLike(connectionID) || !icUUIDLike(domainID) {
		return nil, ErrConnectionDomainNotFound
	}
	out, err := scanConnectionDomain(q.QueryRow(ctx, connectionDomainSelect+`
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND id = $3::uuid
		FOR UPDATE`, tenantID, connectionID, domainID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrConnectionDomainNotFound
		}
		return nil, err
	}
	return out, nil
}

// MarkConnectionDomainVerified sets verified status and timestamp.
func (r *ProviderConnectionRepository) MarkConnectionDomainVerified(ctx context.Context, q Querier, tenantID, connectionID, domainID string, now time.Time) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	_, err := q.Exec(ctx, `UPDATE auth.connection_domains SET verification_status = 'verified',
		verified_at = $4, updated_at = $4
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND id = $3::uuid
			AND verification_status = 'pending'`, tenantID, connectionID, domainID, now)
	if err != nil {
		return nil, err
	}
	return r.GetConnectionDomain(ctx, q, tenantID, connectionID, domainID)
}

// RevokeConnectionDomain marks a domain revoked.
func (r *ProviderConnectionRepository) RevokeConnectionDomain(ctx context.Context, q Querier, tenantID, connectionID, domainID string, now time.Time) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	_, err := q.Exec(ctx, `UPDATE auth.connection_domains SET verification_status = 'revoked',
		updated_at = $4
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND id = $3::uuid`,
		tenantID, connectionID, domainID, now)
	if err != nil {
		return nil, err
	}
	return r.GetConnectionDomain(ctx, q, tenantID, connectionID, domainID)
}

// DeleteConnectionDomain deletes a domain row.
func (r *ProviderConnectionRepository) DeleteConnectionDomain(ctx context.Context, q Querier, tenantID, connectionID, domainID string) error {
	q = r.querier(q)
	tag, err := q.Exec(ctx, `DELETE FROM auth.connection_domains
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid AND id = $3::uuid`,
		tenantID, connectionID, domainID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrConnectionDomainNotFound
	}
	return nil
}

// ListConnectionDomains lists domains for one connection/tenant.
func (r *ProviderConnectionRepository) ListConnectionDomains(ctx context.Context, q Querier, tenantID, connectionID string) ([]ConnectionDomainRow, error) {
	q = r.querier(q)
	rows, err := q.Query(ctx, connectionDomainSelect+`
		WHERE tenant_id = $1::uuid AND connection_id = $2::uuid
		ORDER BY created_at DESC, id DESC`, tenantID, connectionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConnectionDomainRow{}
	for rows.Next() {
		rec, err := scanConnectionDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// LookupVerifiedConnectionDomainForConnection returns the verified exact
// normalized domain row bound to connectionID, or not found.
func (r *ProviderConnectionRepository) LookupVerifiedConnectionDomainForConnection(ctx context.Context, q Querier, connectionID, domain string) (*ConnectionDomainRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(connectionID) || strings.TrimSpace(domain) == "" {
		return nil, ErrFederationConnectionDomainNotBound
	}
	rows, err := q.Query(ctx, connectionDomainSelect+`
		WHERE connection_id = $1::uuid AND lower(domain) = $2
			AND verification_status = 'verified'
		ORDER BY created_at ASC, id ASC LIMIT 2`, connectionID, domain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConnectionDomainRow{}
	for rows.Next() {
		rec, err := scanConnectionDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrFederationConnectionDomainNotBound
	}
	if len(out) > 1 {
		return nil, ErrFederationConnectionDomainAmbiguous
	}
	return &out[0], nil
}

// ListVerifiedConnectionDomainMatches returns all verified rows claiming the
// exact normalized domain across connections; callers fail closed on >1.
func (r *ProviderConnectionRepository) ListVerifiedConnectionDomainMatches(ctx context.Context, q Querier, domain string) ([]ConnectionDomainRow, error) {
	q = r.querier(q)
	if q == nil || strings.TrimSpace(domain) == "" {
		return []ConnectionDomainRow{}, nil
	}
	rows, err := q.Query(ctx, connectionDomainSelect+`
		WHERE lower(domain) = $1 AND verification_status = 'verified'
		ORDER BY created_at ASC, id ASC LIMIT 2`, domain)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ConnectionDomainRow{}
	for rows.Next() {
		rec, err := scanConnectionDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// --- identity_connections ---

// IdentityConnectionRow is one identity_connections row plus application and
// realm status projections for federation fail-closed checks.
type IdentityConnectionRow struct {
	ID                string
	ApplicationID     string
	ClientID          string
	ConfigVersion     int
	ConnectionKey     string
	CreatedBy         string
	DeletedAt         *time.Time
	Issuer            string
	Protocol          string
	RealmID           string
	SecretRef         string
	Status            string
	UpdatedBy         string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	ApplicationStatus string
	RealmStatus       string
}

// IdentityConnectionCreateInput carries explicit ids/timestamps.
type IdentityConnectionCreateInput struct {
	ID            string
	ApplicationID string
	ClientID      string
	ConfigVersion int
	ConnectionKey string
	Issuer        string
	Protocol      string
	RealmID       string
	SecretRef     string
	Status        string
	CreatedBy     string
	UpdatedBy     string
	Now           time.Time
}

// IdentityConnectionUpdateInput carries mutable fields and expected version.
type IdentityConnectionUpdateInput struct {
	ID              string
	ApplicationID   string
	RealmID         string
	ClientID        string
	ConnectionKey   string
	Issuer          string
	Protocol        string
	SecretRef       string
	UpdatedBy       string
	ExpectedVersion int
	Now             time.Time
}

type identityConnectionScanner interface {
	Scan(dest ...any) error
}

const identityConnectionSelect = `SELECT ic.id::text, ic.application_id::text, ic.client_id::text,
	ic.config_version, ic.connection_key, ic.created_by::text, ic.deleted_at,
	ic.issuer, ic.protocol, ic.realm_id::text, COALESCE(ic.secret_ref, ''),
	ic.status, ic.updated_by::text, ic.created_at, ic.updated_at,
	COALESCE(a.status, ''), COALESCE(ir.status, '')
	FROM auth.identity_connections ic
	LEFT JOIN auth.applications a ON a.id = ic.application_id
	LEFT JOIN auth.identity_realms ir ON ir.id = ic.realm_id`

func scanIdentityConnection(row identityConnectionScanner) (*IdentityConnectionRow, error) {
	var out IdentityConnectionRow
	if err := row.Scan(
		&out.ID, &out.ApplicationID, &out.ClientID, &out.ConfigVersion,
		&out.ConnectionKey, &out.CreatedBy, &out.DeletedAt, &out.Issuer,
		&out.Protocol, &out.RealmID, &out.SecretRef, &out.Status,
		&out.UpdatedBy, &out.CreatedAt, &out.UpdatedAt,
		&out.ApplicationStatus, &out.RealmStatus,
	); err != nil {
		return nil, err
	}
	return &out, nil
}

// IdentityConnectionRepository owns identity_connections SQL.
type IdentityConnectionRepository struct {
	pool *pgxpool.Pool
}

// NewIdentityConnectionRepository builds the repository from shared store.
func NewIdentityConnectionRepository(st *Store) *IdentityConnectionRepository {
	if st == nil {
		return nil
	}
	return &IdentityConnectionRepository{pool: st.Pool()}
}

func (r *IdentityConnectionRepository) querier(q Querier) Querier {
	if q != nil {
		return q
	}
	if r == nil {
		return nil
	}
	return r.pool
}

// CheckIdentityConnectionScope verifies application, realm, and optional
// client ownership all match live stored rows.
func (r *IdentityConnectionRepository) CheckIdentityConnectionScope(ctx context.Context, q Querier, applicationID, realmID, clientID string) error {
	q = r.querier(q)
	applicationID = strings.TrimSpace(applicationID)
	realmID = strings.TrimSpace(realmID)
	clientID = strings.TrimSpace(clientID)
	if q == nil || !icUUIDLike(applicationID) || !icUUIDLike(realmID) {
		return ErrIdentityConnectionScopeDenied
	}
	if clientID != "" && !icUUIDLike(clientID) {
		return ErrIdentityConnectionClientInvalid
	}
	var one int
	err := q.QueryRow(ctx, `SELECT 1 FROM auth.applications a
		JOIN auth.identity_realms ir ON ir.id = a.realm_id AND ir.deleted_at IS NULL
		WHERE a.id = $1::uuid AND a.realm_id = $2::uuid AND a.deleted_at IS NULL`,
		applicationID, realmID).Scan(&one)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrIdentityConnectionScopeDenied
		}
		return err
	}
	if clientID != "" {
		err = q.QueryRow(ctx, `SELECT 1 FROM auth.clients
			WHERE id = $1::uuid AND application_id = $2::uuid`, clientID, applicationID).Scan(&one)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrIdentityConnectionClientInvalid
			}
			return err
		}
	}
	return nil
}

// CreateIdentityConnection inserts one realm-scoped identity connection.
func (r *IdentityConnectionRepository) CreateIdentityConnection(ctx context.Context, q Querier, in IdentityConnectionCreateInput) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "draft"
	}
	cfgVersion := in.ConfigVersion
	if cfgVersion <= 0 {
		cfgVersion = 1
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"identity-connection-key:"+in.RealmID+":"+strings.ToLower(strings.TrimSpace(in.ConnectionKey))); err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"identity-connection-issuer:"+in.RealmID+":"+strings.ToLower(strings.TrimSpace(in.Issuer))); err != nil {
		return nil, err
	}
	var existing int
	if err := q.QueryRow(ctx, `SELECT 1 FROM auth.identity_connections
		WHERE realm_id = $1::uuid AND deleted_at IS NULL
			AND lower(connection_key) = lower($2) LIMIT 1`,
		in.RealmID, strings.TrimSpace(in.ConnectionKey)).Scan(&existing); err == nil {
		return nil, ErrIdentityConnectionKeyConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err := q.QueryRow(ctx, `SELECT 1 FROM auth.identity_connections
		WHERE realm_id = $1::uuid AND deleted_at IS NULL
			AND lower(issuer) = lower($2) LIMIT 1`,
		in.RealmID, strings.TrimSpace(in.Issuer)).Scan(&existing); err == nil {
		return nil, ErrIdentityConnectionIssuerConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	_, err := q.Exec(ctx, `INSERT INTO auth.identity_connections
		(id, application_id, client_id, config_version, connection_key,
		 created_by, issuer, protocol, realm_id, secret_ref, status,
		 updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, $5, $6::uuid, $7, $8,
		 $9::uuid, NULLIF($10, ''), $11, $12::uuid, $13, $13)`,
		in.ID, in.ApplicationID, in.ClientID, cfgVersion,
		strings.TrimSpace(in.ConnectionKey), in.CreatedBy, strings.TrimSpace(in.Issuer),
		strings.TrimSpace(in.Protocol), in.RealmID, strings.TrimSpace(in.SecretRef),
		status, in.UpdatedBy, now)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrIdentityConnectionKeyConflict
		}
		return nil, fmt.Errorf("store: create identity connection: %w", err)
	}
	return r.GetIdentityConnection(ctx, q, in.ApplicationID, in.RealmID, in.ID, false)
}

// GetIdentityConnection loads one identity connection scoped to app+realm.
func (r *IdentityConnectionRepository) GetIdentityConnection(ctx context.Context, q Querier, applicationID, realmID, id string, forUpdate bool) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(applicationID) || !icUUIDLike(realmID) || !icUUIDLike(id) {
		return nil, ErrIdentityConnectionNotFound
	}
	sql := identityConnectionSelect + ` WHERE ic.id = $1::uuid
		AND ic.application_id = $2::uuid AND ic.realm_id = $3::uuid
		AND ic.deleted_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE OF ic`
	}
	out, err := scanIdentityConnection(q.QueryRow(ctx, sql, id, applicationID, realmID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIdentityConnectionNotFound
		}
		return nil, err
	}
	return out, nil
}

// LookupIdentityConnectionForFederation loads an identity connection by id
// alone for public federation routing. Authority comes from stored rows.
func (r *IdentityConnectionRepository) LookupIdentityConnectionForFederation(ctx context.Context, q Querier, id string, forUpdate bool) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(id) {
		return nil, ErrIdentityConnectionNotFound
	}
	sql := identityConnectionSelect + ` WHERE ic.id = $1::uuid AND ic.deleted_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE OF ic`
	}
	out, err := scanIdentityConnection(q.QueryRow(ctx, sql, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIdentityConnectionNotFound
		}
		return nil, err
	}
	return out, nil
}

// FindIdentityConnectionByKey resolves a connection key; ambiguous or
// missing keys fail closed.
func (r *IdentityConnectionRepository) FindIdentityConnectionByKey(ctx context.Context, q Querier, connectionKey string) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	if q == nil || strings.TrimSpace(connectionKey) == "" {
		return nil, ErrIdentityConnectionNotFound
	}
	rows, err := q.Query(ctx, identityConnectionSelect+`
		WHERE lower(ic.connection_key) = lower($1) AND ic.deleted_at IS NULL
		ORDER BY ic.created_at ASC, ic.id ASC LIMIT 2`, strings.TrimSpace(connectionKey))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*IdentityConnectionRow{}
	for rows.Next() {
		rec, err := scanIdentityConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, ErrIdentityConnectionNotFound
	}
	if len(out) > 1 {
		return nil, ErrIdentityConnectionAmbiguous
	}
	return out[0], nil
}

// ListIdentityConnections lists connections scoped to app+realm with filters.
func (r *IdentityConnectionRepository) ListIdentityConnections(ctx context.Context, q Querier, applicationID, realmID, protocol, status string) ([]IdentityConnectionRow, error) {
	q = r.querier(q)
	if q == nil || !icUUIDLike(applicationID) || !icUUIDLike(realmID) {
		return []IdentityConnectionRow{}, nil
	}
	args := []any{applicationID, realmID}
	sql := identityConnectionSelect + ` WHERE ic.application_id = $1::uuid
		AND ic.realm_id = $2::uuid AND ic.deleted_at IS NULL`
	if strings.TrimSpace(protocol) != "" {
		args = append(args, strings.TrimSpace(protocol))
		sql += fmt.Sprintf(` AND ic.protocol = $%d`, len(args))
	}
	if strings.TrimSpace(status) != "" {
		args = append(args, strings.TrimSpace(status))
		sql += fmt.Sprintf(` AND ic.status = $%d`, len(args))
	}
	sql += ` ORDER BY ic.created_at DESC, ic.id DESC`
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IdentityConnectionRow{}
	for rows.Next() {
		rec, err := scanIdentityConnection(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// UpdateIdentityConnection updates mutable protocol config and bumps
// config_version atomically.
func (r *IdentityConnectionRepository) UpdateIdentityConnection(ctx context.Context, q Querier, in IdentityConnectionUpdateInput) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	now := in.Now
	if now.IsZero() {
		now = time.Now().UTC()
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"identity-connection-key:"+in.RealmID+":"+strings.ToLower(strings.TrimSpace(in.ConnectionKey))); err != nil {
		return nil, err
	}
	if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`,
		"identity-connection-issuer:"+in.RealmID+":"+strings.ToLower(strings.TrimSpace(in.Issuer))); err != nil {
		return nil, err
	}
	var existing int
	if err := q.QueryRow(ctx, `SELECT 1 FROM auth.identity_connections
		WHERE realm_id = $1::uuid AND deleted_at IS NULL AND id <> $2::uuid
			AND lower(connection_key) = lower($3) LIMIT 1`,
		in.RealmID, in.ID, strings.TrimSpace(in.ConnectionKey)).Scan(&existing); err == nil {
		return nil, ErrIdentityConnectionKeyConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err := q.QueryRow(ctx, `SELECT 1 FROM auth.identity_connections
		WHERE realm_id = $1::uuid AND deleted_at IS NULL AND id <> $2::uuid
			AND lower(issuer) = lower($3) LIMIT 1`,
		in.RealmID, in.ID, strings.TrimSpace(in.Issuer)).Scan(&existing); err == nil {
		return nil, ErrIdentityConnectionIssuerConflict
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	sql := `UPDATE auth.identity_connections SET
		client_id = $4::uuid, connection_key = $5, issuer = $6, protocol = $7,
		secret_ref = NULLIF($8, ''), updated_by = $9::uuid,
		config_version = config_version + 1, updated_at = $10
		WHERE id = $1::uuid AND application_id = $2::uuid AND realm_id = $3::uuid
			AND deleted_at IS NULL`
	args := []any{in.ID, in.ApplicationID, in.RealmID, in.ClientID,
		strings.TrimSpace(in.ConnectionKey), strings.TrimSpace(in.Issuer),
		strings.TrimSpace(in.Protocol), strings.TrimSpace(in.SecretRef),
		in.UpdatedBy, now}
	if in.ExpectedVersion > 0 {
		sql += ` AND config_version = $11`
		args = append(args, in.ExpectedVersion)
	}
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, ErrIdentityConnectionKeyConflict
		}
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		existingRow, getErr := r.GetIdentityConnection(ctx, q, in.ApplicationID, in.RealmID, in.ID, false)
		if getErr != nil {
			return nil, getErr
		}
		if in.ExpectedVersion > 0 && existingRow.ConfigVersion != in.ExpectedVersion {
			return nil, ErrIdentityConnectionVersionConflict
		}
		return nil, ErrIdentityConnectionNotFound
	}
	return r.GetIdentityConnection(ctx, q, in.ApplicationID, in.RealmID, in.ID, false)
}

// SetIdentityConnectionStatus transitions status only from one of the
// allowedFrom statuses and returns the updated row.
func (r *IdentityConnectionRepository) SetIdentityConnectionStatus(ctx context.Context, q Querier, applicationID, realmID, id string, allowedFrom []string, status, actorID string, now time.Time) (*IdentityConnectionRow, error) {
	q = r.querier(q)
	var (
		sql  string
		args []any
	)
	if len(allowedFrom) > 0 {
		sql = `UPDATE auth.identity_connections SET status = $5, updated_by = $6::uuid,
			updated_at = $7
			WHERE id = $1::uuid AND application_id = $2::uuid AND realm_id = $3::uuid
				AND deleted_at IS NULL AND status = ANY($4)`
		args = []any{id, applicationID, realmID, allowedFrom, status, actorID, now}
	} else {
		sql = `UPDATE auth.identity_connections SET status = $4, updated_by = $5::uuid,
			updated_at = $6
			WHERE id = $1::uuid AND application_id = $2::uuid AND realm_id = $3::uuid
				AND deleted_at IS NULL`
		args = []any{id, applicationID, realmID, status, actorID, now}
	}
	tag, err := q.Exec(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrIdentityConnectionNotFound
	}
	return r.GetIdentityConnection(ctx, q, applicationID, realmID, id, false)
}

// DeleteIdentityConnection soft-deletes an identity connection row.
func (r *IdentityConnectionRepository) DeleteIdentityConnection(ctx context.Context, q Querier, applicationID, realmID, id, actorID string, now time.Time) error {
	q = r.querier(q)
	tag, err := q.Exec(ctx, `UPDATE auth.identity_connections SET deleted_at = $5,
		updated_by = $4::uuid, updated_at = $5
		WHERE id = $1::uuid AND application_id = $2::uuid AND realm_id = $3::uuid
			AND deleted_at IS NULL`, id, applicationID, realmID, actorID, now)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrIdentityConnectionNotFound
	}
	return nil
}
