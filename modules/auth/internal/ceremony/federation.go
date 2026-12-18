package ceremony

// Federation login ceremony (authorization-code + PKCE S256 + nonce/state):
//
//   - StartLogin resolves a connection by id/key plus an exact normalized
//     verified domain, discovers provider metadata, validates exact redirect
//     URI/origin allowlists for the platform client, mints state/nonce/PKCE
//     values, seals correlation material, and stores a single-use state row.
//   - Callback consumes the state atomically before any provider call, then
//     discovers metadata again (freshness), exchanges the code with PKCE,
//     validates the ID-token nonce and userinfo subject/email shape, enforces
//     exact verified email domain matching, and links/provisions a realm
//     account only under verified-email + explicit membership rules.
//   - Sessions are issued exclusively through the existing IssueSession
//     helper so token crypto stays in one place.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	clientdef "github.com/irovee/irovee/modules/auth/domain/client"
	federatedidentitydef "github.com/irovee/irovee/modules/auth/domain/federatedidentity"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	federationDefaultStateTTL = 10 * time.Minute
	federationMaxStateTTL     = 30 * time.Minute
)

// FederationServiceOptions configures the ceremony.
type FederationServiceOptions struct {
	Config                   Config
	Provider                 FederationProviderPort
	IdentityProviderResolver FederationIdentityProviderResolver
	SecretResolver           FederationSecretResolver
	StateTTL                 time.Duration
	Now                      func() time.Time
	// RequireVerifiedEmail defaults to true. Disabling verified provider
	// email linkage is not supported and fails closed at construction.
	RequireVerifiedEmail *bool
}

// FederationService runs federation start/callback ceremonies.
type FederationService struct {
	st                   *store.Store
	cfg                  Config
	provider             FederationProviderPort
	identityResolver     FederationIdentityProviderResolver
	secretResolver       FederationSecretResolver
	stateTTL             time.Duration
	now                  func() time.Time
	requireVerifiedEmail bool
	fedRepo              *store.FederatedIdentityRepository
	stateRepo            *store.FederationRepository
	providerRepo         *store.ProviderConnectionRepository
	identityRepo         *store.IdentityConnectionRepository
}

