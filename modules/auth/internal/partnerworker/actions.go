package partnerworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

var errLeaseLost = errors.New("partnerworker: lease lost")

func gateReady(readiness map[string]any, gate string) bool {
	if readiness == nil {
		return false
	}
	state, ok := readiness[gate].(map[string]any)
	if !ok {
		return false
	}
	ready, _ := state["ready"].(bool)
	return ready
}

func valueText(value any) string {
	text, _ := value.(string)
	return strings.TrimSpace(text)
}

func mapValue(value any) map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return typed
	case map[string]string:
		out := make(map[string]any, len(typed))
		for k, v := range typed {
			out[k] = v
		}
		return out
	default:
		return nil
	}
}

func receiptObjects(value any) []map[string]any {
	switch typed := value.(type) {
	case []map[string]any:
		out := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			if item != nil {
				out = append(out, item)
			}
		}
		return out
	case []any:
		out := make([]map[string]any, 0, len(typed))
		for _, item := range typed {
			if m := mapValue(item); m != nil {
				out = append(out, m)
			}
		}
		return out
	default:
		return nil
	}
}

func stringSliceValue(value any) []string {
	switch typed := value.(type) {
	case []string:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := strings.TrimSpace(item); text != "" {
				out = append(out, text)
			}
		}
		return out
	case []any:
		out := make([]string, 0, len(typed))
		for _, item := range typed {
			if text := valueText(item); text != "" {
				out = append(out, text)
			}
		}
		return out
	default:
		return nil
	}
}

func integerLimitsValue(value any) (map[string]int64, error) {
	raw := mapValue(value)
	out := make(map[string]int64, len(raw))
	for key, item := range raw {
		switch typed := item.(type) {
		case float64:
			if typed < 0 || typed != float64(int64(typed)) {
				return nil, fmt.Errorf("package limit %s must be a non-negative integer", key)
			}
			out[key] = int64(typed)
		case int:
			if typed < 0 {
				return nil, fmt.Errorf("package limit %s must be a non-negative integer", key)
			}
			out[key] = int64(typed)
		case int64:
			if typed < 0 {
				return nil, fmt.Errorf("package limit %s must be a non-negative integer", key)
			}
			out[key] = typed
		case json.Number:
			parsed, err := typed.Int64()
			if err != nil || parsed < 0 {
				return nil, fmt.Errorf("package limit %s must be a non-negative integer", key)
			}
			out[key] = parsed
		default:
			return nil, fmt.Errorf("package limit %s must be a non-negative integer", key)
		}
	}
	return out, nil
}

func draftPackageVersions(draft map[string]any) []map[string]any {
	if draft == nil {
		return nil
	}
	return receiptObjects(draft["package_versions"])
}

func draftDomains(draft map[string]any) []map[string]any {
	if draft == nil {
		return nil
	}
	return receiptObjects(draft["domains"])
}

func draftDomainHostname(draft map[string]any, purpose string) string {
	for _, item := range draftDomains(draft) {
		itemPurpose := strings.ToLower(valueText(item["purpose"]))
		if itemPurpose == "" {
			itemPurpose = "marketing"
		}
		if itemPurpose == purpose {
			host := strings.ToLower(strings.TrimSuffix(valueText(item["hostname"]), "."))
			if host != "" {
				return host
			}
		}
	}
	return ""
}

func readinessReceipt(readiness map[string]any, gate string) map[string]any {
	state, _ := readiness[gate].(map[string]any)
	receipt, _ := state["receipt"].(map[string]any)
	return receipt
}

func (w *Worker) ensureLease(ctx context.Context, id, token string) error {
	ok, err := w.leaseHeld(ctx, id, token, w.now().UTC())
	if err != nil {
		return err
	}
	if !ok {
		return errLeaseLost
	}
	return nil
}

