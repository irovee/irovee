package ceremony

// Wave-5 branding ceremony: branding profiles/versions, inheritance
// resolution (platform -> partner -> app -> tenant), base-domain
// ownership management, and asset metadata registration.
//
// Authority rules:
//   - Current scope (tenant/partner/platform/app) is derived only from
//     authenticated token claims in request context. Request payloads
//     never carry tenant or partner authority.
//   - Provider ports (object storage, DNS resolver, publisher) are
//     interfaces. No real S3/DNS/network calls happen in this package.
//   - SaveDraft updates an existing draft version in place or starts the
//     next monotonic version; Publish promotes the draft, supersedes the
//     previous published version, and publishes referenced assets in one
//     repository transaction.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/store"
)

const maxBrandAssetBytes = 2 << 20

var brandColorPattern = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type BrandingErrorKind string

const (
	BrandingErrorUnauthorized BrandingErrorKind = "unauthorized"
	BrandingErrorForbidden    BrandingErrorKind = "forbidden"
	BrandingErrorValidation   BrandingErrorKind = "validation"
	BrandingErrorNotFound     BrandingErrorKind = "not_found"
	BrandingErrorConflict     BrandingErrorKind = "conflict"
	BrandingErrorInternal     BrandingErrorKind = "internal"
)

type BrandingError struct {
	Kind    BrandingErrorKind
	Code    string
	Message string
	Cause   error
}

func (e *BrandingError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}