// NewFederationService constructs the service without network I/O.
func NewFederationService(st *store.Store, opts FederationServiceOptions) (*FederationService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	ttl := opts.StateTTL
	if ttl <= 0 {
		ttl = federationDefaultStateTTL
	}
	if ttl > federationMaxStateTTL {
		ttl = federationMaxStateTTL
	}
	requireVerifiedEmail := true
	if opts.RequireVerifiedEmail != nil {
		if !*opts.RequireVerifiedEmail {
			return nil, federationErr("federation.misconfigured", "federation requires verified provider email")
		}
		requireVerifiedEmail = *opts.RequireVerifiedEmail
	}
	svc := &FederationService{
		st: st, cfg: opts.Config, provider: opts.Provider,
		identityResolver:     opts.IdentityProviderResolver,
		secretResolver:       opts.SecretResolver,
		stateTTL:             ttl,
		now:                  opts.Now,
		requireVerifiedEmail: requireVerifiedEmail,
		fedRepo:              store.NewFederatedIdentityRepository(st),
		stateRepo:            store.NewFederationRepository(st),
		providerRepo:         store.NewProviderConnectionRepository(st),
		identityRepo:         store.NewIdentityConnectionRepository(st),
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc, nil
}

func (s *FederationService) nowUTC() time.Time { return s.now().UTC() }

func (s *FederationService) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.st.Pool().Begin(ctx)
	if err != nil {
		return federationErrCause("federation.internal_error", "transaction start failed", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return federationErrCause("federation.internal_error", "transaction commit failed", err)
	}
	return nil
}

// FederationStartParams carries public login start parameters. None of these
// fields select tenant/realm/application authority; those derive from the
// stored connection/domain/client rows.
type FederationStartParams struct {
	ConnectionID string
	Domain       string
	RedirectURI  string
	ClientID     string
	Scope        string
	LoginHint    string
}

// FederationStartResult is returned once with the raw state and redirect.
type FederationStartResult struct {
	AuthorizationURL string    `json:"authorization_url"`
	State            string    `json:"state"`
	CorrelationID    string    `json:"correlation_id"`
	ConnectionID     string    `json:"connection_id"`
	ConnectionKind   string    `json:"connection_kind"`
	ExpiresAt        time.Time `json:"expires_at"`
}

// FederationCallbackParams carries the provider callback parameters.
type FederationCallbackParams struct {
	State            string
	Code             string
	RedirectURI      string
	Error            string
	ErrorDescription string
}

// FederationCallbackResult is the authenticated session result.
type FederationCallbackResult struct {
	ConnectionID        string
	ConnectionKind      string
	FederatedIdentityID string
	AccountID           string
	TenantID            string
	ApplicationID       string
	RealmID             string
	ClientID            string
	ContextType         string
	Linked              bool
	JITProvisioned      bool
	AssuranceLevel      string
	AuthMethods         []string
	Pair                IssuedPair
	ExpiresAt           time.Time
}

type federationStateMaterial struct {
	ConnectionKind string `json:"connection_kind"`
	ConnectionID   string `json:"connection_id"`
	TenantID       string `json:"tenant_id"`
	ApplicationID  string `json:"application_id"`
	RealmID        string `json:"realm_id"`
	ClientID       string `json:"client_id"`
	Domain         string `json:"domain"`
	RedirectURI    string `json:"redirect_uri"`
	Nonce          string `json:"nonce"`
	CodeVerifier   string `json:"code_verifier"`
	CodeChallenge  string `json:"code_challenge"`
}

type federationResolvedConnection struct {
	Kind          string // provider | identity
	ID            string
	TenantID      string
	ApplicationID string
	RealmID       string
	ConnectionKey string
	Protocol      string
	Issuer        string
	Status        string
	Settings      FederationProviderSettings
	DomainRow     *store.ConnectionDomainRow
}

func normalizeFederationProviderSettings(in FederationProviderSettings) (FederationProviderSettings, error) {
	in.MetadataURL = strings.TrimSpace(in.MetadataURL)
	in.Issuer = strings.TrimRight(strings.TrimSpace(in.Issuer), "/")
	in.JWKSURI = strings.TrimSpace(in.JWKSURI)
	in.ClientID = strings.TrimSpace(in.ClientID)
	in.ClientSecret = strings.TrimSpace(in.ClientSecret)
	if in.ClientID == "" || in.ClientSecret == "" {
		return in, federationErr("federation.connection_invalid", "provider client credentials are not configured")
	}
	if in.MetadataURL == "" {
		if in.Issuer == "" {
			return in, federationErr("federation.connection_invalid", "provider metadata_url or issuer is required")
		}
		in.MetadataURL = strings.TrimRight(in.Issuer, "/") + "/.well-known/openid-configuration"
	}
	if err := validateFederationProviderURL(in.MetadataURL); err != nil {
		return in, federationErrCause("federation.connection_invalid", "provider metadata_url is invalid", err)
	}
	if in.Issuer != "" {
		if err := validateFederationProviderURL(in.Issuer); err != nil {
			return in, federationErrCause("federation.connection_invalid", "provider issuer is invalid", err)
		}
	}
	if in.JWKSURI != "" {
		if err := validateFederationProviderURL(in.JWKSURI); err != nil {
			return in, federationErrCause("federation.connection_invalid", "provider jwks_uri is invalid", err)
		}
	}
	in.Scopes = normalizeFederationScopes(in.Scopes)
	origins, err := normalizeRedirectOrigins(in.RedirectOrigins)
	if err != nil {
		return in, federationErrCause("federation.connection_invalid", "provider redirect_origins are invalid", err)
	}
	in.RedirectOrigins = origins
	in.EmailLinking = strings.ToLower(strings.TrimSpace(in.EmailLinking))
	if in.EmailLinking == "" {
		in.EmailLinking = "verified_existing_user_only"
	}
	if in.EmailLinking != "verified_existing_user_only" && in.EmailLinking != "disabled" {
		return in, federationErr("federation.connection_invalid", "email_linking must be verified_existing_user_only or disabled")
	}
	return in, nil
}

func (s *FederationService) resolveConnection(ctx context.Context, q store.Querier, connectionRef, domainRaw string, forUpdate bool) (*federationResolvedConnection, error) {
	domain, err := NormalizeFederationDomain(domainRaw)
	if err != nil {
		return nil, err
	}
	connectionRef = strings.TrimSpace(connectionRef)
	if connectionRef == "" {
		return nil, federationErr("federation.invalid_request", "connection_id is required")
	}

	var identityRow *store.IdentityConnectionRow
	if federationUUIDLike(connectionRef) {
		row, err := s.identityRepo.LookupIdentityConnectionForFederation(ctx, q, connectionRef, forUpdate)
		if err == nil {
			identityRow = row
		} else if !errors.Is(err, store.ErrIdentityConnectionNotFound) {
			return nil, mapProviderConnectionStoreError(err)
		}
		if identityRow == nil {
			providerRow, pErr := s.providerRepo.LookupProviderConnectionForFederation(ctx, q, connectionRef, forUpdate)
			if pErr == nil {
				return s.resolveProviderConnection(ctx, q, providerRow, domain)
			}
			if !errors.Is(pErr, store.ErrProviderConnectionNotFound) {
				return nil, mapProviderConnectionStoreError(pErr)
			}
			return nil, federationErr("federation.connection_not_found", "connection was not found")
		}
	} else {
		row, err := s.identityRepo.FindIdentityConnectionByKey(ctx, q, connectionRef)
		if err != nil {
			if errors.Is(err, store.ErrIdentityConnectionNotFound) {
				return nil, federationErr("federation.connection_not_found", "connection was not found")
			}
			return nil, mapProviderConnectionStoreError(err)
		}
		identityRow = row
	}
	return s.resolveIdentityConnection(ctx, q, identityRow, domain)
}

func (s *FederationService) resolveIdentityConnection(ctx context.Context, q store.Querier, row *store.IdentityConnectionRow, domain string) (*federationResolvedConnection, error) {
	if row == nil {
		return nil, federationErr("federation.connection_not_found", "identity connection was not found")
	}
	if row.Status != "active" {
		return nil, federationErr("federation.connection_disabled", "identity connection is not active")
	}
	if row.ApplicationStatus != "active" {
		return nil, federationErr("federation.connection_disabled", "identity connection application is not active")
	}
	if row.RealmStatus != "active" {
		return nil, federationErr("federation.connection_disabled", "identity connection realm is not active")
	}
	if row.Protocol != "oidc" {
		return nil, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the federation ceremony")
	}
	domainRow, err := s.providerRepo.LookupVerifiedConnectionDomainForConnection(ctx, q, row.ID, domain)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	if strings.TrimSpace(domainRow.TenantID) == "" {
		return nil, federationErr("federation.connection_scope_denied", "verified domain has no tenant ownership")
	}
	if s.identityResolver == nil {
		return nil, federationErr("federation.misconfigured", "identity connection provider resolver is not configured")
	}
	settings, err := s.identityResolver(ctx, row)
	if err != nil {
		if FederationErrorCode(err) != "" {
			return nil, err
		}
		return nil, federationErrCause("federation.connection_invalid", "identity connection provider settings are unavailable", err)
	}
	if strings.TrimSpace(settings.ClientSecret) == "" && row.SecretRef != "" && s.secretResolver != nil {
		secret, secretErr := s.secretResolver(ctx, row.SecretRef)
		if secretErr != nil {
			return nil, federationErrCause("federation.connection_invalid", "identity connection provider secret is unavailable", secretErr)
		}
		settings.ClientSecret = secret
	}
	settings, err = normalizeFederationProviderSettings(settings)
	if err != nil {
		return nil, err
	}
	return &federationResolvedConnection{
		Kind: "identity", ID: row.ID, TenantID: strings.TrimSpace(domainRow.TenantID),
		ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		ConnectionKey: row.ConnectionKey, Protocol: row.Protocol, Issuer: row.Issuer,
		Status: row.Status, Settings: settings, DomainRow: domainRow,
	}, nil
}

func (s *FederationService) resolveProviderConnection(ctx context.Context, q store.Querier, row *store.ProviderConnectionRow, domain string) (*federationResolvedConnection, error) {
	if row == nil {
		return nil, federationErr("federation.connection_not_found", "provider connection was not found")
	}
	if row.Status != "active" {
		return nil, federationErr("federation.connection_disabled", "provider connection is not active")
	}
	if row.TenantID == "" || row.ApplicationID == "" || row.RealmID == "" {
		return nil, federationErr("federation.connection_scope_denied", "provider connection ownership is incomplete")
	}
	domainRow, err := s.providerRepo.LookupVerifiedConnectionDomainForConnection(ctx, q, row.ID, domain)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	if domainRow.TenantID != row.TenantID {
		return nil, federationErr("federation.domain_not_verified", "connection domain is not verified for this tenant")
	}
	if strings.TrimSpace(row.ConfigurationEncrypted) == "" {
		return nil, federationErr("federation.connection_invalid", "provider connection configuration is not configured")
	}
	if row.ConfigurationKeyReference != providerConnectionConfigKeyReference {
		return nil, federationErr("federation.connection_invalid", "provider connection configuration key reference is unsupported")
	}
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	plain, err := mfaOpenValue(row.ConfigurationEncrypted, s.cfg.TokenSecret)
	if err != nil {
		return nil, federationErrCause("federation.connection_invalid", "provider connection configuration could not be opened", err)
	}
	cfg, _, err := ParseProviderConnectionConfig(row.Strategy, plain)
	if err != nil {
		return nil, err
	}
	settings, err := ProviderSettingsFromConfig(cfg)
	if err != nil {
		return nil, err
	}
	if cfg.OAuth2 != nil && strings.TrimSpace(cfg.OAuth2.JWKSURI) != "" {
		settings.JWKSURI = strings.TrimSpace(cfg.OAuth2.JWKSURI)
	}
	settings, err = normalizeFederationProviderSettings(settings)
	if err != nil {
		return nil, err
	}
	protocol := "oidc"
	if row.Strategy != "oidc" {
		protocol = cfg.Strategy
	}
	return &federationResolvedConnection{
		Kind: "provider", ID: row.ID, TenantID: row.TenantID,
		ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		ConnectionKey: row.Name, Protocol: protocol, Issuer: settings.Issuer,
		Status: row.Status, Settings: settings, DomainRow: domainRow,
	}, nil
}

func federationRedirectOrigin(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return "", federationErr("federation.redirect_not_allowed", "redirect_uri is invalid")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", federationErr("federation.redirect_not_allowed", "redirect_uri scheme is invalid")
	}
	if u.Scheme == "http" && !isFederationLoopbackHost(u.Hostname()) {
		return "", federationErr("federation.redirect_not_allowed", "redirect_uri must use https")
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

func federationOriginAllowed(origin string, allowlist []string) bool {
	if len(allowlist) == 0 {
		return true
	}
	for _, item := range allowlist {
		if strings.EqualFold(strings.TrimSpace(item), origin) {
			return true
		}
	}
	return false
}

func (s *FederationService) validateFederationClientRedirect(ctx context.Context, q store.Querier, resolved *federationResolvedConnection, clientID, redirectURI string) error {
	clientID = strings.TrimSpace(clientID)
	redirectURI = strings.TrimSpace(redirectURI)
	if clientID == "" || redirectURI == "" {
		return federationErr("federation.invalid_request", "client_id and redirect_uri are required")
	}
	clientRec, err := s.st.LookupOAuthClientByID(ctx, q, clientID)
	if err != nil {
		return federationErrCause("federation.internal_error", "client lookup failed", err)
	}
	if clientRec == nil {
		return federationErr("federation.client_invalid", "client is invalid")
	}
	if err := clientUsableForFederation(clientRec); err != nil {
		return err
	}
	if clientRec.ApplicationID != resolved.ApplicationID {
		return federationErr("federation.client_invalid", "client is not owned by connection application")
	}
	redirectRows, err := s.st.ListClientRedirectURIs(ctx, q, clientRec.ApplicationID, clientRec.ID)
	if err != nil {
		return federationErrCause("federation.internal_error", "client redirect lookup failed", err)
	}
	if !RedirectAllowedExact(clientRec.RedirectUris, redirectRows, redirectURI) {
		return federationErr("federation.redirect_not_allowed", "redirect_uri is not allowed for client")
	}
	origin, err := federationRedirectOrigin(redirectURI)
	if err != nil {
		return err
	}
	if !federationOriginAllowed(origin, resolved.Settings.RedirectOrigins) {
		return federationErr("federation.redirect_not_allowed", "redirect origin is not allowed for connection")
	}
	allowed, err := s.providerRepo.CheckConnectionClientAllowed(ctx, q, resolved.TenantID, resolved.ID, clientRec.ID)
	if err != nil {
		return federationErrCause("federation.internal_error", "connection client lookup failed", err)
	}
	if !allowed {
		return federationErr("federation.client_not_allowed", "client is not enabled for this connection")
	}
	return nil
}

func clientUsableForFederation(c *clientdef.Client) error {
	if c == nil {
		return federationErr("federation.client_invalid", "client is invalid")
	}
	if c.Disabled || (c.Status != "" && !strings.EqualFold(c.Status, "active")) {
		return federationErr("federation.client_invalid", "client is disabled")
	}
	return nil
}

func (s *FederationService) discoverFederationMetadata(ctx context.Context, settings FederationProviderSettings) (FederationProviderMetadata, error) {
	if s.provider == nil {
		return FederationProviderMetadata{}, federationErr("federation.provider_unavailable", "federation provider client is not configured")
	}
	metadata, err := s.provider.Discover(ctx, settings.MetadataURL)
	if err != nil {
		return FederationProviderMetadata{}, err
	}
	metadata.Issuer = strings.TrimRight(strings.TrimSpace(metadata.Issuer), "/")
	if metadata.Issuer == "" || metadata.AuthorizationEndpoint == "" || metadata.TokenEndpoint == "" || metadata.UserinfoEndpoint == "" {
		return FederationProviderMetadata{}, federationErr("federation.provider_contract", "provider discovery metadata is incomplete")
	}
	if settings.Issuer != "" && !strings.EqualFold(metadata.Issuer, strings.TrimRight(settings.Issuer, "/")) {
		return FederationProviderMetadata{}, federationErr("federation.provider_contract", "provider issuer does not match configured connection issuer")
	}
	for _, candidate := range []string{metadata.AuthorizationEndpoint, metadata.TokenEndpoint, metadata.UserinfoEndpoint} {
		if err := validateFederationProviderURL(candidate); err != nil {
			return FederationProviderMetadata{}, federationErrCause("federation.provider_contract", "provider metadata endpoint is invalid", err)
		}
	}
	return metadata, nil
}

func federationPKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

// StartLogin resolves connection+domain, discovers metadata, and stores a
// single-use sealed correlation state.
func (s *FederationService) StartLogin(ctx context.Context, params FederationStartParams) (*FederationStartResult, error) {
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	if s.provider == nil {
		return nil, federationErr("federation.provider_unavailable", "federation provider client is not configured")
	}
	params.ConnectionID = strings.TrimSpace(params.ConnectionID)
	params.Domain = strings.TrimSpace(params.Domain)
	params.RedirectURI = strings.TrimSpace(params.RedirectURI)
	params.ClientID = strings.TrimSpace(params.ClientID)
	params.LoginHint = strings.TrimSpace(params.LoginHint)
	if params.ConnectionID == "" || params.RedirectURI == "" || params.ClientID == "" {
		return nil, federationErr("federation.invalid_request", "connection_id, redirect_uri, and client_id are required")
	}
	if params.Domain == "" && strings.Contains(params.LoginHint, "@") {
		parts := strings.SplitN(params.LoginHint, "@", 2)
		params.Domain = parts[1]
	}
	if params.Domain == "" {
		return nil, federationErr("federation.invalid_request", "domain is required")
	}
	domain, err := NormalizeFederationDomain(params.Domain)
	if err != nil {
		return nil, err
	}
	resolved, err := s.resolveConnection(ctx, s.st.Pool(), params.ConnectionID, domain, false)
	if err != nil {
		return nil, err
	}
	if err := s.validateFederationClientRedirect(ctx, s.st.Pool(), resolved, params.ClientID, params.RedirectURI); err != nil {
		return nil, err
	}
	metadata, err := s.discoverFederationMetadata(ctx, resolved.Settings)
	if err != nil {
		return nil, err
	}
	authEndpointu, err := url.Parse(metadata.AuthorizationEndpoint)
	if err != nil || authEndpointu.Scheme == "" || authEndpointu.Host == "" {
		return nil, federationErr("federation.provider_contract", "provider authorization endpoint is invalid")
	}
	stateRaw, err := rawToken()
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "state generation failed", err)
	}
	nonceRaw, err := rawToken()
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "nonce generation failed", err)
	}
	verifierRaw, err := rawToken()
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "pkce generation failed", err)
	}
	challenge := federationPKCEChallenge(verifierRaw)
	now := s.nowUTC()
	expiresAt := now.Add(s.stateTTL)
	correlationID, err := newV7(now)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "correlation id generation failed", err)
	}
	material := federationStateMaterial{
		ConnectionKind: resolved.Kind, ConnectionID: resolved.ID,
		TenantID: resolved.TenantID, ApplicationID: resolved.ApplicationID,
		RealmID: resolved.RealmID, ClientID: strings.TrimSpace(params.ClientID),
		Domain: domain, RedirectURI: params.RedirectURI,
		Nonce: nonceRaw, CodeVerifier: verifierRaw, CodeChallenge: challenge,
	}
	rawMaterial, err := json.Marshal(material)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "state material encoding failed", err)
	}
	sealed, err := mfaSealValue(string(rawMaterial), s.cfg.TokenSecret)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "state material sealing failed", err)
	}
	stateHash, err := tokenDigest(s.cfg.TokenSecret, "federation-state", stateRaw)
	if err != nil {
		return nil, ErrMisconfigured
	}
	bindingDigest, err := tokenDigest(s.cfg.TokenSecret, "federation-binding", params.RedirectURI+"|"+challenge)
	if err != nil {
		return nil, ErrMisconfigured
	}
	if err := s.withTx(ctx, func(tx pgx.Tx) error {
		return mapFederationStoreError(s.stateRepo.InsertFederationState(ctx, tx, store.FederationStateInsert{
			ID: correlationID, RealmID: resolved.RealmID, ApplicationID: resolved.ApplicationID,
			ConnectionID: resolved.ID, StateHash: stateHash, BindingDigest: bindingDigest,
			EncryptedMaterial: sealed, ExpiresAt: expiresAt, Now: now,
		}))
	}); err != nil {
		return nil, err
	}
	q := authEndpointu.Query()
	q.Set("response_type", "code")
	q.Set("client_id", resolved.Settings.ClientID)
	q.Set("redirect_uri", params.RedirectURI)
	q.Set("scope", strings.Join(resolved.Settings.Scopes, " "))
	q.Set("state", stateRaw)
	q.Set("nonce", nonceRaw)
	q.Set("code_challenge", challenge)
	q.Set("code_challenge_method", "S256")
	authEndpointu.RawQuery = q.Encode()
	return &FederationStartResult{
		AuthorizationURL: authEndpointu.String(), State: stateRaw,
		CorrelationID: correlationID, ConnectionID: resolved.ID,
		ConnectionKind: resolved.Kind, ExpiresAt: expiresAt,
	}, nil
}

