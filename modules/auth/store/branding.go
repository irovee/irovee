package store

// Branding persistence layer (pilot wave 5). Owns brand_profiles,
// brand_profile_versions, brand_assets and brand_base_domains queries.
// Handlers and ceremony code never issue SQL; every helper here either
// accepts a Querier for read paths or opens one transaction for writes.
//
// Scope keys are (scope_type, scope_ref) as carried from the legacy
// model: platform -> "platform", partner -> partner UUID text, app ->
// application UUID text, tenant -> tenant UUID text. Tenant and partner
// authority always comes from the caller's authenticated claims.

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const (
	BrandingScopePlatform = "platform"
	BrandingScopeApp      = "app"
	BrandingScopePartner  = "partner"
	BrandingScopeTenant   = "tenant"

	BrandingAssetLogoLight = "logo_light"
	BrandingAssetLogoDark  = "logo_dark"
	BrandingAssetFavicon   = "favicon"
)

var (
	ErrBrandingInvalidScope        = errors.New("store: branding scope is invalid")
	ErrBrandingInvalidAssetRef     = errors.New("store: branding asset reference is invalid")
	ErrBrandingNoDraft             = errors.New("store: branding draft is required")
	ErrBrandingBaseDomainConflict  = errors.New("store: branding base domain conflict")
	ErrBrandingBaseDomainNotFound  = errors.New("store: branding base domain not found")
	ErrBrandingBaseDomainProtected = errors.New("store: branding base domain is protected")
	ErrBrandingNoProfile           = errors.New("store: branding profile not found")
)

type BrandingScope struct {
	Type string
	Ref  string
}

