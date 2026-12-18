package api

// Wave-5 route wiring for the OSS auth Handler.Routes() path. The wave-5
// handlers are plain net/http functions with explicit Mount* methods; this
// file composes them onto the shared mux without touching their authored
// files.
//
// Partner entry/admin services require a non-empty ceremony TokenSecret;
// their Mount* constructors skip registration when it is missing (fail
// closed, never a panic). Branding, tenant-domain, partner onboarding, and
// partner continuity routes mount unconditionally and fail closed on
// missing authentication claims or unconfigured optional provider ports.

import (
	"context"
	"net/http"
	"sync"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/evidence"
	"github.com/irovee/irovee/modules/auth/internal/notifier"
)

// Wave5MountOptions carries concrete provider adapters and partner
// participant clients wired into the wave-5 route mounts. Nil fields stay
// fail-closed; the partner signup gateway defaults to the in-process seam when
// nil.
type Wave5MountOptions struct {
	BrandingAssets       ceremony.BrandingAssetStore
	BrandingResolver     ceremony.BrandingDNSResolver
	BrandingPublisher    ceremony.BrandingPublisher
	TenantDomainResolver ceremony.TenantDomainResolver
	TenantDomainRegistry ceremony.TenantDomainRegistryPort
	PartnerSignupGateway ceremony.PartnerSignupGateway
	PartnerEntryNotifier ceremony.PartnerEntryNotifier
	PartnerBilling       ceremony.PartnerBillingParticipant
	PartnerSite          ceremony.PartnerSiteParticipant
	PartnerControlPlane  ceremony.PartnerControlPlaneProvisioner

	// Production notification adapters built from the notifier gateway.
	// Nil fields keep the route mounts on their no-op defaults.
	EmailVerificationNotifier notifier.EmailVerificationNotifier
	PasswordResetNotifier     notifier.PasswordResetNotifier
	MobileOTPNotifier         notifier.MobileOTPNotifier

	// Optional federation provider defaults and identity-connection resolvers
	// built from resolved runtime config. Nil fields keep MountFederation on
	// its default provider client and fail-closed identity-connection path.
	FederationProvider                 ceremony.FederationProviderPort
	FederationIdentityProviderResolver ceremony.FederationIdentityProviderResolver
	FederationSecretResolver           ceremony.FederationSecretResolver
	FederationRequireVerifiedEmail     *bool

	// Optional SAML/LDAP/SCIM protocol mounts. Zero options keep every
	// protocol disabled (fail-closed typed errors) while routes stay mounted.
	FederationProtocols FederationProtocolHTTPOptions
}

// wave5MountOptionsRegistry attaches resolved wave-5 options to a Handler
// without changing the generated Handler struct. Handlers are created once at
// boot and options are attached before Routes() is called.
var wave5MountOptionsRegistry sync.Map // map[*Handler]Wave5MountOptions

// WithWave5MountOptions attaches resolved provider/participant adapters to
// this handler's wave-5 mounts. Nil adapters remain fail-closed. Safe to call
// before Routes().
func (h *Handler) WithWave5MountOptions(opts Wave5MountOptions) *Handler {
	if h == nil {
		return h
	}
	wave5MountOptionsRegistry.Store(h, opts)
	return h
}

func (h *Handler) wave5MountOptions() Wave5MountOptions {
	if h == nil {
		return Wave5MountOptions{}
	}
	if raw, ok := wave5MountOptionsRegistry.Load(h); ok {
		if opts, ok := raw.(Wave5MountOptions); ok {
			return opts
		}
	}
	return Wave5MountOptions{}
}

// WithCORSOrigins overrides the exact-match static CORS origins used by
// Routes(). Origins are normalized by ceremony.CORSOriginPolicy; wildcards
// and malformed entries are discarded (never widened). Nil/empty clears the
// static allowlist while dynamic per-client origins may still apply.
func (h *Handler) WithCORSOrigins(origins []string) *Handler {
	if h == nil {
		return h
	}
	h.corsOrigins = append([]string(nil), origins...)
	return h
}