func mapFederationStoreError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrFederationStateNotFound):
		return federationErrCause("federation.state_invalid", "federation state is invalid", err)
	case errors.Is(err, store.ErrFederationStateConsumed):
		return federationErrCause("federation.state_replayed", "federation state was already used", err)
	case errors.Is(err, store.ErrFederatedIdentityConflict):
		return federationErrCause("federation.identity_conflict", "federated identity link conflict", err)
	case errors.Is(err, store.ErrFederatedIdentityNotFound):
		return federationErrCause("federation.identity_not_found", "federated identity was not found", err)
	}
	if FederationErrorCode(err) != "" || errors.Is(err, ErrMisconfigured) {
		return err
	}
	return mapProviderConnectionStoreError(err)
}

func parseFederationIDTokenClaims(idToken string) (nonce string, subject string, err error) {
	idToken = strings.TrimSpace(idToken)
	if idToken == "" {
		return "", "", federationErr("federation.provider_contract", "provider id_token is required")
	}
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 || strings.TrimSpace(parts[1]) == "" {
		return "", "", federationErr("federation.provider_contract", "provider id_token is malformed")
	}
	payload, decodeErr := base64.RawURLEncoding.DecodeString(parts[1])
	if decodeErr != nil {
		return "", "", federationErr("federation.provider_contract", "provider id_token payload is malformed")
	}
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(payload, &claims); err != nil {
		return "", "", federationErrCause("federation.provider_contract", "provider id_token payload failed decoding", err)
	}
	readStringClaim := func(name string, required bool) (string, error) {
		raw, ok := claims[name]
		if !ok || len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
			if required {
				return "", federationErr("federation.provider_contract", "provider id_token is missing "+name)
			}
			return "", nil
		}
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return "", federationErrCause("federation.provider_contract", "provider id_token claim "+name+" is invalid", err)
		}
		return strings.TrimSpace(value), nil
	}
	nonce, err = readStringClaim("nonce", true)
	if err != nil {
		return "", "", err
	}
	subject, err = readStringClaim("sub", false)
	if err != nil {
		return "", "", err
	}
	if nonce == "" {
		return "", "", federationErr("federation.provider_contract", "provider id_token is missing nonce")
	}
	return nonce, subject, nil
}

