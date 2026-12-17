package ceremony

// Wave-3c hosted-login multi-context routing: resolve the login
// context (app, tenant, partner, platform, delegated, emergency) from
// the request host/domain, app identity, client, and tenant binding,
// then issue a session bound to that resolved authority with its
// assurance level and authentication methods.
//
// Rules (fail closed):
//   - Domain lookup is exact-match and active-only. Unknown hosts,
//     conflicting matches across sources, and multiple tenants or
//     partners for one host are rejected. There is no suffix/wildcard
//     matching and no header/payload tenant authority: tenant is
//     derived only from the resolved host binding, the authenticated
//     account's live membership, or a grant stored for that tenant.
//   - app/tenant contexts require the live membership/binding rows
//     from the reference model. tenant context additionally requires
//     an active client_tenant_bindings chain.
//   - delegated context requires an existing active support
//     delegation grant belonging to the resolved tenant and an active
//     partner membership for the authenticated account; the session
//     is linked in support_delegated_sessions.
//   - emergency context is disabled unless the explicit policy flag,
//     exact host allowlist, and exact account allowlist all match. It
//     records a security_events audit row and caps session lifetime.
//   - assurance_level (aal1/aal2/aal3) and auth_methods round-trip
//     into sessions.auth_methods as {"methods":[...]} (the generated
//     session scan expects a JSON object).

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	refreshtokendef "github.com/irovee/irovee/modules/auth/domain/refreshtoken"
	sessiondef "github.com/irovee/irovee/modules/auth/domain/session"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	HostedLoginContextApp             = "app"
	HostedLoginContextTenant          = "tenant"
	HostedLoginContextPartner         = "partner"
	HostedLoginContextPlatform        = "platform"
	HostedLoginContextDelegated       = "delegated"
	HostedLoginContextDelegatedTenant = "delegated_tenant"
	HostedLoginContextEmergency       = "emergency"
)

var (
	ErrHostedLoginHostUnknown                   = errors.New("ceremony: hosted login host is unknown")
	ErrHostedLoginHostAmbiguous                 = errors.New("ceremony: hosted login host resolves ambiguously")
	ErrHostedLoginContextInvalid                = errors.New("ceremony: hosted login context_type is invalid")
	ErrHostedLoginClientInvalid                 = errors.New("ceremony: hosted login client is not valid for application")
	ErrHostedLoginApplicationMembershipRequired = errors.New("ceremony: active application membership is required")
	ErrHostedLoginTenantRequired                = errors.New("ceremony: hosted login host does not resolve a tenant")
	ErrHostedLoginTenantBindingMismatch         = errors.New("ceremony: client is not bound to the resolved tenant")
	ErrHostedLoginMembershipRequired            = errors.New("ceremony: active tenant membership is required")
	ErrHostedLoginPartnerUnavailable            = errors.New("ceremony: hosted login partner is unavailable")
	ErrHostedLoginPartnerMembershipRequired     = errors.New("ceremony: active partner membership is required")
	ErrHostedLoginPlatformMembershipRequired    = errors.New("ceremony: active platform membership is required")
	ErrHostedLoginGrantRequired                 = errors.New("ceremony: support delegation grant is required")
	ErrHostedLoginGrantInvalid                  = errors.New("ceremony: support delegation grant is inactive, expired, or not for the resolved tenant")
	ErrHostedLoginEmergencyDisabled             = errors.New("ceremony: emergency hosted login is disabled")
	ErrHostedLoginEmergencyDenied               = errors.New("ceremony: emergency hosted login is not allowlisted")
	ErrHostedLoginInvalidAssurance              = errors.New("ceremony: assurance level is invalid")
)

// HostedLoginEmergencyPolicy is the explicit break-glass gate. All of
// Enabled, an exact host allowlist entry, and an exact account
// allowlist entry must match; an empty allowlist fails closed.
type HostedLoginEmergencyPolicy struct {
	Enabled         bool
	AllowedHosts    []string
	AllowedAccounts []string
	SessionTTL      time.Duration
}

// HostedLoginOptions carries request-independent policy for hosted
// login context resolution/issuance.
type HostedLoginOptions struct {
	Emergency HostedLoginEmergencyPolicy
}

