package ceremony

// Shared federation protocol integration helpers for SAML, LDAP/AD, and
// SCIM. These helpers stay inside the ceremony package so HTTP/root runtime
// code can wire the adapters without owning protocol validation, allowlist,
// or resolver internals.

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/irovee/irovee/modules/auth/store"
)

// SAMLDeploymentConfig is the deployment-owned SAML Service Provider default
// configuration applied to canonical identity_connections rows. The canonical
// identity_connections row currently stores lifecycle metadata (issuer,
// client_id, connection_key, status) but not a complete typed SAML settings
// document; these deployment defaults plus the row issuer supply the adapter
// settings until a governed per-connection typed config migration exists.
type SAMLDeploymentConfig struct {
	SPEntityID              string
	ACSURL                  string
	SSOURL                  string
	IdPCertificatePEM       string
	NameIDFormat            string
	RedirectOrigins         []string
	EmailLinking            string
	JITProvisioning         bool
	EmailAttribute          string
	EmailVerifiedAttribute  string
	DisplayNameAttribute    string
	SignatureAlgorithm      string
	SPPrivateKeySecretRef   string
	RequestSigningAlgorithm string
}

func samlSettingsFromDeployment(cfg SAMLDeploymentConfig, idpEntityID string) SAMLConnectionSettings {
	return SAMLConnectionSettings{
		IdPEntityID:             strings.TrimSpace(idpEntityID),
		SSOURL:                  cfg.SSOURL,
		CertificatePEM:          cfg.IdPCertificatePEM,
		SPEntityID:              cfg.SPEntityID,
		ACSURL:                  cfg.ACSURL,
		NameIDFormat:            cfg.NameIDFormat,
		RedirectOrigins:         append([]string(nil), cfg.RedirectOrigins...),
		EmailLinking:            cfg.EmailLinking,
		JITProvisioning:         cfg.JITProvisioning,
		EmailAttribute:          cfg.EmailAttribute,
		EmailVerifiedAttribute:  cfg.EmailVerifiedAttribute,
		DisplayNameAttribute:    cfg.DisplayNameAttribute,
		SignatureAlgorithm:      cfg.SignatureAlgorithm,
		RequestSigningAlgorithm: cfg.RequestSigningAlgorithm,
	}
}

// ValidateSAMLDeploymentConfig validates the deployment SAML defaults without
// performing network or database I/O. A configured SP private-key secret ref
// delays key material resolution to request time, but the request-signing
// algorithm shape is still validated here.
func ValidateSAMLDeploymentConfig(cfg SAMLDeploymentConfig) error {
	settings := samlSettingsFromDeployment(cfg, "https://idp.example.test")
	if strings.TrimSpace(cfg.SPPrivateKeySecretRef) != "" {
		// The resolved private key will be supplied by the secret resolver at
		// settings resolution time; validate the algorithm identifier here.
		if alg := strings.TrimSpace(cfg.RequestSigningAlgorithm); alg != "" {
			if _, ok := normalizeSAMLSignatureAlgorithm(alg); !ok {
				return federationErr("federation.connection_invalid", "SAML request signing algorithm is not allowed")
			}
		}
		settings.RequestSigningAlgorithm = ""
	}
	_, err := normalizeSAMLSettings(settings)
	return err
}

// NewSAMLDeploymentSettingsResolver builds the resolver used for canonical
// identity_connections rows. It validates deployment defaults at construction
// (no network/filesystem I/O) and resolves the optional SP request-signing
// private key through the federation secret resolver at request time.
func NewSAMLDeploymentSettingsResolver(cfg SAMLDeploymentConfig, secretResolver FederationSecretResolver) (SAMLSettingsResolver, error) {
	if err := ValidateSAMLDeploymentConfig(cfg); err != nil {
		return nil, err
	}
	ref := strings.TrimSpace(cfg.SPPrivateKeySecretRef)
	return func(ctx context.Context, row *store.IdentityConnectionRow) (SAMLConnectionSettings, error) {
		if row == nil {
			return SAMLConnectionSettings{}, federationErr("federation.connection_not_found", "identity connection was not found")
		}
		if protocol := strings.ToLower(strings.TrimSpace(row.Protocol)); protocol != "saml" {
			return SAMLConnectionSettings{}, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the SAML adapter")
		}
		if strings.TrimSpace(row.Issuer) == "" {
			return SAMLConnectionSettings{}, federationErr("federation.connection_invalid", "identity connection issuer is not configured")
		}
		settings := samlSettingsFromDeployment(cfg, row.Issuer)
		if ref != "" {
			if secretResolver == nil {
				return SAMLConnectionSettings{}, federationErr("federation.misconfigured", "SAML service provider signing key secret resolver is not configured")
			}
			secret, err := secretResolver(ctx, ref)
			if err != nil {
				if FederationErrorCode(err) != "" {
					return SAMLConnectionSettings{}, err
				}
				return SAMLConnectionSettings{}, federationErr("federation.connection_invalid", "SAML service provider signing key is unavailable")
			}
			settings.SPPrivateKeyPEM = strings.TrimSpace(secret)
		}
		return NormalizeSAMLConnectionSettings(settings)
	}, nil
}

