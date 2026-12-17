package api

// Pilot tenant-onboarding basics HTTP routes mounted explicitly via
// MountTenantOnboarding. Read returns the aggregate tenant basics; PUT routes
// upsert the primary organization, legal entity, and regional settings.
// Existing generated list endpoints remain untouched.

import (
	"net/http"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type TenantOnboardingHTTPOptions struct {
	Now   func() time.Time
	Audit ceremony.TenantOnboardingAuditHook
}

type tenantOnboardingHTTP struct {
	svc *ceremony.TenantOnboardingService
}

// MountTenantOnboarding registers tenant onboarding basics routes on mux.
func (h *Handler) MountTenantOnboarding(mux *http.ServeMux, opts TenantOnboardingHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svcOpts := []ceremony.TenantOnboardingOption{}
	if opts.Now != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantOnboardingClock(opts.Now))
	}
	if opts.Audit != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantOnboardingAuditHook(opts.Audit))
	}
	svc, err := ceremony.NewTenantOnboardingService(h.store, svcOpts...)
	if err != nil {
		return
	}
	to := &tenantOnboardingHTTP{svc: svc}
	mux.HandleFunc("/v1/tenant-onboarding", requireRoutePermission(
		PermissionTenantOnboardingRead, to.read))
	mux.HandleFunc("/v1/tenant-onboarding/organization", requireRoutePermission(
		PermissionTenantOnboardingManage, to.updateOrganization))
	mux.HandleFunc("/v1/tenant-onboarding/legal-entity", requireRoutePermission(
		PermissionTenantOnboardingManage, to.updateLegalEntity))
	mux.HandleFunc("/v1/tenant-onboarding/regional-settings", requireRoutePermission(
		PermissionTenantOnboardingManage, to.updateRegionalSettings))
}

type tenantOnboardingOrganizationBody struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type tenantOnboardingLegalEntityBody struct {
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	CountryCode    string `json:"country_code"`
	BaseCurrency   string `json:"base_currency"`
	TaxIdentifier  string `json:"tax_identifier"`
	Status         string `json:"status"`
}

type tenantOnboardingRegionalSettingsBody struct {
	DefaultCountryCode   string   `json:"default_country_code"`
	DefaultCurrencyCode  string   `json:"default_currency_code"`
	DefaultLocale        string   `json:"default_locale"`
	EnabledCountryCodes  []string `json:"enabled_country_codes"`
	EnabledCurrencyCodes []string `json:"enabled_currency_codes"`
	EnabledLocales       []string `json:"enabled_locales"`
	TimeZone             string   `json:"time_zone"`
}

func tenantOnboardingOrganizationJSON(o ceremony.TenantOnboardingOrganization) map[string]any {
	return map[string]any{
		"id": o.ID, "tenant_id": o.TenantID, "code": o.Code, "name": o.Name,
		"status":     o.Status,
		"created_at": o.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": o.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func tenantOnboardingLegalEntityJSON(l ceremony.TenantOnboardingLegalEntity) map[string]any {
	return map[string]any{
		"id": l.ID, "tenant_id": l.TenantID, "organization_id": l.OrganizationID,
		"code": l.Code, "name": l.Name, "country_code": l.CountryCode,
		"base_currency": l.BaseCurrency, "tax_identifier": l.TaxIdentifier,
		"status":     l.Status,
		"created_at": l.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at": l.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func tenantOnboardingRegionalSettingsJSON(r ceremony.TenantOnboardingRegionalSettings) map[string]any {
	return map[string]any{
		"id": r.ID, "tenant_id": r.TenantID,
		"default_country_code":   r.DefaultCountryCode,
		"default_currency_code":  r.DefaultCurrencyCode,
		"default_locale":         r.DefaultLocale,
		"enabled_country_codes":  r.EnabledCountryCodes,
		"enabled_currency_codes": r.EnabledCurrencyCodes,
		"enabled_locales":        r.EnabledLocales,
		"time_zone":              r.TimeZone,
		"created_at":             r.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":             r.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func (to *tenantOnboardingHTTP) read(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	view, err := to.svc.Get(r.Context())
	if err != nil {
		tmServiceError(w, err)
		return
	}
	body := map[string]any{
		"tenant_id": view.TenantID, "tenant_name": view.TenantName,
		"tenant_slug": view.TenantSlug, "tenant_description": view.TenantDescription,
		"app_id": view.AppID, "tenant_active": view.TenantActive,
	}
	if view.Organization != nil {
		body["organization"] = tenantOnboardingOrganizationJSON(*view.Organization)
	}
	if view.LegalEntity != nil {
		body["legal_entity"] = tenantOnboardingLegalEntityJSON(*view.LegalEntity)
	}
	if view.RegionalSettings != nil {
		body["regional_settings"] = tenantOnboardingRegionalSettingsJSON(*view.RegionalSettings)
	}
	tmWriteJSON(w, http.StatusOK, body)
}

func (to *tenantOnboardingHTTP) updateOrganization(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var body tenantOnboardingOrganizationBody
	if err := tmDecodeJSON(r, &body); err != nil {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := to.svc.UpdateOrganization(r.Context(), ceremony.TenantOnboardingOrganizationInput{
		ID: body.ID, Code: body.Code, Name: body.Name, Status: body.Status,
	})
	if err != nil {
		tmServiceError(w, err)
		return
	}
	tmWriteJSON(w, http.StatusOK, tenantOnboardingOrganizationJSON(out))
}

func (to *tenantOnboardingHTTP) updateLegalEntity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var body tenantOnboardingLegalEntityBody
	if err := tmDecodeJSON(r, &body); err != nil {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := to.svc.UpdateLegalEntity(r.Context(), ceremony.TenantOnboardingLegalEntityInput{
		ID: body.ID, OrganizationID: body.OrganizationID, Code: body.Code,
		Name: body.Name, CountryCode: body.CountryCode, BaseCurrency: body.BaseCurrency,
		TaxIdentifier: body.TaxIdentifier, Status: body.Status,
	})
	if err != nil {
		tmServiceError(w, err)
		return
	}
	tmWriteJSON(w, http.StatusOK, tenantOnboardingLegalEntityJSON(out))
}

func (to *tenantOnboardingHTTP) updateRegionalSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	var body tenantOnboardingRegionalSettingsBody
	if err := tmDecodeJSON(r, &body); err != nil {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	out, err := to.svc.UpdateRegionalSettings(r.Context(), ceremony.TenantOnboardingRegionalSettingsInput{
		DefaultCountryCode: body.DefaultCountryCode, DefaultCurrencyCode: body.DefaultCurrencyCode,
		DefaultLocale: body.DefaultLocale, EnabledCountryCodes: body.EnabledCountryCodes,
		EnabledCurrencyCodes: body.EnabledCurrencyCodes, EnabledLocales: body.EnabledLocales,
		TimeZone: body.TimeZone,
	})
	if err != nil {
		tmServiceError(w, err)
		return
	}
	tmWriteJSON(w, http.StatusOK, tenantOnboardingRegionalSettingsJSON(out))
}
