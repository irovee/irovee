package ceremony

// OAuth2 consent ceremonies: prompt/consent-required determination,
// durable grant recording (tenant+user+client+audience+scope-hash
// unique active grant), refusal redirects, listing, and revocation
// (which also revokes refresh tokens covered by the grant).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// ConsentPrincipal is derived from authenticated token context only.
type ConsentPrincipal struct {
	TenantID string
	UserID   string
}

// ConsentPromptParams is the authorize-UI consent prompt query.
type ConsentPromptParams struct {
	ClientID    string
	RedirectURI string
	Scope       string
	Audience    string
	State       string
}

// ConsentPromptResult is the consent prompt decision inputs.
type ConsentPromptResult struct {
	ClientID          string
	ClientName        string
	FirstParty        bool
	RequestedScopes   []string
	RequestedAudience string
	AlreadyGranted    bool
	RequiresPrompt    bool
	State             string
}

// ConsentDecisionParams is an accept/deny decision from the UI.
type ConsentDecisionParams struct {
	ClientID    string
	RedirectURI string
	Scope       string
	Audience    string
	State       string
	Decision    string
}

// ConsentDecisionResult reports the decision / grant id / deny redirect.
type ConsentDecisionResult struct {
	Decision   string
	GrantID    string
	RedirectTo string
}

// ConsentRevokeResult reports the revoked grant.
type ConsentRevokeResult struct {
	ID        string
	Status    string
	RevokedAt string
}

// NormalizeConsentScopes dedupes and sorts scope tokens, returning the
// canonical list, normalized string, and SHA-256 hex scope hash
// (order-independent, matching the carried consent implementation).
func NormalizeConsentScopes(scope string) ([]string, string, string) {
	seen := map[string]bool{}
	scopes := []string{}
	for _, item := range strings.Fields(scope) {
		item = strings.TrimSpace(item)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		scopes = append(scopes, item)
	}
	sort.Strings(scopes)
	normalized := strings.Join(scopes, " ")
	sum := sha256.Sum256([]byte(normalized))
	return scopes, normalized, hex.EncodeToString(sum[:])
}

func validateConsentPrincipal(p ConsentPrincipal) error {
	if strings.TrimSpace(p.TenantID) == "" || strings.TrimSpace(p.UserID) == "" {
		return oauthErr("access_denied", "authenticated user context is required")
	}
	return nil
}

// consentClientView is the prompt client summary.
type consentClientView struct {
	ID         string
	Name       string
	FirstParty bool
}

// resolveConsentPrompt validates the prompt request against the client
// tenant/app boundary, exact redirect allowlist, and current client
// scopes. Tenant authority is the principal's token-context tenant.
func resolveConsentPrompt(ctx context.Context, st *store.Store, q store.Querier, principal ConsentPrincipal, params ConsentPromptParams) (*consentClientView, []string, string, string, bool, error) {
	if err := validateConsentPrincipal(principal); err != nil {
		return nil, nil, "", "", false, err
	}
	params.ClientID = strings.TrimSpace(params.ClientID)
	params.RedirectURI = strings.TrimSpace(params.RedirectURI)
	if params.ClientID == "" || params.RedirectURI == "" {
		return nil, nil, "", "", false, oauthErr("invalid_request", "client_id and redirect_uri are required")
	}
	clientRec, err := LookupOAuthClient(ctx, st, q, params.ClientID)
	if err != nil {
		return nil, nil, "", "", false, err
	}
	if err := ensureClientUsable(clientRec); err != nil {
		return nil, nil, "", "", false, err
	}
	tenantRec, err := st.LookupOAuthTenant(ctx, q, strings.TrimSpace(principal.TenantID))
	if err != nil {
		return nil, nil, "", "", false, oauthErr("server_error", "tenant lookup failed")
	}
	if tenantRec == nil || !tenantRec.Active || tenantRec.Deleted ||
		clientRec.ApplicationID == "" || tenantRec.AppID != clientRec.ApplicationID {
		return nil, nil, "", "", false, oauthErr("access_denied", "client tenant mismatch")
	}
	redirects, err := st.ListClientRedirectURIs(ctx, q, clientRec.ApplicationID, clientRec.ID)
	if err != nil {
		return nil, nil, "", "", false, oauthErr("server_error", "redirect uri lookup failed")
	}
	if !RedirectAllowedExact(clientRec.RedirectUris, redirects, params.RedirectURI) {
		return nil, nil, "", "", false, oauthErr("invalid_request", "redirect_uri not allowed")
	}
	scope, err := ClientScopeForRequest(ctx, st, q, clientRec, params.Scope)
	if err != nil {
		return nil, nil, "", "", false, err
	}
	scopes, normalized, hash := NormalizeConsentScopes(scope)
	view := &consentClientView{
		ID: clientRec.ID, Name: clientRec.Name, FirstParty: clientRec.FirstParty,
	}
	return view, scopes, normalized, hash, clientRec.FirstParty, nil
}