// actionControlPlane provisions the Auth control plane through the existing
// service and records the auth_control_plane readiness gate from the receipt.
func (w *Worker) actionControlPlane(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (bool, *ceremony.PartnerOnboardingRun, error) {
	if gateReady(run.Readiness, "auth_control_plane") {
		return false, run, nil
	}
	if run.Status != "provisioning" && run.Status != "waiting_readiness" {
		return false, run, nil
	}
	if !gateReady(run.Readiness, "workflow_approved") || !gateReady(run.Readiness, "catalog_packages") {
		return false, run, nil
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	idempotencyKey := "partner-control-plane:" + run.ID + ":" + strings.ToLower(run.RequestDigest)
	receipt, err := w.svc.ProvisionControlPlane(WithExpectedVersion(ctx, run.Version), run.ID, w.cfg.ActorID, idempotencyKey, run.Version)
	if err != nil {
		if errors.Is(err, ceremony.ErrPartnerOnboardingPortUnavailable) {
			return false, run, nil
		}
		return true, run, err
	}
	updated, err := w.loadRun(ctx, run.ID)
	if err != nil {
		return true, run, err
	}
	receiptMap, err := buildControlPlaneReadinessReceipt(updated, receipt, w.suffix())
	if err != nil {
		return true, updated, Terminal(err)
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return true, updated, err
	}
	recorded, err := w.svc.RecordReadiness(ctx, updated.ID, w.cfg.ActorID, "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: updated.Version, Gate: "auth_control_plane", Ready: true, Receipt: receiptMap,
	})
	if err != nil {
		return true, updated, err
	}
	return true, recorded, nil
}

func buildControlPlaneReadinessReceipt(run *ceremony.PartnerOnboardingRun, receipt *ceremony.PartnerControlPlaneReceipt, suffix string) (map[string]any, error) {
	if run == nil || receipt == nil {
		return nil, errors.New("run and control-plane receipt are required")
	}
	applicationID := strings.TrimSpace(receipt.ApplicationID)
	oauthClientID := strings.TrimSpace(receipt.OAuthClientID)
	if applicationID == "" || oauthClientID == "" {
		return nil, errors.New("control-plane receipt lacks application or OAuth client identity")
	}
	baseDomain := ceremony.GeneratedPartnerBaseDomain(run.Draft, suffix)
	erpHostname := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(receipt.ERPHostname), "."))
	if erpHostname == "" {
		erpHostname = draftDomainHostname(run.Draft, "erp")
	}
	if erpHostname == "" && baseDomain != "" {
		erpHostname = "app." + baseDomain
	}
	adminHostname := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(receipt.AdminHostname), "."))
	if adminHostname == "" && baseDomain != "" {
		adminHostname = "admin." + baseDomain
	}
	if adminHostname == "" && strings.HasPrefix(erpHostname, "app.") {
		adminHostname = "admin." + strings.TrimPrefix(erpHostname, "app.")
	}
	if adminHostname == "" && strings.HasPrefix(erpHostname, "admin.") {
		adminHostname = erpHostname
	}
	if erpHostname == "" || adminHostname == "" {
		return nil, errors.New("control-plane receipt lacks effective partner hostnames")
	}
	return map[string]any{
		"issuer": "auth", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"application_id": applicationID, "oauth_client_id": oauthClientID,
		"erp_hostname": erpHostname, "customer_entry_hostname": erpHostname,
		"admin_hostname": adminHostname, "control_plane_status": strings.TrimSpace(receipt.Status),
	}, nil
}