type BrandingProfile struct {
	ScopeType        string     `json:"scope_type"`
	ScopeRef         string     `json:"-"`
	CompanyName      string     `json:"company_name,omitempty"`
	PrimaryColor     string     `json:"primary_color,omitempty"`
	SecondaryColor   string     `json:"secondary_color,omitempty"`
	AccentColor      string     `json:"accent_color,omitempty"`
	LogoLightURL     string     `json:"logo_light_url,omitempty"`
	LogoDarkURL      string     `json:"logo_dark_url,omitempty"`
	FaviconURL       string     `json:"favicon_url,omitempty"`
	LogoLightAsset   string     `json:"logo_light_asset_id,omitempty"`
	LogoDarkAsset    string     `json:"logo_dark_asset_id,omitempty"`
	FaviconAsset     string     `json:"favicon_asset_id,omitempty"`
	Version          int64      `json:"version"`
	State            string     `json:"state"`
	SourceScope      string     `json:"source_scope,omitempty"`
	ProjectionStatus string     `json:"projection_status,omitempty"`
	PublishedAt      *time.Time `json:"published_at,omitempty"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type BrandingDraftInput struct {
	Scope          BrandingScope
	CompanyName    string
	PrimaryColor   string
	SecondaryColor string
	AccentColor    string
	LogoLightAsset string
	LogoDarkAsset  string
	FaviconAsset   string
	ActorID        string
	Now            time.Time
}

type BrandingAsset struct {
	ID        string    `json:"id"`
	ScopeType string    `json:"scope_type"`
	ScopeRef  string    `json:"scope_ref"`
	Kind      string    `json:"kind"`
	StoreKey  string    `json:"storage_key"`
	MediaType string    `json:"media_type"`
	SHA256    string    `json:"sha256"`
	Size      int64     `json:"size_bytes"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type BrandingAssetInput struct {
	ID        string
	Scope     BrandingScope
	Kind      string
	StoreKey  string
	MediaType string
	SHA256    string
	Size      int64
	ActorID   string
	Now       time.Time
}

type BrandingBaseDomain struct {
	ID                 string     `json:"id"`
	ScopeType          string     `json:"scope_type"`
	ScopeRef           string     `json:"-"`
	BaseDomain         string     `json:"base_domain"`
	Status             string     `json:"status"`
	WildcardReady      bool       `json:"wildcard_ready"`
	ChallengeName      string     `json:"challenge_name,omitempty"`
	ChallengeValue     string     `json:"challenge_value,omitempty"`
	VerificationMethod string     `json:"verification_method,omitempty"`
	RoutingTarget      string     `json:"routing_target,omitempty"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	DnsFailureCount    int        `json:"-"`
	LastDNSCheckedAt   *time.Time `json:"-"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type BrandingBaseDomainInput struct {
	ID               string
	Scope            BrandingScope
	BaseDomain       string
	VerificationHash string
	ActorID          string
	Now              time.Time
}

type BrandingBaseDomainChallengeRotationInput struct {
	Scope            BrandingScope
	DomainID         string
	VerificationHash string
	Reason           string
	ActorID          string
	Now              time.Time
}

type BrandingBaseDomainReconcileClaim struct {
	Domain BrandingBaseDomain
	Scope  BrandingScope
}

type BrandingHierarchy struct {
	TenantID  string
	AppID     string
	PartnerID string
}

func newStoreV7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("store: random uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func brandingActor(actorID string) string {
	if actorID == "" {
		return "system"
	}
	return actorID
}

func brandBaseDomainChallengeName(baseDomain string) string {
	return "_pebblemonk-brand." + baseDomain
}

// ResolveBrandingScopeForTenant reports whether the tenant exists and is
// active (not soft-deleted). Tenant scope authority comes from the
// authenticated token context; this method only validates the target.
func (s *Store) ResolveBrandingScopeForTenant(ctx context.Context, q Querier, tenantID string) (bool, error) {
	var ok bool
	err := q.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM auth.tenants
		WHERE id = $1::uuid AND active = true AND deleted_at IS NULL
	)`, tenantID).Scan(&ok)
	return ok, err
}

// GetBrandingProfile returns the draft or published profile for a scope.
func (s *Store) GetBrandingProfile(ctx context.Context, q Querier, scopeType, scopeRef, state string) (*BrandingProfile, error) {
	pointer := "bp.draft_version_id"
	if state == "published" {
		pointer = "bp.published_version_id"
	}
	row := q.QueryRow(ctx, fmt.Sprintf(`
		SELECT bp.scope_type, bp.scope_ref, v.company_name, v.primary_color,
			v.secondary_color, v.accent_color,
			COALESCE(v.logo_light_asset_id::text, ''),
			COALESCE(v.logo_dark_asset_id::text, ''),
			COALESCE(v.favicon_asset_id::text, ''),
			v.version, v.state, v.published_at, v.updated_at
		FROM auth.brand_profiles bp
		JOIN auth.brand_profile_versions v ON v.id = %s
		WHERE bp.scope_type = $1 AND bp.scope_ref = $2`, pointer), scopeType, scopeRef)
	var p BrandingProfile
	err := row.Scan(&p.ScopeType, &p.ScopeRef, &p.CompanyName, &p.PrimaryColor,
		&p.SecondaryColor, &p.AccentColor, &p.LogoLightAsset, &p.LogoDarkAsset,
		&p.FaviconAsset, &p.Version, &p.State, &p.PublishedAt, &p.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	p.SourceScope = p.ScopeType
	return &p, nil
}

func validateBrandingAssetRefs(ctx context.Context, tx pgx.Tx, input BrandingDraftInput) error {
	refs := []struct {
		id   string
		kind string
	}{
		{input.LogoLightAsset, BrandingAssetLogoLight},
		{input.LogoDarkAsset, BrandingAssetLogoDark},
		{input.FaviconAsset, BrandingAssetFavicon},
	}
	for _, ref := range refs {
		if ref.id == "" {
			continue
		}
		var count int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.brand_assets
			WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3
			AND kind = $4 AND status IN ('draft', 'published')`,
			ref.id, input.Scope.Type, input.Scope.Ref, ref.kind).Scan(&count); err != nil {
			return err
		}
		if count != 1 {
			return ErrBrandingInvalidAssetRef
		}
	}
	return nil
}