// wave5AuditAdapters wires durable audit hooks only when the canonical
// base.outbox schema has been provisioned (harness boot creates it). Without
// it, hooks stay nil so minimal test schemas keep their existing behavior.
func (h *Handler) wave5AuditAdapters() *evidence.Adapters {
	if h == nil || h.store == nil || h.store.Pool() == nil {
		return nil
	}
	var present bool
	if err := h.store.Pool().QueryRow(context.Background(),
		`SELECT to_regclass('base.outbox') IS NOT NULL`).Scan(&present); err != nil || !present {
		return nil
	}
	return evidence.NewAdapters(h.store.Pool())
}

func wave5HasClaims(r *http.Request) bool {
	if r == nil {
		return false
	}
	claims, ok := httpx.ClaimsFromContext(r.Context())
	return ok && claims != nil
}

// mountWave5 registers the wave-5 route groups on mux.
func (h *Handler) mountWave5(mux *http.ServeMux) {
	if h == nil || mux == nil {
		return
	}
	opts := h.wave5MountOptions()
	ev := h.wave5AuditAdapters()
	var partnerHook ceremony.PartnerLifecycleAuditHook
	var platformAdminAudit ceremony.PlatformAdminAuditHook
	var tenantMemberAudit ceremony.TenantMemberAuditHook
	var tenantInviteAudit ceremony.TenantInviteAuditHook
	var tenantOnboardingAudit ceremony.TenantOnboardingAuditHook
	if ev != nil {
		partnerHook = ev.PartnerLifecycle
		platformAdminAudit = ev.PlatformAdmin
		tenantMemberAudit = ev.TenantMember
		tenantInviteAudit = ev.TenantInvite
		tenantOnboardingAudit = ev.TenantOnboarding
	}

	// Public partner entry and signup surface.
	h.MountPartnerEntry(mux, PartnerEntryHTTPOptions{
		Ceremony: h.ceremonyCfg,
		Issuer:   h.issuer,
		Notifier: opts.PartnerEntryNotifier,
		Gateway:  opts.PartnerSignupGateway,
	})

	// Partner admin shares two exact paths with the generated list routes
	// (/v1/partners and /v1/partner-admin-invites). Registering the same
	// patterns twice on one ServeMux panics, so mount the wave-5 admin
	// surface on a private mux and expose it through delegating handlers.
	// Unauthenticated reads keep the generated list behavior; requests with
	// authenticated claims (and every write/subroute) reach the wave-5
	// partner admin handlers. When the ceremony token secret is absent the
	// admin mux stays empty and those paths fail closed (generated reads
	// still work; wave-5 writes/subroutes return 404).
	adminMux := http.NewServeMux()
	h.MountPartnerAdmin(adminMux, PartnerAdminHTTPOptions{
		Ceremony:      h.ceremonyCfg,
		InviteBaseURL: h.issuer,
		Audit:         partnerHook,
	})
	mux.HandleFunc("/v1/partners", func(w http.ResponseWriter, r *http.Request) {
		if wave5HasClaims(r) {
			adminMux.ServeHTTP(w, r)
			return
		}
		h.listPartners(w, r)
	})
	mux.Handle("/v1/partners/", adminMux)
	mux.HandleFunc("/v1/partner-admin-invites", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && !wave5HasClaims(r) {
			h.listPartnerAdminInvites(w, r)
			return
		}
		adminMux.ServeHTTP(w, r)
	})
	mux.Handle("/v1/partner-admin-invites/", adminMux)
	mux.Handle("/v1/partner-admins/", adminMux)

	// Partner onboarding drafts and internal customer continuity.
	h.MountPartnerOnboarding(mux, PartnerOnboardingHTTPOptions{
		AuditHook:    partnerHook,
		Billing:      opts.PartnerBilling,
		Site:         opts.PartnerSite,
		ControlPlane: opts.PartnerControlPlane,
	})
	h.MountPartnerContinuity(mux, PartnerOnboardingHTTPOptions{})

	// Platform admin shares /v1/platform-admin-invites with the generated
	// list route; use the same private-mux delegation pattern.
	platformAdminMux := http.NewServeMux()
	h.MountPlatformAdmin(platformAdminMux, PlatformAdminHTTPOptions{
		Ceremony:      h.ceremonyCfg,
		Issuer:        h.issuer,
		InviteBaseURL: h.issuer,
		Audit:         platformAdminAudit,
	})
	mux.HandleFunc("/v1/platform-admin-invites", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && !wave5HasClaims(r) {
			h.listPlatformAdminInvites(w, r)
			return
		}
		platformAdminMux.ServeHTTP(w, r)
	})
	mux.Handle("/v1/platform-admin-invites/", platformAdminMux)
	mux.Handle("/v1/platform-admins", platformAdminMux)
	mux.Handle("/v1/platform-admins/", platformAdminMux)

	// Tenant members, invites, onboarding basics, support delegation,
	// module entitlements, purge jobs, and tenant deletion requests.
	h.MountTenantMember(mux, TenantMemberHTTPOptions{Ceremony: h.ceremonyCfg, Audit: tenantMemberAudit})
	h.MountTenantInvite(mux, TenantInviteHTTPOptions{
		Ceremony:      h.ceremonyCfg,
		Issuer:        h.issuer,
		InviteBaseURL: h.issuer,
		Audit:         tenantInviteAudit,
	})
	h.MountTenantOnboarding(mux, TenantOnboardingHTTPOptions{Audit: tenantOnboardingAudit})
	emailVerificationNotifier := opts.EmailVerificationNotifier
	if emailVerificationNotifier == nil {
		emailVerificationNotifier = NoopEmailVerificationNotifier()
	}
	passwordResetNotifier := opts.PasswordResetNotifier
	if passwordResetNotifier == nil {
		passwordResetNotifier = NoopPasswordResetNotifier()
	}
	mobileOTPNotifier := opts.MobileOTPNotifier
	if mobileOTPNotifier == nil {
		mobileOTPNotifier = NoopMobileOTPNotifier()
	}
	h.MountEmailVerification(mux, EmailVerificationHandlerConfig{
		Ceremony: h.ceremonyCfg, Notifier: emailVerificationNotifier,
	})
	h.MountPasswordReset(mux, PasswordResetHandlerConfig{
		Ceremony: h.ceremonyCfg, Notifier: passwordResetNotifier,
	})
	h.MountMobileAuth(mux, MobileAuthHandlerConfig{
		Ceremony: h.ceremonyCfg, Notifier: mobileOTPNotifier,
	})
	h.MountSupportDelegation(mux)
	h.MountModuleEntitlement(mux)
	h.MountModulePurge(mux)

	// Branding and tenant-domain surfaces. Optional asset/DNS/publisher and
	// registry ports remain nil unless wired from resolved provider config;
	// dependent operations fail closed while routes mount.
	h.MountBranding(mux, BrandingHTTPOptions{
		Assets:    opts.BrandingAssets,
		Resolver:  opts.BrandingResolver,
		Publisher: opts.BrandingPublisher,
	})
	h.MountTenantDomain(mux, TenantDomainHTTPOptions{
		Resolver: opts.TenantDomainResolver,
		Registry: opts.TenantDomainRegistry,
	})
	// Federation login/start/callback are protocol-public ceremony routes;
	// provider and identity connection administration stays permission-wrapped
	// in MountIdentityConnection (auth.federation.* / auth.identity_connection.*).
	h.MountFederation(mux, FederationHTTPOptions{
		Ceremony:                 h.ceremonyCfg,
		Provider:                 opts.FederationProvider,
		IdentityProviderResolver: opts.FederationIdentityProviderResolver,
		SecretResolver:           opts.FederationSecretResolver,
		RequireVerifiedEmail:     opts.FederationRequireVerifiedEmail,
	})
	h.MountIdentityConnection(mux)
	h.MountFederationProtocols(mux, opts.FederationProtocols)
}
