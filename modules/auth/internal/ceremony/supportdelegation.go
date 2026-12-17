package ceremony

// Customer-approved support delegation ceremony: exact-permission,
// short-lived (<24h) partner support grants, single-use delegated session
// linkage, fail-closed validation, and atomic revocation. Tenant/partner
// authority always comes from the caller's authenticated token context;
// request payloads cannot select a tenant.

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

const supportDelegationMaxTTL = 24 * time.Hour

var (
	ErrSupportDelegationInvalidRequest    = errors.New("ceremony: support delegation request is invalid")
	ErrSupportDelegationPartnerIneligible = errors.New("ceremony: partner is not assigned to customer tenant")
	ErrSupportDelegationExpiryInvalid     = errors.New("ceremony: support grant expiry must be within 24 hours")
	ErrSupportDelegationPermissionInvalid = errors.New("ceremony: support permissions must be non-empty, unique, exact, and wildcard-free")
	ErrSupportDelegationGrantNotFound     = errors.New("ceremony: support delegation grant not found")
	ErrSupportDelegationGrantInactive     = errors.New("ceremony: support delegation grant is inactive or expired")
	ErrSupportDelegationPermissionDenied  = errors.New("ceremony: support delegation permission is not granted")
	ErrSupportDelegationSessionLinkFailed = errors.New("ceremony: delegated session is not eligible for link")
	ErrSupportDelegationDuplicateLink     = errors.New("ceremony: delegated session is already linked")
)

// SupportDelegationRepository is the persistence port for support grants.
type SupportDelegationRepository interface {
	CreateSupportGrant(context.Context, store.SupportDelegationCreateCommand) (store.SupportDelegationGrant, error)
	GetSupportGrant(context.Context, string, string, time.Time) (store.SupportDelegationGrant, error)
	ListSupportGrants(context.Context, string, time.Time) ([]store.SupportDelegationGrant, error)
	IsSupportPartnerEligible(context.Context, string, string) (bool, error)
	ValidateSupportGrantActive(context.Context, string, string, []string, time.Time) (store.SupportDelegationGrant, error)
	LinkSupportDelegatedSession(context.Context, string, string, string, time.Time) error
	RevokeSupportGrant(context.Context, string, string, string, string, time.Time) (store.SupportDelegationRevokeResult, error)
}

// SupportDelegationService owns support delegation approval, listing,
// session linkage, validation, and revocation.
type SupportDelegationService struct {
	repo SupportDelegationRepository
	now  func() time.Time
}

// SupportDelegationOption customizes the service.
type SupportDelegationOption func(*SupportDelegationService)