// actionBilling activates pinned partner sales authorizations through the
// Billing participant port and records billing_authorizations.
func (w *Worker) actionBilling(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (bool, *ceremony.PartnerOnboardingRun, error) {
	if gateReady(run.Readiness, "billing_authorizations") {
		return false, run, nil
	}
	if valueText(run.Draft["onboarding_scope"]) == "marketing_site" {
		return false, run, nil
	}
	if !gateReady(run.Readiness, "catalog_packages") || !gateReady(run.Readiness, "auth_control_plane") {
		return false, run, nil
	}
	if strings.TrimSpace(run.ApplicationID) == "" {
		return false, run, nil
	}
	if w.ports.Billing == nil {
		return false, run, nil
	}
	request, err := buildBillingActivationRequest(run, w.now().UTC())
	if err != nil {
		return true, run, Terminal(err)
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	receipt, err := w.ports.Billing.ActivatePartnerAuthorizations(ctx, request)
	if err != nil {
		return true, run, err
	}
	if err := validateBillingReceipt(run, request, receipt); err != nil {
		return true, run, Terminal(err)
	}
	authorizationRefs := make([]string, 0, len(receipt.AuthorizationRefs))
	for _, ref := range receipt.AuthorizationRefs {
		authorizationRefs = append(authorizationRefs, strings.TrimSpace(ref))
	}
	receiptMap := map[string]any{
		"issuer": "billing", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"authorization_refs": authorizationRefs, "status": "ready",
		"snapshot_digest": strings.ToLower(run.RequestDigest),
	}
	if status := strings.TrimSpace(receipt.Status); status != "" {
		receiptMap["status"] = status
	}
	updated, err := w.svc.RecordReadiness(ctx, run.ID, w.cfg.ActorID, "billing", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "billing_authorizations", Ready: true, Receipt: receiptMap,
	})
	if err != nil {
		return true, run, err
	}
	return true, updated, nil
}

func buildBillingActivationRequest(run *ceremony.PartnerOnboardingRun, now time.Time) (ceremony.PartnerBillingActivationRequest, error) {
	var request ceremony.PartnerBillingActivationRequest
	if run == nil {
		return request, errors.New("run is required")
	}
	agreement := strings.TrimSpace(valueText(run.Draft["agreement_reference"]))
	if agreement == "" {
		return request, errors.New("partner onboarding lacks a governed agreement reference")
	}
	packages := draftPackageVersions(run.Draft)
	if len(packages) == 0 {
		return request, errors.New("partner onboarding draft lacks package versions")
	}
	request = ceremony.PartnerBillingActivationRequest{
		OnboardingRef: run.ID, OnboardingDigest: run.RequestDigest, PartnerRef: run.PartnerID,
	}
	effectiveFrom := run.CreatedAt
	if effectiveFrom.IsZero() {
		effectiveFrom = now
	}
	for _, item := range packages {
		productKey, err := billingProductKey(item)
		if err != nil {
			return request, err
		}
		limits, err := integerLimitsValue(item["limit_ceilings"])
		if err != nil {
			return request, err
		}
		request.Packages = append(request.Packages, ceremony.PartnerBillingPackageAuthorization{
			PackageVersionRef: valueText(item["package_version_ref"]),
			SnapshotDigest:    strings.ToLower(valueText(item["snapshot_digest"])),
			ProductKey:        productKey,
			AgreementRef:      agreement,
			Currency:          strings.ToUpper(valueText(item["currency"])),
			Capabilities:      stringSliceValue(item["capabilities"]),
			LimitCeilings:     limits,
			EffectiveFrom:     effectiveFrom.UTC(),
		})
	}
	if err := request.Validate(); err != nil {
		return request, err
	}
	return request, nil
}

func billingProductKey(item map[string]any) (string, error) {
	allowed := func(key string) bool {
		switch key {
		case "school", "realestate", "erp", "shopping", "site", "pebbleauth", "algotrade":
			return true
		default:
			return false
		}
	}
	if key := strings.ToLower(valueText(item["package_key"])); key != "" {
		if allowed(key) {
			return key, nil
		}
		return "", fmt.Errorf("partner package product %q is not a billable product", key)
	}
	ref := valueText(item["package_version_ref"])
	stem := ref
	if i := strings.LastIndex(stem, "-v"); i > 0 {
		stem = stem[:i]
	}
	stem = strings.ToLower(strings.TrimSpace(stem))
	if allowed(stem) {
		return stem, nil
	}
	if modules := stringSliceValue(item["module_keys"]); len(modules) == 0 {
		return "", errors.New("partner package lacks a product module")
	}
	return "", fmt.Errorf("partner package %q has no resolvable product key", ref)
}

func validateBillingReceipt(run *ceremony.PartnerOnboardingRun, request ceremony.PartnerBillingActivationRequest, receipt ceremony.PartnerBillingActivationReceipt) error {
	if ref := strings.TrimSpace(receipt.OnboardingRef); ref != "" && ref != run.ID {
		return errors.New("billing receipt onboarding ref does not match the onboarding run")
	}
	if digest := strings.TrimSpace(receipt.SnapshotDigest); digest != "" && !strings.EqualFold(digest, run.RequestDigest) {
		return errors.New("billing receipt snapshot digest does not match the pinned onboarding request")
	}
	if status := strings.TrimSpace(receipt.Status); status != "" && status != "ready" {
		return fmt.Errorf("billing receipt status %q is not ready", status)
	}
	if len(receipt.AuthorizationRefs) != len(request.Packages) || len(receipt.AuthorizationRefs) == 0 {
		return errors.New("billing receipt authorization count does not match packages")
	}
	seen := map[string]bool{}
	for _, ref := range receipt.AuthorizationRefs {
		ref = strings.TrimSpace(ref)
		if ref == "" || seen[ref] {
			return errors.New("billing receipt authorization refs are incomplete or duplicate")
		}
		seen[ref] = true
	}
	return nil
}

// actionAdminAcceptance polls governed partner_admin_invites rows for an
// accepted first-administrator invitation and records admin_accepted.
func (w *Worker) actionAdminAcceptance(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (bool, *ceremony.PartnerOnboardingRun, error) {
	if gateReady(run.Readiness, "admin_accepted") {
		return false, run, nil
	}
	if valueText(run.Draft["onboarding_scope"]) == "marketing_site" {
		return false, run, nil
	}
	if !gateReady(run.Readiness, "auth_control_plane") {
		return false, run, nil
	}
	email := strings.ToLower(strings.TrimSpace(valueText(run.Draft["admin_email"])))
	if email == "" || !strings.Contains(email, "@") {
		return false, run, nil
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	invite, err := w.acceptedAdminInvite(ctx, run.PartnerID, email)
	if err != nil {
		return false, run, err
	}
	if invite == nil {
		return false, run, nil
	}
	receiptMap := map[string]any{
		"issuer": "auth", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"admin_user_id": invite.AcceptedBy, "invite_id": invite.ID,
	}
	updated, err := w.svc.RecordReadiness(ctx, run.ID, w.cfg.ActorID, "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "admin_accepted", Ready: true, Receipt: receiptMap,
	})
	if err != nil {
		return true, run, err
	}
	return true, updated, nil
}

// actionSite provisions the Site partner hub and records site_staged plus the
// exact domain readiness gate required by the draft contract.
func (w *Worker) actionSite(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (bool, *ceremony.PartnerOnboardingRun, error) {
	domainGate := siteDomainReadinessGate(run.Draft)
	siteReady := gateReady(run.Readiness, "site_staged")
	domainReady := gateReady(run.Readiness, domainGate)
	if siteReady && domainReady {
		return false, run, nil
	}
	if !gateReady(run.Readiness, "auth_control_plane") || !gateReady(run.Readiness, "catalog_packages") {
		return false, run, nil
	}
	if strings.TrimSpace(run.ApplicationID) == "" {
		return false, run, nil
	}
	if w.ports.Site == nil {
		return false, run, nil
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	// If site_staged already recorded the domain receipts, replaying the
	// readiness gate is enough and the Site participant is not called again.
	if siteReady && !domainReady {
		if receiptMap, ok := storedSiteDomainReadinessReceipt(run); ok {
			updated, err := w.svc.RecordReadiness(ctx, run.ID, w.cfg.ActorID, "site", ceremony.PartnerOnboardingReadinessRequest{
				ExpectedVersion: run.Version, Gate: domainGate, Ready: true, Receipt: receiptMap,
			})
			if err == nil {
				return true, updated, nil
			}
			if !classifyError(err).terminal {
				return true, run, err
			}
		}
	}
	request, err := buildSiteProvisionRequest(run, w.suffix())
	if err != nil {
		return true, run, Terminal(err)
	}
	if err := request.Validate(); err != nil {
		return true, run, Terminal(err)
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	receipt, err := w.ports.Site.ProvisionPartnerSite(ctx, request)
	if err != nil {
		return true, run, err
	}
	if err := validateSiteReceipt(run, request, receipt); err != nil {
		return true, run, Terminal(err)
	}
	updated := run
	if !siteReady {
		siteReceipt := buildSiteStagedReceipt(run, receipt)
		updated, err = w.svc.RecordReadiness(ctx, run.ID, w.cfg.ActorID, "site", ceremony.PartnerOnboardingReadinessRequest{
			ExpectedVersion: updated.Version, Gate: "site_staged", Ready: true, Receipt: siteReceipt,
		})
		if err != nil {
			return true, run, err
		}
	}
	if !gateReady(updated.Readiness, domainGate) {
		domainReceipt := buildSiteDomainReadinessReceipt(updated, receipt)
		updated, err = w.svc.RecordReadiness(ctx, updated.ID, w.cfg.ActorID, "site", ceremony.PartnerOnboardingReadinessRequest{
			ExpectedVersion: updated.Version, Gate: domainGate, Ready: true, Receipt: domainReceipt,
		})
		if err != nil {
			return true, updated, err
		}
	}
	return true, updated, nil
}

func siteDomainReadinessGate(draft map[string]any) string {
	if valueText(draft["onboarding_scope"]) == "marketing_site" {
		return "domains_ready"
	}
	if _, versioned := draft["domain_contract_version"]; versioned {
		return "marketing_domain_ready"
	}
	return "domains_ready"
}

func buildSiteProvisionRequest(run *ceremony.PartnerOnboardingRun, suffix string) (ceremony.PartnerSiteProvisionRequest, error) {
	var request ceremony.PartnerSiteProvisionRequest
	if run == nil {
		return request, errors.New("run is required")
	}
	name := valueText(run.Draft["partner_name"])
	slug := strings.ToLower(valueText(run.Draft["partner_slug"]))
	branding := mapValue(run.Draft["branding"])
	themeVersionID := strings.ToLower(valueText(run.Draft["site_theme_version_id"]))
	if name == "" || slug == "" || len(branding) == 0 || themeVersionID == "" {
		return request, errors.New("partner onboarding draft lacks Site identity, branding, or theme")
	}
	catalogReceipt := readinessReceipt(run.Readiness, "catalog_packages")
	resolvedPackages := receiptObjects(catalogReceipt["package_snapshot_refs"])
	if len(resolvedPackages) == 0 {
		return request, errors.New("Catalog package readiness receipt is missing package snapshot references")
	}
	draftPackages := map[string]map[string]any{}
	for _, item := range draftPackageVersions(run.Draft) {
		draftPackages[strings.TrimSpace(valueText(item["package_version_ref"]))] = item
	}
	packages := make([]ceremony.PartnerSitePackagePage, 0, len(resolvedPackages))
	for _, item := range resolvedPackages {
		ref := valueText(item["package_version_ref"])
		draftItem := draftPackages[ref]
		digest := strings.ToLower(valueText(item["snapshot_digest"]))
		if digest == "" && draftItem != nil {
			digest = strings.ToLower(valueText(draftItem["snapshot_digest"]))
		}
		if ref == "" || digest == "" {
			return request, errors.New("Catalog package readiness receipt lacks exact Site projection fields")
		}
		templateRef := valueText(item["site_template_ref"])
		if templateRef == "" && draftItem != nil {
			templateRef = valueText(draftItem["site_template_ref"])
		}
		marketing := mapValue(item["marketing"])
		if marketing == nil && draftItem != nil {
			marketing = mapValue(draftItem["marketing"])
		}
		if marketing == nil {
			marketing = map[string]any{}
		}
		packages = append(packages, ceremony.PartnerSitePackagePage{
			PackageVersionRef: ref, SnapshotDigest: digest,
			SiteTemplateRef: templateRef, Marketing: marketing,
		})
	}
	domains := make([]ceremony.PartnerSiteDomain, 0)
	for _, item := range draftDomains(run.Draft) {
		purpose := strings.ToLower(valueText(item["purpose"]))
		if purpose == "" {
			purpose = "marketing"
		}
		if purpose == "erp" {
			continue
		}
		host := strings.ToLower(strings.TrimSuffix(valueText(item["hostname"]), "."))
		primary, _ := item["primary"].(bool)
		domains = append(domains, ceremony.PartnerSiteDomain{
			Hostname: host, Purpose: purpose, Primary: primary,
			OwnershipEvidenceRef: valueText(item["ownership_evidence_ref"]),
		})
	}
	authReceipt := readinessReceipt(run.Readiness, "auth_control_plane")
	baseDomain := ceremony.GeneratedPartnerBaseDomain(run.Draft, suffix)
	entryHostname := firstNonEmptyText(
		valueText(authReceipt["customer_entry_hostname"]),
		valueText(authReceipt["erp_hostname"]),
		valueText(authReceipt["platform_hostname"]),
		draftDomainHostname(run.Draft, "erp"),
	)
	if entryHostname == "" && baseDomain != "" {
		entryHostname = "app." + baseDomain
	}
	adminHostname := valueText(authReceipt["admin_hostname"])
	if strings.HasPrefix(entryHostname, "admin.") {
		if adminHostname == "" {
			adminHostname = entryHostname
		}
		entryHostname = "app." + strings.TrimPrefix(entryHostname, "admin.")
	}
	if adminHostname == "" && strings.HasPrefix(entryHostname, "app.") {
		adminHostname = "admin." + strings.TrimPrefix(entryHostname, "app.")
	}
	if adminHostname == "" && baseDomain != "" {
		adminHostname = "admin." + baseDomain
	}
	request = ceremony.PartnerSiteProvisionRequest{
		OnboardingRef: run.ID, PartnerRef: run.PartnerID,
		DisplayName: name, Slug: slug, Branding: branding,
		SiteTheme: ceremony.PartnerSiteThemeSelection{ThemeVersionID: themeVersionID},
		Packages:  packages, Domains: domains,
		CustomerEntryHostname: entryHostname, AdminHostname: adminHostname,
		IdempotencyKey: run.ID + ":site-runtime-v2",
	}
	if err := request.Validate(); err != nil {
		return request, err
	}
	return request, nil
}

func firstNonEmptyText(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func validateSiteReceipt(run *ceremony.PartnerOnboardingRun, request ceremony.PartnerSiteProvisionRequest, receipt ceremony.PartnerSiteReceipt) error {
	if ref := strings.TrimSpace(receipt.OnboardingRef); ref != "" && ref != run.ID {
		return errors.New("site receipt onboarding ref does not match the onboarding run")
	}
	if strings.TrimSpace(receipt.SiteRef) == "" || strings.TrimSpace(receipt.PlatformHostname) == "" {
		return errors.New("site receipt lacks site reference or platform hostname")
	}
	if status := strings.TrimSpace(receipt.Status); status != "" && !strings.EqualFold(status, "published") {
		return fmt.Errorf("site receipt status %q is not published", status)
	}
	if len(request.Domains) > 0 {
		if len(receipt.Domains) != len(request.Domains) {
			return errors.New("site receipt domain count does not match the request")
		}
		byHost := map[string]ceremony.PartnerSiteDomainReceipt{}
		seenHosts := map[string]bool{}
		for _, domain := range receipt.Domains {
			host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain.Hostname), "."))
			if host == "" || seenHosts[host] {
				return errors.New("site receipt domain hostnames are incomplete or duplicate")
			}
			seenHosts[host] = true
			byHost[host] = domain
		}
		for _, requested := range request.Domains {
			host := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(requested.Hostname), "."))
			domain, ok := byHost[host]
			if !ok || domain.VerificationStatus != "verified" || domain.RoutingStatus != "ready" || domain.TLSStatus != "ready" {
				return errors.New("site receipt domains are not verified, routed, and TLS ready")
			}
		}
	}
	return nil
}

func siteDomainReceiptMaps(domains []ceremony.PartnerSiteDomainReceipt) []any {
	out := make([]any, 0, len(domains))
	for _, domain := range domains {
		out = append(out, map[string]any{
			"domain_ref": domain.DomainRef, "hostname": strings.ToLower(strings.TrimSuffix(strings.TrimSpace(domain.Hostname), ".")),
			"verification_name": domain.VerificationName, "verification_value": domain.VerificationValue,
			"verification_status": domain.VerificationStatus, "routing_status": domain.RoutingStatus,
			"tls_status": domain.TLSStatus,
		})
	}
	return out
}

func buildSiteStagedReceipt(run *ceremony.PartnerOnboardingRun, receipt ceremony.PartnerSiteReceipt) map[string]any {
	return map[string]any{
		"issuer": "site", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"site_id": strings.TrimSpace(receipt.SiteRef), "platform_hostname": strings.TrimSpace(receipt.PlatformHostname),
		"domain_receipts": siteDomainReceiptMaps(receipt.Domains),
	}
}

func buildSiteDomainReadinessReceipt(run *ceremony.PartnerOnboardingRun, receipt ceremony.PartnerSiteReceipt) map[string]any {
	platform := strings.TrimSpace(receipt.PlatformHostname)
	return map[string]any{
		"issuer": "site", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"platform_hostname": platform, "effective_hostname": platform,
		"domain_receipts": siteDomainReceiptMaps(receipt.Domains),
	}
}

func storedSiteDomainReadinessReceipt(run *ceremony.PartnerOnboardingRun) (map[string]any, bool) {
	receipt := readinessReceipt(run.Readiness, "site_staged")
	if len(receipt) == 0 {
		return nil, false
	}
	platform := valueText(receipt["platform_hostname"])
	rawDomains := receipt["domain_receipts"]
	objects := receiptObjects(rawDomains)
	if platform == "" && len(objects) == 0 {
		return nil, false
	}
	normalized := make([]any, 0, len(objects))
	for _, item := range objects {
		normalized = append(normalized, map[string]any{
			"hostname":            strings.ToLower(strings.TrimSuffix(valueText(item["hostname"]), ".")),
			"verification_status": valueText(item["verification_status"]),
			"routing_status":      valueText(item["routing_status"]),
			"tls_status":          valueText(item["tls_status"]),
		})
	}
	return map[string]any{
		"issuer": "site", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"platform_hostname": platform, "effective_hostname": platform,
		"domain_receipts": normalized,
	}, true
}

// ERPDomainReadiness is the evaluator's readiness result for the Auth-owned
// erp_domain_ready gate.
type ERPDomainReadiness struct {
	Ready          bool
	Hostname       string
	DomainReceipts []map[string]any
	Reason         string
}

// ERPDomainProbe polls the ERP domain readiness evidence. The default HTTP
// probe mirrors the legacy worker's HTTPS host probe; tests and deployments
// can inject a governed evidence probe instead.
type ERPDomainProbe interface {
	EvaluateERPDomain(context.Context, *ceremony.PartnerOnboardingRun) (ERPDomainReadiness, error)
}

// HTTPDomainProbe is the default HTTPS host probe for erp_domain_ready.
type HTTPDomainProbe struct {
	Client  *http.Client
	Timeout time.Duration
}

// NewHTTPDomainProbe builds a bounded HTTPS domain probe.
func NewHTTPDomainProbe(client *http.Client, timeout time.Duration) *HTTPDomainProbe {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &HTTPDomainProbe{Client: client, Timeout: timeout}
}

// EvaluateERPDomain probes the draft/control-plane ERP hostname over HTTPS.
// Transport failures return Ready=false with nil error so the worker keeps
// polling rather than terminally failing the run.
func (p *HTTPDomainProbe) EvaluateERPDomain(ctx context.Context, run *ceremony.PartnerOnboardingRun) (ERPDomainReadiness, error) {
	var result ERPDomainReadiness
	if run == nil {
		return result, nil
	}
	hostname := draftDomainHostname(run.Draft, "erp")
	if hostname == "" {
		authReceipt := readinessReceipt(run.Readiness, "auth_control_plane")
		hostname = firstNonEmptyText(
			valueText(authReceipt["customer_entry_hostname"]),
			valueText(authReceipt["erp_hostname"]),
		)
	}
	hostname = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(hostname), "."))
	if hostname == "" || strings.ContainsAny(hostname, "/:?# ") {
		return result, nil
	}
	callCtx := ctx
	var cancel context.CancelFunc
	if p.Timeout > 0 {
		callCtx, cancel = context.WithTimeout(ctx, p.Timeout)
		defer cancel()
	}
	request, err := http.NewRequestWithContext(callCtx, http.MethodGet, "https://"+hostname+"/", nil)
	if err != nil {
		return result, nil
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: p.Timeout}
	}
	response, err := client.Do(request)
	if err != nil {
		if ctx != nil && ctx.Err() != nil {
			return result, ctx.Err()
		}
		return result, nil
	}
	response.Body.Close()
	if !strings.EqualFold(response.Request.URL.Hostname(), hostname) {
		return result, nil
	}
	result.Ready = true
	result.Hostname = hostname
	result.DomainReceipts = []map[string]any{{
		"hostname": hostname, "verification_status": "verified",
		"routing_status": "ready", "tls_status": "ready",
	}}
	return result, nil
}

