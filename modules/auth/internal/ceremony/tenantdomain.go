package ceremony

// Wave-5 tenant-domain management and exact-hostname tenant discovery.
//
// Lifecycle: add custom domain (pending_verification, non-apex hostname),
// verify via CNAME resolver port (activates only on exact match), set
// primary (active + verified only; partial unique active-primary index is
// respected by clearing then setting inside one locked transaction), and
// disable (custom only; promotes the earliest active generated subdomain
// when the disabled domain was primary).
//
// Tenant authority is always derived from authenticated token claims.
// Public discovery accepts only an exact normalized hostname and resolves
// authority from stored bindings; unknown hosts and conflicting bindings
// fail closed.

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var tenantDomainHostnamePattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

type TenantDomain = store.TenantDomainRecord
type TenantDomainInput = store.TenantDomainInput
type TenantDomainRef = store.TenantDomainRef

// TenantDomainResolver is the DNS verification port for custom-domain
// CNAME checks. Implementations must not be called from unit tests that
// forbid network I/O unless provided explicitly.
type TenantDomainResolver interface {
	LookupCNAME(ctx context.Context, host string) (string, error)
}

// TenantDomainRegistryPort is an optional site/domain-registry reservation
// port (carried from the legacy site domain registry integration). Nil is a
// valid no-op wiring.
type TenantDomainRegistryPort interface {
	Reserve(ctx context.Context, tenantID, ownerID, host string) error
	MarkVerified(ctx context.Context, tenantID, ownerID, host string) error
	Release(ctx context.Context, tenantID, ownerID, host string) error
}

type TenantDomainOptions struct {
	Resolver    TenantDomainResolver
	CNAMETarget string
	Scopes      *BrandingService
	Registry    TenantDomainRegistryPort
	Now         func() time.Time
}

type TenantDomainService struct {
	st          *store.Store
	resolver    TenantDomainResolver
	scopes      *BrandingService
	cnameTarget string
	registry    TenantDomainRegistryPort
	now         func() time.Time
}

