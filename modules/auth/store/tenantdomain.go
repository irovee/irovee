package store

// Tenant-domain lifecycle and exact-host discovery persistence (pilot
// wave 5). Every tenant-scoped mutation receives the tenant ID resolved
// from authenticated token context; public discovery only accepts an
// exact normalized hostname and resolves authority from stored domain
// bindings (never from request claims about tenant/partner identity).

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	ErrTenantDomainHostConflict       = errors.New("store: tenant domain host already registered")
	ErrTenantDomainNotFound           = errors.New("store: tenant domain not found")
	ErrTenantDomainNotVerified        = errors.New("store: tenant domain is not active and verified")
	ErrTenantDomainGeneratedProtected = errors.New("store: generated tenant domain cannot be disabled")
)

type TenantDomainRecord struct {
	ID                    string     `json:"id"`
	TenantID              string     `json:"tenant_ref_id"`
	TenantName            string     `json:"tenant_name"`
	TenantSlug            string     `json:"tenant_slug"`
	DomainType            string     `json:"domain_type"`
	Host                  string     `json:"host"`
	IsPrimary             bool       `json:"is_primary"`
	SiteKey               string     `json:"site_key"`
	Status                string     `json:"status"`
	CNAMETarget           string     `json:"cname_target,omitempty"`
	VerifiedAt            *time.Time `json:"verified_at,omitempty"`
	LastVerificationAt    *time.Time `json:"last_verification_at,omitempty"`
	LastVerificationError string     `json:"last_verification_error,omitempty"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type TenantDomainInput struct {
	ID          string
	TenantID    string
	Host        string
	SiteKey     string
	CNAMETarget string
	ActorID     string
	Now         time.Time
}

// TenantDomainRef is the public tenant resolution projection for an exact
// hostname binding.
type TenantDomainRef struct {
	SiteKey       string
	TenantID      string
	TenantSlug    string
	TenantName    string
	ClientID      string
	Host          string
	DomainType    string
	IsPrimary     bool
	Status        string
	PartnerID     string
	ApplicationID string
}

const tenantDomainSelect = `SELECT d.id::text, d.tenant_ref_id::text, t.name, t.slug,
	CASE WHEN d.domain_type = 'subdomain' THEN 'generated' ELSE d.domain_type END,
	d.host, d.is_primary, d.site_key,
	CASE WHEN d.status = 'active' THEN 'verified'
		WHEN d.status = 'pending_verification' THEN 'pending_verification'
		ELSE d.status END,
	COALESCE(d.cname_target, ''), d.verified_at, d.last_verification_at,
	COALESCE(d.last_verification_error, ''), d.created_at, d.updated_at
	FROM auth.tenant_domains d
	JOIN auth.tenants t ON t.id = d.tenant_ref_id
		AND t.active = true AND t.deleted_at IS NULL`

type tenantDomainScanner interface {
	Scan(dest ...any) error
}

func scanTenantDomain(row tenantDomainScanner) (*TenantDomainRecord, error) {
	var rec TenantDomainRecord
	err := row.Scan(&rec.ID, &rec.TenantID, &rec.TenantName, &rec.TenantSlug,
		&rec.DomainType, &rec.Host, &rec.IsPrimary, &rec.SiteKey, &rec.Status,
		&rec.CNAMETarget, &rec.VerifiedAt, &rec.LastVerificationAt,
		&rec.LastVerificationError, &rec.CreatedAt, &rec.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

// ListTenantDomains lists domains visible to one tenant (generated and
// custom), primary first.
func (s *Store) ListTenantDomainRecords(ctx context.Context, q Querier, tenantID string) ([]TenantDomainRecord, error) {
	rows, err := q.Query(ctx, tenantDomainSelect+`
		WHERE t.id = $1::uuid
		ORDER BY d.is_primary DESC, d.domain_type, d.host`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TenantDomainRecord, 0)
	for rows.Next() {
		rec, err := scanTenantDomain(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *rec)
	}
	return out, rows.Err()
}

// GetTenantDomain loads one tenant-owned domain by id.
func (s *Store) GetTenantDomain(ctx context.Context, q Querier, tenantID, id string) (*TenantDomainRecord, bool, error) {
	row := q.QueryRow(ctx, tenantDomainSelect+`
		WHERE t.id = $1::uuid AND d.id::text = $2`, tenantID, id)
	rec, err := scanTenantDomain(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return rec, true, nil
}

// TenantDomainHostExists reports whether any domain row (any status) has
// already claimed the exact normalized host.
func (s *Store) TenantDomainHostExists(ctx context.Context, q Querier, host string) (bool, error) {
	var exists bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.tenant_domains WHERE lower(host) = $1
	)`, host).Scan(&exists)
	return exists, err
}