// LDAPDeploymentConfig is the deployment-owned directory profile/search
// configuration applied to canonical identity_connections rows. Canonical
// identity_connections rows do not yet carry typed LDAP/AD profile columns;
// deployment defaults supply profile, search base, fixed filter key, stable
// identifier, returned attributes, group allowlist, and email linking policy.
type LDAPDeploymentConfig struct {
	Profile          LDAPDirectoryProfile
	SearchBase       string
	FilterKey        string
	StableIdentifier string
	Attributes       []string
	GroupAllowlist   []string
	EmailLinking     string
	JITProvisioning  bool
	RedirectOrigins  []string
}

func ldapConnectionConfigFromDeployment(cfg LDAPDeploymentConfig, connectionID string) LDAPDirectoryConnectionConfig {
	return LDAPDirectoryConnectionConfig{
		ConnectionID:     connectionID,
		Profile:          cfg.Profile,
		SearchBase:       cfg.SearchBase,
		FilterKey:        cfg.FilterKey,
		StableIdentifier: cfg.StableIdentifier,
		Attributes:       append([]string(nil), cfg.Attributes...),
		GroupAllowlist:   append([]string(nil), cfg.GroupAllowlist...),
		EmailLinking:     cfg.EmailLinking,
		JITProvisioning:  cfg.JITProvisioning,
		RedirectOrigins:  append([]string(nil), cfg.RedirectOrigins...),
	}
}

// ValidateLDAPDeploymentConfig validates the deployment directory defaults
// without network, filesystem, or database I/O.
func ValidateLDAPDeploymentConfig(cfg LDAPDeploymentConfig) error {
	row := &store.IdentityConnectionRow{ID: "00000000-0000-0000-0000-000000000000", Protocol: "ldap"}
	_, err := normalizeLDAPDirectoryConnectionConfig(ldapConnectionConfigFromDeployment(cfg, ""), row)
	return err
}

// NewLDAPDirectoryDeploymentConfigResolver builds the resolver used for
// canonical identity_connections rows from validated deployment defaults.
func NewLDAPDirectoryDeploymentConfigResolver(cfg LDAPDeploymentConfig) (LDAPDirectoryConfigResolver, error) {
	if err := ValidateLDAPDeploymentConfig(cfg); err != nil {
		return nil, err
	}
	return func(ctx context.Context, row *store.IdentityConnectionRow) (LDAPDirectoryConnectionConfig, error) {
		if row == nil {
			return LDAPDirectoryConnectionConfig{}, federationErr("federation.connection_not_found", "identity connection was not found")
		}
		protocol := strings.ToLower(strings.TrimSpace(row.Protocol))
		if protocol != "ldap" && protocol != "ad" {
			return LDAPDirectoryConnectionConfig{}, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the ldap directory adapter")
		}
		return ldapConnectionConfigFromDeployment(cfg, row.ID), nil
	}, nil
}

// SAMLProtocolService wraps the SAML adapter with deployment enablement and
// connection allowlist gating. Construction performs no I/O. An enabled
// service with an empty allowlist denies every connection (fail closed).
type SAMLProtocolService struct {
	svc     *SAMLService
	allowed map[string]bool
}

// NewSAMLProtocolService constructs the gated SAML protocol service.
func NewSAMLProtocolService(st *store.Store, opts SAMLServiceOptions, allowedConnections []string) (*SAMLProtocolService, error) {
	allowed := make(map[string]bool, len(allowedConnections))
	for _, raw := range allowedConnections {
		entry := strings.ToLower(strings.TrimSpace(raw))
		if entry == "" || len(entry) > 256 || hasSAMLCtl(entry) || strings.ContainsAny(entry, " \t\r\n") {
			return nil, federationErr("federation.misconfigured", "saml connection allowlist contains an invalid entry")
		}
		allowed[entry] = true
	}
	svc, err := NewSAMLService(st, opts)
	if err != nil {
		return nil, err
	}
	return &SAMLProtocolService{svc: svc, allowed: allowed}, nil
}

// Protocol identifies the adapter family.
func (s *SAMLProtocolService) Protocol() FederationProtocolKind {
	return FederationProtocolSAML
}

func (s *SAMLProtocolService) allowedEntry(values ...string) bool {
	if s == nil || len(s.allowed) == 0 {
		return false
	}
	for _, value := range values {
		if s.allowed[strings.ToLower(strings.TrimSpace(value))] {
			return true
		}
	}
	return false
}