// actionERPDomain polls the optional ERP domain probe and records
// erp_domain_ready once ready.
func (w *Worker) actionERPDomain(ctx context.Context, run *ceremony.PartnerOnboardingRun, token string) (bool, *ceremony.PartnerOnboardingRun, error) {
	if gateReady(run.Readiness, "erp_domain_ready") {
		return false, run, nil
	}
	if valueText(run.Draft["onboarding_scope"]) == "marketing_site" {
		return false, run, nil
	}
	if !gateReady(run.Readiness, "auth_control_plane") {
		return false, run, nil
	}
	if w.domainProbe == nil {
		return false, run, nil
	}
	if err := w.ensureLease(ctx, run.ID, token); err != nil {
		return false, run, err
	}
	result, err := w.domainProbe.EvaluateERPDomain(ctx, run)
	if err != nil {
		return true, run, err
	}
	if !result.Ready {
		return false, run, nil
	}
	receiptMap, err := buildERPDomainReadinessReceipt(run, result, w.suffix())
	if err != nil {
		return true, run, Terminal(err)
	}
	updated, err := w.svc.RecordReadiness(ctx, run.ID, w.cfg.ActorID, "auth", ceremony.PartnerOnboardingReadinessRequest{
		ExpectedVersion: run.Version, Gate: "erp_domain_ready", Ready: true, Receipt: receiptMap,
	})
	if err != nil {
		return true, run, err
	}
	return true, updated, nil
}

