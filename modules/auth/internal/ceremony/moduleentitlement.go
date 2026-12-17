package ceremony

// Module entitlement ceremony: tenant/App module grants and removals,
// dependency checks, append-only entitlement history, effective
// entitlement computation, and App deletion retention policy. Tenant/App
// authority comes only from authenticated token context.

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrModuleEntitlementInvalidRequest  = errors.New("ceremony: module entitlement request is invalid")
	ErrModuleEntitlementForbidden       = errors.New("ceremony: module entitlement context is forbidden")
	ErrModuleEntitlementNotFound        = errors.New("ceremony: module or entitlement not found")
	ErrModuleEntitlementConflict        = errors.New("ceremony: module entitlement change conflicts with current state")
	ErrModuleEntitlementPurgeUnverified = errors.New("ceremony: module purge integration must be verified before enablement")
	ErrModuleEntitlementFoundational    = errors.New("ceremony: foundational module cannot be disabled or removed")
	ErrModuleEntitlementDependency      = errors.New("ceremony: module dependency blocks this change")
	ErrModuleEntitlementAppNotEnabled   = errors.New("ceremony: module is not enabled for this app")
	ErrModuleEntitlementRestore         = errors.New("ceremony: module can no longer be restored")
	ErrModuleEntitlementRetry           = errors.New("ceremony: module has no failed standalone purge job")
)

type ModuleEntitlementRepository interface {
	ResolveTenantAppID(context.Context, string) (string, error)
	ListModuleCatalog(context.Context, string) ([]store.ModuleDefinition, error)
	ListTenantModuleEntitlements(context.Context, string) ([]store.ModuleEntitlement, error)
	ListAppModuleEntitlements(context.Context, string) ([]store.ModuleEntitlement, error)
	SetAppModuleEnabled(context.Context, string, string, string, string, bool, time.Time) error
	EnableTenantModule(context.Context, string, string, string, string, string, time.Time) error
	RequestTenantModuleRemoval(context.Context, string, string, string, string, string, time.Time) error
	RestoreTenantModule(context.Context, string, string, string, string, string, time.Time) error
	RetryTenantModulePurge(context.Context, string, string, string, string, string, time.Time) error
	EffectiveModuleEntitlements(context.Context, string) (store.ModuleEntitlementEffective, error)
	GetDeletionRetentionDays(context.Context, string) (int, error)
	SetDeletionRetentionDays(context.Context, string, int, string, string, time.Time) error
}

type ModuleEntitlementService struct {
	repo ModuleEntitlementRepository
	now  func() time.Time
}

type ModuleEntitlementOption func(*ModuleEntitlementService)

func WithModuleEntitlementClock(now func() time.Time) ModuleEntitlementOption {
	return func(s *ModuleEntitlementService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func NewModuleEntitlementService(st *store.Store, opts ...ModuleEntitlementOption) (*ModuleEntitlementService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	repo := store.NewModuleEntitlementRepo(st)
	if repo == nil {
		return nil, errors.New("ceremony: module entitlement repository is unavailable")
	}
	return NewModuleEntitlementServiceWithRepo(repo, opts...)
}

func NewModuleEntitlementServiceWithRepo(repo ModuleEntitlementRepository, opts ...ModuleEntitlementOption) (*ModuleEntitlementService, error) {
	if repo == nil {
		return nil, errors.New("ceremony: module entitlement repository is required")
	}
	svc := &ModuleEntitlementService{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func mapModuleEntitlementError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrModuleNotFound), errors.Is(err, store.ErrModuleTenantNotFound),
		errors.Is(err, store.ErrModuleEntitlementNotFound):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementNotFound, err)
	case errors.Is(err, store.ErrModuleTenantAppMismatch):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementForbidden, err)
	case errors.Is(err, store.ErrModulePurgeNotVerified):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementPurgeUnverified, err)
	case errors.Is(err, store.ErrModuleFoundational):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementFoundational, err)
	case errors.Is(err, store.ErrModuleDependencyConflict):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementDependency, err)
	case errors.Is(err, store.ErrModuleNotEnabledForApp):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementAppNotEnabled, err)
	case errors.Is(err, store.ErrModuleRestoreConflict):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementRestore, err)
	case errors.Is(err, store.ErrModulePurgeRetryConflict):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementRetry, err)
	case errors.Is(err, store.ErrModuleValidation), errors.Is(err, store.ErrModuleRetentionBounds):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementInvalidRequest, err)
	case errors.Is(err, store.ErrModuleInstalledConflict), errors.Is(err, store.ErrModuleNotEnabled):
		return fmt.Errorf("%w: %v", ErrModuleEntitlementConflict, err)
	default:
		return err
	}
}

func normalizeModuleKeyForEntitlement(raw string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" || key == "auth" {
		return "", ErrModuleEntitlementInvalidRequest
	}
	return key, nil
}

