package ceremony

// Explicit partner onboarding participant ports. Billing and Site own their
// commercial and site projections; Auth calls them through these fixed-shape
// contracts and never reaches into their schemas. Production adapters live in
// internal/partneradapters with strict JSON HTTP clients; tests inject stubs.

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
)

var partnerParticipantUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
var partnerParticipantSHA256Pattern = regexp.MustCompile(`^[a-f0-9]{64}$`)

// --- Billing participant (partner sales authorizations) ---

// PartnerBillingPackageAuthorization is one pinned package authorization.
type PartnerBillingPackageAuthorization struct {
	PackageVersionRef string           `json:"package_version_ref"`
	SnapshotDigest    string           `json:"snapshot_digest"`
	ProductKey        string           `json:"product_key"`
	AgreementRef      string           `json:"agreement_ref"`
	Currency          string           `json:"currency"`
	Capabilities      []string         `json:"capabilities"`
	LimitCeilings     map[string]int64 `json:"limit_ceilings"`
	EffectiveFrom     time.Time        `json:"effective_from"`
	EffectiveUntil    *time.Time       `json:"effective_until,omitempty"`
}

// PartnerBillingActivationRequest is the exact Billing activation request.
type PartnerBillingActivationRequest struct {
	OnboardingRef    string                               `json:"onboarding_ref"`
	OnboardingDigest string                               `json:"onboarding_digest"`
	PartnerRef       string                               `json:"partner_ref"`
	Packages         []PartnerBillingPackageAuthorization `json:"packages"`
}

// Validate enforces the Billing activation contract fail-closed.
func (r PartnerBillingActivationRequest) Validate() error {
	if strings.TrimSpace(r.OnboardingRef) == "" || !partnerParticipantSHA256Pattern.MatchString(strings.ToLower(strings.TrimSpace(r.OnboardingDigest))) ||
		!partnerParticipantUUIDPattern.MatchString(strings.TrimSpace(r.PartnerRef)) || len(r.Packages) == 0 {
		return errors.New("partner billing activation request is incomplete")
	}
	seen := map[string]bool{}
	for _, p := range r.Packages {
		ref := strings.TrimSpace(p.PackageVersionRef)
		product := strings.TrimSpace(p.ProductKey)
		if ref == "" || seen[ref] || !partnerParticipantSHA256Pattern.MatchString(strings.ToLower(strings.TrimSpace(p.SnapshotDigest))) ||
			!partnerBillingProductKeyAllowed(product) || strings.TrimSpace(p.AgreementRef) == "" ||
			len(strings.TrimSpace(p.Currency)) != 3 || p.EffectiveFrom.IsZero() {
			return errors.New("partner billing package authorization is invalid")
		}
		if p.EffectiveUntil != nil && !p.EffectiveUntil.After(p.EffectiveFrom) {
			return errors.New("partner billing package authorization effective range is invalid")
		}
		seen[ref] = true
	}
	return nil
}

func partnerBillingProductKeyAllowed(product string) bool {
	switch product {
	case "school", "realestate", "erp", "shopping", "site", "pebbleauth", "algotrade":
		return true
	default:
		return false
	}
}

// PartnerBillingActivationReceipt is the immutable Billing receipt.
type PartnerBillingActivationReceipt struct {
	AuthorizationRefs []string `json:"authorization_refs"`
	OnboardingRef     string   `json:"onboarding_ref"`
	SnapshotDigest    string   `json:"snapshot_digest"`
	Status            string   `json:"status"`
}

// PartnerBillingParticipant activates pinned partner sales authorizations.
type PartnerBillingParticipant interface {
	ActivatePartnerAuthorizations(context.Context, PartnerBillingActivationRequest) (PartnerBillingActivationReceipt, error)
}

// --- Site participant (partner hub provisioning) ---

// PartnerSitePackagePage is one package page projection for Site.
type PartnerSitePackagePage struct {
	PackageVersionRef string         `json:"package_version_ref"`
	SnapshotDigest    string         `json:"snapshot_digest"`
	SiteTemplateRef   string         `json:"site_template_ref"`
	Marketing         map[string]any `json:"marketing"`
}

// PartnerSiteThemeSelection pins the published Site theme version.
type PartnerSiteThemeSelection struct {
	ThemeVersionID string `json:"theme_version_id"`
}

// PartnerSiteDomain is one requested custom domain.
type PartnerSiteDomain struct {
	Hostname             string `json:"hostname"`
	Purpose              string `json:"purpose"`
	Primary              bool   `json:"primary"`
	OwnershipEvidenceRef string `json:"ownership_evidence_ref"`
}

// PartnerSiteProvisionRequest is the exact Site partner-hub provisioning
// request. Onboarding and partner identities come from the governed run.
type PartnerSiteProvisionRequest struct {
	OnboardingRef         string                    `json:"onboarding_ref"`
	PartnerRef            string                    `json:"partner_ref"`
	DisplayName           string                    `json:"display_name"`
	Slug                  string                    `json:"slug"`
	Branding              map[string]any            `json:"branding"`
	SiteTheme             PartnerSiteThemeSelection `json:"site_theme"`
	Packages              []PartnerSitePackagePage  `json:"packages"`
	Domains               []PartnerSiteDomain       `json:"domains"`
	CustomerEntryHostname string                    `json:"customer_entry_hostname"`
	AdminHostname         string                    `json:"admin_hostname"`
	ERPHostname           string                    `json:"erp_hostname,omitempty"`
	IdempotencyKey        string                    `json:"-"`
}