func NewTenantDomainService(st *store.Store, opts TenantDomainOptions) *TenantDomainService {
	scopes := opts.Scopes
	if scopes == nil {
		scopes = NewBrandingService(st, BrandingOptions{Now: opts.Now})
	}
	svc := &TenantDomainService{
		st: st, resolver: opts.Resolver, scopes: scopes,
		cnameTarget: normalizeTenantHostname(opts.CNAMETarget),
		registry:    opts.Registry, now: opts.Now,
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc
}

func (s *TenantDomainService) nowUTC() time.Time { return s.now().UTC() }

func (s *TenantDomainService) tenantScope(ctx context.Context) (BrandingScope, error) {
	scope, err := s.scopes.CurrentScope(ctx)
	if err != nil {
		return BrandingScope{}, err
	}
	if scope.Type != BrandingScopeTenant {
		return BrandingScope{}, newBrandingError(BrandingErrorValidation, "auth.domain.tenant_scope_required", "select a customer workspace to manage its domains", nil)
	}
	return scope, nil
}

func (s *TenantDomainService) EffectiveBaseDomains(ctx context.Context) ([]BrandingBaseDomain, error) {
	scope, err := s.scopes.CurrentScope(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.st.ListEffectiveBrandBaseDomains(ctx, s.st.Pool(), scope)
	if err != nil {
		return nil, newBrandingError(BrandingErrorInternal, "auth.domain.base_domains_load_failed", "list effective base domains failed", err)
	}
	return items, nil
}

func (s *TenantDomainService) List(ctx context.Context) ([]TenantDomain, error) {
	scope, err := s.tenantScope(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.st.ListTenantDomainRecords(ctx, s.st.Pool(), scope.Ref)
	if err != nil {
		return nil, newBrandingError(BrandingErrorInternal, "auth.domain.list_failed", "list tenant domains failed", err)
	}
	return items, nil
}

func (s *TenantDomainService) Create(ctx context.Context, host string) (TenantDomain, error) {
	scope, err := s.tenantScope(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	if s.cnameTarget == "" {
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.cname_target_missing", "custom domain verification is not configured", nil)
	}
	host = normalizeTenantHostname(host)
	if !tenantDomainHostnamePattern.MatchString(host) || isLikelyTenantApex(host) {
		return TenantDomain{}, newBrandingError(BrandingErrorValidation, "auth.domain.custom_host_invalid", "custom domain must be a non-apex hostname such as portal.example.com", nil)
	}
	scopeKey := strings.ReplaceAll(scope.Ref, "-", "")
	if len(scopeKey) > 12 {
		scopeKey = scopeKey[:12]
	}
	if scopeKey == "" {
		return TenantDomain{}, newBrandingError(BrandingErrorValidation, "auth.domain.tenant_scope_invalid", "customer workspace identifier is invalid", nil)
	}
	exists, err := s.st.TenantDomainHostExists(ctx, s.st.Pool(), host)
	if err != nil {
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.host_lookup_failed", "check tenant domain host failed", err)
	}
	if exists {
		return TenantDomain{}, newBrandingError(BrandingErrorConflict, "auth.domain.host_conflict", "custom domain is already registered", nil)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	now := s.nowUTC()
	id, err := newV7(now)
	if err != nil {
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.id_failed", "create tenant domain id failed", err)
	}
	input := TenantDomainInput{
		ID: id, TenantID: scope.Ref, Host: host, SiteKey: "tenant-" + scopeKey,
		CNAMETarget: s.cnameTarget, ActorID: strings.TrimSpace(claims.Subject), Now: now,
	}
	if s.registry != nil {
		if err := s.registry.Reserve(ctx, scope.Ref, input.ID, host); err != nil {
			return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.registry_failed", "reserve tenant domain failed", err)
		}
	}
	created, err := s.st.CreateTenantDomain(ctx, input)
	if err != nil {
		if s.registry != nil {
			_ = s.registry.Release(ctx, scope.Ref, input.ID, host)
		}
		if errors.Is(err, store.ErrTenantDomainHostConflict) {
			return TenantDomain{}, newBrandingError(BrandingErrorConflict, "auth.domain.host_conflict", "custom domain is already registered", err)
		}
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.create_failed", "create custom tenant domain failed", err)
	}
	return *created, nil
}

func (s *TenantDomainService) Verify(ctx context.Context, id string) (TenantDomain, error) {
	scope, err := s.tenantScope(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	domain, found, err := s.st.GetTenantDomain(ctx, s.st.Pool(), scope.Ref, strings.TrimSpace(id))
	if err != nil {
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.load_failed", "load tenant domain failed", err)
	}
	if !found || domain.DomainType != "custom" {
		return TenantDomain{}, newBrandingError(BrandingErrorNotFound, "auth.domain.not_found", "custom tenant domain not found", nil)
	}
	if s.resolver == nil {
		return TenantDomain{}, newBrandingError(BrandingErrorInternal, "auth.domain.resolver_unavailable", "DNS verifier is unavailable", nil)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	actual, lookupErr := s.resolver.LookupCNAME(ctx, domain.Host)
	actual = normalizeTenantHostname(actual)
	expected := normalizeTenantHostname(domain.CNAMETarget)
	matched := lookupErr == nil && actual != "" && actual == expected
	message := ""
	if lookupErr != nil {
		message = "CNAME lookup failed"
	} else if !matched {
		message = fmt.Sprintf("CNAME resolves to %s; expected %s", actual, expected)
	}
	updated, saveErr := s.st.RecordTenantDomainVerification(ctx, scope.Ref, domain.ID, matched, message, strings.TrimSpace(claims.Subject), s.nowUTC())
	if saveErr != nil {
		return TenantDomain{}, mapTenantDomainStoreError(saveErr, "record domain verification")
	}
	if !matched {
		return *updated, newBrandingError(BrandingErrorConflict, "auth.domain.cname_mismatch", message, lookupErr)
	}
	if s.registry != nil {
		if err := s.registry.MarkVerified(ctx, scope.Ref, domain.ID, domain.Host); err != nil {
			return *updated, newBrandingError(BrandingErrorInternal, "auth.domain.registry_failed", "mark tenant domain verified failed", err)
		}
	}
	return *updated, nil
}

func (s *TenantDomainService) SetPrimary(ctx context.Context, id string) (TenantDomain, error) {
	scope, err := s.tenantScope(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return TenantDomain{}, err
	}
	updated, err := s.st.SetPrimaryTenantDomain(ctx, scope.Ref, strings.TrimSpace(id), strings.TrimSpace(claims.Subject), s.nowUTC())
	if err != nil {
		return TenantDomain{}, mapTenantDomainStoreError(err, "set primary tenant domain")
	}
	return *updated, nil
}

func (s *TenantDomainService) Disable(ctx context.Context, id string) error {
	scope, err := s.tenantScope(ctx)
	if err != nil {
		return err
	}
	domain, found, err := s.st.GetTenantDomain(ctx, s.st.Pool(), scope.Ref, strings.TrimSpace(id))
	if err != nil {
		return newBrandingError(BrandingErrorInternal, "auth.domain.load_failed", "load tenant domain failed", err)
	}
	if !found {
		return newBrandingError(BrandingErrorNotFound, "auth.domain.not_found", "custom tenant domain not found", nil)
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return err
	}
	actor := strings.TrimSpace(claims.Subject)
	if err := s.st.DisableTenantDomain(ctx, scope.Ref, domain.ID, actor, s.nowUTC()); err != nil {
		if errors.Is(err, store.ErrTenantDomainGeneratedProtected) {
			return newBrandingError(BrandingErrorValidation, "auth.domain.generated_domain_protected", "generated tenant domains cannot be disabled", err)
		}
		return mapTenantDomainStoreError(err, "disable tenant domain")
	}
	if s.registry != nil {
		if err := s.registry.Release(ctx, scope.Ref, domain.ID, domain.Host); err != nil {
			return newBrandingError(BrandingErrorInternal, "auth.domain.registry_failed", "release tenant domain failed", err)
		}
	}
	return nil
}

func mapTenantDomainStoreError(err error, action string) error {
	if err == nil {
		return nil
	}
	var existing *BrandingError
	if errors.As(err, &existing) {
		return err
	}
	switch {
	case errors.Is(err, store.ErrTenantDomainHostConflict):
		return newBrandingError(BrandingErrorConflict, "auth.domain.host_conflict", "custom domain is already registered", err)
	case errors.Is(err, store.ErrTenantDomainNotFound):
		return newBrandingError(BrandingErrorNotFound, "auth.domain.not_found", "tenant domain not found", err)
	case errors.Is(err, store.ErrTenantDomainNotVerified):
		return newBrandingError(BrandingErrorConflict, "auth.domain.not_verified", "only an active verified domain can be primary", err)
	case errors.Is(err, store.ErrTenantDomainGeneratedProtected):
		return newBrandingError(BrandingErrorValidation, "auth.domain.generated_domain_protected", "generated tenant domains cannot be disabled", err)
	default:
		return newBrandingError(BrandingErrorInternal, "auth.domain.internal_error", action+" failed", err)
	}
}

func normalizeTenantHostname(value string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")
}

func isLikelyTenantApex(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) < 3 {
		return true
	}
	if len(parts) == 3 && len(parts[len(parts)-1]) == 2 && len(parts[len(parts)-2]) <= 3 {
		return true
	}
	return false
}

var (
	ErrTenantDomainHostUnknown   = errors.New("ceremony: tenant host is unknown")
	ErrTenantDomainHostAmbiguous = errors.New("ceremony: tenant host resolves ambiguously")
)

func normalizeTenantResolutionHost(raw string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(raw))
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 ||
		strings.ContainsAny(host, "/:@?#\\ \t\r\n*") ||
		strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") ||
		strings.Contains(host, "..") {
		return "", ErrTenantDomainHostUnknown
	}
	if !tenantDomainHostnamePattern.MatchString(host) {
		return "", ErrTenantDomainHostUnknown
	}
	return host, nil
}

// ResolveTenantByHost resolves a tenant strictly from an exact hostname
// binding. Unknown hosts fail with ErrTenantDomainHostUnknown; conflicting
// bindings across tenant_domains and app_identity_domains fail closed with
// ErrTenantDomainHostAmbiguous.
func ResolveTenantByHost(ctx context.Context, st *store.Store, q store.Querier, rawHost string) (TenantDomainRef, error) {
	host, err := normalizeTenantResolutionHost(rawHost)
	if err != nil {
		return TenantDomainRef{}, ErrTenantDomainHostUnknown
	}
	tdBindings, err := st.TenantDomainHostBindings(ctx, q, host)
	if err != nil {
		return TenantDomainRef{}, err
	}
	appBindings, err := st.AppIdentityDomainHostBindings(ctx, q, host)
	if err != nil {
		return TenantDomainRef{}, err
	}
	bindings := make([]TenantDomainRef, 0, len(tdBindings)+len(appBindings))
	for _, b := range tdBindings {
		if strings.TrimSpace(b.TenantID) == "" || strings.TrimSpace(b.SiteKey) == "" {
			continue
		}
		b.Host = host
		bindings = append(bindings, b)
	}
	for _, b := range appBindings {
		if strings.TrimSpace(b.TenantID) == "" || strings.TrimSpace(b.SiteKey) == "" {
			continue
		}
		b.Host = host
		bindings = append(bindings, b)
	}
	if len(bindings) == 0 {
		return TenantDomainRef{}, ErrTenantDomainHostUnknown
	}
	first := bindings[0]
	for _, b := range bindings[1:] {
		if b.TenantID != first.TenantID || b.ApplicationID != first.ApplicationID ||
			b.ClientID != first.ClientID {
			return TenantDomainRef{}, ErrTenantDomainHostAmbiguous
		}
	}
	// Keep legacy precedence: tenant_domains rows come first.
	return first, nil
}

type TenantDiscoveryOption struct {
	TenantID   string
	TenantSlug string
	TenantName string
	ClientID   string
	Role       string
}

// DiscoverTenantOptions preserves the strict cutover behavior: email/site
// enumeration is validated then rejected as forbidden. Tenant discovery is
// exact-host resolution only (ResolveTenantByHost).
func DiscoverTenantOptions(login, siteKey string) ([]TenantDiscoveryOption, error) {
	email := strings.ToLower(strings.TrimSpace(login))
	normalizedSiteKey := strings.ToLower(strings.TrimSpace(siteKey))
	if email == "" || normalizedSiteKey == "" {
		return nil, newBrandingError(BrandingErrorValidation, "auth.tenant_discovery.invalid_request", "login and site_key are required", nil)
	}
	if !strings.Contains(email, "@") {
		return nil, newBrandingError(BrandingErrorValidation, "auth.tenant_discovery.invalid_login", "login must be an email address", nil)
	}
	return nil, newBrandingError(BrandingErrorForbidden, "auth.tenant_discovery.removed", "unauthenticated tenant discovery was removed by the strict Auth cutover", nil)
}
