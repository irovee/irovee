package main

import "github.com/irovee/starter-base/resource"

// moduleAPIExtension returns module-specific API hook configuration for the
// generator templates. Only Auth carries extension hooks today; every other
// module gets the zero value and therefore byte-identical stock output.
//
// Auth api.gen.go is generator-owned: the generated list routes remain the
// source of truth, while route mount hooks and the outermost permission/CORS
// middleware composition are preserved here across regeneration.
func moduleAPIExtension(module, tier string) resource.APIExtension {
	if module != "auth" {
		return resource.APIExtension{}
	}
	if tier == "ee" {
		return authEEAPIExtension()
	}
	return authOSSAPIExtension()
}

// moduleExtension returns module-specific module.gen.go hook configuration.
// Auth resolves ceremony/wave-5 runtime configuration during construction;
// stock modules keep default wiring.
func moduleExtension(module string) resource.ModuleExtension {
	if module != "auth" {
		return resource.ModuleExtension{}
	}
	return authModuleExtension()
}

const authOSSHandlerBlock = `// Handler serves the pilot read endpoints plus the wave-2/3 auth
// surfaces (JWKS, OAuth/OIDC, MFA, WebAuthn, hosted login).
type Handler struct {
	store       *store.Store
	ceremonyCfg ceremony.Config
	webAuthnCfg ceremony.WebAuthnConfig
	issuer      string
	corsOrigins []string
}

// New returns the module HTTP handler with zero ceremony/WebAuthn config:
// every route is mounted, and secret-dependent handlers fail closed until
// NewWithConfig supplies runtime configuration.
func New(s *store.Store) *Handler {
	return NewWithConfig(s, ceremony.Config{}, ceremony.WebAuthnConfig{})
}

// NewWithConfig returns the module HTTP handler with resolved runtime
// ceremony and WebAuthn configuration. Routes always mount the full
// wave-2/3 surface; missing secrets or relying-party settings stay
// fail-closed in the handlers that depend on them.
func NewWithConfig(s *store.Store, cfg ceremony.Config, webAuthn ceremony.WebAuthnConfig, issuer ...string) *Handler {
	h := &Handler{
		store: s, ceremonyCfg: cfg, webAuthnCfg: webAuthn,
		corsOrigins: append([]string(nil), webAuthn.RPOrigins...),
	}
	if len(issuer) > 0 {
		h.issuer = issuer[0]
	}
	return h
}`

func authOSSAPIExtension() resource.APIExtension {
	return resource.APIExtension{
		ExtraImportsBefore: []string{
			"\"github.com/irovee/irovee/modules/auth/internal/ceremony\"",
		},
		HandlerBlock: authOSSHandlerBlock,
		RoutesCommentExtra: []string{
			"// Wave-2/3/5 mounts below are the minimal wiring added to the generated",
			"// list routes; handlers live in jwks.go, oauth.go, mfa_handlers.go,",
			"// webauthn_handlers.go, hostedlogin.go, partner_*.go, branding.go,",
			"// tenantdomain.go, and wave5_mount.go. CORS headers are applied by the",
			"// middleware wrapper (exact-match origins; MountCORS preflight catch-all",
			"// is intentionally not registered on the shared mux).",
			"// Every generated list route below must have an explicit entry in",
			"// generatedListRoutePermissions (route_permissions.go); new Auth resources",
			"// must add their permission mapping before shipping.",
		},
		RouteReplacements: map[string]string{
			"/v1/partners":               authOSSPartnersRouteComment,
			"/v1/partner-admin-invites":  "",
			"/v1/platform-admin-invites": authOSSPlatformAdminInvitesRouteComment,
		},
		AfterRoutes:      authOSSAfterRoutes,
		RouteReturnBlock: `return h.CORSMiddleware(CORSHTTPOptions{StaticOrigins: h.corsOrigins})(mux)`,
	}
}

const authOSSPartnersRouteComment = `// /v1/partners and /v1/partner-admin-invites are mounted by
// mountWave5 below, which delegates to the generated list handlers
// for unauthenticated reads and to the wave-5 partner admin handlers
// when authenticated claims are present (no duplicate pattern panic).`

const authOSSPlatformAdminInvitesRouteComment = `// /v1/platform-admin-invites is mounted by mountWave5 below: generated
// list behavior for unauthenticated reads, wave-5 admin handlers with
// authenticated claims (no duplicate pattern panic).`

const authOSSAfterRoutes = `// Wave-2/3 auth surface (hand-written mounts; emergency hosted-login
// policy stays disabled by default via zero HostedLoginHTTPOptions).
h.MountWave2(mux)
h.MountOAuth(mux, h.ceremonyCfg, h.issuer)
h.MountMFA(mux, MFAHandlerConfig{Ceremony: h.ceremonyCfg})
h.MountWebAuthn(mux, WebAuthnHandlerConfig{Ceremony: h.ceremonyCfg, WebAuthn: h.webAuthnCfg})
h.MountHostedLogin(mux, HostedLoginHTTPOptions{Ceremony: h.ceremonyCfg})
h.mountWave5(mux)`