// SaveBrandingDraft creates or updates a scope's draft profile version in
// one transaction. Existing drafts update in place; published scopes
// start a new draft version (max(version)+1).
func (s *Store) SaveBrandingDraft(ctx context.Context, input BrandingDraftInput) (*BrandingProfile, error) {
	actor := brandingActor(input.ActorID)
	now := input.Now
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
	if err := validateBrandingAssetRefs(ctx, tx, input); err != nil {
		return nil, err
	}
	var profileID, draftVersionID string
	err = tx.QueryRow(ctx, `SELECT id::text, COALESCE(draft_version_id::text, '')
		FROM auth.brand_profiles WHERE scope_type = $1 AND scope_ref = $2 FOR UPDATE`,
		input.Scope.Type, input.Scope.Ref).Scan(&profileID, &draftVersionID)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}
	if profileID == "" {
		profileID, err = newStoreV7(now)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth.brand_profiles
			(id, scope_type, scope_ref, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2, $3, $4, $4, $5, $5)`,
			profileID, input.Scope.Type, input.Scope.Ref, now, actor); err != nil {
			if isUniqueViolation(err) {
				return nil, ErrBrandingNoProfile
			}
			return nil, err
		}
	}
	version := int64(1)
	var versionID string
	if draftVersionID != "" {
		versionID = draftVersionID
		if err := tx.QueryRow(ctx, `SELECT version FROM auth.brand_profile_versions
			WHERE id = $1::uuid AND profile_id = $2::uuid AND state = 'draft' FOR UPDATE`,
			versionID, profileID).Scan(&version); err != nil {
			if err == pgx.ErrNoRows {
				return nil, ErrBrandingNoDraft
			}
			return nil, err
		}
		if _, err := tx.Exec(ctx, `UPDATE auth.brand_profile_versions SET
			company_name = $1, primary_color = $2, secondary_color = $3, accent_color = $4,
			logo_light_asset_id = NULLIF($5, '')::uuid,
			logo_dark_asset_id = NULLIF($6, '')::uuid,
			favicon_asset_id = NULLIF($7, '')::uuid,
			updated_at = $8, updated_by = $9
			WHERE id = $10::uuid AND state = 'draft'`,
			input.CompanyName, input.PrimaryColor, input.SecondaryColor, input.AccentColor,
			input.LogoLightAsset, input.LogoDarkAsset, input.FaviconAsset, now, actor, versionID); err != nil {
			return nil, err
		}
	} else {
		if err := tx.QueryRow(ctx, `SELECT COALESCE(MAX(version), 0) + 1
			FROM auth.brand_profile_versions WHERE profile_id = $1::uuid`, profileID).Scan(&version); err != nil {
			return nil, err
		}
		versionID, err = newStoreV7(now)
		if err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO auth.brand_profile_versions
			(id, profile_id, version, state, company_name, primary_color, secondary_color,
			 accent_color, logo_light_asset_id, logo_dark_asset_id, favicon_asset_id,
			 created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3, 'draft', $4, $5, $6, $7,
			 NULLIF($8, '')::uuid, NULLIF($9, '')::uuid, NULLIF($10, '')::uuid,
			 $11, $11, $12, $12)`,
			versionID, profileID, version, input.CompanyName, input.PrimaryColor,
			input.SecondaryColor, input.AccentColor, input.LogoLightAsset,
			input.LogoDarkAsset, input.FaviconAsset, now, actor); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_profiles SET
		draft_version_id = $1::uuid, updated_at = $2, updated_by = $3
		WHERE id = $4::uuid`, versionID, now, actor, profileID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &BrandingProfile{
		ScopeType: input.Scope.Type, ScopeRef: input.Scope.Ref,
		CompanyName: input.CompanyName, PrimaryColor: input.PrimaryColor,
		SecondaryColor: input.SecondaryColor, AccentColor: input.AccentColor,
		LogoLightAsset: input.LogoLightAsset, LogoDarkAsset: input.LogoDarkAsset,
		FaviconAsset: input.FaviconAsset, Version: version, State: "draft",
		UpdatedAt: now,
	}, nil
}

// PublishBrandingProfile promotes the current draft to published,
// supersedes the previous published version, and flips referenced assets
// to published in one transaction.
func (s *Store) PublishBrandingProfile(ctx context.Context, scopeType, scopeRef, actorID string, now time.Time) (*BrandingProfile, error) {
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
	var profileID, draftVersionID, publishedVersionID string
	err = tx.QueryRow(ctx, `SELECT id::text, COALESCE(draft_version_id::text, ''),
		COALESCE(published_version_id::text, '')
		FROM auth.brand_profiles WHERE scope_type = $1 AND scope_ref = $2 FOR UPDATE`,
		scopeType, scopeRef).Scan(&profileID, &draftVersionID, &publishedVersionID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrBrandingNoDraft
		}
		return nil, err
	}
	if draftVersionID == "" {
		return nil, ErrBrandingNoDraft
	}
	if publishedVersionID != "" {
		if _, err := tx.Exec(ctx, `UPDATE auth.brand_profile_versions
			SET state = 'superseded', updated_at = $2, updated_by = $3
			WHERE id = $1::uuid`, publishedVersionID, now, actor); err != nil {
			return nil, err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_profile_versions
		SET state = 'published', published_at = $2, updated_at = $2, updated_by = $3
		WHERE id = $1::uuid AND state = 'draft'`, draftVersionID, now, actor); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_profiles SET
		published_version_id = $1::uuid, draft_version_id = NULL,
		updated_at = $2, updated_by = $3 WHERE id = $4::uuid`,
		draftVersionID, now, actor, profileID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_assets SET status = 'published',
		updated_at = $1, updated_by = $2
		WHERE id IN (
			SELECT logo_light_asset_id FROM auth.brand_profile_versions WHERE id = $3::uuid
			UNION SELECT logo_dark_asset_id FROM auth.brand_profile_versions WHERE id = $3::uuid
			UNION SELECT favicon_asset_id FROM auth.brand_profile_versions WHERE id = $3::uuid
		)`, now, actor, draftVersionID); err != nil {
		return nil, err
	}
	row := tx.QueryRow(ctx, `SELECT bp.scope_type, bp.scope_ref, v.company_name, v.primary_color,
		v.secondary_color, v.accent_color,
		COALESCE(v.logo_light_asset_id::text, ''),
		COALESCE(v.logo_dark_asset_id::text, ''),
		COALESCE(v.favicon_asset_id::text, ''),
		v.version, v.state, v.published_at, v.updated_at
		FROM auth.brand_profiles bp
		JOIN auth.brand_profile_versions v ON v.id = bp.published_version_id
		WHERE bp.id = $1::uuid`, profileID)
	var p BrandingProfile
	if err := row.Scan(&p.ScopeType, &p.ScopeRef, &p.CompanyName, &p.PrimaryColor,
		&p.SecondaryColor, &p.AccentColor, &p.LogoLightAsset, &p.LogoDarkAsset,
		&p.FaviconAsset, &p.Version, &p.State, &p.PublishedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.SourceScope = p.ScopeType
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &p, nil
}

