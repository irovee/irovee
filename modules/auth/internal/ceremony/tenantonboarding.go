package ceremony

// Tenant onboarding basics: aggregate read of the tenant identity plus the
// primary organization, legal entity, and regional settings, and governed
// upserts for those basics. Tenant authority comes only from authenticated
// token claims; payload tenant identifiers are never accepted. Existing
// generated list endpoints remain the canonical list surface for these tables.

import (
	"context"
	"errors"
	"github.com/irovee/irovee/modules/auth/internal/evidence/txctx"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrTenantOnboardingNotFound             = errors.New("ceremony: tenant onboarding data not found")
	ErrTenantOnboardingInvalid              = errors.New("ceremony: tenant onboarding request is invalid")
	ErrTenantOnboardingOrganizationRequired = errors.New("ceremony: an organization is required before creating a legal entity")
	ErrTenantOnboardingConflict             = errors.New("ceremony: tenant onboarding values conflict with an existing record")
)

var (
	tenantCountryCodePattern  = regexp.MustCompile(`^[A-Z]{2}$`)
	tenantCurrencyCodePattern = regexp.MustCompile(`^[A-Z]{3}$`)
	tenantLocalePattern       = regexp.MustCompile(`^[A-Za-z]{2,8}(?:[-_][A-Za-z0-9]{2,8})*$`)
)

type TenantOnboardingOrganization = store.TenantOnboardingOrganization
type TenantOnboardingLegalEntity = store.TenantOnboardingLegalEntity
type TenantOnboardingRegionalSettings = store.TenantOnboardingRegionalSettings

type TenantOnboardingView struct {
	TenantID          string
	TenantName        string
	TenantSlug        string
	TenantDescription string
	AppID             string
	TenantActive      bool
	Organization      *TenantOnboardingOrganization
	LegalEntity       *TenantOnboardingLegalEntity
	RegionalSettings  *TenantOnboardingRegionalSettings
}

type TenantOnboardingOrganizationInput struct {
	ID     string
	Code   string
	Name   string
	Status string
}

type TenantOnboardingLegalEntityInput struct {
	ID             string
	OrganizationID string
	Code           string
	Name           string
	CountryCode    string
	BaseCurrency   string
	TaxIdentifier  string
	Status         string
}

type TenantOnboardingRegionalSettingsInput struct {
	DefaultCountryCode   string
	DefaultCurrencyCode  string
	DefaultLocale        string
	EnabledCountryCodes  []string
	EnabledCurrencyCodes []string
	EnabledLocales       []string
	TimeZone             string
}

type TenantOnboardingAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type TenantOnboardingAuditHook interface {
	RecordTenantOnboardingMutation(context.Context, TenantOnboardingAuditEvent) error
}

type TenantOnboardingService struct {
	store *store.Store
	now   func() time.Time
	audit TenantOnboardingAuditHook
}

type TenantOnboardingOption func(*TenantOnboardingService)