// HostedLoginParams carries routing hints and authenticated-subject
// input. Host and client_id are routing selectors; AccountID is the
// already-authenticated subject. Tenant is never accepted here.
type HostedLoginParams struct {
	Host              string
	AccountID         string
	RequestedContext  string
	ClientID          string
	DelegationGrantID string
	AssuranceLevel    string
	AuthMethods       []string
	IPAddress         string
	UserAgent         string
}

// HostedLoginContext is the resolved authority binding. ContextType is
// the canonical value stored on the session (delegated maps to
// delegated_tenant); RequestedContextType is the normalized input.
type HostedLoginContext struct {
	ContextType             string
	RequestedContextType    string
	Host                    string
	DomainSource            string
	ApplicationID           string
	RealmID                 string
	AppSlug                 string
	TenantID                string
	TenantSlug              string
	MembershipID            string
	ApplicationMembershipID string
	PartnerID               string
	PartnerSlug             string
	ClientID                string
	DelegationGrantID       string
}

// HostedLoginIssued is the session/refresh pair plus its resolved
// context and auditable binding facts.
type HostedLoginIssued struct {
	Context                HostedLoginContext
	Pair                   IssuedPair
	AssuranceLevel         string
	AuthMethods            []string
	DelegatedSessionLinked bool
	EmergencyAuditRecorded bool
}

func normalizeHostedLoginHost(raw string) (string, error) {
	host := strings.ToLower(strings.TrimSpace(raw))
	if host == "" || strings.ContainsAny(host, "/:@?#\\ \t\r\n*") ||
		strings.HasPrefix(host, ".") || strings.HasSuffix(host, ".") || strings.Contains(host, "..") {
		return "", ErrHostedLoginHostUnknown
	}
	return host, nil
}

func normalizeHostedLoginContextType(raw string) (requested, stored string, err error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", HostedLoginContextApp:
		return HostedLoginContextApp, HostedLoginContextApp, nil
	case HostedLoginContextTenant:
		return HostedLoginContextTenant, HostedLoginContextTenant, nil
	case HostedLoginContextPartner:
		return HostedLoginContextPartner, HostedLoginContextPartner, nil
	case HostedLoginContextPlatform:
		return HostedLoginContextPlatform, HostedLoginContextPlatform, nil
	case HostedLoginContextDelegated, HostedLoginContextDelegatedTenant, "delegated_partner":
		return HostedLoginContextDelegated, HostedLoginContextDelegatedTenant, nil
	case HostedLoginContextEmergency:
		return HostedLoginContextEmergency, HostedLoginContextEmergency, nil
	default:
		return "", "", ErrHostedLoginContextInvalid
	}
}

func hostedLoginBindingPriority(source, requested string) int {
	switch source {
	case "app_identity_domain":
		if requested == HostedLoginContextTenant || requested == HostedLoginContextDelegated {
			return 2
		}
		return 1
	case "tenant_domain":
		if requested == HostedLoginContextTenant || requested == HostedLoginContextDelegated {
			return 1
		}
		return 2
	case "partner_entry":
		return 3
	case "redirect_uri":
		return 4
	default:
		return 5
	}
}

