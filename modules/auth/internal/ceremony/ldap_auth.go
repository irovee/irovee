package ceremony

// LDAP/AD directory authentication ceremony.
//
// A directory login resolves one active canonical realm/application
// identity_connections row by id/key plus an exact verified domain, verifies
// tenant/realm/application/client bindings, and calls the configured
// directory adapter outside any database transaction with a bounded timeout.
// On a verified directory identity it links/JIT-provisions a realm account
// under the same verified-email, membership, email-linking, and JIT rules as
// the OIDC ceremony, then issues a session exclusively through IssueSession.
// Directory passwords are in-memory ceremony input only: never persisted,
// cached, logged, audited, or placed in errors. Groups are allowlisted and
// never grant platform permissions or tenant authority implicitly.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	federatedidentitydef "github.com/irovee/irovee/modules/auth/domain/federatedidentity"
	"github.com/irovee/irovee/modules/auth/store"
)

// LDAPDirectoryConfigResolver resolves deployment-owned directory settings
// for an active canonical identity_connections row. Nil or error fails
// closed. Construction performs no network or database I/O.
type LDAPDirectoryConfigResolver func(ctx context.Context, connection *store.IdentityConnectionRow) (LDAPDirectoryConnectionConfig, error)

// LDAPDirectoryAuthServiceOptions configures the directory authentication
// ceremony. Enabled defaults to false; connection/application allowlists are
// mandatory and fail closed when empty.
type LDAPDirectoryAuthServiceOptions struct {
	Config                Config
	Enabled               bool
	Gateway               LDAPDirectoryAuthenticator
	ConfigResolver        LDAPDirectoryConfigResolver
	AllowedConnectionIDs  []string
	AllowedApplicationIDs []string
	Timeout               time.Duration
	Now                   func() time.Time
}

// LDAPDirectoryAuthService runs LDAP/AD directory authentication ceremonies.
type LDAPDirectoryAuthService struct {
	fed                   *FederationService
	gateway               LDAPDirectoryAuthenticator
	configResolver        LDAPDirectoryConfigResolver
	allowedConnectionIDs  map[string]bool
	allowedApplicationIDs map[string]bool
	timeout               time.Duration
	now                   func() time.Time
}

// LDAPDirectoryAuthParams carries public directory login parameters. Authority
// derives only from stored connection/domain/client rows; none of these
// fields selects tenant/realm/application scope. Password is sensitive.
type LDAPDirectoryAuthParams struct {
	ConnectionID string
	Domain       string
	ClientID     string
	RedirectURI  string
	Identity     string
	Password     string
}

type ldapResolvedDirectoryConnection struct {
	row       *store.IdentityConnectionRow
	domainRow *store.ConnectionDomainRow
	tenantID  string
	domain    string
}