func (e *BrandingError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func newBrandingError(kind BrandingErrorKind, code, message string, cause error) error {
	return &BrandingError{Kind: kind, Code: code, Message: message, Cause: cause}
}

type BrandingScope = store.BrandingScope
type BrandingProfile = store.BrandingProfile
type BrandingDraftInput = store.BrandingDraftInput
type BrandingAsset = store.BrandingAsset
type BrandingBaseDomain = store.BrandingBaseDomain
type BrandingBaseDomainInput = store.BrandingBaseDomainInput
type BrandingBaseDomainChallengeRotationInput = store.BrandingBaseDomainChallengeRotationInput
type BrandingBaseDomainReconcileClaim = store.BrandingBaseDomainReconcileClaim

const (
	BrandingScopePlatform = store.BrandingScopePlatform
	BrandingScopeApp      = store.BrandingScopeApp
	BrandingScopePartner  = store.BrandingScopePartner
	BrandingScopeTenant   = store.BrandingScopeTenant

	BrandingAssetLogoLight = store.BrandingAssetLogoLight
	BrandingAssetLogoDark  = store.BrandingAssetLogoDark
	BrandingAssetFavicon   = store.BrandingAssetFavicon
)

// BrandingView is the Get response projection: draft, published, and
// (for tenant scope) the effective inherited profile.
type BrandingView struct {
	ScopeType   string           `json:"scope_type"`
	Draft       *BrandingProfile `json:"draft"`
	Published   *BrandingProfile `json:"published"`
	HasOverride bool             `json:"has_override"`
	Effective   *BrandingProfile `json:"effective,omitempty"`
}

// BrandingAssetStore is the object-storage port for managed branding
// assets. Put persists bytes under key; Get reads them by owning scope ref
// and key.
type BrandingAssetStore interface {
	Put(ctx context.Context, key string, body io.Reader, mediaType string, size int64, sha256 string) error
	Get(ctx context.Context, owner, key string) (io.ReadCloser, string, int64, error)
}

// BrandingPublisher is the visual projection port emitted after publish or
// override removal. Implementations are best-effort adapters; projection
// status is reported without failing the durable transition.
type BrandingPublisher interface {
	PublishVisual(ctx context.Context, profile BrandingProfile) error
}

// BrandingDNSResolver is the DNS verification port. No implementation in
// this package performs network I/O.
type BrandingDNSResolver interface {
	LookupTXT(ctx context.Context, name string) ([]string, error)
	LookupCNAME(ctx context.Context, name string) (string, error)
	LookupHost(ctx context.Context, name string) ([]string, error)
}

type BrandingOptions struct {
	Assets     BrandingAssetStore
	Publisher  BrandingPublisher
	PublicBase string
	Now        func() time.Time
}

type BrandingService struct {
	st         *store.Store
	assets     BrandingAssetStore
	publisher  BrandingPublisher
	publicBase string
	now        func() time.Time
}

func NewBrandingService(st *store.Store, opts BrandingOptions) *BrandingService {
	svc := &BrandingService{
		st: st, assets: opts.Assets, publisher: opts.Publisher,
		publicBase: strings.TrimRight(opts.PublicBase, "/"),
		now:        opts.Now,
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc
}

func (s *BrandingService) nowUTC() time.Time { return s.now().UTC() }

func brandingClaimsFromContext(ctx context.Context) (*httpx.Claims, error) {
	claims, ok := httpx.ClaimsFromContext(ctx)
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		return nil, newBrandingError(BrandingErrorUnauthorized, "auth.unauthorized", "authentication required", nil)
	}
	return claims, nil
}

// CurrentScope derives the branding scope from authenticated token claims.
func (s *BrandingService) CurrentScope(ctx context.Context) (BrandingScope, error) {
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingScope{}, err
	}
	scopeType := strings.ToLower(strings.TrimSpace(claims.ScopeType))
	tenantID := strings.TrimSpace(claims.TenantID)
	appID := strings.TrimSpace(claims.AppID)
	if scopeType == "app" && appID != "" {
		return BrandingScope{Type: BrandingScopeApp, Ref: appID}, nil
	}
	if scopeType == "tenant" || (tenantID != "" && scopeType != "app") {
		if tenantID == "" {
			return BrandingScope{}, newBrandingError(BrandingErrorForbidden, "auth.branding.scope_forbidden", "tenant branding scope is not available", nil)
		}
		parsed, parseErr := httpx.ParseTenantID(tenantID)
		if parseErr != nil {
			return BrandingScope{}, newBrandingError(BrandingErrorForbidden, "auth.branding.scope_forbidden", "branding scope is not available", parseErr)
		}
		found, lookupErr := s.st.ResolveBrandingScopeForTenant(ctx, s.st.Pool(), parsed.String())
		if lookupErr != nil {
			return BrandingScope{}, newBrandingError(BrandingErrorInternal, "auth.branding.scope_lookup_failed", "branding scope lookup failed", lookupErr)
		}
		if !found {
			return BrandingScope{}, newBrandingError(BrandingErrorNotFound, "auth.branding.scope_not_found", "branding scope not found", nil)
		}
		return BrandingScope{Type: BrandingScopeTenant, Ref: parsed.String()}, nil
	}
	partnerID := strings.TrimSpace(claims.PartnerID)
	if claims.PartnerAdmin && partnerID != "" {
		return BrandingScope{Type: BrandingScopePartner, Ref: partnerID}, nil
	}
	if claims.PlatformAdmin {
		return BrandingScope{Type: BrandingScopePlatform, Ref: BrandingScopePlatform}, nil
	}
	return BrandingScope{}, newBrandingError(BrandingErrorForbidden, "auth.branding.scope_forbidden", "branding scope is not available", nil)
}

// PartnerScope authorizes explicit partner branding from claims: platform
// admins, the matching partner admin, or a matching partner service token.
func (s *BrandingService) PartnerScope(ctx context.Context, partnerID string) (BrandingScope, error) {
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingScope{}, err
	}
	partnerID = strings.TrimSpace(partnerID)
	if partnerID == "" {
		return BrandingScope{}, newBrandingError(BrandingErrorValidation, "auth.branding.partner_required", "partner id is required", nil)
	}
	matchingPartnerAdmin := claims.PartnerAdmin && strings.TrimSpace(claims.PartnerID) == partnerID
	matchingPartnerService := strings.EqualFold(strings.TrimSpace(claims.ScopeType), "service") &&
		strings.TrimSpace(claims.PartnerID) == partnerID
	if !claims.PlatformAdmin && !matchingPartnerAdmin && !matchingPartnerService {
		return BrandingScope{}, newBrandingError(BrandingErrorForbidden, "auth.branding.partner_forbidden", "partner branding is not available", nil)
	}
	return BrandingScope{Type: BrandingScopePartner, Ref: partnerID}, nil
}