// DeleteBrandingOverride removes a scope's profile overrides and marks its
// assets deleted. Missing profiles are a no-op.
func (s *Store) DeleteBrandingOverride(ctx context.Context, scopeType, scopeRef, actorID string, now time.Time) error {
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
	var profileID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM auth.brand_profiles
		WHERE scope_type = $1 AND scope_ref = $2 FOR UPDATE`, scopeType, scopeRef).Scan(&profileID)
	if err != nil && err != pgx.ErrNoRows {
		return err
	}
	if profileID == "" {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		committed = true
		return nil
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_assets SET status = 'deleted',
		updated_at = $1, updated_by = $2
		WHERE scope_type = $3 AND scope_ref = $4 AND status <> 'deleted'`,
		now, actor, scopeType, scopeRef); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM auth.brand_profiles WHERE id = $1::uuid`, profileID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// ResolveBrandingHierarchy returns the tenant/app/partner chain used by
// effective-profile resolution. Inactive tenants or applications do not
// resolve.
func (s *Store) ResolveBrandingHierarchy(ctx context.Context, q Querier, tenantID string) (*BrandingHierarchy, error) {
	row := q.QueryRow(ctx, `SELECT child.id::text, child.app_id::text,
		COALESCE(child.partner_id::text, parent_app.partner_id::text, '')
		FROM auth.tenants child
		JOIN auth.applications parent_app
			ON parent_app.id = child.app_id
			AND parent_app.status = 'active' AND parent_app.deleted_at IS NULL
		WHERE child.id = $1::uuid AND child.active = true AND child.deleted_at IS NULL`, tenantID)
	var h BrandingHierarchy
	err := row.Scan(&h.TenantID, &h.AppID, &h.PartnerID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	return &h, nil
}

// ListBrandingTenantIDsForScope enumerates active tenants affected by a
// scope's published branding (used for projection ports).
func (s *Store) ListBrandingTenantIDsForScope(ctx context.Context, q Querier, scopeType, scopeRef string) ([]string, error) {
	var rows pgx.Rows
	var err error
	switch scopeType {
	case BrandingScopePlatform:
		rows, err = q.Query(ctx, `SELECT id::text FROM auth.tenants
			WHERE active = true AND deleted_at IS NULL ORDER BY id`)
	case BrandingScopeApp:
		rows, err = q.Query(ctx, `SELECT id::text FROM auth.tenants
			WHERE active = true AND deleted_at IS NULL AND app_id = $1::uuid ORDER BY id`, scopeRef)
	case BrandingScopePartner:
		rows, err = q.Query(ctx, `SELECT child.id::text FROM auth.tenants child
			JOIN auth.applications app ON app.id = child.app_id AND app.deleted_at IS NULL
			WHERE child.active = true AND child.deleted_at IS NULL
			AND (child.partner_id = $1::uuid OR app.partner_id = $1::uuid)
			ORDER BY child.id`, scopeRef)
	case BrandingScopeTenant:
		rows, err = q.Query(ctx, `SELECT id::text FROM auth.tenants
			WHERE active = true AND deleted_at IS NULL AND id = $1::uuid`, scopeRef)
	default:
		return nil, ErrBrandingInvalidScope
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]string, 0)
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// CreateBrandingAsset records asset metadata for a scope. Object bytes are
// stored through the ceremony AssetStore port, never here.
func (s *Store) CreateBrandingAsset(ctx context.Context, input BrandingAssetInput) (*BrandingAsset, error) {
	actor := brandingActor(input.ActorID)
	assetID := input.ID
	if assetID == "" {
		var err error
		assetID, err = newStoreV7(input.Now)
		if err != nil {
			return nil, err
		}
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO auth.brand_assets
		(id, scope_type, scope_ref, kind, storage_key, media_type, content_hash,
		 size_bytes, status, created_by, updated_by, created_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, 'draft', $9, $9, $10, $10)`,
		assetID, input.Scope.Type, input.Scope.Ref, input.Kind, input.StoreKey,
		input.MediaType, input.SHA256, input.Size, actor, input.Now); err != nil {
		return nil, err
	}
	return &BrandingAsset{
		ID: assetID, ScopeType: input.Scope.Type, ScopeRef: input.Scope.Ref,
		Kind: input.Kind, StoreKey: input.StoreKey, MediaType: input.MediaType,
		SHA256: input.SHA256, Size: input.Size, Status: "draft", CreatedAt: input.Now,
	}, nil
}