// connectionRefAllowed resolves a connection reference (id or key) enough to
// evaluate the allowlist. Unknown references return allowed=true so the
// adapter returns its own typed not-found/invalid error without leaking
// existence through the gate.
func (s *SAMLProtocolService) connectionRefAllowed(ctx context.Context, ref string) (bool, error) {
	if s == nil || len(s.allowed) == 0 {
		return false, nil
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return false, nil
	}
	if s.allowedEntry(ref) {
		return true, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	q := s.svc.st.Pool()
	if federationUUIDLike(ref) {
		row, err := s.svc.identityRepo.LookupIdentityConnectionForFederation(ctx, q, ref, false)
		if err == nil && row != nil {
			return s.allowedEntry(row.ID, row.ConnectionKey), nil
		}
		if err != nil && !errors.Is(err, store.ErrIdentityConnectionNotFound) {
			return false, mapProviderConnectionStoreError(err)
		}
		providerRow, pErr := s.svc.providerRepo.LookupProviderConnectionForFederation(ctx, q, ref, false)
		if pErr == nil && providerRow != nil {
			return s.allowedEntry(providerRow.ID, providerRow.Name), nil
		}
		if pErr != nil && !errors.Is(pErr, store.ErrProviderConnectionNotFound) {
			return false, mapProviderConnectionStoreError(pErr)
		}
		return true, nil
	}
	row, err := s.svc.identityRepo.FindIdentityConnectionByKey(ctx, q, ref)
	if err == nil && row != nil {
		return s.allowedEntry(row.ID, row.ConnectionKey), nil
	}
	if err != nil && !errors.Is(err, store.ErrIdentityConnectionNotFound) {
		return false, mapProviderConnectionStoreError(err)
	}
	return true, nil
}

// StartLogin starts an SP-initiated SAML login after allowlist validation.
func (s *SAMLProtocolService) StartLogin(ctx context.Context, params SAMLStartParams) (*SAMLStartResult, error) {
	if s == nil || s.svc == nil {
		return nil, federationErr("federation.misconfigured", "SAML service is not configured")
	}
	if len(s.allowed) == 0 {
		return nil, federationErr("federation.connection_scope_denied", "SAML protocol connection allowlist is empty")
	}
	allowed, err := s.connectionRefAllowed(ctx, params.ConnectionID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, federationErr("federation.connection_scope_denied", "identity connection is not enabled for SAML authentication")
	}
	return s.svc.StartLogin(ctx, params)
}

// Callback consumes the SAML ACS response after verifying that the pending
// single-use state belongs to an allowlisted connection.
func (s *SAMLProtocolService) Callback(ctx context.Context, params SAMLCallbackParams) (*FederationCallbackResult, error) {
	if s == nil || s.svc == nil {
		return nil, federationErr("federation.misconfigured", "SAML service is not configured")
	}
	if len(s.allowed) == 0 {
		return nil, federationErr("federation.connection_scope_denied", "SAML protocol connection allowlist is empty")
	}
	connectionID, ok := s.peekSAMLStateConnection(ctx, params.RelayState)
	if ok {
		allowed, err := s.connectionRefAllowed(ctx, connectionID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, federationErr("federation.connection_scope_denied", "identity connection is not enabled for SAML authentication")
		}
	}
	return s.svc.Callback(ctx, params)
}

// ConsumeResponse is the accepted ADR callback alias.
func (s *SAMLProtocolService) ConsumeResponse(ctx context.Context, params SAMLCallbackParams) (*FederationCallbackResult, error) {
	return s.Callback(ctx, params)
}

func (s *SAMLProtocolService) peekSAMLStateConnection(ctx context.Context, relayState string) (string, bool) {
	if s == nil || s.svc == nil || s.svc.cfg.TokenSecret == "" {
		return "", false
	}
	relayState = strings.TrimSpace(relayState)
	if relayState == "" {
		return "", false
	}
	if ctx == nil {
		ctx = context.Background()
	}
	stateHash, err := tokenDigest(s.svc.cfg.TokenSecret, "federation-saml-state", relayState)
	if err != nil {
		return "", false
	}
	row, err := s.svc.stateRepo.LockFederationStateByHash(ctx, s.svc.st.Pool(), stateHash)
	if err != nil || row == nil {
		return "", false
	}
	if row.Status != "pending" || row.ConsumedAt != nil || !row.ExpiresAt.After(s.svc.nowUTC()) {
		return "", false
	}
	plain, err := mfaOpenValue(row.EncryptedMaterial, s.svc.cfg.TokenSecret)
	if err != nil {
		return "", false
	}
	var material samlStateMaterial
	if err := json.Unmarshal([]byte(plain), &material); err != nil {
		return "", false
	}
	if strings.TrimSpace(material.ConnectionID) == "" {
		return "", false
	}
	return material.ConnectionID, true
}