const authEEHandlerBlock = `// Handler serves the scoped read endpoints. Same paths and
// envelopes as the OSS API; scope comes from edge-set context.
type Handler struct {
	store   *Store
	oss     *ossapi.Handler
	authCfg authroot.RuntimeAuthConfig
}

// NewHandler returns the EE HTTP handler over the scoped store.
// (New is the Store constructor; Go has no overloading.)
func NewHandler(s *Store) *Handler {
	return NewHandlerWithAuthConfig(s, authroot.RuntimeAuthConfig{})
}

// NewHandlerWithAuthConfig returns the EE HTTP handler with resolved
// auth runtime configuration for the mounted wave-2/3 OSS routes.
func NewHandlerWithAuthConfig(s *Store, cfg authroot.RuntimeAuthConfig) *Handler {
	return &Handler{
		store:   s,
		oss:     ossapi.NewWithConfig(s.Inner(), cfg.Ceremony, cfg.WebAuthn, cfg.Issuer),
		authCfg: cfg,
	}
}`

const authEEBeforeRouteMounts = `var wave5 *http.ServeMux
if h.oss != nil {
	h.oss.MountWave2(mux)
	h.oss.MountOAuth(mux, h.authCfg.Ceremony, h.authCfg.Issuer)
	h.oss.MountMFA(mux, ossapi.MFAHandlerConfig{Ceremony: h.authCfg.Ceremony})
	h.oss.MountWebAuthn(mux, ossapi.WebAuthnHandlerConfig{Ceremony: h.authCfg.Ceremony, WebAuthn: h.authCfg.WebAuthn})
	h.oss.MountHostedLogin(mux, ossapi.HostedLoginHTTPOptions{Ceremony: h.authCfg.Ceremony})
	wave5 = h.mountWave5()
}`

const authEERouteReturnBlock = `var handler http.Handler = mux
if wave5 != nil {
	handler = wave5Overlay{base: mux, wave5: wave5}
	handler = h.oss.CORSMiddleware(ossapi.CORSHTTPOptions{StaticOrigins: h.authCfg.CORSOrigins})(handler)
}
return handler`

