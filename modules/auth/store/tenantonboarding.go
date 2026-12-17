package store

// Pilot tenant onboarding persistence: read the tenant's onboarding basics
// (tenant identity, primary organization, primary legal entity, and regional
// settings) and upsert those basics per tenant. Existing generated list
// endpoints remain the canonical list surface; these helpers only back the
// aggregate onboarding read/update workflow.

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrTenantOnboardingOrganizationRequired = errors.New("store: tenant onboarding organization is required")

type TenantOnboardingProfile struct {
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

type TenantOnboardingOrganization struct {
	ID        string
	TenantID  string
	Code      string
	Name      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type TenantOnboardingOrganizationInput struct {
	ID     string
	Code   string
	Name   string
	Status string
}

type TenantOnboardingLegalEntity struct {
	ID             string
	TenantID       string
	OrganizationID string
	Code           string
	Name           string
	CountryCode    string
	BaseCurrency   string
	TaxIdentifier  string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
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

type TenantOnboardingRegionalSettings struct {
	ID                   string
	TenantID             string
	DefaultCountryCode   string
	DefaultCurrencyCode  string
	DefaultLocale        string
	EnabledCountryCodes  []string
	EnabledCurrencyCodes []string
	EnabledLocales       []string
	TimeZone             string
	CreatedAt            time.Time
	UpdatedAt            time.Time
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

func tboardUUIDLike(value string) bool { return tmemberUUIDLike(value) }

func tboardNewUUIDv7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("store: tenant onboarding uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func decodeTboardStringList(raw string) []string {
	out := []string{}
	if strings.TrimSpace(raw) == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []string{}
	}
	if out == nil {
		out = []string{}
	}
	return out
}

// TenantOnboardingRead returns the tenant's onboarding basics.
func (s *Store) TenantOnboardingRead(ctx context.Context, q Querier, tenantID string) (*TenantOnboardingProfile, error) {
	tenantID = strings.TrimSpace(tenantID)
	if !tboardUUIDLike(tenantID) {
		return nil, pgx.ErrNoRows
	}
	var profile TenantOnboardingProfile
	err := q.QueryRow(ctx, `SELECT id::text, name, slug, COALESCE(description, ''),
		app_id::text, active FROM auth.tenants
		WHERE id = $1::uuid AND deleted_at IS NULL`, tenantID).
		Scan(&profile.TenantID, &profile.TenantName, &profile.TenantSlug,
			&profile.TenantDescription, &profile.AppID, &profile.TenantActive)
	if err != nil {
		return nil, err
	}
	orgRow := q.QueryRow(ctx, `SELECT id::text, tenant_id::text, code, name, status, created_at, updated_at
		FROM auth.organizations
		WHERE tenant_id = $1::uuid AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1`, tenantID)
	var org TenantOnboardingOrganization
	if err := orgRow.Scan(&org.ID, &org.TenantID, &org.Code, &org.Name, &org.Status, &org.CreatedAt, &org.UpdatedAt); err == nil {
		profile.Organization = &org
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	legalRow := q.QueryRow(ctx, `SELECT id::text, tenant_id::text, organization_id, code, name,
		country_code, base_currency, COALESCE(tax_identifier, ''), status, created_at, updated_at
		FROM auth.legal_entities
		WHERE tenant_id = $1::uuid AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1`, tenantID)
	var legal TenantOnboardingLegalEntity
	if err := legalRow.Scan(&legal.ID, &legal.TenantID, &legal.OrganizationID, &legal.Code,
		&legal.Name, &legal.CountryCode, &legal.BaseCurrency, &legal.TaxIdentifier,
		&legal.Status, &legal.CreatedAt, &legal.UpdatedAt); err == nil {
		profile.LegalEntity = &legal
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	regionalRow := q.QueryRow(ctx, `SELECT id::text, tenant_id::text,
		COALESCE(default_country_code, ''), COALESCE(default_currency_code, ''),
		default_locale, COALESCE(enabled_country_codes::text, '[]'),
		COALESCE(enabled_currency_codes::text, '[]'), COALESCE(enabled_locales::text, '[]'),
		time_zone, created_at, updated_at
		FROM auth.tenant_regional_settings
		WHERE tenant_id = $1::uuid AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1`, tenantID)
	var regional TenantOnboardingRegionalSettings
	var countryRaw, currencyRaw, localeRaw string
	if err := regionalRow.Scan(&regional.ID, &regional.TenantID, &regional.DefaultCountryCode,
		&regional.DefaultCurrencyCode, &regional.DefaultLocale, &countryRaw, &currencyRaw,
		&localeRaw, &regional.TimeZone, &regional.CreatedAt, &regional.UpdatedAt); err == nil {
		regional.EnabledCountryCodes = decodeTboardStringList(countryRaw)
		regional.EnabledCurrencyCodes = decodeTboardStringList(currencyRaw)
		regional.EnabledLocales = decodeTboardStringList(localeRaw)
		profile.RegionalSettings = &regional
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return &profile, nil
}

func normalizeTboardStatus(status string) string {
	status = strings.ToLower(strings.TrimSpace(status))
	if status == "" {
		return "active"
	}
	return status
}

// TenantOnboardingUpsertOrganization creates or updates the tenant's primary
// organization basics. A zero input ID updates the existing primary
// organization when present, else inserts one.
func (s *Store) TenantOnboardingUpsertOrganization(ctx context.Context, ex Querier, tenantID, actorID string, input TenantOnboardingOrganizationInput, now time.Time) (*TenantOnboardingOrganization, error) {
	tenantID, actorID = strings.TrimSpace(tenantID), strings.TrimSpace(actorID)
	if !tboardUUIDLike(tenantID) {
		return nil, errors.New("store: tenant onboarding organization requires uuid tenant")
	}
	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	status := normalizeTboardStatus(input.Status)
	var existingID string
	if id := strings.TrimSpace(input.ID); id != "" {
		if !tboardUUIDLike(id) {
			return nil, pgx.ErrNoRows
		}
		err := ex.QueryRow(ctx, `SELECT id::text FROM auth.organizations
			WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL FOR UPDATE`,
			tenantID, id).Scan(&existingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		if err != nil {
			return nil, err
		}
	} else {
		err := ex.QueryRow(ctx, `SELECT id::text FROM auth.organizations
			WHERE tenant_id = $1::uuid AND deleted_at IS NULL
			ORDER BY created_at ASC, id ASC LIMIT 1 FOR UPDATE`, tenantID).Scan(&existingID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	if existingID != "" {
		if _, err := ex.Exec(ctx, `UPDATE auth.organizations
			SET code = $3, name = $4, status = $5,
				hierarchy_version = hierarchy_version + 1,
				updated_at = $6, updated_by = $7
			WHERE tenant_id = $1::uuid AND id = $2::uuid`,
			tenantID, existingID, code, name, status, now, actorID); err != nil {
			return nil, err
		}
	} else {
		id, err := tboardNewUUIDv7(now)
		if err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.organizations
			(id, tenant_id, code, name, status, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $6, $7, $7)`,
			id, tenantID, code, name, status, now, actorID); err != nil {
			return nil, err
		}
		existingID = id
	}
	row := ex.QueryRow(ctx, `SELECT id::text, tenant_id::text, code, name, status, created_at, updated_at
		FROM auth.organizations WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, existingID)
	var out TenantOnboardingOrganization
	if err := row.Scan(&out.ID, &out.TenantID, &out.Code, &out.Name, &out.Status, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, nil
}

// TenantOnboardingUpsertLegalEntity creates or updates the tenant's primary
// legal entity basics. The organization must belong to the same tenant.
func (s *Store) TenantOnboardingUpsertLegalEntity(ctx context.Context, ex Querier, tenantID, actorID string, input TenantOnboardingLegalEntityInput, now time.Time) (*TenantOnboardingLegalEntity, error) {
	tenantID, actorID = strings.TrimSpace(tenantID), strings.TrimSpace(actorID)
	if !tboardUUIDLike(tenantID) {
		return nil, errors.New("store: tenant onboarding legal entity requires uuid tenant")
	}
	orgID := strings.TrimSpace(input.OrganizationID)
	if orgID == "" {
		err := ex.QueryRow(ctx, `SELECT id::text FROM auth.organizations
			WHERE tenant_id = $1::uuid AND deleted_at IS NULL
			ORDER BY created_at ASC, id ASC LIMIT 1`, tenantID).Scan(&orgID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTenantOnboardingOrganizationRequired
		}
		if err != nil {
			return nil, err
		}
	} else {
		if !tboardUUIDLike(orgID) {
			return nil, ErrTenantOnboardingOrganizationRequired
		}
		var exists bool
		if err := ex.QueryRow(ctx, `SELECT EXISTS (
			SELECT 1 FROM auth.organizations
			WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL
		)`, tenantID, orgID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrTenantOnboardingOrganizationRequired
		}
	}
	code := strings.TrimSpace(input.Code)
	name := strings.TrimSpace(input.Name)
	country := strings.ToUpper(strings.TrimSpace(input.CountryCode))
	currency := strings.ToUpper(strings.TrimSpace(input.BaseCurrency))
	taxID := strings.TrimSpace(input.TaxIdentifier)
	status := normalizeTboardStatus(input.Status)
	var existingID string
	if id := strings.TrimSpace(input.ID); id != "" {
		if !tboardUUIDLike(id) {
			return nil, pgx.ErrNoRows
		}
		err := ex.QueryRow(ctx, `SELECT id::text FROM auth.legal_entities
			WHERE tenant_id = $1::uuid AND id = $2::uuid AND deleted_at IS NULL FOR UPDATE`,
			tenantID, id).Scan(&existingID)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, pgx.ErrNoRows
		}
		if err != nil {
			return nil, err
		}
	} else {
		err := ex.QueryRow(ctx, `SELECT id::text FROM auth.legal_entities
			WHERE tenant_id = $1::uuid AND deleted_at IS NULL
			ORDER BY created_at ASC, id ASC LIMIT 1 FOR UPDATE`, tenantID).Scan(&existingID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}
	if existingID != "" {
		if _, err := ex.Exec(ctx, `UPDATE auth.legal_entities
			SET organization_id = $3, code = $4, name = $5, country_code = $6,
				base_currency = $7, tax_identifier = NULLIF($8, ''), status = $9,
				updated_at = $10, updated_by = $11
			WHERE tenant_id = $1::uuid AND id = $2::uuid`,
			tenantID, existingID, orgID, code, name, country, currency, taxID, status, now, actorID); err != nil {
			return nil, err
		}
	} else {
		id, err := tboardNewUUIDv7(now)
		if err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.legal_entities
			(id, tenant_id, organization_id, code, name, country_code, base_currency,
			 tax_identifier, status, created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $10, $10, $11, $11)`,
			id, tenantID, orgID, code, name, country, currency, taxID, status, now, actorID); err != nil {
			return nil, err
		}
		existingID = id
	}
	row := ex.QueryRow(ctx, `SELECT id::text, tenant_id::text, organization_id, code, name,
		country_code, base_currency, COALESCE(tax_identifier, ''), status, created_at, updated_at
		FROM auth.legal_entities WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, existingID)
	var out TenantOnboardingLegalEntity
	if err := row.Scan(&out.ID, &out.TenantID, &out.OrganizationID, &out.Code,
		&out.Name, &out.CountryCode, &out.BaseCurrency, &out.TaxIdentifier,
		&out.Status, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	return &out, nil
}

// TenantOnboardingUpsertRegionalSettings creates or updates the tenant's
// single active regional settings row.
func (s *Store) TenantOnboardingUpsertRegionalSettings(ctx context.Context, ex Querier, tenantID, actorID string, input TenantOnboardingRegionalSettingsInput, now time.Time) (*TenantOnboardingRegionalSettings, error) {
	tenantID, actorID = strings.TrimSpace(tenantID), strings.TrimSpace(actorID)
	if !tboardUUIDLike(tenantID) {
		return nil, errors.New("store: tenant onboarding regional settings requires uuid tenant")
	}
	defaultLocale := strings.TrimSpace(input.DefaultLocale)
	if defaultLocale == "" {
		defaultLocale = "en"
	}
	timeZone := strings.TrimSpace(input.TimeZone)
	if timeZone == "" {
		timeZone = "UTC"
	}
	locales := input.EnabledLocales
	if locales == nil {
		locales = []string{defaultLocale}
	}
	countries := input.EnabledCountryCodes
	if countries == nil {
		countries = []string{}
	}
	currencies := input.EnabledCurrencyCodes
	if currencies == nil {
		currencies = []string{}
	}
	countriesJSON, err := json.Marshal(countries)
	if err != nil {
		return nil, err
	}
	currenciesJSON, err := json.Marshal(currencies)
	if err != nil {
		return nil, err
	}
	localesJSON, err := json.Marshal(locales)
	if err != nil {
		return nil, err
	}
	country := strings.ToUpper(strings.TrimSpace(input.DefaultCountryCode))
	currency := strings.ToUpper(strings.TrimSpace(input.DefaultCurrencyCode))
	var existingID string
	err = ex.QueryRow(ctx, `SELECT id::text FROM auth.tenant_regional_settings
		WHERE tenant_id = $1::uuid AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC LIMIT 1 FOR UPDATE`, tenantID).Scan(&existingID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if existingID != "" {
		if _, err := ex.Exec(ctx, `UPDATE auth.tenant_regional_settings
			SET default_country_code = NULLIF($3, ''), default_currency_code = NULLIF($4, ''),
				default_locale = $5, enabled_country_codes = CAST($6 AS jsonb),
				enabled_currency_codes = CAST($7 AS jsonb), enabled_locales = CAST($8 AS jsonb),
				time_zone = $9, updated_at = $10, updated_by = $11
			WHERE tenant_id = $1::uuid AND id = $2::uuid`,
			tenantID, existingID, country, currency, defaultLocale,
			string(countriesJSON), string(currenciesJSON), string(localesJSON),
			timeZone, now, actorID); err != nil {
			return nil, err
		}
	} else {
		id, err := tboardNewUUIDv7(now)
		if err != nil {
			return nil, err
		}
		if _, err := ex.Exec(ctx, `INSERT INTO auth.tenant_regional_settings
			(id, tenant_id, default_country_code, default_currency_code, default_locale,
			 enabled_country_codes, enabled_currency_codes, enabled_locales, time_zone,
			 created_at, updated_at, created_by, updated_by)
			VALUES ($1::uuid, $2::uuid, NULLIF($3, ''), NULLIF($4, ''), $5,
			 CAST($6 AS jsonb), CAST($7 AS jsonb), CAST($8 AS jsonb), $9, $10, $10, $11, $11)`,
			id, tenantID, country, currency, defaultLocale,
			string(countriesJSON), string(currenciesJSON), string(localesJSON),
			timeZone, now, actorID); err != nil {
			return nil, err
		}
		existingID = id
	}
	row := ex.QueryRow(ctx, `SELECT id::text, tenant_id::text,
		COALESCE(default_country_code, ''), COALESCE(default_currency_code, ''),
		default_locale, COALESCE(enabled_country_codes::text, '[]'),
		COALESCE(enabled_currency_codes::text, '[]'), COALESCE(enabled_locales::text, '[]'),
		time_zone, created_at, updated_at
		FROM auth.tenant_regional_settings WHERE tenant_id = $1::uuid AND id = $2::uuid`,
		tenantID, existingID)
	var out TenantOnboardingRegionalSettings
	var countryRaw, currencyRaw, localeRaw string
	if err := row.Scan(&out.ID, &out.TenantID, &out.DefaultCountryCode,
		&out.DefaultCurrencyCode, &out.DefaultLocale, &countryRaw, &currencyRaw,
		&localeRaw, &out.TimeZone, &out.CreatedAt, &out.UpdatedAt); err != nil {
		return nil, err
	}
	out.EnabledCountryCodes = decodeTboardStringList(countryRaw)
	out.EnabledCurrencyCodes = decodeTboardStringList(currencyRaw)
	out.EnabledLocales = decodeTboardStringList(localeRaw)
	return &out, nil
}
