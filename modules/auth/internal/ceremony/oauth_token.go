package ceremony

// OAuth2 token endpoint ceremonies: authorization_code exchange (with
// PKCE S256 and consume-once semantics), refresh_token grant delegated
// to the wave-2 RefreshSessionToken rotation (no duplicate rotation
// logic), and device_code grant dispatch. Client authentication covers
// both client_secret_basic and client_secret_post; client secret
// verification uses the wave-2 $argon2id-secret$ profile.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	clientdef "github.com/irovee/irovee/modules/auth/domain/client"
	"github.com/irovee/irovee/modules/auth/store"
)

// OAuthTokenRequest is the token endpoint request shape (form or JSON).
type OAuthTokenRequest struct {
	GrantType    string
	ClientID     string
	ClientSecret string
	Code         string
	RedirectURI  string
	CodeVerifier string
	RefreshToken string
	DeviceCode   string
	Scope        string
	Audience     string
}

// OAuthTokenResponse is the OAuth token wire response.
type OAuthTokenResponse struct {
	AccessToken  string
	RefreshToken string
	IDToken      string
	TokenType    string
	ExpiresIn    int
	Scope        string
}

const deviceCodeGrantType = "urn:ietf:params:oauth:grant-type:device_code"

// HandleOAuthToken dispatches the supported token grants.
func HandleOAuthToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, req OAuthTokenRequest, now time.Time) (OAuthTokenResponse, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", err.Error())
	}
	switch strings.TrimSpace(req.GrantType) {
	case "authorization_code":
		return ExchangeAuthorizationCode(ctx, st, tx, cfg, req, now)
	case "refresh_token":
		return RefreshOAuthToken(ctx, st, tx, cfg, req, now)
	case deviceCodeGrantType:
		return DeviceCodeGrant(ctx, st, tx, cfg, req, now)
	case "client_credentials", "password":
		return OAuthTokenResponse{}, oauthErr("unsupported_grant_type", "unsupported grant_type")
	default:
		return OAuthTokenResponse{}, oauthErr("unsupported_grant_type", "unsupported grant_type")
	}
}

// Token is an alias for HandleOAuthToken matching the carried usecase
// naming.
func Token(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, req OAuthTokenRequest, now time.Time) (OAuthTokenResponse, error) {
	return HandleOAuthToken(ctx, st, tx, cfg, req, now)
}

// ExchangeAuthorizationCode redeems a one-time authorization code:
//
//   - client authentication (confidential secret required);
//   - code hash lookup (legacy SHA-256 hex) with row lock;
//   - expiry, client binding, exact redirect_uri match;
//   - PKCE S256 verification when a challenge was recorded;
//   - current client scope re-validation (narrowing denies invalid_scope);
//   - context membership re-validation (fail closed);
//   - atomic consume-once (a second exchange fails invalid_grant);
//   - wave-2 session+refresh issuance (refresh token carries the
//     granted scope/audience so rotation never widens or loses it).
func ExchangeAuthorizationCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, req OAuthTokenRequest, now time.Time) (OAuthTokenResponse, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", err.Error())
	}
	long := func(v string) string { return strings.TrimSpace(v) }
	if long(req.Code) == "" || long(req.ClientID) == "" || long(req.RedirectURI) == "" {
		return OAuthTokenResponse{}, oauthErr("invalid_request", "code, client_id, and redirect_uri are required")
	}
	clientRec, err := LookupOAuthClient(ctx, st, tx, req.ClientID)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	if err := AuthenticateOAuthClient(ctx, st, tx, clientRec, req.ClientSecret, now); err != nil {
		return OAuthTokenResponse{}, err
	}
	codeRec, err := st.LookupOAuthAuthorizationCodeByHash(ctx, tx, HashOAuthToken(req.Code), true)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "authorization code lookup failed")
	}
	if codeRec == nil {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "invalid authorization code")
	}
	if codeRec.ConsumedAt != nil {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code already used")
	}
	if !codeRec.ExpiresAt.After(now) {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code expired")
	}
	if codeRec.ClientID != clientRec.ID {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code client mismatch")
	}
	if codeRec.RedirectUri != req.RedirectURI {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "redirect_uri mismatch")
	}
	if codeRec.CodeChallenge != "" {
		if err := VerifyPKCE(codeRec.CodeChallenge, codeRec.CodeChallengeMethod, req.CodeVerifier); err != nil {
			return OAuthTokenResponse{}, err
		}
	}
	if codeRec.ApplicationID != clientRec.ApplicationID {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code application mismatch")
	}
	scope, err := ClientScopeForRequest(ctx, st, tx, clientRec, codeRec.Scope)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	switch codeRec.ContextType {
	case "app":
		if codeRec.TenantID != "" || codeRec.MembershipID != "" || codeRec.ApplicationMembershipID == "" {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code application context is invalid")
		}
		current, err := st.LookupActiveApplicationMembershipID(ctx, tx, codeRec.ApplicationID, codeRec.AccountID, now)
		if err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "application membership lookup failed")
		}
		if current == "" || current != codeRec.ApplicationMembershipID {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code application membership changed")
		}
	case "tenant":
		if codeRec.TenantID == "" || codeRec.MembershipID == "" || codeRec.ApplicationMembershipID != "" {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code tenant context is invalid")
		}
		current, err := st.LookupActiveTenantMembershipID(ctx, tx, codeRec.TenantID, codeRec.AccountID, now)
		if err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "tenant membership lookup failed")
		}
		if current == "" || current != codeRec.MembershipID {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code tenant membership changed")
		}
	default:
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code context is invalid")
	}
	consumed, err := st.ConsumeOAuthAuthorizationCode(ctx, tx, codeRec.ID, now)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "consume authorization code")
	}
	if !consumed {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "authorization code already used")
	}
	resp, err := issueOAuthSession(ctx, st, tx, cfg, clientRec, SessionParams{
		AccountID: codeRec.AccountID, ApplicationID: codeRec.ApplicationID,
		RealmID: codeRec.RealmID, TenantID: codeRec.TenantID, UserID: codeRec.AccountID,
		ClientID: clientRec.ID, ContextType: codeRec.ContextType,
		AssuranceLevel: "aal1", AuthMethods: []string{"authorization_code"},
	}, scope, codeRec.Audience, now)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	return resp, nil
}