// CreateTenantDomain inserts a pending custom domain. Host uniqueness is
// enforced both by the explicit pre-check (caller) and the schema's unique
// constraints (reported as ErrTenantDomainHostConflict).
func (s *Store) CreateTenantDomain(ctx context.Context, input TenantDomainInput) (*TenantDomainRecord, error) {
	actor := brandingActor(input.ActorID)
	if _, err := s.pool.Exec(ctx, `INSERT INTO auth.tenant_domains
		(id, tenant_id, tenant_ref_id, domain_type, host, is_primary, site_key,
		 status, cname_target, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, $2::uuid, 'custom', $3, false, $4,
		 'pending_verification', $5, $6, $6, $7, $7)`,
		input.ID, input.TenantID, input.Host, input.SiteKey, input.CNAMETarget,
		input.Now, actor); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrTenantDomainHostConflict
		}
		return nil, err
	}
	rec, found, err := s.GetTenantDomain(ctx, s.pool, input.TenantID, input.ID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrTenantDomainNotFound
	}
	return rec, nil
}

// RecordTenantDomainVerification updates verification state and timestamps
// for a custom domain. Verification failure keeps the domain pending and
// records the last error message; success activates it.
func (s *Store) RecordTenantDomainVerification(ctx context.Context, tenantID, id string, verified bool, message, actorID string, now time.Time) (*TenantDomainRecord, error) {
	status := "pending_verification"
	var verifiedAt *time.Time
	if verified {
		status = "active"
		verifiedAt = &now
	}
	tag, err := s.pool.Exec(ctx, `UPDATE auth.tenant_domains SET
		status = $1, verified_at = COALESCE($2::timestamptz, verified_at),
		last_verification_at = $3, last_verification_error = $4,
		updated_at = $3, updated_by = $5
		WHERE id::text = $6 AND tenant_ref_id = $7::uuid AND domain_type = 'custom'`,
		status, verifiedAt, now, message, brandingActor(actorID), id, tenantID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrTenantDomainNotFound
	}
	rec, found, err := s.GetTenantDomain(ctx, s.pool, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrTenantDomainNotFound
	}
	return rec, nil
}

type lockedTenantDomainRow struct {
	ID         string
	DomainType string
	Status     string
	VerifiedAt *time.Time
	IsPrimary  bool
}