func federationEmailDomain(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	at := strings.LastIndex(email, "@")
	if at <= 0 || at >= len(email)-1 {
		return ""
	}
	return strings.TrimSuffix(email[at+1:], ".")
}

func (s *FederationService) consumeFederationState(ctx context.Context, stateRaw string, now time.Time) (*federationStateMaterial, string, error) {
	stateRaw = strings.TrimSpace(stateRaw)
	if stateRaw == "" {
		return nil, "", federationErr("federation.invalid_request", "state is required")
	}
	stateHash, err := tokenDigest(s.cfg.TokenSecret, "federation-state", stateRaw)
	if err != nil {
		return nil, "", ErrMisconfigured
	}
	var material federationStateMaterial
	var stateID string
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		row, err := s.stateRepo.LockFederationStateByHash(ctx, tx, stateHash)
		if err != nil {
			if errors.Is(err, store.ErrFederationStateNotFound) || row == nil {
				return federationErr("federation.state_invalid", "federation state is invalid")
			}
			return mapFederationStoreError(err)
		}
		if row.Status == "consumed" || row.ConsumedAt != nil {
			return federationErr("federation.state_replayed", "federation state was already used")
		}
		if row.Status == "expired" || !row.ExpiresAt.After(now) {
			return federationErr("federation.state_expired", "federation state is expired")
		}
		if row.Status != "pending" {
			return federationErr("federation.state_invalid", "federation state is invalid")
		}
		if s.cfg.TokenSecret == "" {
			return ErrMisconfigured
		}
		plain, err := mfaOpenValue(row.EncryptedMaterial, s.cfg.TokenSecret)
		if err != nil {
			return federationErrCause("federation.state_invalid", "federation state material is invalid", err)
		}
		dec := json.NewDecoder(strings.NewReader(plain))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&material); err != nil {
			return federationErrCause("federation.state_invalid", "federation state material contract failed", err)
		}
		if err := s.stateRepo.ConsumeFederationState(ctx, tx, row.ID, now); err != nil {
			if errors.Is(err, store.ErrFederationStateConsumed) {
				return federationErr("federation.state_replayed", "federation state was already used")
			}
			return mapFederationStoreError(err)
		}
		stateID = row.ID
		return nil
	})
	if err != nil {
		return nil, "", err
	}
	if material.ConnectionID == "" || material.ClientID == "" || material.Domain == "" ||
		material.RedirectURI == "" || material.Nonce == "" || material.CodeVerifier == "" {
		return nil, "", federationErr("federation.state_invalid", "federation state material is incomplete")
	}
	return &material, stateID, nil
}