func mergeHostedLoginBindings(host, requested string, bindings []store.HostedLoginDomainBinding) (store.HostedLoginDomainBinding, error) {
	if len(bindings) == 0 {
		return store.HostedLoginDomainBinding{}, ErrHostedLoginHostUnknown
	}
	appID, tenantID, partnerID := "", "", ""
	partnerConflict := false
	for _, b := range bindings {
		if b.ApplicationID != "" {
			if appID != "" && appID != b.ApplicationID {
				return store.HostedLoginDomainBinding{}, ErrHostedLoginHostAmbiguous
			}
			appID = b.ApplicationID
		}
		if b.TenantID != "" {
			if tenantID != "" && tenantID != b.TenantID {
				return store.HostedLoginDomainBinding{}, ErrHostedLoginHostAmbiguous
			}
			tenantID = b.TenantID
		}
		if b.PartnerID != "" {
			if partnerID != "" && partnerID != b.PartnerID {
				partnerConflict = true
			}
			partnerID = b.PartnerID
		}
	}
	if requested == HostedLoginContextPartner && partnerConflict {
		return store.HostedLoginDomainBinding{}, ErrHostedLoginHostAmbiguous
	}

	ordered := append([]store.HostedLoginDomainBinding(nil), bindings...)
	for i := 1; i < len(ordered); i++ {
		for j := i; j > 0 && hostedLoginBindingPriority(ordered[j].Source, requested) < hostedLoginBindingPriority(ordered[j-1].Source, requested); j-- {
			ordered[j], ordered[j-1] = ordered[j-1], ordered[j]
		}
	}
	merged := ordered[0]
	merged.Host = host
	clientID := ""
	for _, b := range ordered {
		if merged.Hostname == "" {
			merged.Hostname = b.Hostname
		}
		if merged.SurfaceKey == "" {
			merged.SurfaceKey = b.SurfaceKey
		}
		if merged.DomainType == "" {
			merged.DomainType = b.DomainType
		}
		if merged.SiteKey == "" {
			merged.SiteKey = b.SiteKey
		}
		if !merged.IsPrimary {
			merged.IsPrimary = b.IsPrimary
		}
		if merged.ApplicationID == "" {
			merged.ApplicationID = b.ApplicationID
		}
		if merged.RealmID == "" {
			merged.RealmID = b.RealmID
		}
		if merged.AppSlug == "" {
			merged.AppSlug = b.AppSlug
		}
		if merged.WorkspaceMode == "" {
			merged.WorkspaceMode = b.WorkspaceMode
		}
		if merged.DefaultTenantID == "" {
			merged.DefaultTenantID = b.DefaultTenantID
		}
		if merged.TenantID == "" {
			merged.TenantID = b.TenantID
		}
		if merged.TenantSlug == "" {
			merged.TenantSlug = b.TenantSlug
		}
		if merged.PartnerID == "" {
			merged.PartnerID = b.PartnerID
		}
		if merged.PartnerSlug == "" {
			merged.PartnerSlug = b.PartnerSlug
		}
		if merged.PartnerStatus == "" {
			merged.PartnerStatus = b.PartnerStatus
		}
		if merged.PartnerName == "" {
			merged.PartnerName = b.PartnerName
		}
		if b.ClientID != "" {
			if clientID != "" && clientID != b.ClientID {
				return store.HostedLoginDomainBinding{}, ErrHostedLoginHostAmbiguous
			}
			clientID = b.ClientID
		}
	}
	merged.ClientID = clientID
	return merged, nil
}

func hostedLoginEmergencyAllowed(policy HostedLoginEmergencyPolicy, host, accountID string) bool {
	if !policy.Enabled || len(policy.AllowedHosts) == 0 || len(policy.AllowedAccounts) == 0 {
		return false
	}
	hostAllowed := false
	for _, allowed := range policy.AllowedHosts {
		if strings.ToLower(strings.TrimSpace(allowed)) == host {
			hostAllowed = true
			break
		}
	}
	accountAllowed := false
	for _, allowed := range policy.AllowedAccounts {
		if strings.TrimSpace(allowed) == accountID {
			accountAllowed = true
			break
		}
	}
	return hostAllowed && accountAllowed
}

func normalizeHostedLoginAssurance(raw string) (string, error) {
	level := strings.ToLower(strings.TrimSpace(raw))
	if level == "" {
		return "aal1", nil
	}
	switch level {
	case "aal1", "aal2", "aal3":
		return level, nil
	default:
		return "", ErrHostedLoginInvalidAssurance
	}
}

func normalizeHostedLoginAuthMethods(raw []string) []string {
	out := make([]string, 0, len(raw))
	seen := map[string]bool{}
	for _, item := range raw {
		method := strings.ToLower(strings.TrimSpace(item))
		if method == "" || seen[method] {
			continue
		}
		seen[method] = true
		out = append(out, method)
	}
	if len(out) == 0 {
		return []string{"pwd"}
	}
	return out
}