// AppScope authorizes application-scope branding from claims: platform
// admins or an app-context token for the exact application.
func (s *BrandingService) AppScope(ctx context.Context, appID string) (BrandingScope, error) {
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingScope{}, err
	}
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return BrandingScope{}, newBrandingError(BrandingErrorValidation, "auth.branding.app_required", "app id is required", nil)
	}
	matchingApp := strings.EqualFold(strings.TrimSpace(claims.ScopeType), "app") &&
		strings.TrimSpace(claims.AppID) == appID
	if !claims.PlatformAdmin && !matchingApp {
		return BrandingScope{}, newBrandingError(BrandingErrorForbidden, "auth.branding.app_forbidden", "app branding is not available", nil)
	}
	return BrandingScope{Type: BrandingScopeApp, Ref: appID}, nil
}

func (s *BrandingService) Get(ctx context.Context) (BrandingView, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingView{}, err
	}
	return s.getForScope(ctx, scope)
}

func (s *BrandingService) GetPartner(ctx context.Context, partnerID string) (BrandingView, error) {
	scope, err := s.PartnerScope(ctx, partnerID)
	if err != nil {
		return BrandingView{}, err
	}
	return s.getForScope(ctx, scope)
}

func (s *BrandingService) getForScope(ctx context.Context, scope BrandingScope) (BrandingView, error) {
	draft, err := s.st.GetBrandingProfile(ctx, s.st.Pool(), scope.Type, scope.Ref, "draft")
	if err != nil {
		return BrandingView{}, newBrandingError(BrandingErrorInternal, "auth.branding.load_failed", "load branding draft failed", err)
	}
	published, err := s.st.GetBrandingProfile(ctx, s.st.Pool(), scope.Type, scope.Ref, "published")
	if err != nil {
		return BrandingView{}, newBrandingError(BrandingErrorInternal, "auth.branding.load_failed", "load branding published profile failed", err)
	}
	s.decorate(draft)
	s.decorate(published)
	view := BrandingView{
		ScopeType: scope.Type, Draft: draft, Published: published,
		HasOverride: draft != nil || published != nil,
	}
	if scope.Type == BrandingScopeTenant {
		effective, found, resolveErr := s.ResolveEffective(ctx, scope.Ref)
		if resolveErr != nil {
			return BrandingView{}, resolveErr
		}
		if found {
			view.Effective = &effective
		}
	}
	return view, nil
}

func (s *BrandingService) SaveDraft(ctx context.Context, input BrandingDraftInput) (BrandingProfile, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.saveDraftForScope(ctx, scope, input)
}

func (s *BrandingService) SavePartnerDraft(ctx context.Context, partnerID string, input BrandingDraftInput) (BrandingProfile, error) {
	scope, err := s.PartnerScope(ctx, partnerID)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.saveDraftForScope(ctx, scope, input)
}

func (s *BrandingService) SaveAppDraft(ctx context.Context, appID string, input BrandingDraftInput) (BrandingProfile, error) {
	scope, err := s.AppScope(ctx, appID)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.saveDraftForScope(ctx, scope, input)
}