func lockTenantDomains(ctx context.Context, tx pgx.Tx, tenantID string) ([]lockedTenantDomainRow, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, domain_type, status, verified_at, is_primary
		FROM auth.tenant_domains WHERE tenant_ref_id = $1::uuid ORDER BY id FOR UPDATE`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []lockedTenantDomainRow
	for rows.Next() {
		var r lockedTenantDomainRow
		if err := rows.Scan(&r.ID, &r.DomainType, &r.Status, &r.VerifiedAt, &r.IsPrimary); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SetPrimaryTenantDomain flips the tenant's active primary marker inside
// one transaction. The partial unique index
// (tenant_ref_id) WHERE is_primary = true AND status = 'active' is
// satisfied by clearing the previous primary before setting the new one.
func (s *Store) SetPrimaryTenantDomain(ctx context.Context, tenantID, id, actorID string, now time.Time) (*TenantDomainRecord, error) {
	actor := brandingActor(actorID)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	rows, err := lockTenantDomains(ctx, tx, tenantID)
	if err != nil {
		return nil, err
	}
	var target *lockedTenantDomainRow
	for i := range rows {
		if rows[i].ID == id {
			target = &rows[i]
			break
		}
	}
	if target == nil {
		return nil, ErrTenantDomainNotFound
	}
	if target.Status != "active" || (target.DomainType == "custom" && target.VerifiedAt == nil) {
		return nil, ErrTenantDomainNotVerified
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_domains SET is_primary = false,
		updated_at = $2, updated_by = $3
		WHERE tenant_ref_id = $1::uuid AND is_primary = true`, tenantID, now, actor); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_domains SET is_primary = true,
		updated_at = $3, updated_by = $4
		WHERE id::text = $1 AND tenant_ref_id = $2::uuid`, id, tenantID, now, actor); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	rec, found, err := s.GetTenantDomain(ctx, s.pool, tenantID, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrTenantDomainNotFound
	}
	return rec, nil
}

// DisableTenantDomain disables a custom domain and, when it was primary,
// promotes the earliest active generated subdomain back to primary.
func (s *Store) DisableTenantDomain(ctx context.Context, tenantID, id, actorID string, now time.Time) error {
	actor := brandingActor(actorID)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	rows, err := lockTenantDomains(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	var target *lockedTenantDomainRow
	for i := range rows {
		if rows[i].ID == id {
			target = &rows[i]
			break
		}
	}
	if target == nil {
		return ErrTenantDomainNotFound
	}
	if target.DomainType != "custom" {
		return ErrTenantDomainGeneratedProtected
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.tenant_domains SET status = 'disabled',
		is_primary = false, updated_at = $2, updated_by = $3
		WHERE id::text = $1 AND tenant_ref_id = $4::uuid`,
		id, now, actor, tenantID); err != nil {
		return err
	}
	if target.IsPrimary {
		var promoteID string
		err := tx.QueryRow(ctx, `SELECT id::text FROM auth.tenant_domains
			WHERE tenant_ref_id = $1::uuid AND domain_type = 'subdomain'
			AND status = 'active'
			ORDER BY created_at ASC, id ASC LIMIT 1 FOR UPDATE`, tenantID).Scan(&promoteID)
		if err != nil && err != pgx.ErrNoRows {
			return err
		}
		if promoteID != "" {
			if _, err := tx.Exec(ctx, `UPDATE auth.tenant_domains SET is_primary = true,
				updated_at = $2, updated_by = $3 WHERE id::text = $1`,
				promoteID, now, actor); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// TenantDomainHostBindings returns active tenant_domains rows matching the
// exact host. Ambiguity is detected by the caller from the full result.
func (s *Store) TenantDomainHostBindings(ctx context.Context, q Querier, host string) ([]TenantDomainRef, error) {
	rows, err := q.Query(ctx, `SELECT td.host, COALESCE(td.site_key, ''), td.domain_type,
		td.is_primary, COALESCE(td.status, ''),
		t.id::text, t.slug, t.name,
		COALESCE(t.partner_id::text, ''),
		app.id::text,
		COALESCE(
			(SELECT ai.customer_web_client_id::text FROM auth.app_identities ai
			 WHERE ai.application_id = app.id AND ai.status = 'ready'
			 ORDER BY ai.updated_at DESC, ai.id LIMIT 1),
			(SELECT c.id::text FROM auth.clients c
			 WHERE c.application_id = app.id AND c.disabled = false
			 ORDER BY c.created_at ASC, c.id ASC LIMIT 1),
			''
		)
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
	out := make([]TenantDomainRef, 0)
	for rows.Next() {
		var r TenantDomainRef
		if err := rows.Scan(&r.Host, &r.SiteKey, &r.DomainType, &r.IsPrimary, &r.Status,
			&r.TenantID, &r.TenantSlug, &r.TenantName, &r.PartnerID,
			&r.ApplicationID, &r.ClientID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// AppIdentityDomainHostBindings returns active Site/app-identity domain rows
// matching the exact host. Project app hosts are the legacy fallback when no
// tenant_domains binding exists; callers fail closed when sources conflict.
func (s *Store) AppIdentityDomainHostBindings(ctx context.Context, q Querier, host string) ([]TenantDomainRef, error) {
	rows, err := q.Query(ctx, `SELECT d.hostname, COALESCE(d.surface_key, ''),
		app.id::text, app.slug,
		t.id::text, t.slug, t.name,
		COALESCE(t.partner_id::text, ''),
		CASE d.surface_key
			WHEN 'admin_web' THEN COALESCE(ai.admin_web_client_id::text, '')
			WHEN 'customer_mobile' THEN COALESCE(ai.mobile_client_id::text, '')
			ELSE COALESCE(ai.customer_web_client_id::text, '')
		END
		FROM auth.app_identity_domains d
		JOIN auth.app_identities ai ON ai.id = d.app_identity_id
			AND ai.application_id = d.application_id AND ai.status = 'ready'
		JOIN auth.applications app ON app.id = d.application_id
			AND app.status = 'active' AND app.deleted_at IS NULL
		JOIN auth.identity_realms ir ON ir.id = app.realm_id
			AND ir.status = 'active' AND ir.deleted_at IS NULL
		JOIN auth.tenants t ON t.id = app.default_tenant_id
			AND t.active = true AND t.deleted_at IS NULL
		WHERE lower(d.hostname) = $1 AND d.status = 'active'`, host)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TenantDomainRef, 0)
	for rows.Next() {
		var r TenantDomainRef
		var surfaceKey string
		if err := rows.Scan(&r.Host, &surfaceKey, &r.ApplicationID, &r.SiteKey,
			&r.TenantID, &r.TenantSlug, &r.TenantName, &r.PartnerID, &r.ClientID); err != nil {
			return nil, err
		}
		if strings.TrimSpace(r.TenantID) == "" || strings.TrimSpace(r.ClientID) == "" {
			continue
		}
		r.DomainType = "project_app"
		r.IsPrimary = true
		r.Status = "active"
		out = append(out, r)
	}
	return out, rows.Err()
}