// GetPublishedBrandingAsset resolves a published asset by id.
func (s *Store) GetPublishedBrandingAsset(ctx context.Context, q Querier, id string) (*BrandingAsset, bool, error) {
	row := q.QueryRow(ctx, `SELECT id::text, scope_type, scope_ref, kind, storage_key,
		media_type, content_hash, size_bytes, status, created_at
		FROM auth.brand_assets WHERE id::text = $1 AND status = 'published'`, id)
	var a BrandingAsset
	err := row.Scan(&a.ID, &a.ScopeType, &a.ScopeRef, &a.Kind, &a.StoreKey,
		&a.MediaType, &a.SHA256, &a.Size, &a.Status, &a.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &a, true, nil
}

// ListBrandingBaseDomains lists registered base domains for a scope.
func (s *Store) ListBrandingBaseDomains(ctx context.Context, q Querier, scopeType, scopeRef string) ([]BrandingBaseDomain, error) {
	rows, err := q.Query(ctx, `SELECT id::text, scope_type, scope_ref, base_domain, status,
		wildcard_ready, verified_at, dns_failure_count, last_dns_checked_at, created_at, updated_at
		FROM auth.brand_base_domains
		WHERE scope_type = $1 AND scope_ref = $2
		ORDER BY created_at DESC`, scopeType, scopeRef)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BrandingBaseDomain, 0)
	for rows.Next() {
		var d BrandingBaseDomain
		if err := rows.Scan(&d.ID, &d.ScopeType, &d.ScopeRef, &d.BaseDomain, &d.Status,
			&d.WildcardReady, &d.VerifiedAt, &d.DnsFailureCount, &d.LastDNSCheckedAt,
			&d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		d.ChallengeName = brandBaseDomainChallengeName(d.BaseDomain)
		out = append(out, d)
	}
	return out, rows.Err()
}

// ListEffectiveBrandBaseDomains returns verified base domains inherited by
// a scope (partner/app/tenant/platform hierarchy).
func (s *Store) ListEffectiveBrandBaseDomains(ctx context.Context, q Querier, scope BrandingScope) ([]BrandingBaseDomain, error) {
	var sql string
	var args []any
	switch scope.Type {
	case BrandingScopeTenant:
		sql = `SELECT bd.id::text, bd.scope_type, bd.scope_ref, bd.base_domain, bd.status,
			bd.wildcard_ready, bd.verified_at, bd.created_at, bd.updated_at
			FROM auth.brand_base_domains bd
			WHERE bd.status = 'verified' AND (
				bd.scope_type = 'platform'
				OR (bd.scope_type = 'app' AND bd.scope_ref = (SELECT app_id::text FROM auth.tenants WHERE id = $1::uuid))
				OR (bd.scope_type = 'partner' AND bd.scope_ref = COALESCE((SELECT COALESCE(t.partner_id::text, a.partner_id::text)
					FROM auth.tenants t LEFT JOIN auth.applications a ON a.id = t.app_id
					WHERE t.id = $1::uuid), ''))
			)`
		args = []any{scope.Ref}
	case BrandingScopeApp:
		sql = `SELECT bd.id::text, bd.scope_type, bd.scope_ref, bd.base_domain, bd.status,
			bd.wildcard_ready, bd.verified_at, bd.created_at, bd.updated_at
			FROM auth.brand_base_domains bd
			WHERE bd.status = 'verified' AND (
				bd.scope_type = 'platform'
				OR (bd.scope_type = 'app' AND bd.scope_ref = $1)
				OR (bd.scope_type = 'partner' AND bd.scope_ref = COALESCE((SELECT partner_id::text FROM auth.applications WHERE id = $1::uuid), ''))
			)`
		args = []any{scope.Ref}
	case BrandingScopePartner:
		sql = `SELECT bd.id::text, bd.scope_type, bd.scope_ref, bd.base_domain, bd.status,
			bd.wildcard_ready, bd.verified_at, bd.created_at, bd.updated_at
			FROM auth.brand_base_domains bd
			WHERE bd.status = 'verified' AND (
				bd.scope_type = 'platform'
				OR (bd.scope_type = 'partner' AND bd.scope_ref = $1)
			)`
		args = []any{scope.Ref}
	default:
		sql = `SELECT bd.id::text, bd.scope_type, bd.scope_ref, bd.base_domain, bd.status,
			bd.wildcard_ready, bd.verified_at, bd.created_at, bd.updated_at
			FROM auth.brand_base_domains bd
			WHERE bd.status = 'verified' AND bd.scope_type = 'platform'`
	}
	sql += ` ORDER BY CASE bd.scope_type WHEN 'partner' THEN 0 WHEN 'app' THEN 1 ELSE 2 END, bd.base_domain`
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BrandingBaseDomain, 0)
	for rows.Next() {
		var d BrandingBaseDomain
		if err := rows.Scan(&d.ID, &d.ScopeType, &d.ScopeRef, &d.BaseDomain, &d.Status,
			&d.WildcardReady, &d.VerifiedAt, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, err
		}
		d.ChallengeName = brandBaseDomainChallengeName(d.BaseDomain)
		out = append(out, d)
	}
	return out, rows.Err()
}