// NewLDAPDirectoryAuthService constructs the service without network I/O.
func NewLDAPDirectoryAuthService(st *store.Store, opts LDAPDirectoryAuthServiceOptions) (*LDAPDirectoryAuthService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	if !opts.Enabled {
		return nil, federationErr("federation.misconfigured", "ldap directory auth service is disabled")
	}
	if opts.Gateway == nil {
		return nil, federationErr("federation.misconfigured", "ldap directory gateway adapter is not configured")
	}
	if opts.ConfigResolver == nil {
		return nil, federationErr("federation.misconfigured", "ldap directory connection configuration resolver is not configured")
	}
	if opts.Timeout < 0 {
		return nil, federationErr("federation.misconfigured", "ldap directory timeout must not be negative")
	}
	if opts.Timeout > MaxFederationProviderTimeout {
		return nil, federationErr("federation.misconfigured", "ldap directory timeout exceeds bound")
	}
	timeout := opts.Timeout
	if timeout == 0 {
		timeout = DefaultFederationProviderTimeout
	}
	connIDs := make(map[string]bool, len(opts.AllowedConnectionIDs))
	for _, raw := range opts.AllowedConnectionIDs {
		id := strings.TrimSpace(raw)
		if !federationUUIDLike(id) {
			return nil, federationErr("federation.misconfigured", "ldap directory connection allowlist contains an invalid id")
		}
		connIDs[id] = true
	}
	if len(connIDs) == 0 {
		return nil, federationErr("federation.misconfigured", "ldap directory connection allowlist is required")
	}
	appIDs := make(map[string]bool, len(opts.AllowedApplicationIDs))
	for _, raw := range opts.AllowedApplicationIDs {
		id := strings.TrimSpace(raw)
		if !federationUUIDLike(id) {
			return nil, federationErr("federation.misconfigured", "ldap directory application allowlist contains an invalid id")
		}
		appIDs[id] = true
	}
	if len(appIDs) == 0 {
		return nil, federationErr("federation.misconfigured", "ldap directory application allowlist is required")
	}
	now := opts.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	fed, err := NewFederationService(st, FederationServiceOptions{
		Config: opts.Config,
		Now:    now,
	})
	if err != nil {
		return nil, err
	}
	return &LDAPDirectoryAuthService{
		fed:                   fed,
		gateway:               opts.Gateway,
		configResolver:        opts.ConfigResolver,
		allowedConnectionIDs:  connIDs,
		allowedApplicationIDs: appIDs,
		timeout:               timeout,
		now:                   now,
	}, nil
}

func (s *LDAPDirectoryAuthService) nowUTC() time.Time { return s.now().UTC() }

func (s *LDAPDirectoryAuthService) resolveDirectoryConnection(ctx context.Context, q store.Querier, connectionRef, domain string, forUpdate bool) (*ldapResolvedDirectoryConnection, error) {
	connectionRef = strings.TrimSpace(connectionRef)
	if connectionRef == "" {
		return nil, federationErr("federation.invalid_request", "connection_id is required")
	}
	normalizedDomain, err := NormalizeFederationDomain(domain)
	if err != nil {
		return nil, err
	}
	var row *store.IdentityConnectionRow
	if federationUUIDLike(connectionRef) {
		found, lookupErr := s.fed.identityRepo.LookupIdentityConnectionForFederation(ctx, q, connectionRef, forUpdate)
		if lookupErr != nil {
			if errors.Is(lookupErr, store.ErrIdentityConnectionNotFound) {
				return nil, federationErr("federation.connection_not_found", "identity connection was not found")
			}
			return nil, mapProviderConnectionStoreError(lookupErr)
		}
		row = found
	} else {
		found, lookupErr := s.fed.identityRepo.FindIdentityConnectionByKey(ctx, q, connectionRef)
		if lookupErr != nil {
			if errors.Is(lookupErr, store.ErrIdentityConnectionNotFound) {
				return nil, federationErr("federation.connection_not_found", "identity connection was not found")
			}
			return nil, mapProviderConnectionStoreError(lookupErr)
		}
		if forUpdate {
			found, lookupErr = s.fed.identityRepo.LookupIdentityConnectionForFederation(ctx, q, found.ID, true)
			if lookupErr != nil {
				if errors.Is(lookupErr, store.ErrIdentityConnectionNotFound) {
					return nil, federationErr("federation.connection_not_found", "identity connection was not found")
				}
				return nil, mapProviderConnectionStoreError(lookupErr)
			}
		}
		row = found
	}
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
	if strings.ToLower(strings.TrimSpace(row.Protocol)) != "ldap" {
		return nil, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the ldap directory ceremony")
	}
	domainRow, err := s.fed.providerRepo.LookupVerifiedConnectionDomainForConnection(ctx, q, row.ID, normalizedDomain)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	tenantID := strings.TrimSpace(domainRow.TenantID)
	if tenantID == "" {
		return nil, federationErr("federation.connection_scope_denied", "verified domain has no tenant ownership")
	}
	if err := s.fed.identityRepo.CheckIdentityConnectionScope(ctx, q, row.ApplicationID, row.RealmID, row.ClientID); err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	if err := s.fed.providerRepo.CheckProviderConnectionTenantScope(ctx, q, tenantID, row.ApplicationID, row.RealmID); err != nil {
		return nil, federationErr("federation.connection_scope_denied", "directory connection tenant scope is not valid")
	}
	return &ldapResolvedDirectoryConnection{
		row: row, domainRow: domainRow, tenantID: tenantID, domain: normalizedDomain,
	}, nil
}