func (s *BrandingService) saveDraftForScope(ctx context.Context, scope BrandingScope, input BrandingDraftInput) (BrandingProfile, error) {
	if err := validateBrandingDraft(input); err != nil {
		return BrandingProfile{}, err
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	input.Scope = scope
	input.CompanyName = strings.TrimSpace(input.CompanyName)
	input.PrimaryColor = strings.TrimSpace(input.PrimaryColor)
	input.SecondaryColor = strings.TrimSpace(input.SecondaryColor)
	input.AccentColor = strings.TrimSpace(input.AccentColor)
	input.LogoLightAsset = strings.TrimSpace(input.LogoLightAsset)
	input.LogoDarkAsset = strings.TrimSpace(input.LogoDarkAsset)
	input.FaviconAsset = strings.TrimSpace(input.FaviconAsset)
	input.ActorID = strings.TrimSpace(claims.Subject)
	input.Now = s.nowUTC()
	profile, err := s.st.SaveBrandingDraft(ctx, input)
	if err != nil {
		return BrandingProfile{}, mapBrandingStoreError(err, "save branding draft")
	}
	s.decorate(profile)
	return *profile, nil
}

func (s *BrandingService) Publish(ctx context.Context) (BrandingProfile, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.publishForScope(ctx, scope)
}

func (s *BrandingService) PublishPartner(ctx context.Context, partnerID string) (BrandingProfile, error) {
	scope, err := s.PartnerScope(ctx, partnerID)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.publishForScope(ctx, scope)
}

func (s *BrandingService) PublishApp(ctx context.Context, appID string) (BrandingProfile, error) {
	scope, err := s.AppScope(ctx, appID)
	if err != nil {
		return BrandingProfile{}, err
	}
	return s.publishForScope(ctx, scope)
}

func (s *BrandingService) publishForScope(ctx context.Context, scope BrandingScope) (BrandingProfile, error) {
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	profile, err := s.st.PublishBrandingProfile(ctx, scope.Type, scope.Ref, strings.TrimSpace(claims.Subject), s.nowUTC())
	if err != nil {
		return BrandingProfile{}, mapBrandingStoreError(err, "publish branding")
	}
	s.decorate(profile)
	profile.ProjectionStatus = "event_pending"
	if s.publisher != nil {
		tenantIDs, listErr := s.st.ListBrandingTenantIDsForScope(ctx, s.st.Pool(), scope.Type, scope.Ref)
		projected := 0
		for _, tenantID := range tenantIDs {
			effective, found, resolveErr := s.ResolveEffective(ctx, tenantID)
			if resolveErr != nil || !found {
				continue
			}
			effective.ScopeRef = tenantID
			effective.Version = profile.Version
			if publishErr := s.publisher.PublishVisual(ctx, effective); publishErr == nil {
				projected++
			}
		}
		if listErr == nil && projected == len(tenantIDs) {
			profile.ProjectionStatus = "projected"
		} else if projected > 0 {
			profile.ProjectionStatus = "projection_partial"
		}
	}
	return *profile, nil
}

func (s *BrandingService) RestoreInherited(ctx context.Context) (BrandingProfile, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	if scope.Type != BrandingScopeTenant {
		return BrandingProfile{}, newBrandingError(BrandingErrorForbidden, "auth.branding.restore_scope_forbidden", "only tenant branding can be restored to inherited values", nil)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingProfile{}, err
	}
	if err := s.st.DeleteBrandingOverride(ctx, scope.Type, scope.Ref, strings.TrimSpace(claims.Subject), s.nowUTC()); err != nil {
		return BrandingProfile{}, mapBrandingStoreError(err, "restore inherited branding")
	}
	profile, found, err := s.ResolveEffective(ctx, scope.Ref)
	if err != nil {
		return BrandingProfile{}, err
	}
	if !found {
		return BrandingProfile{}, newBrandingError(BrandingErrorNotFound, "auth.branding.inherited_unavailable", "inherited branding is not available", nil)
	}
	profile.ProjectionStatus = "event_pending"
	if s.publisher != nil {
		profile.ScopeRef = scope.Ref
		if publishErr := s.publisher.PublishVisual(ctx, profile); publishErr == nil {
			profile.ProjectionStatus = "projected"
		}
	}
	return profile, nil
}

// ResolveEffective resolves the published branding hierarchy for a tenant:
// platform -> partner -> app -> tenant, with field-level overlay and static
// defaults for any remaining blank fields.
func (s *BrandingService) ResolveEffective(ctx context.Context, tenantID string) (BrandingProfile, bool, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return BrandingProfile{}, false, nil
	}
	hierarchy, err := s.st.ResolveBrandingHierarchy(ctx, s.st.Pool(), tenantID)
	if err != nil {
		return BrandingProfile{}, false, newBrandingError(BrandingErrorInternal, "auth.branding.hierarchy_failed", "resolve branding hierarchy failed", err)
	}
	if hierarchy == nil {
		return BrandingProfile{}, false, nil
	}
	scopes := []BrandingScope{{Type: BrandingScopePlatform, Ref: BrandingScopePlatform}}
	if hierarchy.PartnerID != "" {
		scopes = append(scopes, BrandingScope{Type: BrandingScopePartner, Ref: hierarchy.PartnerID})
	}
	if hierarchy.AppID != "" {
		scopes = append(scopes, BrandingScope{Type: BrandingScopeApp, Ref: hierarchy.AppID})
	}
	scopes = append(scopes, BrandingScope{Type: BrandingScopeTenant, Ref: hierarchy.TenantID})
	effective := BrandingProfile{
		ScopeType: BrandingScopeTenant, ScopeRef: hierarchy.TenantID, SourceScope: "static",
	}
	for _, scope := range scopes {
		profile, lookupErr := s.st.GetBrandingProfile(ctx, s.st.Pool(), scope.Type, scope.Ref, "published")
		if lookupErr != nil {
			return BrandingProfile{}, false, newBrandingError(BrandingErrorInternal, "auth.branding.hierarchy_failed", "resolve branding hierarchy failed", lookupErr)
		}
		if profile == nil {
			continue
		}
		effective = overlayBrandingProfile(effective, *profile)
	}
	effective.ScopeRef = hierarchy.TenantID
	applyStaticBrandFallback(&effective)
	s.decorate(&effective)
	return effective, true, nil
}

