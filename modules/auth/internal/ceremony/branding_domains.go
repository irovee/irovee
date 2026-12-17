package ceremony

// Wave-5 branding base-domain ownership workflow: create ownership
// challenge, rotate challenge, verify via DNS resolver port (TXT challenge
// hash, approved CNAME target, or approved address target), record DNS
// health, and resolve partner evidence. No network calls happen here; all
// lookups go through BrandingDNSResolver.

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/store"
)

var brandingBaseDomainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

type BrandingDomainVerificationPolicy struct {
	CNAMETargets   []string
	AddressTargets []string
}

type BrandingDomainOptions struct {
	Resolver BrandingDNSResolver
	Policy   BrandingDomainVerificationPolicy
	Now      func() time.Time
}

type BrandingDomainService struct {
	st       *store.Store
	verifier BrandingDNSResolver
	scopes   *BrandingService
	policy   BrandingDomainVerificationPolicy
	now      func() time.Time
}

func NewBrandingDomainService(st *store.Store, scopes *BrandingService, opts BrandingDomainOptions) *BrandingDomainService {
	if scopes == nil {
		scopes = NewBrandingService(st, BrandingOptions{Now: opts.Now})
	}
	svc := &BrandingDomainService{
		st: st, verifier: opts.Resolver, scopes: scopes,
		policy: normalizeBrandingDomainVerificationPolicy(opts.Policy),
		now:    opts.Now,
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc
}

func (s *BrandingDomainService) nowUTC() time.Time { return s.now().UTC() }

func (s *BrandingDomainService) scope(ctx context.Context, partnerID string) (BrandingScope, error) {
	var scope BrandingScope
	var err error
	if strings.TrimSpace(partnerID) != "" {
		scope, err = s.scopes.PartnerScope(ctx, partnerID)
	} else {
		scope, err = s.scopes.CurrentScope(ctx)
	}
	if err != nil {
		return BrandingScope{}, err
	}
	if scope.Type == BrandingScopeTenant {
		return BrandingScope{}, newBrandingError(BrandingErrorValidation, "auth.branding.base_domain_scope_invalid", "base domains are configured at platform, app, or partner scope", nil)
	}
	return scope, nil
}

func (s *BrandingDomainService) List(ctx context.Context, partnerID string) ([]BrandingBaseDomain, error) {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return nil, err
	}
	domains, err := s.st.ListBrandingBaseDomains(ctx, s.st.Pool(), scope.Type, scope.Ref)
	if err != nil {
		return nil, mapBrandingStoreError(err, "list branding base domains")
	}
	for i := range domains {
		s.decorate(&domains[i])
	}
	return domains, nil
}

func (s *BrandingDomainService) Create(ctx context.Context, partnerID, value string) (BrandingBaseDomain, error) {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	value = normalizeBrandingBaseDomain(value)
	if !brandingBaseDomainPattern.MatchString(value) {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorValidation, "auth.branding.invalid_base_domain", "base_domain must be a valid DNS name", nil)
	}
	rawTokenValue, err := rawToken()
	if err != nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.challenge_failed", "generate base-domain verification token", err)
	}
	challengeValue := "pebblemonk-verification=" + rawTokenValue
	digest := sha256.Sum256([]byte(challengeValue))
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	now := s.nowUTC()
	id, err := newV7(now)
	if err != nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.id_failed", "create branding base domain id", err)
	}
	domain, err := s.st.CreateBrandingBaseDomain(ctx, store.BrandingBaseDomainInput{
		ID: id, Scope: scope, BaseDomain: value,
		VerificationHash: hex.EncodeToString(digest[:]),
		ActorID:          strings.TrimSpace(claims.Subject), Now: now,
	})
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "create branding base domain")
	}
	domain.ChallengeValue = challengeValue
	s.decorate(domain)
	return *domain, nil
}