func (s *LDAPDirectoryAuthService) connectionAllowed(res *ldapResolvedDirectoryConnection) error {
	if res == nil || res.row == nil {
		return federationErr("federation.connection_scope_denied", "identity connection is not enabled for directory authentication")
	}
	if !s.allowedConnectionIDs[res.row.ID] || !s.allowedApplicationIDs[res.row.ApplicationID] {
		return federationErr("federation.connection_scope_denied", "identity connection is not enabled for directory authentication")
	}
	return nil
}

func (s *LDAPDirectoryAuthService) resolveConnectionConfig(ctx context.Context, row *store.IdentityConnectionRow) (LDAPDirectoryConnectionConfig, error) {
	if s.configResolver == nil {
		return LDAPDirectoryConnectionConfig{}, federationErr("federation.misconfigured", "ldap directory connection configuration resolver is not configured")
	}
	raw, err := s.configResolver(ctx, row)
	if err != nil {
		if FederationErrorCode(err) != "" {
			return LDAPDirectoryConnectionConfig{}, err
		}
		return LDAPDirectoryConnectionConfig{}, federationErr("federation.connection_invalid", "directory connection configuration is unavailable")
	}
	return normalizeLDAPDirectoryConnectionConfig(raw, row)
}

func (s *LDAPDirectoryAuthService) validateDirectoryClient(ctx context.Context, q store.Querier, res *ldapResolvedDirectoryConnection, cfg *LDAPDirectoryConnectionConfig, clientID, redirectURI string) (string, error) {
	clientID = strings.TrimSpace(clientID)
	redirectURI = strings.TrimSpace(redirectURI)
	if clientID == "" {
		return "", federationErr("federation.invalid_request", "client_id is required")
	}
	if !federationUUIDLike(clientID) {
		return "", federationErr("federation.client_invalid", "client is invalid")
	}
	clientRec, err := s.fed.st.LookupOAuthClientByID(ctx, q, clientID)
	if err != nil {
		return "", federationErr("federation.internal_error", "client lookup failed")
	}
	if clientRec == nil {
		return "", federationErr("federation.client_invalid", "client is invalid")
	}
	if err := clientUsableForFederation(clientRec); err != nil {
		return "", err
	}
	if clientRec.ApplicationID != res.row.ApplicationID {
		return "", federationErr("federation.client_invalid", "client is not owned by connection application")
	}
	if strings.TrimSpace(res.row.ClientID) != "" && res.row.ClientID != clientRec.ID {
		return "", federationErr("federation.client_invalid", "client is not bound to identity connection")
	}
	if redirectURI != "" {
		redirectRows, err := s.fed.st.ListClientRedirectURIs(ctx, q, clientRec.ApplicationID, clientRec.ID)
		if err != nil {
			return "", federationErr("federation.internal_error", "client redirect lookup failed")
		}
		if !RedirectAllowedExact(clientRec.RedirectUris, redirectRows, redirectURI) {
			return "", federationErr("federation.redirect_not_allowed", "redirect_uri is not allowed for client")
		}
		origin, err := federationRedirectOrigin(redirectURI)
		if err != nil {
			return "", err
		}
		if !federationOriginAllowed(origin, cfg.RedirectOrigins) {
			return "", federationErr("federation.redirect_not_allowed", "redirect origin is not allowed for connection")
		}
	}
	allowed, err := s.fed.providerRepo.CheckConnectionClientAllowed(ctx, q, res.tenantID, res.row.ID, clientRec.ID)
	if err != nil {
		return "", federationErr("federation.internal_error", "connection client lookup failed")
	}
	if !allowed {
		return "", federationErr("federation.client_not_allowed", "client is not enabled for this connection")
	}
	return clientRec.ID, nil
}