// CreateBrandingBaseDomain inserts a pending base-domain ownership claim.
func (s *Store) CreateBrandingBaseDomain(ctx context.Context, input BrandingBaseDomainInput) (*BrandingBaseDomain, error) {
	actor := brandingActor(input.ActorID)
	if _, err := s.pool.Exec(ctx, `INSERT INTO auth.brand_base_domains
		(id, scope_type, scope_ref, base_domain, status, verification_token_hash,
		 wildcard_ready, created_at, updated_at, created_by, updated_by)
		VALUES ($1::uuid, $2, $3, $4, 'pending_verification', $5, false, $6, $6, $7, $7)`,
		input.ID, input.Scope.Type, input.Scope.Ref, input.BaseDomain,
		input.VerificationHash, input.Now, actor); err != nil {
		if isUniqueViolation(err) {
			return nil, ErrBrandingBaseDomainConflict
		}
		return nil, err
	}
	d := &BrandingBaseDomain{
		ID: input.ID, ScopeType: input.Scope.Type, ScopeRef: input.Scope.Ref,
		BaseDomain: input.BaseDomain, Status: "pending_verification",
		ChallengeName: brandBaseDomainChallengeName(input.BaseDomain),
		CreatedAt:     input.Now, UpdatedAt: input.Now,
	}
	return d, nil
}