// ResolveHostedLoginContext resolves the request host and requested
// context_type to an authority binding for the authenticated account.
// Unknown/ambiguous hosts and unmet authority requirements fail closed.
func ResolveHostedLoginContext(ctx context.Context, st *store.Store, tx pgx.Tx, params HostedLoginParams, opts HostedLoginOptions, now time.Time) (HostedLoginContext, error) {
	if st == nil || tx == nil {
		return HostedLoginContext{}, errors.New("ceremony: store and transaction are required")
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	host, err := normalizeHostedLoginHost(params.Host)
	if err != nil {
		return HostedLoginContext{}, err
	}
	accountID := strings.TrimSpace(params.AccountID)
	if accountID == "" {
		return HostedLoginContext{}, errors.New("ceremony: authenticated account is required")
	}
	requested, storedType, err := normalizeHostedLoginContextType(params.RequestedContext)
	if err != nil {
		return HostedLoginContext{}, err
	}

	appBindings, err := st.HostedLoginAppIdentityDomainBindings(ctx, tx, host)
	if err != nil {
		return HostedLoginContext{}, err
	}
	tenantBindings, err := st.HostedLoginTenantDomainBindings(ctx, tx, host)
	if err != nil {
		return HostedLoginContext{}, err
	}
	redirectBindings, err := st.HostedLoginRedirectHostAppBindings(ctx, tx, host)
	if err != nil {
		return HostedLoginContext{}, err
	}
	all := make([]store.HostedLoginDomainBinding, 0, len(appBindings)+len(tenantBindings)+len(redirectBindings))
	all = append(all, appBindings...)
	all = append(all, tenantBindings...)
	all = append(all, redirectBindings...)
	if len(all) == 0 {
		partnerBindings, err := st.HostedLoginPartnerEntryBindings(ctx, tx, host)
		if err != nil {
			return HostedLoginContext{}, err
		}
		all = append(all, partnerBindings...)
	}
	if len(all) == 0 {
		return HostedLoginContext{}, ErrHostedLoginHostUnknown
	}
	merged, err := mergeHostedLoginBindings(host, requested, all)
	if err != nil {
		return HostedLoginContext{}, err
	}
	if merged.ApplicationID == "" || merged.RealmID == "" {
		return HostedLoginContext{}, ErrHostedLoginHostUnknown
	}

	clientID := strings.TrimSpace(params.ClientID)
	if clientID != "" {
		ok, err := st.HostedLoginValidateClient(ctx, tx, merged.ApplicationID, clientID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginClientInvalid
		}
	} else {
		clientID = strings.TrimSpace(merged.ClientID)
		if clientID == "" {
			clientID, err = st.HostedLoginDefaultClientID(ctx, tx, merged.ApplicationID)
			if err != nil {
				return HostedLoginContext{}, err
			}
		}
		if clientID == "" {
			return HostedLoginContext{}, ErrHostedLoginClientInvalid
		}
		ok, err := st.HostedLoginValidateClient(ctx, tx, merged.ApplicationID, clientID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginClientInvalid
		}
	}

	resolved := HostedLoginContext{
		ContextType:          storedType,
		RequestedContextType: requested,
		Host:                 host,
		DomainSource:         merged.Source,
		ApplicationID:        merged.ApplicationID,
		RealmID:              merged.RealmID,
		AppSlug:              merged.AppSlug,
		TenantID:             merged.TenantID,
		TenantSlug:           merged.TenantSlug,
		PartnerID:            merged.PartnerID,
		PartnerSlug:          merged.PartnerSlug,
		ClientID:             clientID,
	}

	switch requested {
	case HostedLoginContextApp:
		membershipID, ok, err := st.HostedLoginApplicationMembershipID(ctx, tx, resolved.ApplicationID, accountID, now)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginApplicationMembershipRequired
		}
		resolved.TenantID = ""
		resolved.TenantSlug = ""
		resolved.MembershipID = ""
		resolved.ApplicationMembershipID = membershipID
		resolved.PartnerID = ""
		resolved.PartnerSlug = ""

	case HostedLoginContextTenant:
		if strings.TrimSpace(resolved.TenantID) == "" {
			return HostedLoginContext{}, ErrHostedLoginTenantRequired
		}
		bound, err := st.HostedLoginHasActiveClientTenantBinding(ctx, tx, resolved.ApplicationID, resolved.ClientID, resolved.TenantID, now)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !bound {
			return HostedLoginContext{}, ErrHostedLoginTenantBindingMismatch
		}
		membershipID, ok, err := st.HostedLoginTenantMembershipID(ctx, tx, resolved.TenantID, accountID, now)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginMembershipRequired
		}
		resolved.MembershipID = membershipID
		resolved.ApplicationMembershipID = ""
		resolved.PartnerID = ""
		resolved.PartnerSlug = ""

	case HostedLoginContextPartner:
		if strings.TrimSpace(resolved.PartnerID) == "" || merged.PartnerStatus != "active" {
			return HostedLoginContext{}, ErrHostedLoginPartnerUnavailable
		}
		ok, err := st.HostedLoginHasActivePartnerMembership(ctx, tx, resolved.PartnerID, accountID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginPartnerMembershipRequired
		}
		resolved.TenantID = ""
		resolved.TenantSlug = ""
		resolved.MembershipID = ""
		resolved.ApplicationMembershipID = ""

	case HostedLoginContextPlatform:
		ok, err := st.HostedLoginHasActivePlatformMembership(ctx, tx, accountID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginPlatformMembershipRequired
		}
		resolved.TenantID = ""
		resolved.TenantSlug = ""
		resolved.MembershipID = ""
		resolved.ApplicationMembershipID = ""
		resolved.PartnerID = ""
		resolved.PartnerSlug = ""

	case HostedLoginContextDelegated:
		if strings.TrimSpace(resolved.TenantID) == "" {
			return HostedLoginContext{}, ErrHostedLoginTenantRequired
		}
		bound, err := st.HostedLoginHasActiveClientTenantBinding(ctx, tx, resolved.ApplicationID, resolved.ClientID, resolved.TenantID, now)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !bound {
			return HostedLoginContext{}, ErrHostedLoginTenantBindingMismatch
		}
		grantID := strings.TrimSpace(params.DelegationGrantID)
		if grantID == "" {
			return HostedLoginContext{}, ErrHostedLoginGrantRequired
		}
		grant, err := st.HostedLoginSupportGrantForUpdate(ctx, tx, grantID, resolved.TenantID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if grant == nil || grant.Status != "active" || grant.RevokedAt != nil ||
			!now.Before(grant.ExpiresAt) || len(grant.Permissions) == 0 ||
			grant.PartnerStatus != "active" {
			return HostedLoginContext{}, ErrHostedLoginGrantInvalid
		}
		ok, err := st.HostedLoginHasActivePartnerMembership(ctx, tx, grant.PartnerID, accountID)
		if err != nil {
			return HostedLoginContext{}, err
		}
		if !ok {
			return HostedLoginContext{}, ErrHostedLoginPartnerMembershipRequired
		}
		resolved.PartnerID = grant.PartnerID
		resolved.PartnerSlug = grant.PartnerSlug
		resolved.MembershipID = ""
		resolved.ApplicationMembershipID = ""
		resolved.DelegationGrantID = grant.ID

	case HostedLoginContextEmergency:
		if !opts.Emergency.Enabled {
			return HostedLoginContext{}, ErrHostedLoginEmergencyDisabled
		}
		if !hostedLoginEmergencyAllowed(opts.Emergency, host, accountID) {
			return HostedLoginContext{}, ErrHostedLoginEmergencyDenied
		}
		resolved.MembershipID = ""
		resolved.ApplicationMembershipID = ""
	}
	return resolved, nil
}