// Authenticate performs a directory login and returns the same session result
// shape as the federation callback.
func (s *LDAPDirectoryAuthService) Authenticate(ctx context.Context, params LDAPDirectoryAuthParams) (*FederationCallbackResult, error) {
	if s == nil || s.fed == nil {
		return nil, federationErr("federation.misconfigured", "ldap directory auth service is not configured")
	}
	if s.fed.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	if ctx == nil {
		ctx = context.Background()
	}
	params.ConnectionID = strings.TrimSpace(params.ConnectionID)
	params.Domain = strings.TrimSpace(params.Domain)
	params.ClientID = strings.TrimSpace(params.ClientID)
	params.RedirectURI = strings.TrimSpace(params.RedirectURI)
	bindIdentity, err := NormalizeLDAPDirectoryBindIdentity(params.Identity)
	if err != nil {
		return nil, err
	}
	if params.Password == "" {
		return nil, federationErr("federation.directory_credentials_invalid", "directory password is required")
	}
	if len(params.Password) > LDAPDirectoryMaxPasswordLength {
		return nil, federationErr("federation.invalid_request", "directory password exceeds bound")
	}
	if params.ConnectionID == "" {
		return nil, federationErr("federation.invalid_request", "connection_id is required")
	}
	if params.ClientID == "" {
		return nil, federationErr("federation.invalid_request", "client_id is required")
	}
	domainRaw := params.Domain
	if domainRaw == "" && strings.Contains(bindIdentity, "@") {
		parts := strings.SplitN(bindIdentity, "@", 2)
		if len(parts) == 2 {
			domainRaw = parts[1]
		}
	}
	domain, err := NormalizeFederationDomain(domainRaw)
	if err != nil {
		return nil, err
	}
	resolved, err := s.resolveDirectoryConnection(ctx, s.fed.st.Pool(), params.ConnectionID, domain, false)
	if err != nil {
		return nil, err
	}
	if err := s.connectionAllowed(resolved); err != nil {
		return nil, err
	}
	cfg, err := s.resolveConnectionConfig(ctx, resolved.row)
	if err != nil {
		return nil, err
	}
	if _, err := s.validateDirectoryClient(ctx, s.fed.st.Pool(), resolved, &cfg, params.ClientID, params.RedirectURI); err != nil {
		return nil, err
	}
	authReq := LDAPDirectoryAuthenticationRequest{
		ConnectionID:        resolved.row.ID,
		Profile:             cfg.Profile,
		BindIdentity:        bindIdentity,
		Password:            params.Password,
		SearchBase:          cfg.SearchBase,
		FilterKey:           cfg.FilterKey,
		StableIdentifier:    cfg.StableIdentifier,
		Attributes:          append([]string(nil), cfg.Attributes...),
		GroupAllowlist:      append([]string(nil), cfg.GroupAllowlist...),
		CredentialSecretRef: strings.TrimSpace(resolved.row.SecretRef),
	}
	authCtx, cancel := context.WithTimeout(ctx, s.timeout)
	result, authErr := s.gateway.Authenticate(authCtx, authReq)
	timedOut := errors.Is(authCtx.Err(), context.DeadlineExceeded) || isFederationTimeout(authErr)
	cancel()
	if authErr != nil {
		if FederationErrorCode(authErr) != "" {
			return nil, authErr
		}
		if timedOut {
			return nil, federationErr("federation.provider_timeout", "directory authentication timed out")
		}
		return nil, federationErr("federation.provider_unavailable", "directory authentication failed")
	}
	if timedOut {
		return nil, federationErr("federation.provider_timeout", "directory authentication timed out")
	}
	verified, err := validateLDAPDirectoryAuthenticationResult(result, bindIdentity, cfg.GroupAllowlist)
	if err != nil {
		return nil, err
	}
	email := verified.Email
	if !verified.EmailVerified {
		return nil, ErrFederationEmailUnverified
	}
	if federationEmailDomain(email) != domain {
		return nil, federationErr("federation.email_domain_mismatch", "verified directory email domain does not match connection domain")
	}
	if strings.Count(email, "@") != 1 {
		return nil, federationErr("federation.email_unverified", "directory email is invalid")
	}

	var out *FederationCallbackResult
	err = s.fed.withTx(ctx, func(tx pgx.Tx) error {
		txResolved, err := s.resolveDirectoryConnection(ctx, tx, resolved.row.ID, domain, true)
		if err != nil {
			return err
		}
		if err := s.connectionAllowed(txResolved); err != nil {
			return err
		}
		if txResolved.row.ConfigVersion != resolved.row.ConfigVersion ||
			txResolved.tenantID != resolved.tenantID ||
			txResolved.row.ApplicationID != resolved.row.ApplicationID ||
			txResolved.row.RealmID != resolved.row.RealmID {
			return federationErr("federation.connection_scope_denied", "identity connection scope changed during authentication")
		}
		clientID, err := s.validateDirectoryClient(ctx, tx, txResolved, &cfg, params.ClientID, params.RedirectURI)
		if err != nil {
			return err
		}
		now := s.fed.nowUTC()
		subjectHash, err := HashFederationSubject(s.fed.cfg.TokenSecret, txResolved.row.ID, verified.Subject)
		if err != nil {
			return err
		}
		linkKey := "federation-link:identity:" + txResolved.row.ID + ":" + subjectHash
		if err := s.fed.fedRepo.LockFederationLink(ctx, tx, linkKey); err != nil {
			return mapFederationStoreError(err)
		}
		existing, err := s.fed.fedRepo.LookupFederatedIdentityLoose(ctx, tx, txResolved.row.RealmID, txResolved.row.ID, subjectHash, true)
		if err != nil {
			return mapFederationStoreError(err)
		}
		ctxType := "tenant"
		if txResolved.tenantID == "" {
			ctxType = "app"
		}
		settings := FederationProviderSettings{
			EmailLinking: cfg.EmailLinking, JITProvisioning: cfg.JITProvisioning,
		}
		resolvedForMembership := &federationResolvedConnection{
			Kind: "identity", ID: txResolved.row.ID, TenantID: txResolved.tenantID,
			ApplicationID: txResolved.row.ApplicationID, RealmID: txResolved.row.RealmID,
			ConnectionKey: txResolved.row.ConnectionKey, Protocol: txResolved.row.Protocol,
			Issuer: txResolved.row.Issuer, Status: txResolved.row.Status,
			Settings: settings, DomainRow: txResolved.domainRow,
		}
		var accountID, federatedIdentityID string
		linked := false
		jit := false
		if existing != nil {
			if existing.Status != "active" || existing.DeletedAt != nil {
				return ErrFederationIdentityInactive
			}
			if existing.RealmID != txResolved.row.RealmID || existing.ConnectionID != txResolved.row.ID {
				return federationErr("federation.identity_conflict", "federated identity binding mismatch")
			}
			accountID = existing.AccountID
			federatedIdentityID = existing.ID
			if err := s.fed.requireFederationContextMembership(ctx, tx, resolvedForMembership, accountID, ctxType, now); err != nil {
				return err
			}
			if err := s.fed.fedRepo.MarkFederatedIdentityAuthenticated(ctx, tx, existing.ID, accountID, now); err != nil {
				return mapFederationStoreError(err)
			}
		} else {
			emailHash := HashAccountIdentifier(s.fed.cfg.TokenSecret, email)
			if err := s.fed.fedRepo.LockFederationLink(ctx, tx, "federation-email:"+txResolved.row.RealmID+":"+emailHash); err != nil {
				return mapFederationStoreError(err)
			}
			accountIDs, err := s.fed.fedRepo.LookupActiveAccountIDsByVerifiedEmail(ctx, tx, txResolved.row.RealmID, emailHash)
			if err != nil {
				return mapFederationStoreError(err)
			}
			switch len(accountIDs) {
			case 0:
				if !cfg.JITProvisioning {
					return federationErr("federation.account_not_linked", "directory identity is not linked to a realm account")
				}
				accountID, federatedIdentityID, err = s.fed.provisionFederationJITAccount(ctx, tx, resolvedForMembership, subjectHash, email, emailHash, verified.DisplayName, now)
				if err != nil {
					return err
				}
				jit = true
			case 1:
				if cfg.EmailLinking == "disabled" {
					return federationErr("federation.account_not_linked", "email linking is disabled for this connection")
				}
				accountID = accountIDs[0]
				if err := s.fed.requireFederationContextMembership(ctx, tx, resolvedForMembership, accountID, ctxType, now); err != nil {
					return err
				}
				id, idErr := newV7(now)
				if idErr != nil {
					return federationErr("federation.internal_error", "federated identity id generation failed")
				}
				federatedIdentityID = id
				rec := &federatedidentitydef.FederatedIdentity{
					ID: id, AccountID: accountID, ConnectionID: txResolved.row.ID,
					ProviderSubjectHash: subjectHash, RealmID: txResolved.row.RealmID,
					Status: "active", CreatedBy: accountID, UpdatedBy: accountID,
					LastAuthenticatedAt: &now, CreatedAt: now, UpdatedAt: now,
				}
				if err := s.fed.fedRepo.InsertFederatedIdentity(ctx, tx, rec); err != nil {
					return mapFederationStoreError(err)
				}
				linked = true
			default:
				return federationErr("federation.account_ambiguous", "verified email matches multiple realm accounts")
			}
		}
		account, err := s.fed.st.LookupAccount(ctx, tx, accountID)
		if err != nil {
			return federationErr("federation.internal_error", "account lookup failed")
		}
		if account == nil || account.DeletedAt != nil || account.Status != "active" {
			return ErrFederationAccountInactive
		}
		if account.RealmID != txResolved.row.RealmID {
			return federationErr("federation.account_not_linked", "account belongs to a different realm")
		}
		sessionCtxType := "app"
		if txResolved.tenantID != "" {
			sessionCtxType = "tenant"
		}
		authMethods := []string{"federation", string(cfg.Profile)}
		pair, err := IssueSession(ctx, s.fed.st, tx, s.fed.cfg, SessionParams{
			AccountID: accountID, ApplicationID: txResolved.row.ApplicationID,
			RealmID: txResolved.row.RealmID, TenantID: txResolved.tenantID,
			UserID: accountID, ClientID: clientID,
			ContextType: sessionCtxType, AssuranceLevel: "aal1",
			AuthMethods: authMethods,
		}, now)
		if err != nil {
			if FederationErrorCode(err) != "" {
				return err
			}
			return federationErr("federation.internal_error", "session issuance failed")
		}
		out = &FederationCallbackResult{
			ConnectionID: txResolved.row.ID, ConnectionKind: "identity",
			FederatedIdentityID: federatedIdentityID, AccountID: accountID,
			TenantID: txResolved.tenantID, ApplicationID: txResolved.row.ApplicationID,
			RealmID: txResolved.row.RealmID, ClientID: clientID,
			ContextType: sessionCtxType, Linked: linked, JITProvisioned: jit,
			AssuranceLevel: "aal1", AuthMethods: append([]string(nil), authMethods...),
			Pair: pair, ExpiresAt: pair.ExpiresAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