func (s *FederationService) revalidateMaterialConnection(ctx context.Context, q store.Querier, material *federationStateMaterial, forUpdate bool) (*federationResolvedConnection, error) {
	resolved, err := s.resolveConnection(ctx, q, material.ConnectionID, material.Domain, forUpdate)
	if err != nil {
		return nil, err
	}
	if resolved.Kind != material.ConnectionKind || resolved.ID != material.ConnectionID ||
		resolved.TenantID != material.TenantID || resolved.ApplicationID != material.ApplicationID ||
		resolved.RealmID != material.RealmID {
		return nil, federationErr("federation.connection_scope_denied", "connection ownership changed after federation start")
	}
	return resolved, nil
}

// Callback validates callback state/provider responses, links or JIT
// provisions a realm account under verified-email/membership rules, and
// issues a session using IssueSession.
func (s *FederationService) Callback(ctx context.Context, params FederationCallbackParams) (*FederationCallbackResult, error) {
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	if s.provider == nil {
		return nil, federationErr("federation.provider_unavailable", "federation provider client is not configured")
	}
	now := s.nowUTC()
	material, _, err := s.consumeFederationState(ctx, params.State, now)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(params.Error) != "" {
		return nil, federationErr("federation.provider_denied", "provider denied the authorization request")
	}
	code := strings.TrimSpace(params.Code)
	if code == "" {
		return nil, federationErr("federation.invalid_request", "code is required")
	}
	callbackRedirect := strings.TrimSpace(params.RedirectURI)
	if callbackRedirect != "" && callbackRedirect != material.RedirectURI {
		return nil, ErrFederationRedirectMismatch
	}
	resolved, err := s.revalidateMaterialConnection(ctx, s.st.Pool(), material, false)
	if err != nil {
		return nil, err
	}
	if err := s.validateFederationClientRedirect(ctx, s.st.Pool(), resolved, material.ClientID, material.RedirectURI); err != nil {
		return nil, err
	}
	metadata, err := s.discoverFederationMetadata(ctx, resolved.Settings)
	if err != nil {
		return nil, err
	}
	expectedIssuer := strings.TrimSpace(resolved.Settings.Issuer)
	if expectedIssuer == "" {
		expectedIssuer = strings.TrimSpace(metadata.Issuer)
	}
	jwksURI := strings.TrimSpace(resolved.Settings.JWKSURI)
	if jwksURI == "" {
		jwksURI = strings.TrimSpace(metadata.JWKSURI)
	}
	if jwksURI == "" {
		return nil, federationErr("federation.provider_contract", "provider jwks_uri is not configured")
	}
	tokenResp, err := s.provider.ExchangeCode(ctx, FederationProviderTokenRequest{
		TokenURL: metadata.TokenEndpoint, ClientID: resolved.Settings.ClientID,
		ClientSecret: resolved.Settings.ClientSecret, Code: code,
		RedirectURI: material.RedirectURI, CodeVerifier: material.CodeVerifier,
		Issuer: expectedIssuer, JWKSURI: jwksURI, Nonce: material.Nonce,
		RequireVerifiedEmail: s.requireVerifiedEmail,
	})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(tokenResp.AccessToken) == "" {
		return nil, federationErr("federation.provider_contract", "provider token response is missing access_token")
	}
	if tokenType := strings.TrimSpace(tokenResp.TokenType); tokenType != "" && !strings.EqualFold(tokenType, "Bearer") {
		return nil, federationErr("federation.provider_contract", "provider token_type must be Bearer")
	}
	var idTokenNonce, idTokenSubject string
	if tokenResp.IDTokenClaims != nil {
		idTokenNonce = tokenResp.IDTokenClaims.Nonce
		idTokenSubject = tokenResp.IDTokenClaims.Subject
	} else {
		idTokenNonce, idTokenSubject, err = parseFederationIDTokenClaims(tokenResp.IDToken)
		if err != nil {
			return nil, err
		}
	}
	if subtle.ConstantTimeCompare([]byte(idTokenNonce), []byte(material.Nonce)) != 1 {
		return nil, ErrFederationNonceMismatch
	}
	userinfo, err := s.provider.FetchUserinfo(ctx, FederationProviderUserinfoRequest{
		UserinfoURL: metadata.UserinfoEndpoint, AccessToken: tokenResp.AccessToken,
	})
	if err != nil {
		return nil, err
	}
	subject := strings.TrimSpace(userinfo.Subject)
	email := strings.ToLower(strings.TrimSpace(userinfo.Email))
	if subject == "" || email == "" {
		return nil, federationErr("federation.provider_contract", "provider userinfo response is missing subject or email")
	}
	if idTokenSubject != "" && idTokenSubject != subject {
		return nil, ErrFederationSubjectMismatch
	}
	if s.requireVerifiedEmail && !userinfo.EmailVerified {
		return nil, ErrFederationEmailUnverified
	}
	if federationEmailDomain(email) != material.Domain {
		return nil, federationErr("federation.email_domain_mismatch", "verified provider email domain does not match connection domain")
	}
	if strings.Count(email, "@") != 1 {
		return nil, federationErr("federation.email_unverified", "provider email is invalid")
	}

	var result *FederationCallbackResult
	err = s.withTx(ctx, func(tx pgx.Tx) error {
		txResolved, err := s.revalidateMaterialConnection(ctx, tx, material, true)
		if err != nil {
			return err
		}
		if err := s.validateFederationClientRedirect(ctx, tx, txResolved, material.ClientID, material.RedirectURI); err != nil {
			return err
		}
		subjectHash, err := HashFederationSubject(s.cfg.TokenSecret, txResolved.ID, subject)
		if err != nil {
			return err
		}
		linkKey := "federation-link:" + txResolved.Kind + ":" + txResolved.ID + ":" + subjectHash
		if err := s.fedRepo.LockFederationLink(ctx, tx, linkKey); err != nil {
			return mapFederationStoreError(err)
		}
		existing, err := s.fedRepo.LookupFederatedIdentityLoose(ctx, tx, txResolved.RealmID, txResolved.ID, subjectHash, true)
		if err != nil {
			return mapFederationStoreError(err)
		}
		var accountID string
		var federatedIdentityID string
		linked := false
		jit := false
		now = s.nowUTC()

		ctxType := "tenant"
		if txResolved.TenantID == "" {
			ctxType = "app"
		}
		if existing != nil {
			if existing.Status != "active" || existing.DeletedAt != nil {
				return ErrFederationIdentityInactive
			}
			if existing.RealmID != txResolved.RealmID || existing.ConnectionID != txResolved.ID {
				return federationErr("federation.identity_conflict", "federated identity binding mismatch")
			}
			accountID = existing.AccountID
			federatedIdentityID = existing.ID
			if err := s.requireFederationContextMembership(ctx, tx, txResolved, accountID, ctxType, now); err != nil {
				return err
			}
			if err := s.fedRepo.MarkFederatedIdentityAuthenticated(ctx, tx, existing.ID, accountID, now); err != nil {
				return mapFederationStoreError(err)
			}
		} else {
			emailHash := HashAccountIdentifier(s.cfg.TokenSecret, email)
			if err := s.fedRepo.LockFederationLink(ctx, tx, "federation-email:"+txResolved.RealmID+":"+emailHash); err != nil {
				return mapFederationStoreError(err)
			}
			accountIDs, err := s.fedRepo.LookupActiveAccountIDsByVerifiedEmail(ctx, tx, txResolved.RealmID, emailHash)
			if err != nil {
				return mapFederationStoreError(err)
			}
			switch len(accountIDs) {
			case 0:
				if !txResolved.Settings.JITProvisioning {
					return federationErr("federation.account_not_linked", "provider identity is not linked to a realm account")
				}
				accountID, federatedIdentityID, err = s.provisionFederationJITAccount(ctx, tx, txResolved, subjectHash, email, emailHash, userinfo.Name, now)
				if err != nil {
					return err
				}
				jit = true
			case 1:
				if txResolved.Settings.EmailLinking == "disabled" {
					return federationErr("federation.account_not_linked", "email linking is disabled for this connection")
				}
				accountID = accountIDs[0]
				if err := s.requireFederationContextMembership(ctx, tx, txResolved, accountID, ctxType, now); err != nil {
					return err
				}
				id, err := newV7(now)
				if err != nil {
					return federationErrCause("federation.internal_error", "federated identity id generation failed", err)
				}
				federatedIdentityID = id
				rec := &federatedidentitydef.FederatedIdentity{
					ID: id, AccountID: accountID, ConnectionID: txResolved.ID,
					ProviderSubjectHash: subjectHash, RealmID: txResolved.RealmID,
					Status: "active", CreatedBy: accountID, UpdatedBy: accountID,
					LastAuthenticatedAt: &now, CreatedAt: now, UpdatedAt: now,
				}
				if err := s.fedRepo.InsertFederatedIdentity(ctx, tx, rec); err != nil {
					return mapFederationStoreError(err)
				}
				linked = true
			default:
				return federationErr("federation.account_ambiguous", "verified email matches multiple realm accounts")
			}
		}
		account, err := s.st.LookupAccount(ctx, tx, accountID)
		if err != nil {
			return federationErrCause("federation.internal_error", "account lookup failed", err)
		}
		if account == nil || account.DeletedAt != nil {
			return ErrFederationAccountInactive
		}
		if account.Status != "active" {
			return ErrFederationAccountInactive
		}
		if account.RealmID != txResolved.RealmID {
			return federationErr("federation.account_not_linked", "account belongs to a different realm")
		}
		// JIT inserts membership rows above; existing links were checked
		// explicitly before this point.
		sessionCtxType := "app"
		if txResolved.TenantID != "" {
			sessionCtxType = "tenant"
		}
		pair, err := IssueSession(ctx, s.st, tx, s.cfg, SessionParams{
			AccountID: accountID, ApplicationID: txResolved.ApplicationID,
			RealmID: txResolved.RealmID, TenantID: txResolved.TenantID,
			UserID: accountID, ClientID: material.ClientID,
			ContextType: sessionCtxType, AssuranceLevel: "aal1",
			AuthMethods: []string{"federation"},
		}, now)
		if err != nil {
			if FederationErrorCode(err) != "" {
				return err
			}
			return federationErrCause("federation.internal_error", "session issuance failed", err)
		}
		result = &FederationCallbackResult{
			ConnectionID: txResolved.ID, ConnectionKind: txResolved.Kind,
			FederatedIdentityID: federatedIdentityID, AccountID: accountID,
			TenantID: txResolved.TenantID, ApplicationID: txResolved.ApplicationID,
			RealmID: txResolved.RealmID, ClientID: material.ClientID,
			ContextType: sessionCtxType, Linked: linked, JITProvisioned: jit,
			AssuranceLevel: "aal1", AuthMethods: []string{"federation"},
			Pair: pair, ExpiresAt: pair.ExpiresAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *FederationService) requireFederationContextMembership(ctx context.Context, q store.Querier, resolved *federationResolvedConnection, accountID, contextType string, now time.Time) error {
	account, err := s.st.LookupAccount(ctx, q, accountID)
	if err != nil {
		return federationErrCause("federation.internal_error", "account lookup failed", err)
	}
	if account == nil || account.DeletedAt != nil || account.Status != "active" {
		return ErrFederationAccountInactive
	}
	if account.RealmID != resolved.RealmID {
		return federationErr("federation.account_not_linked", "account belongs to a different realm")
	}
	if contextType == "tenant" {
		if resolved.TenantID == "" {
			return federationErr("federation.membership_required", "tenant context is missing")
		}
		ok, err := s.st.IsTenantMember(ctx, q, resolved.TenantID, accountID, now)
		if err != nil {
			return federationErrCause("federation.internal_error", "tenant membership lookup failed", err)
		}
		if !ok {
			return federationErr("federation.membership_required", "active tenant membership is required to link this account")
		}
		return nil
	}
	membershipID, err := s.st.LookupActiveApplicationMembershipID(ctx, q, resolved.ApplicationID, accountID, now)
	if err != nil {
		return federationErrCause("federation.internal_error", "application membership lookup failed", err)
	}
	if membershipID == "" {
		return federationErr("federation.membership_required", "active application membership is required to link this account")
	}
	return nil
}

func (s *FederationService) provisionFederationJITAccount(ctx context.Context, tx pgx.Tx, resolved *federationResolvedConnection, subjectHash, email, emailHash, displayName string, now time.Time) (accountID, federatedIdentityID string, err error) {
	accountID, err = newV7(now)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "account id generation failed", err)
	}
	identifierID, err := newV7(now)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "identifier id generation failed", err)
	}
	appMembershipID, err := newV7(now)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "application membership id generation failed", err)
	}
	tenantMembershipID := ""
	if resolved.TenantID != "" {
		tenantMembershipID, err = newV7(now)
		if err != nil {
			return "", "", federationErrCause("federation.internal_error", "tenant membership id generation failed", err)
		}
	}
	sealedEmail, err := mfaSealValue(email, s.cfg.TokenSecret)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "email display encryption failed", err)
	}
	sealedName := ""
	if strings.TrimSpace(displayName) != "" {
		sealedName, err = mfaSealValue(strings.TrimSpace(displayName), s.cfg.TokenSecret)
		if err != nil {
			return "", "", federationErrCause("federation.internal_error", "display name encryption failed", err)
		}
	}
	if err := s.fedRepo.InsertFederationJITAccount(ctx, tx, store.FederationJITAccountInput{
		AccountID: accountID, IdentifierID: identifierID,
		ApplicationMembershipID: appMembershipID, TenantMembershipID: tenantMembershipID,
		RealmID: resolved.RealmID, ApplicationID: resolved.ApplicationID,
		TenantID: resolved.TenantID, Email: email, EmailNormalizedHash: emailHash,
		DisplayNameEncrypted: sealedName, EmailDisplayValueEncrypted: sealedEmail,
		ActorID: accountID, Now: now,
	}); err != nil {
		return "", "", federationErrCause("federation.jit_failed", "just-in-time account provisioning failed", err)
	}
	federatedIdentityID, err = newV7(now)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "federated identity id generation failed", err)
	}
	rec := &federatedidentitydef.FederatedIdentity{
		ID: federatedIdentityID, AccountID: accountID, ConnectionID: resolved.ID,
		ProviderSubjectHash: subjectHash, RealmID: resolved.RealmID,
		Status: "active", CreatedBy: accountID, UpdatedBy: accountID,
		LastAuthenticatedAt: &now, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.fedRepo.InsertFederatedIdentity(ctx, tx, rec); err != nil {
		return "", "", mapFederationStoreError(err)
	}
	return accountID, federatedIdentityID, nil
}

// HashFederationSubject computes the purpose-bound stored provider subject
// hash for an exact connection + upstream subject pair.
func HashFederationSubject(secret, connectionID, subject string) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", ErrMisconfigured
	}
	// Reuse the package tokenDigest HMAC construction; include connection id
	// in both the scope and value so subjects cannot collide across providers.
	return tokenDigest(secret, "federation-subject", strings.TrimSpace(connectionID)+"|"+strings.TrimSpace(subject))
}

// federationDebugSummary is reserved for bounded diagnostics; it never
// includes secrets, state, nonce, verifier, or provider tokens.
func federationDebugSummary(connectionID, kind, status string) string {
	return fmt.Sprintf("connection=%s kind=%s status=%s", connectionID, kind, status)
}