// EffectiveCustomerEntryHostname prefers the explicit hostname contract.
func (r PartnerSiteProvisionRequest) EffectiveCustomerEntryHostname() string {
	if value := strings.TrimSpace(r.CustomerEntryHostname); value != "" {
		return value
	}
	return strings.TrimSpace(r.ERPHostname)
}

// Validate enforces the Site provisioning contract fail-closed.
func (r PartnerSiteProvisionRequest) Validate() error {
	if strings.TrimSpace(r.OnboardingRef) == "" || strings.TrimSpace(r.PartnerRef) == "" ||
		strings.TrimSpace(r.DisplayName) == "" || strings.TrimSpace(r.Slug) == "" ||
		len(r.Branding) == 0 || len(r.Packages) == 0 {
		return errors.New("partner site identity, branding, and packages are required")
	}
	if !partnerParticipantUUIDPattern.MatchString(strings.ToLower(strings.TrimSpace(r.SiteTheme.ThemeVersionID))) {
		return errors.New("partner site theme version is required")
	}
	seenPackages, seenDomains := map[string]bool{}, map[string]bool{}
	primary := 0
	for _, p := range r.Packages {
		ref := strings.TrimSpace(p.PackageVersionRef)
		if ref == "" || seenPackages[ref] || !partnerParticipantSHA256Pattern.MatchString(strings.ToLower(strings.TrimSpace(p.SnapshotDigest))) {
			return errors.New("partner site package page is invalid")
		}
		seenPackages[ref] = true
	}
	for _, d := range r.Domains {
		host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(d.Hostname), "."))
		purpose := strings.ToLower(strings.TrimSpace(d.Purpose))
		if purpose == "" {
			purpose = "marketing"
		}
		if host == "" || seenDomains[host] || strings.TrimSpace(d.OwnershipEvidenceRef) == "" ||
			(purpose != "marketing" && purpose != "erp") {
			return errors.New("partner site domains must be unique and valid")
		}
		seenDomains[host] = true
		if d.Primary {
			primary++
		}
	}
	entryHost := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.EffectiveCustomerEntryHostname()), "."))
	if entryHost == "" || strings.ContainsAny(entryHost, "/:?#") || !strings.Contains(entryHost, ".") {
		return errors.New("effective customer entry hostname is required")
	}
	adminHost := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(r.AdminHostname), "."))
	if adminHost == "" || strings.ContainsAny(adminHost, "/:?#") || !strings.Contains(adminHost, ".") {
		return errors.New("effective admin hostname is required")
	}
	if len(r.Domains) > 0 && primary != 1 {
		return errors.New("exactly one custom domain must be primary")
	}
	return nil
}

// PartnerSiteDomainReceipt is one domain readiness result from Site.
type PartnerSiteDomainReceipt struct {
	DomainRef          string `json:"domain_ref"`
	Hostname           string `json:"hostname"`
	VerificationName   string `json:"verification_name"`
	VerificationValue  string `json:"verification_value"`
	VerificationStatus string `json:"verification_status"`
	RoutingStatus      string `json:"routing_status"`
	TLSStatus          string `json:"tls_status"`
}

// PartnerSiteReceipt is the Site provisioning receipt.
type PartnerSiteReceipt struct {
	OnboardingRef    string                     `json:"onboarding_ref"`
	SiteRef          string                     `json:"site_ref"`
	Status           string                     `json:"status"`
	PlatformHostname string                     `json:"platform_hostname"`
	Domains          []PartnerSiteDomainReceipt `json:"domains"`
	RequestDigest    string                     `json:"request_digest"`
}

// Ready reports whether the Site receipt is terminal and every requested
// domain is verified, routed, and TLS-ready.
func (r PartnerSiteReceipt) Ready() bool {
	if strings.TrimSpace(r.SiteRef) == "" || r.Status != "published" || strings.TrimSpace(r.PlatformHostname) == "" {
		return false
	}
	for _, d := range r.Domains {
		if d.VerificationStatus != "verified" || d.RoutingStatus != "ready" || d.TLSStatus != "ready" {
			return false
		}
	}
	return true
}

// PartnerSiteParticipant provisions the partner hub projection in Site.
type PartnerSiteParticipant interface {
	ProvisionPartnerSite(context.Context, PartnerSiteProvisionRequest) (PartnerSiteReceipt, error)
}

// --- Auth control-plane provisioner port ---

// PartnerControlPlaneProvisionRequest starts the Auth-owned application
// control plane for a pinned, approved onboarding run. Partner/tenant
// authority is resolved from the governed run, never from caller payload.
type PartnerControlPlaneProvisionRequest struct {
	OnboardingRef    string
	OnboardingDigest string
	PartnerRef       string
	PartnerSlug      string
	PartnerName      string
	AdminName        string
	AdminEmail       string
	BaseDomain       string
	Draft            map[string]any
	IdempotencyKey   string
}

// PartnerControlPlaneReceipt is the control-plane provisioning outcome.
type PartnerControlPlaneReceipt struct {
	OnboardingRef    string `json:"onboarding_ref"`
	OnboardingDigest string `json:"onboarding_digest"`
	ApplicationID    string `json:"application_id"`
	OAuthClientID    string `json:"oauth_client_id"`
	ERPHostname      string `json:"erp_hostname"`
	AdminHostname    string `json:"admin_hostname"`
	Status           string `json:"status"`
}

// PartnerControlPlaneProvisioner owns Auth application control-plane
// provisioning. Absent wiring fails closed.
type PartnerControlPlaneProvisioner interface {
	ProvisionPartnerControlPlane(context.Context, PartnerControlPlaneProvisionRequest) (PartnerControlPlaneReceipt, error)
}