// ResolveTenantApp resolves the tenant's owning App and enforces the
// token-context App claim when present.
func (s *ModuleEntitlementService) ResolveTenantApp(ctx context.Context, tenantID, claimAppID string) (string, error) {
	if s == nil || s.repo == nil {
		return "", errors.New("ceremony: module entitlement service is not configured")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return "", ErrModuleEntitlementInvalidRequest
	}
	appID, err := s.repo.ResolveTenantAppID(ctx, tenantID)
	if err != nil {
		return "", mapModuleEntitlementError(err)
	}
	claimAppID = strings.TrimSpace(claimAppID)
	if claimAppID != "" && claimAppID != appID {
		return "", ErrModuleEntitlementForbidden
	}
	return appID, nil
}

func (s *ModuleEntitlementService) Catalog(ctx context.Context, tenantID string) ([]store.ModuleDefinition, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModuleEntitlementInvalidRequest
	}
	appID, err := s.repo.ResolveTenantAppID(ctx, tenantID)
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	items, err := s.repo.ListModuleCatalog(ctx, appID)
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	if items == nil {
		items = []store.ModuleDefinition{}
	}
	return items, nil
}

func (s *ModuleEntitlementService) List(ctx context.Context, tenantID string) ([]store.ModuleEntitlement, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModuleEntitlementInvalidRequest
	}
	items, err := s.repo.ListTenantModuleEntitlements(ctx, tenantID)
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	if items == nil {
		items = []store.ModuleEntitlement{}
	}
	return items, nil
}

func (s *ModuleEntitlementService) ListApp(ctx context.Context, appID string) ([]store.ModuleEntitlement, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, ErrModuleEntitlementInvalidRequest
	}
	items, err := s.repo.ListAppModuleEntitlements(ctx, appID)
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	if items == nil {
		items = []store.ModuleEntitlement{}
	}
	return items, nil
}

// SetApp grants or revokes a module at the App ceiling and returns the
// updated App entitlement list.
func (s *ModuleEntitlementService) SetApp(ctx context.Context, appID, moduleKey, actorID, reason string, enabled bool) ([]store.ModuleEntitlement, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, ErrModuleEntitlementInvalidRequest
	}
	key, err := normalizeModuleKeyForEntitlement(moduleKey)
	if err != nil {
		return nil, err
	}
	if err := s.repo.SetAppModuleEnabled(ctx, appID, key, strings.TrimSpace(actorID), strings.TrimSpace(reason), enabled, s.now()); err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	return s.ListApp(ctx, appID)
}

// ChangeTenant applies enable/remove/restore/retry actions to a tenant
// module entitlement using the tenant's owning App resolved server-side.
func (s *ModuleEntitlementService) ChangeTenant(ctx context.Context, tenantID, moduleKey, action, actorID, reason string) ([]store.ModuleEntitlement, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, ErrModuleEntitlementInvalidRequest
	}
	appID, err := s.repo.ResolveTenantAppID(ctx, tenantID)
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	key, err := normalizeModuleKeyForEntitlement(moduleKey)
	if err != nil {
		return nil, err
	}
	now := s.now()
	actor := strings.TrimSpace(actorID)
	reason = strings.TrimSpace(reason)
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "enable", "grant":
		err = s.repo.EnableTenantModule(ctx, tenantID, appID, key, actor, reason, now)
	case "remove", "revoke", "disable":
		err = s.repo.RequestTenantModuleRemoval(ctx, tenantID, appID, key, actor, reason, now)
	case "restore":
		err = s.repo.RestoreTenantModule(ctx, tenantID, appID, key, actor, reason, now)
	case "retry":
		err = s.repo.RetryTenantModulePurge(ctx, tenantID, appID, key, actor, reason, now)
	default:
		return nil, ErrModuleEntitlementInvalidRequest
	}
	if err != nil {
		return nil, mapModuleEntitlementError(err)
	}
	return s.List(ctx, tenantID)
}

func (s *ModuleEntitlementService) Effective(ctx context.Context, tenantID string) (store.ModuleEntitlementEffective, error) {
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return store.ModuleEntitlementEffective{}, ErrModuleEntitlementInvalidRequest
	}
	result, err := s.repo.EffectiveModuleEntitlements(ctx, tenantID)
	if err != nil {
		return store.ModuleEntitlementEffective{}, mapModuleEntitlementError(err)
	}
	if result.Entitlements == nil {
		result.Entitlements = []store.ModuleEntitlement{}
	}
	if result.Permissions == nil {
		result.Permissions = []string{}
	}
	return result, nil
}

func (s *ModuleEntitlementService) GetDeletionPolicy(ctx context.Context, appID string) (int, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return 0, ErrModuleEntitlementInvalidRequest
	}
	days, err := s.repo.GetDeletionRetentionDays(ctx, appID)
	if err != nil {
		return 0, mapModuleEntitlementError(err)
	}
	return days, nil
}

func (s *ModuleEntitlementService) SetDeletionPolicy(ctx context.Context, appID string, days int, actorID, reason string) (int, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return 0, ErrModuleEntitlementInvalidRequest
	}
	if days < store.ModuleMinimumRetentionDays || days > store.ModuleMaximumRetentionDays {
		return 0, fmt.Errorf("%w: retention_days must be between 7 and 90", ErrModuleEntitlementInvalidRequest)
	}
	if err := s.repo.SetDeletionRetentionDays(ctx, appID, days, strings.TrimSpace(actorID), strings.TrimSpace(reason), s.now()); err != nil {
		return 0, mapModuleEntitlementError(err)
	}
	return days, nil
}