func overlayBrandingProfile(base, override BrandingProfile) BrandingProfile {
	if override.CompanyName != "" {
		base.CompanyName = override.CompanyName
	}
	if override.PrimaryColor != "" {
		base.PrimaryColor = override.PrimaryColor
	}
	if override.SecondaryColor != "" {
		base.SecondaryColor = override.SecondaryColor
	}
	if override.AccentColor != "" {
		base.AccentColor = override.AccentColor
	}
	if override.LogoLightAsset != "" {
		base.LogoLightAsset = override.LogoLightAsset
	}
	if override.LogoDarkAsset != "" {
		base.LogoDarkAsset = override.LogoDarkAsset
	}
	if override.FaviconAsset != "" {
		base.FaviconAsset = override.FaviconAsset
	}
	base.ScopeType, base.ScopeRef, base.SourceScope = override.ScopeType, override.ScopeRef, override.ScopeType
	base.Version, base.State, base.PublishedAt, base.UpdatedAt = override.Version, override.State, override.PublishedAt, override.UpdatedAt
	return base
}

func applyStaticBrandFallback(profile *BrandingProfile) {
	if profile == nil {
		return
	}
	if strings.TrimSpace(profile.CompanyName) == "" {
		profile.CompanyName = "PebbleMonk"
	}
	if strings.TrimSpace(profile.PrimaryColor) == "" {
		profile.PrimaryColor = "#2563eb"
	}
	if strings.TrimSpace(profile.SecondaryColor) == "" {
		profile.SecondaryColor = "#111827"
	}
	if strings.TrimSpace(profile.AccentColor) == "" {
		profile.AccentColor = "#14b8a6"
	}
}

func (s *BrandingService) Upload(ctx context.Context, kind, filename, mediaType string, reader io.Reader) (BrandingAsset, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingAsset{}, err
	}
	return s.uploadForScope(ctx, scope, kind, filename, mediaType, reader)
}

func (s *BrandingService) UploadPartner(ctx context.Context, partnerID, kind, filename, mediaType string, reader io.Reader) (BrandingAsset, error) {
	scope, err := s.PartnerScope(ctx, partnerID)
	if err != nil {
		return BrandingAsset{}, err
	}
	return s.uploadForScope(ctx, scope, kind, filename, mediaType, reader)
}