func buildERPDomainReadinessReceipt(run *ceremony.PartnerOnboardingRun, result ERPDomainReadiness, suffix string) (map[string]any, error) {
	if run == nil {
		return nil, errors.New("run is required")
	}
	hostname := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(result.Hostname), "."))
	if hostname == "" {
		hostname = draftDomainHostname(run.Draft, "erp")
	}
	if hostname == "" {
		authReceipt := readinessReceipt(run.Readiness, "auth_control_plane")
		hostname = firstNonEmptyText(
			valueText(authReceipt["customer_entry_hostname"]),
			valueText(authReceipt["erp_hostname"]),
			valueText(authReceipt["platform_hostname"]),
		)
	}
	if hostname == "" {
		if base := ceremony.GeneratedPartnerBaseDomain(run.Draft, suffix); base != "" {
			hostname = "app." + base
		}
	}
	if hostname == "" {
		return nil, errors.New("ERP domain readiness lacks an effective hostname")
	}
	receipts := make([]any, 0, len(result.DomainReceipts))
	for _, item := range result.DomainReceipts {
		host := strings.ToLower(strings.TrimSuffix(valueText(item["hostname"]), "."))
		if host == "" {
			host = hostname
		}
		receipts = append(receipts, map[string]any{
			"hostname":            host,
			"verification_status": firstNonEmptyText(valueText(item["verification_status"]), "verified"),
			"routing_status":      firstNonEmptyText(valueText(item["routing_status"]), "ready"),
			"tls_status":          firstNonEmptyText(valueText(item["tls_status"]), "ready"),
		})
	}
	if len(receipts) == 0 {
		receipts = append(receipts, map[string]any{
			"hostname": hostname, "verification_status": "verified",
			"routing_status": "ready", "tls_status": "ready",
		})
	}
	return map[string]any{
		"issuer": "auth", "onboarding_ref": run.ID, "onboarding_digest": run.RequestDigest,
		"effective_hostname": hostname, "platform_hostname": hostname,
		"domain_receipts": receipts,
	}, nil
}