const authEEExtraTopLevelCode = `// mountWave5 registers the wave-5 partner, branding, and tenant-domain
// handlers on a dedicated mux. Rendered separately from the scoped list mux
// because MountPartnerAdmin owns exact paths (/v1/partners,
// /v1/partner-admin-invites) that also carry generated scoped list routes;
// wave5Overlay resolves those overlaps without a ServeMux pattern panic.
func (h *Handler) mountWave5() *http.ServeMux {
	mux := http.NewServeMux()
	wave5Opts, err := authroot.BuildWave5MountOptions(h.authCfg)
	if err != nil {
		// Config loading validates provider settings; configs constructed
		// manually that fail construction stay fail-closed with nil adapters
		// while routes remain mounted.
		wave5Opts = ossapi.Wave5MountOptions{}
	}
	h.oss.MountPartnerEntry(mux, ossapi.PartnerEntryHTTPOptions{
		Ceremony: h.authCfg.Ceremony,
		Issuer:   h.authCfg.Issuer,
		Notifier: wave5Opts.PartnerEntryNotifier,
		Gateway:  wave5Opts.PartnerSignupGateway,
	})
	h.oss.MountPartnerAdmin(mux, ossapi.PartnerAdminHTTPOptions{
		Ceremony:      h.authCfg.Ceremony,
		InviteBaseURL: h.authCfg.Issuer,
	})
	h.oss.MountPartnerOnboarding(mux, ossapi.PartnerOnboardingHTTPOptions{
		Billing:      wave5Opts.PartnerBilling,
		Site:         wave5Opts.PartnerSite,
		ControlPlane: wave5Opts.PartnerControlPlane,
	})
	h.oss.MountPartnerContinuity(mux, ossapi.PartnerOnboardingHTTPOptions{})
	h.oss.MountPlatformAdmin(mux, ossapi.PlatformAdminHTTPOptions{
		Ceremony:      h.authCfg.Ceremony,
		Issuer:        h.authCfg.Issuer,
		InviteBaseURL: h.authCfg.Issuer,
	})
	h.oss.MountTenantMember(mux, ossapi.TenantMemberHTTPOptions{Ceremony: h.authCfg.Ceremony})
	h.oss.MountTenantInvite(mux, ossapi.TenantInviteHTTPOptions{
		Ceremony:      h.authCfg.Ceremony,
		Issuer:        h.authCfg.Issuer,
		InviteBaseURL: h.authCfg.Issuer,
	})
	h.oss.MountTenantOnboarding(mux, ossapi.TenantOnboardingHTTPOptions{})
	h.oss.MountSupportDelegation(mux)
	h.oss.MountModuleEntitlement(mux)
	h.oss.MountModulePurge(mux)
	h.oss.MountBranding(mux, ossapi.BrandingHTTPOptions{
		Assets:    wave5Opts.BrandingAssets,
		Resolver:  wave5Opts.BrandingResolver,
		Publisher: wave5Opts.BrandingPublisher,
	})
	h.oss.MountTenantDomain(mux, ossapi.TenantDomainHTTPOptions{
		Resolver: wave5Opts.TenantDomainResolver,
		Registry: wave5Opts.TenantDomainRegistry,
	})
	h.oss.MountFederation(mux, ossapi.FederationHTTPOptions{
		Ceremony:                 h.authCfg.Ceremony,
		Provider:                 wave5Opts.FederationProvider,
		IdentityProviderResolver: wave5Opts.FederationIdentityProviderResolver,
		SecretResolver:           wave5Opts.FederationSecretResolver,
		RequireVerifiedEmail:     wave5Opts.FederationRequireVerifiedEmail,
	})
	h.oss.MountIdentityConnection(mux)
	h.oss.MountFederationProtocols(mux, wave5Opts.FederationProtocols)
	emailVerificationNotifier := wave5Opts.EmailVerificationNotifier
	if emailVerificationNotifier == nil {
		emailVerificationNotifier = ossapi.NoopEmailVerificationNotifier()
	}
	passwordResetNotifier := wave5Opts.PasswordResetNotifier
	if passwordResetNotifier == nil {
		passwordResetNotifier = ossapi.NoopPasswordResetNotifier()
	}
	mobileOTPNotifier := wave5Opts.MobileOTPNotifier
	if mobileOTPNotifier == nil {
		mobileOTPNotifier = ossapi.NoopMobileOTPNotifier()
	}
	h.oss.MountEmailVerification(mux, ossapi.EmailVerificationHandlerConfig{
		Ceremony: h.authCfg.Ceremony, Notifier: emailVerificationNotifier,
	})
	h.oss.MountPasswordReset(mux, ossapi.PasswordResetHandlerConfig{
		Ceremony: h.authCfg.Ceremony, Notifier: passwordResetNotifier,
	})
	h.oss.MountMobileAuth(mux, ossapi.MobileAuthHandlerConfig{
		Ceremony: h.authCfg.Ceremony, Notifier: mobileOTPNotifier,
	})
	return mux
}

// wave5Overlay dispatches to the wave-5 mux when it owns the path, falling
// back to the scoped list mux otherwise. Where both match an exact path,
// wave-5 wins for non-GET methods and for authenticated subject-bearing
// claims; plain tenant-scoped reads keep the generated list behavior.
type wave5Overlay struct {
	base  *http.ServeMux
	wave5 *http.ServeMux
}

func (o wave5Overlay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	_, basePattern := o.base.Handler(r)
	_, wavePattern := o.wave5.Handler(r)
	// Dispatch through the selected mux's ServeHTTP (not the handler returned
	// by Handler) so ServeMux sets request path values and pattern state for
	// parameterized wave-5 routes such as /v1/public/branding/assets/{id}.
	switch {
	case wavePattern == "":
		o.base.ServeHTTP(w, r)
	case basePattern == "":
		o.wave5.ServeHTTP(w, r)
	case preferWave5Overlap(r):
		o.wave5.ServeHTTP(w, r)
	default:
		o.base.ServeHTTP(w, r)
	}
}

func preferWave5Overlap(r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return true
	}
	claims, ok := osshttpx.ClaimsFromContext(r.Context())
	return ok && claims != nil && strings.TrimSpace(claims.Subject) != ""
}`

func authEEAPIExtension() resource.APIExtension {
	return resource.APIExtension{
		StdExtraImports: []string{"\"strings\""},
		ExtraImportsBefore: []string{
			"authroot \"github.com/irovee/irovee/modules/auth\"",
		},
		ExtraImportsAfter: []string{
			"osshttpx \"github.com/irovee/starter-base/httpx\"",
		},
		HandlerBlock:      authEEHandlerBlock,
		BeforeRouteMounts: authEEBeforeRouteMounts,
		RouteReturnBlock:  authEERouteReturnBlock,
		ExtraTopLevelCode: authEEExtraTopLevelCode,
	}
}

const authModuleNewAfterDDL = `runtimeCfg, err := LoadRuntimeAuthConfig()
if err != nil {
	return nil, err
}
wave5Opts, err := BuildWave5MountOptions(runtimeCfg)
if err != nil {
	return nil, fmt.Errorf("auth providers: %w", err)
}
s := store.New(pool)
return &Module{
	store: s,
	api: api.NewWithConfig(s, runtimeCfg.Ceremony, runtimeCfg.WebAuthn, runtimeCfg.Issuer).
		WithCORSOrigins(runtimeCfg.CORSOrigins).
		WithWave5MountOptions(wave5Opts),
}, nil`

func authModuleExtension() resource.ModuleExtension {
	return resource.ModuleExtension{
		StdExtraImports: []string{"\"fmt\""},
		NewAfterDDL:     authModuleNewAfterDDL,
	}
}