// RotateBrandingBaseDomainChallenge replaces the verification hash and
// resets verification/health state.
func (s *Store) RotateBrandingBaseDomainChallenge(ctx context.Context, input BrandingBaseDomainChallengeRotationInput) (*BrandingBaseDomain, error) {
	actor := brandingActor(input.ActorID)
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
	var baseDomain string
	err = tx.QueryRow(ctx, `SELECT base_domain FROM auth.brand_base_domains
		WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3 FOR UPDATE`,
		input.DomainID, input.Scope.Type, input.Scope.Ref).Scan(&baseDomain)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrBrandingBaseDomainNotFound
		}
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_base_domains SET
		status = 'pending_verification', verification_token_hash = $1,
		wildcard_ready = false, verified_at = NULL, dns_failure_count = 0,
		last_dns_checked_at = NULL, updated_at = $2, updated_by = $3
		WHERE id::text = $4 AND scope_type = $5 AND scope_ref = $6`,
		input.VerificationHash, input.Now, actor, input.DomainID,
		input.Scope.Type, input.Scope.Ref); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	d, _, found, err := s.GetBrandingBaseDomainForVerification(ctx, s.pool, input.Scope.Type, input.Scope.Ref, input.DomainID)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrBrandingBaseDomainNotFound
	}
	return d, nil
}

// GetBrandingBaseDomainForVerification loads a base domain plus its stored
// verification token hash.
func (s *Store) GetBrandingBaseDomainForVerification(ctx context.Context, q Querier, scopeType, scopeRef, id string) (*BrandingBaseDomain, string, bool, error) {
	row := q.QueryRow(ctx, `SELECT id::text, scope_type, scope_ref, base_domain, status,
		wildcard_ready, COALESCE(verification_token_hash, ''), verified_at,
		dns_failure_count, last_dns_checked_at, created_at, updated_at
		FROM auth.brand_base_domains
		WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3`, id, scopeType, scopeRef)
	var d BrandingBaseDomain
	var hash string
	err := row.Scan(&d.ID, &d.ScopeType, &d.ScopeRef, &d.BaseDomain, &d.Status,
		&d.WildcardReady, &hash, &d.VerifiedAt, &d.DnsFailureCount,
		&d.LastDNSCheckedAt, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, "", false, nil
		}
		return nil, "", false, err
	}
	d.ChallengeName = brandBaseDomainChallengeName(d.BaseDomain)
	return &d, hash, true, nil
}

// GetBrandingBaseDomain loads a base domain projection (no token hash).
func (s *Store) GetBrandingBaseDomain(ctx context.Context, q Querier, scopeType, scopeRef, id string) (*BrandingBaseDomain, bool, error) {
	row := q.QueryRow(ctx, `SELECT id::text, scope_type, scope_ref, base_domain, status,
		wildcard_ready, verified_at, dns_failure_count, last_dns_checked_at,
		created_at, updated_at
		FROM auth.brand_base_domains
		WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3`, id, scopeType, scopeRef)
	var d BrandingBaseDomain
	err := row.Scan(&d.ID, &d.ScopeType, &d.ScopeRef, &d.BaseDomain, &d.Status,
		&d.WildcardReady, &d.VerifiedAt, &d.DnsFailureCount, &d.LastDNSCheckedAt,
		&d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, err
	}
	d.ChallengeName = brandBaseDomainChallengeName(d.BaseDomain)
	return &d, true, nil
}

// MarkBrandingBaseDomainVerified marks a non-disabled domain verified and
// wildcard-ready.
func (s *Store) MarkBrandingBaseDomainVerified(ctx context.Context, scopeType, scopeRef, id, actorID string, now time.Time) (*BrandingBaseDomain, error) {
	actor := brandingActor(actorID)
	tag, err := s.pool.Exec(ctx, `UPDATE auth.brand_base_domains SET
		status = 'verified', wildcard_ready = true, dns_failure_count = 0,
		last_dns_checked_at = $1, verified_at = $1, updated_at = $1, updated_by = $2
		WHERE id::text = $3 AND scope_type = $4 AND scope_ref = $5 AND status <> 'disabled'`,
		now, actor, id, scopeType, scopeRef)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrBrandingBaseDomainNotFound
	}
	d, found, err := s.GetBrandingBaseDomain(ctx, s.pool, scopeType, scopeRef, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrBrandingBaseDomainNotFound
	}
	return d, nil
}

// RecordBrandingBaseDomainDNSHealth updates DNS reachability and suspends
// the domain after consecutive failures reach failureThreshold.
func (s *Store) RecordBrandingBaseDomainDNSHealth(ctx context.Context, scopeType, scopeRef, id string, healthy bool, failureThreshold int, actorID string, now time.Time) (*BrandingBaseDomain, error) {
	if failureThreshold < 1 {
		failureThreshold = 3
	}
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
	var currentStatus string
	var failures int
	err = tx.QueryRow(ctx, `SELECT status, dns_failure_count FROM auth.brand_base_domains
		WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3 AND status <> 'disabled'
		FOR UPDATE`, id, scopeType, scopeRef).Scan(&currentStatus, &failures)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrBrandingBaseDomainNotFound
		}
		return nil, err
	}
	status := "verified"
	newFailures := 0
	if !healthy {
		newFailures = failures + 1
		status = currentStatus
		if newFailures >= failureThreshold {
			status = "suspended_dns"
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE auth.brand_base_domains SET
		status = $1, wildcard_ready = $2, dns_failure_count = $3,
		last_dns_checked_at = $4,
		verified_at = CASE WHEN $2 THEN COALESCE(verified_at, $4) ELSE verified_at END,
		updated_at = $4, updated_by = $5
		WHERE id::text = $6 AND scope_type = $7 AND scope_ref = $8`,
		status, healthy, newFailures, now, actor, id, scopeType, scopeRef); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	d, found, err := s.GetBrandingBaseDomain(ctx, s.pool, scopeType, scopeRef, id)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, ErrBrandingBaseDomainNotFound
	}
	return d, nil
}