// WithSupportDelegationClock injects a deterministic clock for tests.
func WithSupportDelegationClock(now func() time.Time) SupportDelegationOption {
	return func(s *SupportDelegationService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

// NewSupportDelegationService builds the service over the shared store.
func NewSupportDelegationService(st *store.Store, opts ...SupportDelegationOption) (*SupportDelegationService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	repo := store.NewSupportDelegationRepo(st)
	if repo == nil {
		return nil, errors.New("ceremony: support delegation repository is unavailable")
	}
	return NewSupportDelegationServiceWithRepo(repo, opts...)
}

// NewSupportDelegationServiceWithRepo builds the service over an injected
// repository port (used by unit tests).
func NewSupportDelegationServiceWithRepo(repo SupportDelegationRepository, opts ...SupportDelegationOption) (*SupportDelegationService, error) {
	if repo == nil {
		return nil, errors.New("ceremony: support delegation repository is required")
	}
	svc := &SupportDelegationService{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func mapSupportDelegationStoreError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrSupportGrantNotFound):
		return fmt.Errorf("%w: %v", ErrSupportDelegationGrantNotFound, err)
	case errors.Is(err, store.ErrSupportGrantInactive):
		return fmt.Errorf("%w: %v", ErrSupportDelegationGrantInactive, err)
	case errors.Is(err, store.ErrSupportGrantPermissionDeny):
		return fmt.Errorf("%w: %v", ErrSupportDelegationPermissionDenied, err)
	case errors.Is(err, store.ErrSupportGrantInvalidPerms):
		return fmt.Errorf("%w: %v", ErrSupportDelegationPermissionInvalid, err)
	case errors.Is(err, store.ErrSupportPartnerNotEligible):
		return fmt.Errorf("%w: %v", ErrSupportDelegationPartnerIneligible, err)
	case errors.Is(err, store.ErrSupportSessionLinkFailed):
		return fmt.Errorf("%w: %v", ErrSupportDelegationSessionLinkFailed, err)
	case errors.Is(err, store.ErrSupportDuplicateSessionLink):
		return fmt.Errorf("%w: %v", ErrSupportDelegationDuplicateLink, err)
	case errors.Is(err, store.ErrSupportGrantValidation):
		return fmt.Errorf("%w: %v", ErrSupportDelegationInvalidRequest, err)
	default:
		return err
	}
}

func normalizeSupportDelegationPermissions(permissions []string) ([]string, error) {
	if len(permissions) == 0 {
		return nil, ErrSupportDelegationPermissionInvalid
	}
	seen := make(map[string]struct{}, len(permissions))
	exact := make([]string, 0, len(permissions))
	for _, raw := range permissions {
		permission := strings.TrimSpace(raw)
		if permission == "" || strings.Contains(permission, "*") || strings.ContainsAny(permission, " \t\r\n") {
			return nil, ErrSupportDelegationPermissionInvalid
		}
		if _, duplicate := seen[permission]; duplicate {
			return nil, ErrSupportDelegationPermissionInvalid
		}
		seen[permission] = struct{}{}
		exact = append(exact, permission)
	}
	if len(exact) == 0 {
		return nil, ErrSupportDelegationPermissionInvalid
	}
	sort.Strings(exact)
	return exact, nil
}

// ApproveGrant creates an active customer-approved grant for the trusted
// tenant. Partner assignment and expiry (within 24 hours) are validated and
// permissions are constrained to an exact, unique, wildcard-free allowlist.
func (s *SupportDelegationService) ApproveGrant(ctx context.Context, tenantID, partnerID, approverID, reason string, permissions []string, expiresAt time.Time) (store.SupportDelegationGrant, error) {
	if s == nil || s.repo == nil {
		return store.SupportDelegationGrant{}, errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	partnerID = strings.TrimSpace(partnerID)
	approverID = strings.TrimSpace(approverID)
	if tenantID == "" || partnerID == "" || approverID == "" {
		return store.SupportDelegationGrant{}, ErrSupportDelegationInvalidRequest
	}
	eligible, err := s.repo.IsSupportPartnerEligible(ctx, tenantID, partnerID)
	if err != nil {
		return store.SupportDelegationGrant{}, mapSupportDelegationStoreError(err)
	}
	if !eligible {
		return store.SupportDelegationGrant{}, ErrSupportDelegationPartnerIneligible
	}
	now := s.now().UTC()
	expiresAt = expiresAt.UTC()
	if !expiresAt.After(now) || expiresAt.After(now.Add(supportDelegationMaxTTL)) {
		return store.SupportDelegationGrant{}, ErrSupportDelegationExpiryInvalid
	}
	exact, err := normalizeSupportDelegationPermissions(permissions)
	if err != nil {
		return store.SupportDelegationGrant{}, err
	}
	grant, err := s.repo.CreateSupportGrant(ctx, store.SupportDelegationCreateCommand{
		TenantID: tenantID, PartnerID: partnerID, ApprovedBy: approverID,
		Reason: strings.TrimSpace(reason), Permissions: exact, ExpiresAt: expiresAt, Now: now,
	})
	if err != nil {
		return store.SupportDelegationGrant{}, mapSupportDelegationStoreError(err)
	}
	return grant, nil
}

// GetGrant returns one grant for the trusted tenant.
func (s *SupportDelegationService) GetGrant(ctx context.Context, tenantID, grantID string) (store.SupportDelegationGrant, error) {
	if s == nil || s.repo == nil {
		return store.SupportDelegationGrant{}, errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	grantID = strings.TrimSpace(grantID)
	if tenantID == "" || grantID == "" {
		return store.SupportDelegationGrant{}, ErrSupportDelegationInvalidRequest
	}
	grant, err := s.repo.GetSupportGrant(ctx, tenantID, grantID, s.now())
	if err != nil {
		return store.SupportDelegationGrant{}, mapSupportDelegationStoreError(err)
	}
	return grant, nil
}

// ListGrants lists grants for the trusted tenant.
func (s *SupportDelegationService) ListGrants(ctx context.Context, tenantID string) ([]store.SupportDelegationGrant, error) {
	if s == nil || s.repo == nil {
		return nil, errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrSupportDelegationInvalidRequest
	}
	grants, err := s.repo.ListSupportGrants(ctx, tenantID, s.now())
	if err != nil {
		return nil, mapSupportDelegationStoreError(err)
	}
	if grants == nil {
		grants = []store.SupportDelegationGrant{}
	}
	return grants, nil
}

// ValidateActiveGrant fails closed unless the grant is active/unexpired for
// this tenant and contains every exact requested permission.
func (s *SupportDelegationService) ValidateActiveGrant(ctx context.Context, tenantID, grantID string, permissions []string) (store.SupportDelegationGrant, error) {
	if s == nil || s.repo == nil {
		return store.SupportDelegationGrant{}, errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	grantID = strings.TrimSpace(grantID)
	if tenantID == "" || grantID == "" {
		return store.SupportDelegationGrant{}, ErrSupportDelegationInvalidRequest
	}
	exact, err := normalizeSupportDelegationPermissions(permissions)
	if err != nil {
		return store.SupportDelegationGrant{}, err
	}
	grant, err := s.repo.ValidateSupportGrantActive(ctx, tenantID, grantID, exact, s.now())
	if err != nil {
		return store.SupportDelegationGrant{}, mapSupportDelegationStoreError(err)
	}
	return grant, nil
}

// ValidateDelegatedAuthority validates a delegated token's target tenant,
// partner context, grant state, and exact permissions fail-closed.
func (s *SupportDelegationService) ValidateDelegatedAuthority(ctx context.Context, tenantID, partnerID, grantID string, permissions []string) (store.SupportDelegationGrant, error) {
	partnerID = strings.TrimSpace(partnerID)
	if partnerID == "" {
		return store.SupportDelegationGrant{}, ErrSupportDelegationPermissionDenied
	}
	grant, err := s.ValidateActiveGrant(ctx, tenantID, grantID, permissions)
	if err != nil {
		return store.SupportDelegationGrant{}, err
	}
	if grant.PartnerID != partnerID {
		return store.SupportDelegationGrant{}, ErrSupportDelegationPermissionDenied
	}
	return grant, nil
}

// LinkSession links a single active tenant session to an active grant.
func (s *SupportDelegationService) LinkSession(ctx context.Context, tenantID, grantID, sessionID string) error {
	if s == nil || s.repo == nil {
		return errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	grantID = strings.TrimSpace(grantID)
	sessionID = strings.TrimSpace(sessionID)
	if tenantID == "" || grantID == "" || sessionID == "" {
		return ErrSupportDelegationInvalidRequest
	}
	if err := s.repo.LinkSupportDelegatedSession(ctx, tenantID, grantID, sessionID, s.now()); err != nil {
		return mapSupportDelegationStoreError(err)
	}
	return nil
}

// RevokeGrant revokes a grant and atomically terminates linked sessions.
func (s *SupportDelegationService) RevokeGrant(ctx context.Context, tenantID, actorID, grantID, reason string) (store.SupportDelegationRevokeResult, error) {
	if s == nil || s.repo == nil {
		return store.SupportDelegationRevokeResult{}, errors.New("ceremony: support delegation service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	actorID = strings.TrimSpace(actorID)
	grantID = strings.TrimSpace(grantID)
	if tenantID == "" || actorID == "" || grantID == "" {
		return store.SupportDelegationRevokeResult{}, ErrSupportDelegationInvalidRequest
	}
	result, err := s.repo.RevokeSupportGrant(ctx, tenantID, actorID, grantID, strings.TrimSpace(reason), s.now())
	if err != nil {
		return store.SupportDelegationRevokeResult{}, mapSupportDelegationStoreError(err)
	}
	return result, nil
}