// RefreshOAuthToken handles grant_type=refresh_token: authenticate the
// client, validate ownership and current client scope, delegate the
// consume+rotate+reuse-detection to wave-2 RefreshSessionToken, and
// apply requested scope narrowing to the rotated token without ever
// widening access.
func RefreshOAuthToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, req OAuthTokenRequest, now time.Time) (OAuthTokenResponse, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(req.RefreshToken) == "" || strings.TrimSpace(req.ClientID) == "" {
		return OAuthTokenResponse{}, oauthErr("invalid_request", "client_id and refresh_token are required")
	}
	clientRec, err := LookupOAuthClient(ctx, st, tx, req.ClientID)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	if err := AuthenticateOAuthClient(ctx, st, tx, clientRec, req.ClientSecret, now); err != nil {
		return OAuthTokenResponse{}, err
	}
	refreshHash, err := tokenDigest(cfg.TokenSecret, "refresh", req.RefreshToken)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "token secret is not configured")
	}
	stored, err := st.LookupRefreshTokenByHash(ctx, tx, refreshHash)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "refresh token lookup failed")
	}
	if stored == nil {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "invalid refresh token")
	}
	if stored.ClientID != clientRec.ID {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "refresh token client mismatch")
	}
	requestedScope := strings.TrimSpace(req.Scope)
	candidate := stored.Scope
	if requestedScope != "" {
		candidate = requestedScope
	}
	if _, err := ClientScopeForRequest(ctx, st, tx, clientRec, candidate); err != nil {
		return OAuthTokenResponse{}, err
	}
	scope := stored.Scope
	if requestedScope != "" {
		if err := ValidateScopesAllowed(requestedScope, stored.Scope); err != nil {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "scope cannot be expanded")
		}
		scope = strings.Join(normalizedUniqueValues(strings.Fields(requestedScope)), " ")
	}
	pair, err := RefreshSessionToken(ctx, st, tx, cfg, req.RefreshToken, now)
	if err != nil {
		switch {
		case errors.Is(err, ErrReuseDetected):
			return OAuthTokenResponse{}, oauthErrCause("invalid_grant", "refresh token reuse detected", ErrReuseDetected)
		case errors.Is(err, ErrTokenUnknown), errors.Is(err, ErrTokenConsumed):
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "invalid refresh token")
		case errors.Is(err, ErrTokenExpired):
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "refresh token expired or revoked")
		case errors.Is(err, ErrMisconfigured):
			return OAuthTokenResponse{}, oauthErr("server_error", "token secret is not configured")
		default:
			return OAuthTokenResponse{}, oauthErr("server_error", "refresh token rotation failed")
		}
	}
	if requestedScope != "" {
		newHash, err := tokenDigest(cfg.TokenSecret, "refresh", pair.RefreshToken)
		if err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "token secret is not configured")
		}
		if err := st.UpdateOAuthRefreshTokenScope(ctx, tx, newHash, scope, stored.Audience, now); err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "persist narrowed refresh scope")
		}
	}
	expiresIn := int(pair.ExpiresAt.Sub(now).Seconds())
	if expiresIn < 0 {
		expiresIn = 0
	}
	return OAuthTokenResponse{
		AccessToken:  pair.SessionToken,
		RefreshToken: pair.RefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		Scope:        scope,
	}, nil
}

// issueOAuthSession issues a wave-2 session+refresh pair and stamps the
// granted scope/audience onto the refresh token. When the client does
// not allow refresh, the minted refresh is revoked in the same tx and
// omitted from the response.
func issueOAuthSession(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, clientRec *clientdef.Client, params SessionParams, scope, audience string, now time.Time) (OAuthTokenResponse, error) {
	pair, err := IssueSession(ctx, st, tx, cfg, params, now)
	if err != nil {
		if errors.Is(err, ErrMisconfigured) {
			return OAuthTokenResponse{}, oauthErr("server_error", "token secret is not configured")
		}
		return OAuthTokenResponse{}, oauthErr("server_error", "token issuance failed")
	}
	refreshHash, err := tokenDigest(cfg.TokenSecret, "refresh", pair.RefreshToken)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "token secret is not configured")
	}
	if err := st.UpdateOAuthRefreshTokenScope(ctx, tx, refreshHash, scope, audience, now); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "persist refresh token scope")
	}
	refreshOut := pair.RefreshToken
	if !clientRec.AllowRefresh {
		if err := st.RevokeOAuthRefreshTokenByHash(ctx, tx, refreshHash, "refresh_not_allowed", now); err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "revoke disallowed refresh token")
		}
		refreshOut = ""
	}
	expiresIn := int(pair.ExpiresAt.Sub(now).Seconds())
	if expiresIn < 0 {
		expiresIn = 0
	}
	return OAuthTokenResponse{
		AccessToken:  pair.SessionToken,
		RefreshToken: refreshOut,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
		Scope:        scope,
	}, nil
}