func (s *BrandingDomainService) RotateChallenge(ctx context.Context, partnerID, id, reason string) (BrandingBaseDomain, error) {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	id, reason = strings.TrimSpace(id), strings.TrimSpace(reason)
	if id == "" || reason == "" {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorValidation, "auth.branding.challenge_rotation_invalid", "domain id and rotation reason are required", nil)
	}
	rawTokenValue, err := rawToken()
	if err != nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.challenge_failed", "generate base-domain verification token", err)
	}
	challengeValue := "pebblemonk-verification=" + rawTokenValue
	digest := sha256.Sum256([]byte(challengeValue))
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	domain, err := s.st.RotateBrandingBaseDomainChallenge(ctx, store.BrandingBaseDomainChallengeRotationInput{
		Scope: scope, DomainID: id, VerificationHash: hex.EncodeToString(digest[:]),
		Reason: reason, ActorID: strings.TrimSpace(claims.Subject), Now: s.nowUTC(),
	})
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "rotate branding base-domain challenge")
	}
	domain.ChallengeValue = challengeValue
	s.decorate(domain)
	return *domain, nil
}

func (s *BrandingDomainService) Verify(ctx context.Context, partnerID, id string) (BrandingBaseDomain, error) {
	if s.verifier == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.resolver_unavailable", "DNS verifier is unavailable", nil)
	}
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	return s.VerifyForScope(ctx, scope, strings.TrimSpace(id), strings.TrimSpace(claims.Subject))
}

func (s *BrandingDomainService) VerifyForScope(ctx context.Context, scope BrandingScope, id, actorID string) (BrandingBaseDomain, error) {
	if s.verifier == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.resolver_unavailable", "DNS verifier is unavailable", nil)
	}
	domain, expectedHash, found, err := s.st.GetBrandingBaseDomainForVerification(ctx, s.st.Pool(), scope.Type, scope.Ref, strings.TrimSpace(id))
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "load branding base domain")
	}
	if !found || domain == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorNotFound, "auth.branding.base_domain_not_found", "branding base domain not found", nil)
	}
	method := s.domainVerificationMethod(ctx, *domain, expectedHash)
	if method == "" {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorConflict, "auth.branding.dns_challenge_missing", "DNS ownership record does not match an approved TXT, CNAME, A, or AAAA target", nil)
	}
	now := s.nowUTC()
	verified, markErr := s.st.MarkBrandingBaseDomainVerified(ctx, scope.Type, scope.Ref, domain.ID, actorID, now)
	if markErr != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(markErr, "verify branding base domain")
	}
	verified.VerificationMethod = method
	health, healthErr := s.st.RecordBrandingBaseDomainDNSHealth(ctx, scope.Type, scope.Ref, domain.ID,
		s.routingReady(ctx, domain.BaseDomain), 1, actorID, now)
	if healthErr != nil {
		return *verified, mapBrandingStoreError(healthErr, "record branding base domain health")
	}
	health.VerificationMethod = method
	s.decorate(health)
	return *health, nil
}

func (s *BrandingDomainService) decorate(domain *BrandingBaseDomain) {
	if domain == nil {
		return
	}
	if len(s.policy.CNAMETargets) > 0 {
		domain.RoutingTarget = s.policy.CNAMETargets[0]
	} else if len(s.policy.AddressTargets) > 0 {
		domain.RoutingTarget = s.policy.AddressTargets[0]
	}
}

func (s *BrandingDomainService) routingReady(ctx context.Context, baseDomain string) bool {
	if len(s.policy.CNAMETargets) == 0 && len(s.policy.AddressTargets) == 0 {
		return false
	}
	for _, hostname := range []string{
		baseDomain,
		"pebblemonk-routing-check." + baseDomain,
		"pebblemonk-routing-check.site." + baseDomain,
	} {
		if !s.routingNameReady(ctx, hostname) {
			return false
		}
	}
	return true
}

func (s *BrandingDomainService) routingNameReady(ctx context.Context, hostname string) bool {
	if len(s.policy.CNAMETargets) != 0 {
		actual, err := s.verifier.LookupCNAME(ctx, hostname)
		if err == nil && containsNormalizedDNSValue(s.policy.CNAMETargets, actual) {
			return true
		}
	}
	if len(s.policy.AddressTargets) != 0 {
		actual, err := s.verifier.LookupHost(ctx, hostname)
		return err == nil && intersectsNormalizedDNSValues(s.policy.AddressTargets, actual)
	}
	return false
}