func hostedLoginEmergencySessionTTL(policy HostedLoginEmergencyPolicy, configured time.Duration) time.Duration {
	const maxEmergencyTTL = 2 * time.Minute
	ttl := policy.SessionTTL
	if ttl <= 0 || ttl > maxEmergencyTTL {
		ttl = maxEmergencyTTL
	}
	if configured > 0 && configured < ttl {
		return configured
	}
	return ttl
}

// IssueHostedLoginSession issues a session + refresh pair bound to the
// resolved context. Delegated sessions are linked to their grant in
// support_delegated_sessions; emergency sessions record an audit
// security event and carry a capped lifetime. Writes stay inside tx.
func IssueHostedLoginSession(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, resolved HostedLoginContext, params HostedLoginParams, opts HostedLoginOptions, now time.Time) (HostedLoginIssued, error) {
	if st == nil || tx == nil {
		return HostedLoginIssued{}, errors.New("ceremony: store and transaction are required")
	}
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return HostedLoginIssued{}, ErrMisconfigured
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	accountID := strings.TrimSpace(params.AccountID)
	if accountID == "" || resolved.ApplicationID == "" || resolved.RealmID == "" || resolved.ClientID == "" {
		return HostedLoginIssued{}, errors.New("ceremony: hosted login context binding is incomplete")
	}
	if resolved.ContextType == "" {
		resolved.ContextType = HostedLoginContextApp
	}
	switch resolved.ContextType {
	case HostedLoginContextApp:
		if resolved.ApplicationMembershipID == "" {
			return HostedLoginIssued{}, ErrHostedLoginApplicationMembershipRequired
		}
	case HostedLoginContextTenant, HostedLoginContextDelegatedTenant:
		if resolved.TenantID == "" {
			return HostedLoginIssued{}, ErrHostedLoginTenantRequired
		}
	case HostedLoginContextPartner:
		if resolved.PartnerID == "" {
			return HostedLoginIssued{}, ErrHostedLoginPartnerUnavailable
		}
	case HostedLoginContextPlatform:
	case HostedLoginContextEmergency:
		if !opts.Emergency.Enabled {
			return HostedLoginIssued{}, ErrHostedLoginEmergencyDisabled
		}
		host, err := normalizeHostedLoginHost(resolved.Host)
		if err != nil {
			return HostedLoginIssued{}, err
		}
		if !hostedLoginEmergencyAllowed(opts.Emergency, host, accountID) {
			return HostedLoginIssued{}, ErrHostedLoginEmergencyDenied
		}
	default:
		return HostedLoginIssued{}, ErrHostedLoginContextInvalid
	}

	assurance, err := normalizeHostedLoginAssurance(params.AssuranceLevel)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	authMethods := normalizeHostedLoginAuthMethods(params.AuthMethods)

	ttl := cfg.SessionTTL
	refreshTTL := cfg.RefreshTTL
	if resolved.ContextType == HostedLoginContextEmergency {
		ttl = hostedLoginEmergencySessionTTL(opts.Emergency, ttl)
		refreshTTL = ttl
	}

	sessionRaw, err := rawToken()
	if err != nil {
		return HostedLoginIssued{}, err
	}
	refreshRaw, err := rawToken()
	if err != nil {
		return HostedLoginIssued{}, err
	}
	sessionHash, err := tokenDigest(cfg.TokenSecret, "session", sessionRaw)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	refreshHash, err := tokenDigest(cfg.TokenSecret, "refresh", refreshRaw)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	sessionID, err := newV7(now)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	refreshID, err := newV7(now)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	familyID, err := newV7(now)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	expiresAt := now.Add(ttl)
	sess := &sessiondef.Session{
		ID: sessionID, TenantID: resolved.TenantID, UserID: accountID,
		ClientID: resolved.ClientID, IpAddress: params.IPAddress, UserAgent: params.UserAgent,
		ExpiresAt: expiresAt, SessionHash: sessionHash, Status: "active",
		Amr: map[string]any{}, CredentialsVersion: 1, AccountID: accountID,
		ApplicationID: resolved.ApplicationID, AssuranceLevel: assurance,
		AuthMethods: map[string]any{"methods": authMethods}, AuthTime: now,
		ContextType: resolved.ContextType, LastSeenAt: now, RealmID: resolved.RealmID,
		MembershipID:            resolved.MembershipID,
		ApplicationMembershipID: resolved.ApplicationMembershipID,
	}
	if err := st.CreateSessions(ctx, tx, sess); err != nil {
		return HostedLoginIssued{}, err
	}
	createdSess, err := st.LookupSessionByHash(ctx, tx, sessionHash)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	if createdSess == nil {
		return HostedLoginIssued{}, ErrTokenUnknown
	}

	refresh := &refreshtokendef.RefreshToken{
		ID: refreshID, TenantID: resolved.TenantID, ClientID: resolved.ClientID,
		TokenHash: refreshHash, ExpiresAt: now.Add(refreshTTL), SubjectType: "user",
		RefreshFamilyID: familyID, Status: "active", IssuedAt: now, Generation: 0,
		AccountID: accountID, ApplicationID: resolved.ApplicationID,
		AssuranceLevel: assurance, AuthorizationVersion: 1,
		ContextType: resolved.ContextType, MembershipID: resolved.MembershipID,
		ApplicationMembershipID: resolved.ApplicationMembershipID,
		RealmID:                 resolved.RealmID, SessionID: createdSess.ID,
	}
	if err := st.CreateRefreshTokens(ctx, tx, refresh); err != nil {
		return HostedLoginIssued{}, err
	}
	createdRefresh, err := st.LookupRefreshTokenByHash(ctx, tx, refreshHash)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	if createdRefresh == nil {
		return HostedLoginIssued{}, ErrTokenUnknown
	}

	issued := HostedLoginIssued{
		Context: resolved,
		Pair: IssuedPair{
			SessionToken: sessionRaw, SessionID: createdSess.ID,
			RefreshToken: refreshRaw, RefreshID: createdRefresh.ID, ExpiresAt: expiresAt,
		},
		AssuranceLevel: assurance,
		AuthMethods:    authMethods,
	}

	if resolved.ContextType == HostedLoginContextDelegatedTenant {
		if strings.TrimSpace(resolved.DelegationGrantID) == "" {
			return HostedLoginIssued{}, ErrHostedLoginGrantRequired
		}
		linked, err := st.HostedLoginLinkSupportDelegatedSession(ctx, tx, resolved.DelegationGrantID, createdSess.ID, resolved.TenantID, now)
		if err != nil {
			return HostedLoginIssued{}, err
		}
		if !linked {
			return HostedLoginIssued{}, ErrHostedLoginGrantInvalid
		}
		issued.DelegatedSessionLinked = true
	}
	if resolved.ContextType == HostedLoginContextEmergency {
		auditTenant := resolved.TenantID
		if auditTenant == "" {
			auditTenant = resolved.ApplicationID
		}
		if err := RecordSecurityEvent(ctx, st, tx, SecurityEventParams{
			TenantID:  auditTenant,
			EventType: "hosted_login.emergency_session_issued",
			UserID:    accountID,
			ClientID:  resolved.ClientID,
			SessionID: createdSess.ID,
			RiskLevel: "high",
			Decision:  "allow",
			ReasonCodes: []string{
				"emergency_context",
			},
			Metadata: map[string]any{
				"context_type":                  HostedLoginContextEmergency,
				"host":                          resolved.Host,
				"application_id":                resolved.ApplicationID,
				"tenant_id":                     resolved.TenantID,
				"assurance_level":               assurance,
				"auth_methods":                  authMethods,
				"emergency_session_ttl_seconds": ttl.Seconds(),
			},
		}, now); err != nil {
			return HostedLoginIssued{}, err
		}
		issued.EmergencyAuditRecorded = true
	}
	return issued, nil
}

// CreateHostedLoginSession resolves the context and issues its bound
// session/refresh pair in one transaction (all-or-nothing).
func CreateHostedLoginSession(ctx context.Context, st *store.Store, cfg Config, params HostedLoginParams, opts HostedLoginOptions, now time.Time) (HostedLoginIssued, error) {
	if st == nil || st.Pool() == nil {
		return HostedLoginIssued{}, errors.New("ceremony: store is required")
	}
	tx, err := st.Pool().Begin(ctx)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	resolved, err := ResolveHostedLoginContext(ctx, st, tx, params, opts, now)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	issued, err := IssueHostedLoginSession(ctx, st, tx, cfg, resolved, params, opts, now)
	if err != nil {
		return HostedLoginIssued{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return HostedLoginIssued{}, err
	}
	committed = true
	return issued, nil
}
