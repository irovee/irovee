package ceremony

// Wave-5 partner onboarding draft creation. Mirrors the carried partner
// onboarding create semantics: canonicalize the operator draft, derive a
// SHA-256 request digest over the canonical JSON, create the partner
// registry row (status onboarding) and its draft partner_onboarding_runs
// row in one transaction, and fail closed on duplicate slugs.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPartnerOnboardingInvalid      = errors.New("ceremony: complete partner, administrator, package, and branding data are required")
	ErrPartnerOnboardingSlugConflict = errors.New("ceremony: partner slug is already registered")
)

var partnerOnboardingSlugPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{1,118}[a-z0-9]$`)
var partnerUUIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type PartnerOnboardingPackageSelection struct {
	PackageVersionRef string         `json:"package_version_ref"`
	PackageKey        string         `json:"package_key,omitempty"`
	SnapshotDigest    string         `json:"snapshot_digest"`
	ModuleKeys        []string       `json:"module_keys"`
	Currency          string         `json:"currency"`
	Capabilities      []string       `json:"capabilities,omitempty"`
	LimitCeilings     map[string]any `json:"limit_ceilings,omitempty"`
	SiteTemplateRef   string         `json:"site_template_ref,omitempty"`
	Marketing         map[string]any `json:"marketing,omitempty"`
}

type PartnerOnboardingDomainSelection struct {
	Hostname             string `json:"hostname"`
	Purpose              string `json:"purpose,omitempty"`
	Primary              bool   `json:"primary,omitempty"`
	OwnershipEvidenceRef string `json:"ownership_evidence_ref"`
}

// PartnerOnboardingDraft is the platform-admin-authored onboarding input.
// Partner, tenant, and application identities are server generated and
// intentionally absent.
type PartnerOnboardingDraft struct {
	PartnerName        string
	PartnerSlug        string
	ERPModuleKey       string
	AdminName          string
	AdminEmail         string
	PackageVersions    []PartnerOnboardingPackageSelection
	SiteThemeVersionID string
	Branding           map[string]any
	Domains            []PartnerOnboardingDomainSelection
	AgreementReference string
}

// PartnerOnboardingRun is the created draft run projection.
type PartnerOnboardingRun struct {
	ID            string
	PartnerID     string
	ActorID       string
	Status        string
	Version       int
	RequestDigest string
	Draft         map[string]any
	Readiness     map[string]any
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func partnerIsLikelyApexHost(host string) bool {
	parts := strings.Split(host, ".")
	if len(parts) < 3 {
		return true
	}
	return len(parts) == 3 && len(parts[2]) == 2 && len(parts[1]) <= 3
}

func normalizePartnerOnboardingDraft(input PartnerOnboardingDraft) (map[string]any, string, error) {
	name := strings.TrimSpace(input.PartnerName)
	slug := strings.ToLower(strings.TrimSpace(input.PartnerSlug))
	email := strings.ToLower(strings.TrimSpace(input.AdminEmail))
	erpModuleKey := strings.ToLower(strings.TrimSpace(input.ERPModuleKey))
	if name == "" || !partnerOnboardingSlugPattern.MatchString(slug) || strings.TrimSpace(input.AdminName) == "" ||
		!strings.Contains(email, "@") || len(input.PackageVersions) == 0 || len(input.Branding) == 0 {
		return nil, "", ErrPartnerOnboardingInvalid
	}
	themeVersionID := strings.ToLower(strings.TrimSpace(input.SiteThemeVersionID))
	if !partnerUUIDPattern.MatchString(themeVersionID) {
		return nil, "", fmt.Errorf("%w: a published Site theme version is required", ErrPartnerOnboardingInvalid)
	}
	packages := make([]map[string]any, 0, len(input.PackageVersions))
	domains := make([]map[string]any, 0, len(input.Domains))
	seenPackage, seenDomain, seenPurpose, selectedModules := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, p := range input.PackageVersions {
		ref := strings.TrimSpace(p.PackageVersionRef)
		digest := strings.ToLower(strings.TrimSpace(p.SnapshotDigest))
		if ref == "" || len(digest) != 64 || seenPackage[ref] {
			return nil, "", fmt.Errorf("%w: package versions must be unique and include a SHA-256 snapshot digest", ErrPartnerOnboardingInvalid)
		}
		seenPackage[ref] = true
		packageKey := strings.ToLower(strings.TrimSpace(p.PackageKey))
		modules := append([]string(nil), p.ModuleKeys...)
		for index := range modules {
			modules[index] = strings.ToLower(strings.TrimSpace(modules[index]))
			if modules[index] == "" {
				return nil, "", fmt.Errorf("%w: package module keys must be non-empty", ErrPartnerOnboardingInvalid)
			}
			selectedModules[modules[index]] = true
		}
		sort.Strings(modules)
		caps := append([]string(nil), p.Capabilities...)
		sort.Strings(caps)
		packages = append(packages, map[string]any{
			"package_version_ref": ref, "package_key": packageKey, "snapshot_digest": digest,
			"module_keys": modules, "currency": strings.ToUpper(strings.TrimSpace(p.Currency)),
			"capabilities": caps, "limit_ceilings": p.LimitCeilings,
			"site_template_ref": strings.TrimSpace(p.SiteTemplateRef), "marketing": p.Marketing,
		})
	}
	if erpModuleKey != "" && !selectedModules[erpModuleKey] {
		return nil, "", fmt.Errorf("%w: ERP module must be provided by a selected package", ErrPartnerOnboardingInvalid)
	}
	for _, d := range input.Domains {
		host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(d.Hostname), "."))
		evidenceRef := strings.TrimSpace(d.OwnershipEvidenceRef)
		purpose := strings.ToLower(strings.TrimSpace(d.Purpose))
		if purpose == "" {
			purpose = "marketing"
		}
		if host == "" || evidenceRef == "" || seenDomain[host] || seenPurpose[purpose] ||
			(purpose != "marketing" && purpose != "erp") {
			return nil, "", fmt.Errorf("%w: domains must be non-empty and unique", ErrPartnerOnboardingInvalid)
		}
		seenDomain[host], seenPurpose[purpose] = true, true
		if purpose == "erp" && partnerIsLikelyApexHost(host) {
			return nil, "", fmt.Errorf("%w: ERP custom domain must be a subdomain such as console.example.com", ErrPartnerOnboardingInvalid)
		}
		domains = append(domains, map[string]any{
			"hostname": host, "purpose": purpose, "primary": purpose == "marketing",
			"ownership_evidence_ref": evidenceRef,
		})
	}
	draft := map[string]any{
		"domain_contract_version": 3,
		"partner_name":            name,
		"partner_slug":            slug,
		"erp_module_key":          erpModuleKey,
		"admin_name":              strings.TrimSpace(input.AdminName),
		"admin_email":             email,
		"package_versions":        packages,
		"site_theme_version_id":   themeVersionID,
		"branding":                input.Branding,
		"domains":                 domains,
	}
	if agreement := strings.TrimSpace(input.AgreementReference); agreement != "" {
		draft["agreement_reference"] = agreement
	}
	raw, err := json.Marshal(draft)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(raw)
	return draft, hex.EncodeToString(sum[:]), nil
}

// CreatePartnerOnboardingDraft creates the partner registry row and its
// draft partner_onboarding_runs row atomically.
func CreatePartnerOnboardingDraft(ctx context.Context, st *store.Store, actorID string, input PartnerOnboardingDraft, now time.Time) (*PartnerOnboardingRun, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	actorID = strings.TrimSpace(actorID)
	if actorID == "" {
		return nil, fmt.Errorf("%w: platform administrator is required", ErrPartnerOnboardingInvalid)
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	now = now.UTC()
	draft, digest, err := normalizePartnerOnboardingDraft(input)
	if err != nil {
		return nil, err
	}
	runID, err := newV7(now)
	if err != nil {
		return nil, err
	}
	partnerID, err := newV7(now)
	if err != nil {
		return nil, err
	}
	run := store.PartnerOnboardingDraftRow{
		ID: runID, PartnerID: partnerID, ActorID: actorID, Status: "draft",
		Version: 1, RequestDigest: digest, Draft: draft, Readiness: map[string]any{},
		CreatedAt: now, UpdatedAt: now,
	}
	tx, err := st.Pool().Begin(ctx)
	if err != nil {
		return nil, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	name, _ := draft["partner_name"].(string)
	slug, _ := draft["partner_slug"].(string)
	if err := st.CreatePartnerOnboardingDraft(ctx, tx, run, name, slug, actorID, now); err != nil {
		if constraint := store.PartnerUniqueViolationConstraint(err); strings.Contains(constraint, "slug") || strings.Contains(err.Error(), "slug") {
			return nil, ErrPartnerOnboardingSlugConflict
		}
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	committed = true
	return &PartnerOnboardingRun{
		ID: run.ID, PartnerID: run.PartnerID, ActorID: run.ActorID, Status: run.Status,
		Version: run.Version, RequestDigest: run.RequestDigest, Draft: run.Draft,
		Readiness: run.Readiness, CreatedAt: run.CreatedAt, UpdatedAt: run.UpdatedAt,
	}, nil
}