func (s *BrandingService) uploadForScope(ctx context.Context, scope BrandingScope, kind, filename, mediaType string, reader io.Reader) (BrandingAsset, error) {
	if s.assets == nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorInternal, "auth.branding.asset_store_unavailable", "branding asset storage is unavailable", nil)
	}
	kind = strings.TrimSpace(kind)
	if !validBrandingAssetKind(kind) {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset_kind", "asset kind is invalid", nil)
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxBrandAssetBytes+1))
	if err != nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "read branding asset", err)
	}
	if len(body) == 0 || len(body) > maxBrandAssetBytes {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "asset must be between 1 byte and 2 MiB", nil)
	}
	mediaType = strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0]))
	if !validBrandingAsset(kind, mediaType, body) {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "asset must be a valid PNG, JPEG, WebP, or ICO image", nil)
	}
	sum := sha256.Sum256(body)
	digest := hex.EncodeToString(sum[:])
	ext := strings.ToLower(path.Ext(filename))
	if ext == "" || len(ext) > 5 {
		ext = extensionForBrandingMediaType(mediaType)
	}
	owner := scope.Ref
	if scope.Type == BrandingScopePlatform {
		owner = BrandingScopePlatform
	}
	key := owner + "/branding/" + kind + "/" + digest + ext
	if err := s.assets.Put(ctx, key, bytes.NewReader(body), mediaType, int64(len(body)), digest); err != nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorInternal, "auth.branding.asset_store_failed", "store branding asset", err)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingAsset{}, err
	}
	now := s.nowUTC()
	assetID, err := newV7(now)
	if err != nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorInternal, "auth.branding.asset_id_failed", "create branding asset id", err)
	}
	asset, err := s.st.CreateBrandingAsset(ctx, store.BrandingAssetInput{
		ID: assetID, Scope: scope, Kind: kind, StoreKey: key, MediaType: mediaType,
		SHA256: digest, Size: int64(len(body)), ActorID: strings.TrimSpace(claims.Subject), Now: now,
	})
	if err != nil {
		return BrandingAsset{}, mapBrandingStoreError(err, "save branding asset")
	}
	return *asset, nil
}

// RegisterAsset records asset metadata for bytes already stored through a
// host-managed object-storage adapter. It validates metadata without any
// network I/O.
func (s *BrandingService) RegisterAsset(ctx context.Context, kind, mediaType, storeKey, sha256Hex string, size int64) (BrandingAsset, error) {
	scope, err := s.CurrentScope(ctx)
	if err != nil {
		return BrandingAsset{}, err
	}
	kind = strings.TrimSpace(kind)
	if !validBrandingAssetKind(kind) {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset_kind", "asset kind is invalid", nil)
	}
	mediaType = strings.ToLower(strings.TrimSpace(strings.Split(mediaType, ";")[0]))
	switch mediaType {
	case "image/png", "image/jpeg", "image/webp", "image/x-icon", "image/vnd.microsoft.icon":
	default:
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "asset media type is invalid", nil)
	}
	if kind != BrandingAssetFavicon && (mediaType == "image/x-icon" || mediaType == "image/vnd.microsoft.icon") {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "ICO assets are only valid as favicons", nil)
	}
	storeKey = strings.TrimSpace(storeKey)
	if storeKey == "" {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "storage key is required", nil)
	}
	sha256Hex = strings.ToLower(strings.TrimSpace(sha256Hex))
	if len(sha256Hex) != 64 {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "sha256 must be 64 hex characters", nil)
	}
	if _, decodeErr := hex.DecodeString(sha256Hex); decodeErr != nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "sha256 must be 64 hex characters", decodeErr)
	}
	if size <= 0 {
		return BrandingAsset{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset", "asset size must be positive", nil)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingAsset{}, err
	}
	now := s.nowUTC()
	assetID, err := newV7(now)
	if err != nil {
		return BrandingAsset{}, newBrandingError(BrandingErrorInternal, "auth.branding.asset_id_failed", "create branding asset id", err)
	}
	asset, err := s.st.CreateBrandingAsset(ctx, store.BrandingAssetInput{
		ID: assetID, Scope: scope, Kind: kind, StoreKey: storeKey, MediaType: mediaType,
		SHA256: sha256Hex, Size: size, ActorID: strings.TrimSpace(claims.Subject), Now: now,
	})
	if err != nil {
		return BrandingAsset{}, mapBrandingStoreError(err, "save branding asset")
	}
	return *asset, nil
}

func (s *BrandingService) OpenPublishedAsset(ctx context.Context, id string) (io.ReadCloser, string, int64, bool, error) {
	asset, ok, err := s.st.GetPublishedBrandingAsset(ctx, s.st.Pool(), strings.TrimSpace(id))
	if err != nil {
		return nil, "", 0, false, newBrandingError(BrandingErrorInternal, "auth.branding.asset_load_failed", "load branding asset", err)
	}
	if !ok {
		return nil, "", 0, false, nil
	}
	if s.assets == nil {
		return nil, "", 0, true, newBrandingError(BrandingErrorInternal, "auth.branding.asset_store_unavailable", "branding asset storage is unavailable", nil)
	}
	body, mediaType, size, getErr := s.assets.Get(ctx, asset.ScopeRef, asset.StoreKey)
	if getErr != nil {
		return nil, "", 0, false, newBrandingError(BrandingErrorInternal, "auth.branding.asset_load_failed", "load branding asset", getErr)
	}
	return body, mediaType, size, true, nil
}