// DisableBrandingBaseDomain disables a base domain idempotently.
func (s *Store) DisableBrandingBaseDomain(ctx context.Context, scopeType, scopeRef, id, actorID string, now time.Time) error {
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
	var status string
	err = tx.QueryRow(ctx, `SELECT status FROM auth.brand_base_domains
		WHERE id::text = $1 AND scope_type = $2 AND scope_ref = $3 FOR UPDATE`,
		id, scopeType, scopeRef).Scan(&status)
	if err != nil {
		if err == pgx.ErrNoRows {
			return ErrBrandingBaseDomainNotFound
		}
		return err
	}
	if status == "disabled" {
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		committed = true
		return nil
	}
	tag, err := tx.Exec(ctx, `UPDATE auth.brand_base_domains SET status = 'disabled',
		wildcard_ready = false, updated_at = $1, updated_by = $2
		WHERE id::text = $3 AND scope_type = $4 AND scope_ref = $5`,
		now, actor, id, scopeType, scopeRef)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrBrandingBaseDomainNotFound
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	committed = true
	return nil
}

// ListBrandingBaseDomainReconcileClaims lists domains eligible for DNS
// reconciliation ordered by least-recently checked.
func (s *Store) ListBrandingBaseDomainReconcileClaims(ctx context.Context, q Querier, limit int) ([]BrandingBaseDomainReconcileClaim, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := q.Query(ctx, `SELECT id::text, scope_type, scope_ref, base_domain
		FROM auth.brand_base_domains
		WHERE status IN ('pending_verification', 'verified', 'suspended_dns')
		ORDER BY last_dns_checked_at ASC NULLS FIRST, created_at ASC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BrandingBaseDomainReconcileClaim, 0)
	for rows.Next() {
		var d BrandingBaseDomain
		if err := rows.Scan(&d.ID, &d.ScopeType, &d.ScopeRef, &d.BaseDomain); err != nil {
			return nil, err
		}
		d.ChallengeName = brandBaseDomainChallengeName(d.BaseDomain)
		out = append(out, BrandingBaseDomainReconcileClaim{
			Domain: d,
			Scope:  BrandingScope{Type: d.ScopeType, Ref: d.ScopeRef},
		})
	}
	return out, rows.Err()
}