func WithTenantOnboardingClock(now func() time.Time) TenantOnboardingOption {
	return func(s *TenantOnboardingService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithTenantOnboardingAuditHook(hook TenantOnboardingAuditHook) TenantOnboardingOption {
	return func(s *TenantOnboardingService) { s.audit = hook }
}

func NewTenantOnboardingService(st *store.Store, opts ...TenantOnboardingOption) (*TenantOnboardingService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	svc := &TenantOnboardingService{
		store: st,
		now:   func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func (s *TenantOnboardingService) emit(ctx context.Context, event TenantOnboardingAuditEvent) error {
	if s.audit == nil {
		return nil
	}
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = s.now()
	}
	return s.audit.RecordTenantOnboardingMutation(ctx, event)
}

func validTenantOnboardingStatus(status string) bool {
	switch status {
	case "active", "inactive", "archived":
		return true
	default:
		return false
	}
}

// Get returns the aggregate onboarding basics for the caller's token tenant.
func (s *TenantOnboardingService) Get(ctx context.Context) (TenantOnboardingView, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), false)
	if err != nil {
		return TenantOnboardingView{}, err
	}
	profile, err := s.store.TenantOnboardingRead(ctx, s.store.Pool(), actor.TenantID)
	if errors.Is(err, pgx.ErrNoRows) {
		return TenantOnboardingView{}, ErrTenantOnboardingNotFound
	}
	if err != nil {
		return TenantOnboardingView{}, err
	}
	return TenantOnboardingView{
		TenantID: profile.TenantID, TenantName: profile.TenantName,
		TenantSlug: profile.TenantSlug, TenantDescription: profile.TenantDescription,
		AppID: profile.AppID, TenantActive: profile.TenantActive,
		Organization: profile.Organization, LegalEntity: profile.LegalEntity,
		RegionalSettings: profile.RegionalSettings,
	}, nil
}

// UpdateOrganization upserts the primary organization basics.
func (s *TenantOnboardingService) UpdateOrganization(ctx context.Context, input TenantOnboardingOrganizationInput) (TenantOnboardingOrganization, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantOnboardingOrganization{}, err
	}
	code := strings.ToLower(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status == "" {
		status = "active"
	}
	if code == "" || len(code) > 120 || name == "" || len(name) > 240 || !validTenantOnboardingStatus(status) {
		return TenantOnboardingOrganization{}, ErrTenantOnboardingInvalid
	}
	id := strings.TrimSpace(input.ID)
	if id != "" && !platformAdminUUIDLike(id) {
		return TenantOnboardingOrganization{}, ErrTenantOnboardingInvalid
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantOnboardingOrganization{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	out, err := s.store.TenantOnboardingUpsertOrganization(ctx, tx, actor.TenantID, actor.ActorID,
		store.TenantOnboardingOrganizationInput{ID: id, Code: code, Name: name, Status: status}, now)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantOnboardingOrganization{}, ErrTenantOnboardingNotFound
		}
		if store.PartnerUniqueViolationConstraint(err) != "" {
			return TenantOnboardingOrganization{}, ErrTenantOnboardingConflict
		}
		return TenantOnboardingOrganization{}, err
	}
	if err := s.emit(ctx, TenantOnboardingAuditEvent{
		Action: "auth.tenant_onboarding.organization.updated", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "organization", TargetID: out.ID,
		Metadata: map[string]any{"code": out.Code, "name": out.Name, "status": out.Status},
	}); err != nil {
		return TenantOnboardingOrganization{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantOnboardingOrganization{}, err
	}
	committed = true
	return *out, nil
}

// UpdateLegalEntity upserts the primary legal entity basics.
func (s *TenantOnboardingService) UpdateLegalEntity(ctx context.Context, input TenantOnboardingLegalEntityInput) (TenantOnboardingLegalEntity, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantOnboardingLegalEntity{}, err
	}
	code := strings.ToLower(strings.TrimSpace(input.Code))
	name := strings.TrimSpace(input.Name)
	country := strings.ToUpper(strings.TrimSpace(input.CountryCode))
	currency := strings.ToUpper(strings.TrimSpace(input.BaseCurrency))
	status := strings.ToLower(strings.TrimSpace(input.Status))
	if status == "" {
		status = "active"
	}
	taxID := strings.TrimSpace(input.TaxIdentifier)
	orgID := strings.TrimSpace(input.OrganizationID)
	id := strings.TrimSpace(input.ID)
	if code == "" || len(code) > 120 || name == "" || len(name) > 240 ||
		!tenantCountryCodePattern.MatchString(country) ||
		!tenantCurrencyCodePattern.MatchString(currency) ||
		len(taxID) > 120 || !validTenantOnboardingStatus(status) ||
		(id != "" && !platformAdminUUIDLike(id)) ||
		(orgID != "" && !platformAdminUUIDLike(orgID)) {
		return TenantOnboardingLegalEntity{}, ErrTenantOnboardingInvalid
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantOnboardingLegalEntity{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	out, err := s.store.TenantOnboardingUpsertLegalEntity(ctx, tx, actor.TenantID, actor.ActorID,
		store.TenantOnboardingLegalEntityInput{
			ID: id, OrganizationID: orgID, Code: code, Name: name,
			CountryCode: country, BaseCurrency: currency, TaxIdentifier: taxID, Status: status,
		}, now)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return TenantOnboardingLegalEntity{}, ErrTenantOnboardingNotFound
		case errors.Is(err, store.ErrTenantOnboardingOrganizationRequired):
			return TenantOnboardingLegalEntity{}, ErrTenantOnboardingOrganizationRequired
		case store.PartnerUniqueViolationConstraint(err) != "":
			return TenantOnboardingLegalEntity{}, ErrTenantOnboardingConflict
		default:
			return TenantOnboardingLegalEntity{}, err
		}
	}
	if err := s.emit(ctx, TenantOnboardingAuditEvent{
		Action: "auth.tenant_onboarding.legal_entity.updated", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "legal_entity", TargetID: out.ID,
		Metadata: map[string]any{
			"code": out.Code, "name": out.Name, "country_code": out.CountryCode,
			"base_currency": out.BaseCurrency, "status": out.Status,
		},
	}); err != nil {
		return TenantOnboardingLegalEntity{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantOnboardingLegalEntity{}, err
	}
	committed = true
	return *out, nil
}

func normalizeTenantCodeList(values []string, upper bool, pattern *regexp.Regexp) ([]string, bool) {
	out := make([]string, 0, len(values))
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if upper {
			value = strings.ToUpper(value)
		} else {
			value = strings.ToLower(value)
		}
		if value == "" {
			continue
		}
		if !pattern.MatchString(value) {
			return nil, false
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out, true
}

// UpdateRegionalSettings upserts the tenant's regional settings basics.
func (s *TenantOnboardingService) UpdateRegionalSettings(ctx context.Context, input TenantOnboardingRegionalSettingsInput) (TenantOnboardingRegionalSettings, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantOnboardingRegionalSettings{}, err
	}
	defaultCountry := strings.ToUpper(strings.TrimSpace(input.DefaultCountryCode))
	defaultCurrency := strings.ToUpper(strings.TrimSpace(input.DefaultCurrencyCode))
	defaultLocale := strings.ToLower(strings.TrimSpace(input.DefaultLocale))
	if defaultLocale == "" {
		defaultLocale = "en"
	}
	timeZone := strings.TrimSpace(input.TimeZone)
	if timeZone == "" {
		timeZone = "UTC"
	}
	if defaultCountry != "" && !tenantCountryCodePattern.MatchString(defaultCountry) {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	if defaultCurrency != "" && !tenantCurrencyCodePattern.MatchString(defaultCurrency) {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	if len(defaultLocale) > 16 || !tenantLocalePattern.MatchString(defaultLocale) || len(timeZone) > 80 {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	countries, ok := normalizeTenantCodeList(input.EnabledCountryCodes, true, tenantCountryCodePattern)
	if !ok {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	currencies, ok := normalizeTenantCodeList(input.EnabledCurrencyCodes, true, tenantCurrencyCodePattern)
	if !ok {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	locales, ok := normalizeTenantCodeList(input.EnabledLocales, false, tenantLocalePattern)
	if !ok {
		return TenantOnboardingRegionalSettings{}, ErrTenantOnboardingInvalid
	}
	if input.EnabledLocales == nil || len(input.EnabledLocales) == 0 {
		locales = []string{defaultLocale}
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantOnboardingRegionalSettings{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	out, err := s.store.TenantOnboardingUpsertRegionalSettings(ctx, tx, actor.TenantID, actor.ActorID,
		store.TenantOnboardingRegionalSettingsInput{
			DefaultCountryCode: defaultCountry, DefaultCurrencyCode: defaultCurrency,
			DefaultLocale: defaultLocale, EnabledCountryCodes: countries,
			EnabledCurrencyCodes: currencies, EnabledLocales: locales, TimeZone: timeZone,
		}, now)
	if err != nil {
		return TenantOnboardingRegionalSettings{}, err
	}
	if err := s.emit(ctx, TenantOnboardingAuditEvent{
		Action: "auth.tenant_onboarding.regional_settings.updated", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_regional_settings", TargetID: out.ID,
		Metadata: map[string]any{
			"default_locale": out.DefaultLocale, "time_zone": out.TimeZone,
		},
	}); err != nil {
		return TenantOnboardingRegionalSettings{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantOnboardingRegionalSettings{}, err
	}
	committed = true
	return *out, nil
}