func consentFirstParty(ctx context.Context, st *store.Store, q store.Querier, view *consentClientView) (bool, error) {
	if view.FirstParty {
		return true, nil
	}
	settingsJSON, err := st.LookupOAuthClientSettingsJSON(ctx, q, view.ID)
	if err != nil {
		return false, oauthErr("server_error", "client settings lookup failed")
	}
	if strings.TrimSpace(settingsJSON) == "" {
		return false, nil
	}
	var settings struct {
		FirstParty      bool  `json:"first_party"`
		ConsentRequired *bool `json:"consent_required"`
	}
	if err := json.Unmarshal([]byte(settingsJSON), &settings); err != nil {
		return false, oauthErr("server_error", "client settings invalid")
	}
	return settings.FirstParty || (settings.ConsentRequired != nil && !*settings.ConsentRequired), nil
}

// ConsentPrompt evaluates whether consent is required for the
// principal/client/scope and whether a grant already exists.
func ConsentPrompt(ctx context.Context, st *store.Store, q store.Querier, principal ConsentPrincipal, params ConsentPromptParams) (ConsentPromptResult, error) {
	view, scopes, _, hash, _, err := resolveConsentPrompt(ctx, st, q, principal, params)
	if err != nil {
		return ConsentPromptResult{}, err
	}
	firstParty, err := consentFirstParty(ctx, st, q, view)
	if err != nil {
		return ConsentPromptResult{}, err
	}
	audience := strings.TrimSpace(params.Audience)
	already, err := st.HasActiveOAuthConsentGrant(ctx, q, strings.TrimSpace(principal.TenantID), strings.TrimSpace(principal.UserID), view.ID, audience, hash)
	if err != nil {
		return ConsentPromptResult{}, oauthErr("server_error", "consent grant lookup failed")
	}
	return ConsentPromptResult{
		ClientID: view.ID, ClientName: view.Name, FirstParty: firstParty,
		RequestedScopes: scopes, RequestedAudience: audience,
		AlreadyGranted: already, RequiresPrompt: !already && !firstParty,
		State: params.State,
	}, nil
}