func (s *BrandingDomainService) domainVerificationMethod(ctx context.Context, domain BrandingBaseDomain, expectedHash string) string {
	records, _ := s.verifier.LookupTXT(ctx, domain.ChallengeName)
	for _, record := range records {
		digest := sha256.Sum256([]byte(strings.TrimSpace(record)))
		candidate := hex.EncodeToString(digest[:])
		if subtle.ConstantTimeCompare([]byte(candidate), []byte(expectedHash)) == 1 {
			return "txt"
		}
	}
	if len(s.policy.CNAMETargets) != 0 {
		if actual, err := s.verifier.LookupCNAME(ctx, domain.BaseDomain); err == nil &&
			containsNormalizedDNSValue(s.policy.CNAMETargets, actual) {
			return "cname"
		}
	}
	if len(s.policy.AddressTargets) != 0 {
		if actual, err := s.verifier.LookupHost(ctx, domain.BaseDomain); err == nil &&
			intersectsNormalizedDNSValues(s.policy.AddressTargets, actual) {
			return "address"
		}
	}
	return ""
}

// ReconcileDNSHealth re-checks DNS ownership and routing health for one
// base domain, re-verifying when an ownership record matches and recording
// consecutive failures toward the suspension threshold.
func (s *BrandingDomainService) ReconcileDNSHealth(ctx context.Context, scope BrandingScope, id, actorID string, failureThreshold int) (BrandingBaseDomain, error) {
	if s.verifier == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorInternal, "auth.branding.resolver_unavailable", "DNS verifier is unavailable", nil)
	}
	domain, expectedHash, found, err := s.st.GetBrandingBaseDomainForVerification(ctx, s.st.Pool(), scope.Type, scope.Ref, strings.TrimSpace(id))
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "load branding base domain")
	}
	if !found || domain == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorNotFound, "auth.branding.base_domain_not_found", "branding base domain not found", nil)
	}
	now := s.nowUTC()
	method := s.domainVerificationMethod(ctx, *domain, expectedHash)
	if method != "" && domain.Status != "verified" {
		if _, markErr := s.st.MarkBrandingBaseDomainVerified(ctx, scope.Type, scope.Ref, domain.ID, actorID, now); markErr != nil {
			return BrandingBaseDomain{}, mapBrandingStoreError(markErr, "verify branding base domain")
		}
	}
	health, healthErr := s.st.RecordBrandingBaseDomainDNSHealth(ctx, scope.Type, scope.Ref, domain.ID,
		method != "" && s.routingReady(ctx, domain.BaseDomain), failureThreshold, actorID, now)
	if healthErr != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(healthErr, "record branding base domain health")
	}
	if method != "" {
		health.VerificationMethod = method
	}
	s.decorate(health)
	return *health, nil
}

// VerifiedEvidence returns one verified, wildcard-ready base domain owned by
// the partner scope.
func (s *BrandingDomainService) VerifiedEvidence(ctx context.Context, partnerID, evidenceRef string) (BrandingBaseDomain, error) {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	domains, err := s.st.ListBrandingBaseDomains(ctx, s.st.Pool(), scope.Type, scope.Ref)
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "list branding base domains")
	}
	evidenceRef = strings.TrimSpace(evidenceRef)
	for _, domain := range domains {
		if domain.ID == evidenceRef && domain.Status == "verified" && domain.WildcardReady && domain.VerifiedAt != nil {
			s.decorate(&domain)
			return domain, nil
		}
	}
	return BrandingBaseDomain{}, newBrandingError(BrandingErrorNotFound, "auth.branding.evidence_not_found", "verified partner branding domain evidence not found", nil)
}

