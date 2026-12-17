package ceremony

// OAuth2 authorization-code issuance with PKCE. Ports the carried
// reference Authorize behavior onto the pilot stores:
//
//   - response_type must be "code";
//   - redirect_uri matches the client allowlist exactly (CSV + active
//     client_redirect_uris rows), never by prefix or wildcard;
//   - require_pkce clients must present a challenge and only S256 is
//     accepted (plain was rejected by the reference and schema);
//   - scope is narrowed to the client's currently allowed scopes
//     (explicit client_scopes override default_scopes, exact tokens);
//   - openid requires a nonce; audience is resolved against client
//     settings with the client default;
//   - identity/tenant/app/realm context comes from the authenticated
//     token context (params), never from OAuth request fields; missing
//     or mismatched application/tenant membership fails closed;
//   - the authorization code stores only its legacy-compatible SHA-256
//     hex hash and expires per client AuthorizationCodeLifetimeSeconds
//     (default 5 minutes, matching the carried AuthCodeTTL).

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// AuthorizeParams carries OAuth request parameters plus the trusted
// authenticated principal/context resolved from token context.
type AuthorizeParams struct {
	ResponseType        string
	ClientID            string
	RedirectURI         string
	Scope               string
	State               string
	Nonce               string
	CodeChallenge       string
	CodeChallengeMethod string
	Audience            string

	// Trusted token-context fields (never populated from OAuth request
	// body/query parameters).
	AccountID               string
	TenantID                string
	RealmID                 string
	ApplicationID           string
	ContextType             string
	MembershipID            string
	ApplicationMembershipID string
}

// AuthorizeResult is the authorization response: the redirect URI with
// code/state plus the minted raw code (shown once).
type AuthorizeResult struct {
	RedirectURI string
	Code        string
}

const defaultAuthorizationCodeTTL = 5 * time.Minute