// ConsentDecide records an accept decision or returns the access_denied
// redirect for a deny decision. Accept is idempotent for an existing
// active grant covering the exact same scope hash.
func ConsentDecide(ctx context.Context, st *store.Store, tx pgx.Tx, principal ConsentPrincipal, params ConsentDecisionParams, now time.Time) (ConsentDecisionResult, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return ConsentDecisionResult{}, oauthErr("server_error", err.Error())
	}
	decision := strings.ToLower(strings.TrimSpace(params.Decision))
	if decision != "accept" && decision != "deny" {
		return ConsentDecisionResult{}, oauthErr("invalid_request", "decision must be accept or deny")
	}
	view, scopes, _, hash, _, err := resolveConsentPrompt(ctx, st, tx, principal, ConsentPromptParams{
		ClientID: params.ClientID, RedirectURI: params.RedirectURI,
		Scope: params.Scope, Audience: params.Audience, State: params.State,
	})
	if err != nil {
		return ConsentDecisionResult{}, err
	}
	if decision == "deny" {
		return ConsentDecisionResult{
			Decision:   "deny",
			RedirectTo: AppendOAuthErrorRedirect(params.RedirectURI, "access_denied", "consent denied", params.State),
		}, nil
	}
	tenantID := strings.TrimSpace(principal.TenantID)
	userID := strings.TrimSpace(principal.UserID)
	audience := strings.TrimSpace(params.Audience)
	existing, err := st.LookupActiveOAuthConsentGrantForUpdate(ctx, tx, tenantID, userID, view.ID, audience, hash)
	if err != nil {
		return ConsentDecisionResult{}, oauthErr("server_error", "consent grant lookup failed")
	}
	if existing != nil {
		return ConsentDecisionResult{Decision: "accept", GrantID: existing.ID}, nil
	}
	grantID, err := newV7(now)
	if err != nil {
		return ConsentDecisionResult{}, oauthErr("server_error", "generate consent grant id")
	}
	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return ConsentDecisionResult{}, oauthErr("server_error", "encode consent scopes")
	}
	if err := st.InsertOAuthConsentGrant(ctx, tx, store.OAuthConsentGrant{
		ID: grantID, TenantID: tenantID, UserID: userID, ClientID: view.ID,
		Audience: audience, ScopeHash: hash, ScopesJSON: string(scopesJSON),
		Status: "active", GrantedAt: now, CreatedBy: userID, UpdatedBy: userID,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return ConsentDecisionResult{}, oauthErr("server_error", "record consent grant")
	}
	return ConsentDecisionResult{Decision: "accept", GrantID: grantID}, nil
}

// ListConsentGrants lists the principal's grants (tenant+user scoped).
func ListConsentGrants(ctx context.Context, st *store.Store, q store.Querier, principal ConsentPrincipal, clientID, audience, status string) ([]store.OAuthConsentGrant, error) {
	if err := validateConsentPrincipal(principal); err != nil {
		return nil, err
	}
	status = strings.TrimSpace(status)
	if status != "" && status != "active" && status != "revoked" {
		return nil, oauthErr("invalid_request", "status is invalid")
	}
	items, err := st.ListOAuthConsentGrants(ctx, q, strings.TrimSpace(principal.TenantID), strings.TrimSpace(principal.UserID), clientID, audience, status, 100)
	if err != nil {
		return nil, oauthErr("server_error", "list consent grants failed")
	}
	return items, nil
}

// RevokeConsentGrant revokes a grant owned by the principal and revokes
// refresh tokens covered by that grant's exact scope set.
func RevokeConsentGrant(ctx context.Context, st *store.Store, tx pgx.Tx, principal ConsentPrincipal, id, reason string, now time.Time) (ConsentRevokeResult, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return ConsentRevokeResult{}, oauthErr("server_error", err.Error())
	}
	if err := validateConsentPrincipal(principal); err != nil {
		return ConsentRevokeResult{}, err
	}
	id = strings.TrimSpace(id)
	if id == "" {
		return ConsentRevokeResult{}, oauthErr("invalid_request", "id is required")
	}
	grant, err := st.LookupOAuthConsentGrantForUpdate(ctx, tx, id, strings.TrimSpace(principal.TenantID), strings.TrimSpace(principal.UserID))
	if err != nil {
		return ConsentRevokeResult{}, oauthErr("server_error", "consent grant lookup failed")
	}
	if grant == nil {
		return ConsentRevokeResult{}, oauthErr("invalid_request", "consent grant not found")
	}
	revokedAt := now
	if grant.Status != "revoked" {
		if err := st.RevokeOAuthConsentGrant(ctx, tx, grant.ID, strings.TrimSpace(principal.UserID), strings.TrimSpace(reason), now); err != nil {
			return ConsentRevokeResult{}, oauthErr("server_error", "revoke consent grant")
		}
		if err := st.RevokeOAuthConsentCoveredRefreshTokens(ctx, tx, grant.TenantID, grant.UserID, grant.ClientID, grant.Audience, grant.Scopes, now); err != nil {
			return ConsentRevokeResult{}, oauthErr("server_error", "revoke covered refresh tokens")
		}
		grant.Status = "revoked"
	} else if grant.RevokedAt != nil {
		revokedAt = *grant.RevokedAt
	}
	return ConsentRevokeResult{ID: grant.ID, Status: "revoked", RevokedAt: revokedAt.UTC().Format(time.RFC3339)}, nil
}