// ResolveVerifiedEvidence returns the single verified partner-owned base
// domain covering hostname (exact base domain or any subdomain). Multiple
// covering verified domains fail closed as ambiguous.
func (s *BrandingDomainService) ResolveVerifiedEvidence(ctx context.Context, partnerID, hostname string) (BrandingBaseDomain, error) {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return BrandingBaseDomain{}, err
	}
	hostname = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(hostname)), ".")
	if hostname == "" {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorValidation, "auth.branding.hostname_required", "hostname is required", nil)
	}
	domains, err := s.st.ListBrandingBaseDomains(ctx, s.st.Pool(), scope.Type, scope.Ref)
	if err != nil {
		return BrandingBaseDomain{}, mapBrandingStoreError(err, "list branding base domains")
	}
	var matched *BrandingBaseDomain
	for i := range domains {
		domain := &domains[i]
		base := normalizeBrandingBaseDomain(domain.BaseDomain)
		if domain.Status != "verified" || !domain.WildcardReady || domain.VerifiedAt == nil ||
			(hostname != base && !strings.HasSuffix(hostname, "."+base)) {
			continue
		}
		if matched != nil {
			return BrandingBaseDomain{}, newBrandingError(BrandingErrorConflict, "auth.branding.evidence_ambiguous", "multiple verified partner domains cover hostname", nil)
		}
		copyDomain := *domain
		matched = &copyDomain
	}
	if matched == nil {
		return BrandingBaseDomain{}, newBrandingError(BrandingErrorNotFound, "auth.branding.evidence_not_found", "verified partner branding domain evidence not found", nil)
	}
	s.decorate(matched)
	return *matched, nil
}

func (s *BrandingDomainService) Disable(ctx context.Context, partnerID, id string) error {
	scope, err := s.scope(ctx, partnerID)
	if err != nil {
		return err
	}
	claims, err := brandingClaimsFromContext(ctx)
	if err != nil {
		return err
	}
	if err := s.st.DisableBrandingBaseDomain(ctx, scope.Type, scope.Ref, strings.TrimSpace(id),
		strings.TrimSpace(claims.Subject), s.nowUTC()); err != nil {
		return mapBrandingStoreError(err, "disable branding base domain")
	}
	return nil
}

func normalizeBrandingDomainVerificationPolicy(policy BrandingDomainVerificationPolicy) BrandingDomainVerificationPolicy {
	out := BrandingDomainVerificationPolicy{
		CNAMETargets:   append([]string(nil), policy.CNAMETargets...),
		AddressTargets: append([]string(nil), policy.AddressTargets...),
	}
	for i := range out.CNAMETargets {
		out.CNAMETargets[i] = normalizeBrandingBaseDomain(out.CNAMETargets[i])
	}
	for i := range out.AddressTargets {
		out.AddressTargets[i] = strings.TrimSpace(strings.ToLower(out.AddressTargets[i]))
	}
	return out
}

func containsNormalizedDNSValue(expected []string, actual string) bool {
	actual = normalizeBrandingBaseDomain(actual)
	if actual == "" {
		return false
	}
	for _, value := range expected {
		if value != "" && value == actual {
			return true
		}
	}
	return false
}

func intersectsNormalizedDNSValues(expected, actual []string) bool {
	for _, value := range actual {
		if containsNormalizedDNSValue(expected, value) {
			return true
		}
	}
	return false
}

func normalizeBrandingBaseDomain(value string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".")
}

// BrandingDomainReconciler reconciles base-domain DNS health in batches.
type BrandingDomainReconciler struct {
	st               *store.Store
	service          *BrandingDomainService
	PollEvery        time.Duration
	BatchSize        int
	FailureThreshold int
}

func NewBrandingDomainReconciler(st *store.Store, service *BrandingDomainService, pollEvery time.Duration, batchSize int) *BrandingDomainReconciler {
	if pollEvery <= 0 {
		pollEvery = 30 * time.Second
	}
	if batchSize <= 0 || batchSize > 500 {
		batchSize = 100
	}
	return &BrandingDomainReconciler{st: st, service: service, PollEvery: pollEvery, BatchSize: batchSize, FailureThreshold: 3}
}

func (r *BrandingDomainReconciler) ReconcileOnce(ctx context.Context) error {
	claims, err := r.st.ListBrandingBaseDomainReconcileClaims(ctx, r.st.Pool(), r.BatchSize)
	if err != nil {
		return err
	}
	var joined error
	threshold := r.FailureThreshold
	if threshold < 1 {
		threshold = 3
	}
	for _, claim := range claims {
		if _, err := r.service.ReconcileDNSHealth(ctx, claim.Scope, claim.Domain.ID, "branding-domain-reconciler", threshold); err != nil {
			joined = errors.Join(joined, err)
		}
	}
	return joined
}