// Authorize validates an authorization request and stores a one-time
// authorization code inside tx.
func Authorize(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params AuthorizeParams, now time.Time) (AuthorizeResult, error) {
	cfg = cfg.withDefaults()
	if err := GuardOAuthTx(tx); err != nil {
		return AuthorizeResult{}, oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(params.ResponseType) != "code" {
		return AuthorizeResult{}, oauthErr("unsupported_response_type", "unsupported response_type")
	}
	params.ClientID = strings.TrimSpace(params.ClientID)
	params.RedirectURI = strings.TrimSpace(params.RedirectURI)
	if params.ClientID == "" || params.RedirectURI == "" {
		return AuthorizeResult{}, oauthErr("invalid_request", "client_id and redirect_uri are required")
	}
	params.AccountID = strings.TrimSpace(params.AccountID)
	if params.AccountID == "" {
		return AuthorizeResult{}, oauthErr("invalid_token", "authenticated user is required")
	}

	clientRec, err := LookupOAuthClient(ctx, st, tx, params.ClientID)
	if err != nil {
		return AuthorizeResult{}, err
	}
	if err := ensureClientUsable(clientRec); err != nil {
		return AuthorizeResult{}, err
	}
	redirects, err := st.ListClientRedirectURIs(ctx, tx, clientRec.ApplicationID, clientRec.ID)
	if err != nil {
		return AuthorizeResult{}, oauthErr("server_error", "redirect uri lookup failed")
	}
	if !RedirectAllowedExact(clientRec.RedirectUris, redirects, params.RedirectURI) {
		return AuthorizeResult{}, oauthErr("invalid_request", "redirect_uri not allowed")
	}
	if clientRec.RequirePkce && strings.TrimSpace(params.CodeChallenge) == "" {
		return AuthorizeResult{}, oauthErr("invalid_request", "code_challenge is required")
	}
	if err := ValidateCodeChallengeMethod(params.CodeChallengeMethod); err != nil {
		return AuthorizeResult{}, err
	}
	scope, err := ClientScopeForRequest(ctx, st, tx, clientRec, params.Scope)
	if err != nil {
		return AuthorizeResult{}, err
	}
	if includesScope(scope, "openid") && strings.TrimSpace(params.Nonce) == "" {
		return AuthorizeResult{}, oauthErr("invalid_request", "nonce is required for openid scope")
	}
	audience, err := ResolveAudience(ctx, st, tx, clientRec, params.Audience, true)
	if err != nil {
		return AuthorizeResult{}, err
	}
	app, err := st.LookupOAuthApplication(ctx, tx, clientRec.ApplicationID)
	if err != nil {
		return AuthorizeResult{}, oauthErr("server_error", "application lookup failed")
	}
	if app == nil || !strings.EqualFold(app.Status, "active") ||
		(app.RealmStatus != "" && !strings.EqualFold(app.RealmStatus, "active")) {
		return AuthorizeResult{}, oauthErr("unauthorized_client", "client application is not active")
	}
	if params.ApplicationID != "" && params.ApplicationID != app.ID {
		return AuthorizeResult{}, oauthErr("access_denied", "authorization context application mismatch")
	}
	if params.RealmID != "" && params.RealmID != app.RealmID {
		return AuthorizeResult{}, oauthErr("access_denied", "authorization context realm mismatch")
	}

	contextType := strings.ToLower(strings.TrimSpace(params.ContextType))
	if contextType == "" {
		if strings.TrimSpace(params.TenantID) != "" {
			contextType = "tenant"
		} else {
			contextType = "app"
		}
	}
	var tenantID, membershipID, applicationMembershipID string
	switch contextType {
	case "app":
		if strings.TrimSpace(params.TenantID) != "" {
			return AuthorizeResult{}, oauthErr("access_denied", "app context must not carry a tenant")
		}
		appMembership, err := st.LookupActiveApplicationMembershipID(ctx, tx, app.ID, params.AccountID, now)
		if err != nil {
			return AuthorizeResult{}, oauthErr("server_error", "application membership lookup failed")
		}
		if appMembership == "" {
			return AuthorizeResult{}, oauthErr("access_denied", "active application membership is required")
		}
		if params.ApplicationMembershipID != "" && params.ApplicationMembershipID != appMembership {
			return AuthorizeResult{}, oauthErr("access_denied", "application membership mismatch")
		}
		applicationMembershipID = appMembership
	case "tenant":
		tenantID = strings.TrimSpace(params.TenantID)
		if tenantID == "" {
			return AuthorizeResult{}, oauthErr("access_denied", "tenant context is required")
		}
		tenantRec, err := st.LookupOAuthTenant(ctx, tx, tenantID)
		if err != nil {
			return AuthorizeResult{}, oauthErr("server_error", "tenant lookup failed")
		}
		if tenantRec == nil || !tenantRec.Active || tenantRec.Deleted || tenantRec.AppID != app.ID {
			return AuthorizeResult{}, oauthErr("access_denied", "tenant context is unavailable")
		}
		membership, err := st.LookupActiveTenantMembershipID(ctx, tx, tenantID, params.AccountID, now)
		if err != nil {
			return AuthorizeResult{}, oauthErr("server_error", "tenant membership lookup failed")
		}
		if membership == "" {
			return AuthorizeResult{}, oauthErr("access_denied", "active tenant membership is required")
		}
		if params.MembershipID != "" && params.MembershipID != membership {
			return AuthorizeResult{}, oauthErr("access_denied", "tenant membership mismatch")
		}
		membershipID = membership
	default:
		return AuthorizeResult{}, oauthErr("access_denied", "authorization context is not interactive")
	}

	codeRaw, err := randomHexToken(32)
	if err != nil {
		return AuthorizeResult{}, oauthErr("server_error", "generate authorization code")
	}
	codeID, err := newV7(now)
	if err != nil {
		return AuthorizeResult{}, oauthErr("server_error", "generate authorization code id")
	}
	ttl := cfg.AuthCodeTTL
	if clientRec.AuthorizationCodeLifetimeSeconds > 0 {
		ttl = time.Duration(clientRec.AuthorizationCodeLifetimeSeconds) * time.Second
	}
	expiresAt := now.Add(ttl)
	if err := st.InsertOAuthAuthorizationCode(ctx, tx, store.OAuthAuthorizationCode{
		ID: codeID, TenantID: tenantID, ClientID: clientRec.ID,
		CodeHash: HashOAuthToken(codeRaw), RedirectURI: params.RedirectURI,
		Scope: scope, Nonce: strings.TrimSpace(params.Nonce),
		CodeChallenge:       strings.TrimSpace(params.CodeChallenge),
		CodeChallengeMethod: "S256",
		ExpiresAt:           expiresAt, Audience: audience,
		RealmID: app.RealmID, ApplicationID: app.ID, AccountID: params.AccountID,
		ContextType: contextType, MembershipID: membershipID,
		ApplicationMembershipID: applicationMembershipID,
		CreatedBy:               params.AccountID, UpdatedBy: params.AccountID, Now: now,
	}); err != nil {
		return AuthorizeResult{}, oauthErr("server_error", "store authorization code")
	}
	redirect, err := AppendAuthCodeRedirect(params.RedirectURI, codeRaw, params.State)
	if err != nil {
		return AuthorizeResult{}, oauthErr("invalid_request", "redirect_uri is invalid")
	}
	return AuthorizeResult{RedirectURI: redirect, Code: codeRaw}, nil
}
