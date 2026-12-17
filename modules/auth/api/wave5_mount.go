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
	"net/http"

	"github.com/irovee/starter-base/httpx"
)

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

	// Public partner entry and signup surface.
	h.MountPartnerEntry(mux, PartnerEntryHTTPOptions{
		Ceremony: h.ceremonyCfg,
		Issuer:   h.issuer,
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
	h.MountPartnerOnboarding(mux, PartnerOnboardingHTTPOptions{})
	h.MountPartnerContinuity(mux, PartnerOnboardingHTTPOptions{})

	// Platform admin shares /v1/platform-admin-invites with the generated
	// list route; use the same private-mux delegation pattern.
	platformAdminMux := http.NewServeMux()
	h.MountPlatformAdmin(platformAdminMux, PlatformAdminHTTPOptions{
		Ceremony:      h.ceremonyCfg,
		Issuer:        h.issuer,
		InviteBaseURL: h.issuer,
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
	h.MountTenantMember(mux, TenantMemberHTTPOptions{Ceremony: h.ceremonyCfg})
	h.MountTenantInvite(mux, TenantInviteHTTPOptions{
		Ceremony:      h.ceremonyCfg,
		Issuer:        h.issuer,
		InviteBaseURL: h.issuer,
	})
	h.MountTenantOnboarding(mux, TenantOnboardingHTTPOptions{})
	h.MountSupportDelegation(mux)
	h.MountModuleEntitlement(mux)
	h.MountModulePurge(mux)

	// Branding and tenant-domain surfaces. Optional asset/DNS/publisher
	// ports remain nil; dependent operations fail closed while routes mount.
	h.MountBranding(mux, BrandingHTTPOptions{})
	h.MountTenantDomain(mux, TenantDomainHTTPOptions{})
}