func (s *BrandingService) decorate(profile *BrandingProfile) {
	if profile == nil {
		return
	}
	if profile.LogoLightAsset != "" {
		profile.LogoLightURL = s.publicBase + "/v1/public/branding/assets/" + profile.LogoLightAsset
	}
	if profile.LogoDarkAsset != "" {
		profile.LogoDarkURL = s.publicBase + "/v1/public/branding/assets/" + profile.LogoDarkAsset
	}
	if profile.FaviconAsset != "" {
		profile.FaviconURL = s.publicBase + "/v1/public/branding/assets/" + profile.FaviconAsset
	}
}

func validateBrandingDraft(input BrandingDraftInput) error {
	if len([]rune(strings.TrimSpace(input.CompanyName))) > 120 {
		return newBrandingError(BrandingErrorValidation, "auth.branding.invalid_profile", "company_name must be at most 120 characters", nil)
	}
	for name, color := range map[string]string{
		"primary_color":   input.PrimaryColor,
		"secondary_color": input.SecondaryColor,
		"accent_color":    input.AccentColor,
	} {
		if color != "" && !brandColorPattern.MatchString(color) {
			return newBrandingError(BrandingErrorValidation, "auth.branding.invalid_profile", fmt.Sprintf("%s must be a six-digit hex color", name), nil)
		}
	}
	return nil
}

func validBrandingAssetKind(kind string) bool {
	return kind == BrandingAssetLogoLight || kind == BrandingAssetLogoDark || kind == BrandingAssetFavicon
}

func validBrandingAsset(kind, mediaType string, body []byte) bool {
	switch mediaType {
	case "image/png", "image/jpeg":
		config, _, err := image.DecodeConfig(bytes.NewReader(body))
		return err == nil && config.Width > 0 && config.Height > 0 &&
			config.Width <= 4096 && config.Height <= 4096
	case "image/webp":
		return len(body) >= 12 && string(body[:4]) == "RIFF" && string(body[8:12]) == "WEBP"
	case "image/x-icon", "image/vnd.microsoft.icon":
		return kind == BrandingAssetFavicon && len(body) >= 6 &&
			body[0] == 0 && body[1] == 0 && body[2] == 1 && body[3] == 0
	default:
		return false
	}
}

func extensionForBrandingMediaType(mediaType string) string {
	switch mediaType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/webp":
		return ".webp"
	default:
		return ".ico"
	}
}

func mapBrandingStoreError(err error, action string) error {
	if err == nil {
		return nil
	}
	var existing *BrandingError
	if errors.As(err, &existing) {
		return err
	}
	switch {
	case errors.Is(err, store.ErrBrandingInvalidAssetRef):
		return newBrandingError(BrandingErrorValidation, "auth.branding.invalid_asset_reference", "branding asset does not belong to this scope or kind", err)
	case errors.Is(err, store.ErrBrandingNoDraft):
		return newBrandingError(BrandingErrorValidation, "auth.branding.no_draft", "branding draft is required", err)
	case errors.Is(err, store.ErrBrandingBaseDomainConflict):
		return newBrandingError(BrandingErrorConflict, "auth.branding.base_domain_conflict", "base domain is already registered", err)
	case errors.Is(err, store.ErrBrandingBaseDomainNotFound):
		return newBrandingError(BrandingErrorNotFound, "auth.branding.base_domain_not_found", "branding base domain not found", err)
	case errors.Is(err, store.ErrBrandingBaseDomainProtected):
		return newBrandingError(BrandingErrorValidation, "auth.branding.base_domain_protected", "branding base domain cannot be changed", err)
	case errors.Is(err, store.ErrBrandingInvalidScope):
		return newBrandingError(BrandingErrorValidation, "auth.branding.invalid_scope", "branding scope is invalid", err)
	default:
		return newBrandingError(BrandingErrorInternal, "auth.branding.internal_error", action+" failed", err)
	}
}
