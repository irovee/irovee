package ceremony

// SAML 2.0 Web SSO federation adapter (Auth is the Service Provider).
//
// The adapter is fail-closed by default and performs no network I/O:
//   - StartLogin resolves an active, allowlisted SAML identity connection by id
//     or key plus an exact normalized verified domain, validates the platform
//     client/redirect binding, and emits an SP-initiated HTTP-Redirect
//     AuthnRequest carrying a single-use RelayState correlation bound to the
//     request ID and exact connection/realm/application/tenant/client/domain.
//   - Callback consumes RelayState atomically, revalidates the stored
//     connection/config/client bindings, strictly parses and validates the
//     base64 SAMLResponse XML (pinned IdP certificate XML-DSig verification,
//     exact issuer/audience/destination/recipient/InResponseTo, bounded time
//     skew, duplicate-ID/wrapping/XXE/DTD/oversize defenses, unsigned or
//     unverified claims rejected), then links/JIT-provisions only through
//     realm-scoped federated identities and issues sessions exclusively via
//     IssueSession.

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	federatedidentitydef "github.com/irovee/irovee/modules/auth/domain/federatedidentity"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	samlNameIDFormatPersistent  = "urn:oasis:names:tc:SAML:2.0:nameid-format:persistent"
	samlNameIDFormatEmail       = "urn:oasis:names:tc:SAML:1.1:nameid-format:emailAddress"
	samlNameIDFormatUnspecified = "urn:oasis:names:tc:SAML:1.1:nameid-format:unspecified"
	samlBindingHTTPPost         = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST"
	samlBindingHTTPRedirect     = "urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect"
	samlStatusSuccess           = "urn:oasis:names:tc:SAML:2.0:status:Success"
	samlBearerMethod            = "urn:oasis:names:tc:SAML:2.0:cm:bearer"
)

const (
	defaultSAMLClockSkew = 30 * time.Second
	maxSAMLClockSkew     = 5 * time.Minute
)

var allowedSAMLNameIDFormats = map[string]bool{
	samlNameIDFormatPersistent:  true,
	samlNameIDFormatEmail:       true,
	samlNameIDFormatUnspecified: true,
}

// SAMLConnectionSettings is the normalized runtime configuration for one SAML
// connection. Integration supplies it through SAMLSettingsResolver because
// the canonical identity_connections row carries lifecycle metadata while
// protocol deployment configuration is resolved by the owning config layer.
// CertificatePEM may contain one or more overlapping PEM public certificates
// for rotation; CertificatesPEM adds further certificates.
type SAMLConnectionSettings struct {
	IdPEntityID             string
	SSOURL                  string
	SLOURL                  string
	CertificatePEM          string
	CertificatesPEM         []string
	SPEntityID              string
	ACSURL                  string
	NameIDFormat            string
	RedirectOrigins         []string
	EmailLinking            string
	JITProvisioning         bool
	SignatureAlgorithm      string
	EmailAttribute          string
	EmailVerifiedAttribute  string
	DisplayNameAttribute    string
	SPPrivateKeyPEM         string
	RequestSigningAlgorithm string
}

// SAMLVerifiedSettings carries validated, parsed material derived from
// SAMLConnectionSettings. It is never exposed outside the adapter.
type samlVerifiedSettings struct {
	SAMLConnectionSettings
	certs             []*x509.Certificate
	signatureAlg      string
	nameIDFormat      string
	emailAttr         string
	emailVerified     string
	displayNameAttr   string
	emailLinking      string
	spSigningKey      crypto.Signer
	requestSigningAlg samlSignatureAlgorithm
}

func hasSAMLCtl(value string) bool {
	for _, r := range value {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return true
		}
		if r == 0x7f {
			return true
		}
	}
	return false
}

func parseSAMLCertificatePEM(raw []string) ([]*x509.Certificate, error) {
	var certs []*x509.Certificate
	for _, source := range raw {
		trimmed := strings.TrimSpace(source)
		if trimmed == "" {
			continue
		}
		rest := []byte(trimmed)
		for len(rest) > 0 {
			rest = bytes.TrimSpace(rest)
			if len(rest) == 0 {
				break
			}
			if !bytes.HasPrefix(rest, []byte("-----BEGIN ")) {
				return nil, errors.New("certificate block is malformed")
			}
			block, remaining := pem.Decode(rest)
			if block == nil || block.Type != "CERTIFICATE" || len(block.Headers) != 0 {
				return nil, errors.New("certificate block is invalid")
			}
			cert, err := x509.ParseCertificate(block.Bytes)
			if err != nil {
				return nil, errors.New("certificate is invalid")
			}
			switch pub := cert.PublicKey.(type) {
			case *rsa.PublicKey:
				if pub == nil || pub.N.BitLen() < 2048 {
					return nil, errors.New("certificate key is weak")
				}
			case *ecdsa.PublicKey:
				if pub == nil || !(sameCurve(pub.Curve, elliptic.P256()) || sameCurve(pub.Curve, elliptic.P384()) || sameCurve(pub.Curve, elliptic.P521())) {
					return nil, errors.New("certificate key curve is unsupported")
				}
			default:
				return nil, errors.New("certificate key type is unsupported")
			}
			certs = append(certs, cert)
			if len(certs) > 8 {
				return nil, errors.New("too many configured certificates")
			}
			rest = remaining
		}
	}
	if len(certs) == 0 {
		return nil, errors.New("IdP signing certificate is required")
	}
	return certs, nil
}

func parseSAMLSPPrivateKey(raw string) (crypto.Signer, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, nil
	}
	block, rest := pem.Decode([]byte(trimmed))
	if block == nil || len(bytes.TrimSpace(rest)) != 0 || len(block.Headers) != 0 {
		return nil, errors.New("service provider signing key is invalid")
	}
	var signer crypto.Signer
	switch block.Type {
	case "RSA PRIVATE KEY":
		key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, errors.New("service provider signing key is invalid")
		}
		signer = key
	case "EC PRIVATE KEY":
		key, err := x509.ParseECPrivateKey(block.Bytes)
		if err != nil {
			return nil, errors.New("service provider signing key is invalid")
		}
		signer = key
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return nil, errors.New("service provider signing key is invalid")
		}
		typed, ok := key.(crypto.Signer)
		if !ok {
			return nil, errors.New("service provider signing key type is unsupported")
		}
		signer = typed
	default:
		return nil, errors.New("service provider signing key type is unsupported")
	}
	switch pub := signer.Public().(type) {
	case *rsa.PublicKey:
		if pub == nil || pub.N.BitLen() < 2048 {
			return nil, errors.New("service provider signing key is weak")
		}
	case *ecdsa.PublicKey:
		if pub == nil || !(sameCurve(pub.Curve, elliptic.P256()) || sameCurve(pub.Curve, elliptic.P384()) || sameCurve(pub.Curve, elliptic.P521())) {
			return nil, errors.New("service provider signing key curve is unsupported")
		}
	default:
		return nil, errors.New("service provider signing key type is unsupported")
	}
	return signer, nil
}

func normalizeSAMLSettings(in SAMLConnectionSettings) (*samlVerifiedSettings, error) {
	out := SAMLConnectionSettings{
		IdPEntityID:             strings.TrimSpace(in.IdPEntityID),
		SSOURL:                  strings.TrimSpace(in.SSOURL),
		SLOURL:                  strings.TrimSpace(in.SLOURL),
		CertificatePEM:          strings.TrimSpace(in.CertificatePEM),
		CertificatesPEM:         append([]string(nil), in.CertificatesPEM...),
		SPEntityID:              strings.TrimSpace(in.SPEntityID),
		ACSURL:                  strings.TrimSpace(in.ACSURL),
		NameIDFormat:            strings.TrimSpace(in.NameIDFormat),
		RedirectOrigins:         append([]string(nil), in.RedirectOrigins...),
		EmailLinking:            strings.ToLower(strings.TrimSpace(in.EmailLinking)),
		JITProvisioning:         in.JITProvisioning,
		SignatureAlgorithm:      strings.TrimSpace(in.SignatureAlgorithm),
		EmailAttribute:          strings.TrimSpace(in.EmailAttribute),
		EmailVerifiedAttribute:  strings.TrimSpace(in.EmailVerifiedAttribute),
		DisplayNameAttribute:    strings.TrimSpace(in.DisplayNameAttribute),
		SPPrivateKeyPEM:         strings.TrimSpace(in.SPPrivateKeyPEM),
		RequestSigningAlgorithm: strings.TrimSpace(in.RequestSigningAlgorithm),
	}
	if out.IdPEntityID == "" || out.SPEntityID == "" || out.SSOURL == "" || out.ACSURL == "" {
		return nil, federationErr("federation.connection_invalid", "SAML configuration requires idp_entity_id, sso_url, sp_entity_id, and acs_url")
	}
	for _, entity := range []string{out.IdPEntityID, out.SPEntityID} {
		if len(entity) > 512 || hasSAMLCtl(entity) {
			return nil, federationErr("federation.connection_invalid", "SAML entity identifier is invalid")
		}
	}
	if err := validateFederationProviderURL(out.SSOURL); err != nil {
		return nil, federationErrCause("federation.connection_invalid", "SAML sso_url is invalid", errors.New("invalid URL"))
	}
	if err := validateFederationProviderURL(out.ACSURL); err != nil {
		return nil, federationErrCause("federation.connection_invalid", "SAML acs_url is invalid", errors.New("invalid URL"))
	}
	if out.SLOURL != "" {
		if err := validateFederationProviderURL(out.SLOURL); err != nil {
			return nil, federationErrCause("federation.connection_invalid", "SAML slo_url is invalid", errors.New("invalid URL"))
		}
	}
	certSources := make([]string, 0, 1+len(out.CertificatesPEM))
	if out.CertificatePEM != "" {
		certSources = append(certSources, out.CertificatePEM)
	}
	for _, cert := range out.CertificatesPEM {
		certSources = append(certSources, strings.TrimSpace(cert))
	}
	certs, err := parseSAMLCertificatePEM(certSources)
	if err != nil {
		return nil, federationErrCause("federation.connection_invalid", "SAML signing certificate is invalid", errors.New("invalid certificate"))
	}
	if out.NameIDFormat == "" {
		out.NameIDFormat = samlNameIDFormatPersistent
	}
	if !allowedSAMLNameIDFormats[out.NameIDFormat] {
		return nil, federationErr("federation.connection_invalid", "SAML name_id_format is not allowed")
	}
	origins, err := normalizeRedirectOrigins(out.RedirectOrigins)
	if err != nil {
		return nil, federationErrCause("federation.connection_invalid", "SAML redirect_origins are invalid", errors.New("invalid redirect origins"))
	}
	out.RedirectOrigins = origins
	if out.EmailLinking == "" {
		out.EmailLinking = "verified_existing_user_only"
	}
	if out.EmailLinking != "verified_existing_user_only" && out.EmailLinking != "disabled" {
		return nil, federationErr("federation.connection_invalid", "SAML email_linking must be verified_existing_user_only or disabled")
	}
	signatureAlg := ""
	if out.SignatureAlgorithm != "" {
		alg, ok := normalizeSAMLSignatureAlgorithm(out.SignatureAlgorithm)
		if !ok {
			return nil, federationErr("federation.connection_invalid", "SAML signature algorithm is not allowed")
		}
		signatureAlg = alg.uri
	}
	if out.EmailAttribute == "" {
		out.EmailAttribute = "email"
	}
	if out.EmailVerifiedAttribute == "" {
		out.EmailVerifiedAttribute = "email_verified"
	}
	if out.DisplayNameAttribute == "" {
		out.DisplayNameAttribute = "displayName"
	}
	for _, attr := range []string{out.EmailAttribute, out.EmailVerifiedAttribute, out.DisplayNameAttribute} {
		if len(attr) > 256 || hasSAMLCtl(attr) {
			return nil, federationErr("federation.connection_invalid", "SAML attribute mapping is invalid")
		}
	}
	signingKey, err := parseSAMLSPPrivateKey(out.SPPrivateKeyPEM)
	if err != nil {
		return nil, federationErrCause("federation.connection_invalid", "SAML request signing key is invalid", errors.New("invalid signing key"))
	}
	var requestAlg samlSignatureAlgorithm
	if signingKey != nil {
		defaultAlg := samlAlgRSASHA256
		switch signingKey.Public().(type) {
		case *rsa.PublicKey:
			defaultAlg = samlAlgRSASHA256
		case *ecdsa.PublicKey:
			defaultAlg = samlAlgECDSASHA256
		}
		requestAlg, _ = samlSignatureAlgorithmByURI(defaultAlg)
		if out.RequestSigningAlgorithm != "" {
			requestAlg, _ = normalizeSAMLSignatureAlgorithm(out.RequestSigningAlgorithm)
			if requestAlg.uri == "" {
				return nil, federationErr("federation.connection_invalid", "SAML request signing algorithm is not allowed")
			}
		}
		switch signingKey.Public().(type) {
		case *rsa.PublicKey:
			if !requestAlg.rsa {
				return nil, federationErr("federation.connection_invalid", "SAML request signing algorithm does not match key type")
			}
		case *ecdsa.PublicKey:
			if !requestAlg.ecdsa {
				return nil, federationErr("federation.connection_invalid", "SAML request signing algorithm does not match key type")
			}
		}
	} else if out.RequestSigningAlgorithm != "" {
		return nil, federationErr("federation.connection_invalid", "SAML request signing requires a private key")
	}
	return &samlVerifiedSettings{
		SAMLConnectionSettings: out,
		certs:                  certs,
		signatureAlg:           signatureAlg,
		nameIDFormat:           out.NameIDFormat,
		emailAttr:              out.EmailAttribute,
		emailVerified:          out.EmailVerifiedAttribute,
		displayNameAttr:        out.DisplayNameAttribute,
		emailLinking:           out.EmailLinking,
		spSigningKey:           signingKey,
		requestSigningAlg:      requestAlg,
	}, nil
}

// NormalizeSAMLConnectionSettings validates and normalizes one settings shape
// without any network or database I/O.
func NormalizeSAMLConnectionSettings(in SAMLConnectionSettings) (SAMLConnectionSettings, error) {
	parsed, err := normalizeSAMLSettings(in)
	if err != nil {
		return SAMLConnectionSettings{}, err
	}
	return parsed.SAMLConnectionSettings, nil
}

// SAMLConnectionSettingsFromProviderConfig maps the strict SAMLProviderConfig
// management shape to adapter settings with fail-closed defaults.
func SAMLConnectionSettingsFromProviderConfig(cfg SAMLProviderConfig) (SAMLConnectionSettings, error) {
	return NormalizeSAMLConnectionSettings(SAMLConnectionSettings{
		IdPEntityID:     cfg.IdPEntityID,
		SSOURL:          cfg.SSOURL,
		SLOURL:          cfg.SLOURL,
		CertificatePEM:  cfg.CertificatePEM,
		SPEntityID:      cfg.SPEntityID,
		ACSURL:          cfg.ACSURL,
		NameIDFormat:    cfg.NameIDFormat,
		RedirectOrigins: cfg.RedirectOrigins,
	})
}

// SAMLSettingsResolver resolves and validates the deployment SAML configuration
// for one stored identity connection row. Nil resolvers fail closed.
type SAMLSettingsResolver func(ctx context.Context, connection *store.IdentityConnectionRow) (SAMLConnectionSettings, error)

// SAMLServiceOptions configures the SAML adapter/ceremony.
type SAMLServiceOptions struct {
	Config           Config
	SettingsResolver SAMLSettingsResolver
	StateTTL         time.Duration
	ClockSkew        time.Duration
	MaxXMLBytes      int
	Now              func() time.Time
}

// SAMLService is the fail-closed SAML 2.0 Web SSO adapter/ceremony.
type SAMLService struct {
	st           *store.Store
	cfg          Config
	fed          *FederationService
	resolver     SAMLSettingsResolver
	stateTTL     time.Duration
	clockSkew    time.Duration
	maxXMLBytes  int
	now          func() time.Time
	stateRepo    *store.FederationRepository
	providerRepo *store.ProviderConnectionRepository
	identityRepo *store.IdentityConnectionRepository
	fedRepo      *store.FederatedIdentityRepository
	replayRepo   *store.SAMLRepository
}

// NewSAMLService constructs the adapter without network, filesystem, or
// database I/O. Invalid bounds and embedded strict configuration fail closed.
func NewSAMLService(st *store.Store, opts SAMLServiceOptions) (*SAMLService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	ttl := opts.StateTTL
	if ttl < 0 {
		return nil, federationErr("federation.misconfigured", "SAML state TTL must not be negative")
	}
	if ttl == 0 {
		ttl = federationDefaultStateTTL
	}
	if ttl > federationMaxStateTTL {
		ttl = federationMaxStateTTL
	}
	skew := opts.ClockSkew
	if skew < 0 || skew > maxSAMLClockSkew {
		return nil, federationErr("federation.misconfigured", "SAML clock skew is out of bounds")
	}
	if skew == 0 {
		skew = defaultSAMLClockSkew
	}
	maxXML := opts.MaxXMLBytes
	if maxXML < 0 || maxXML > maxSAMLXMLMaxBytes {
		return nil, federationErr("federation.misconfigured", "SAML XML size limit is out of bounds")
	}
	if maxXML == 0 {
		maxXML = defaultSAMLXMLMaxBytes
	}
	if maxXML < 256 {
		return nil, federationErr("federation.misconfigured", "SAML XML size limit is too small")
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	fed, err := NewFederationService(st, FederationServiceOptions{Config: opts.Config, Now: nowFn})
	if err != nil {
		return nil, err
	}
	svc := &SAMLService{
		st:           st,
		cfg:          opts.Config,
		fed:          fed,
		resolver:     opts.SettingsResolver,
		stateTTL:     ttl,
		clockSkew:    skew,
		maxXMLBytes:  maxXML,
		now:          nowFn,
		stateRepo:    store.NewFederationRepository(st),
		providerRepo: store.NewProviderConnectionRepository(st),
		identityRepo: store.NewIdentityConnectionRepository(st),
		fedRepo:      store.NewFederatedIdentityRepository(st),
		replayRepo:   store.NewSAMLRepository(st),
	}
	return svc, nil
}

// Protocol identifies this adapter for the accepted federation protocol seam.
func (s *SAMLService) Protocol() FederationProtocolKind {
	return FederationProtocolSAML
}

var _ FederationProtocolAdapter = (*SAMLService)(nil)

func (s *SAMLService) nowUTC() time.Time { return s.now().UTC() }

type samlResolvedConnection struct {
	Kind          string
	ID            string
	TenantID      string
	ApplicationID string
	RealmID       string
	ConnectionKey string
	Protocol      string
	Issuer        string
	Status        string
	DomainRow     *store.ConnectionDomainRow
	Settings      SAMLConnectionSettings
	Verified      *samlVerifiedSettings
}

func (r *samlResolvedConnection) federationResolved() *federationResolvedConnection {
	return &federationResolvedConnection{
		Kind: r.Kind, ID: r.ID, TenantID: r.TenantID,
		ApplicationID: r.ApplicationID, RealmID: r.RealmID,
		ConnectionKey: r.ConnectionKey, Protocol: r.Protocol,
		Issuer: r.Issuer, Status: r.Status, DomainRow: r.DomainRow,
		Settings: FederationProviderSettings{
			Issuer:          r.Settings.IdPEntityID,
			RedirectOrigins: append([]string(nil), r.Settings.RedirectOrigins...),
			EmailLinking:    r.Settings.EmailLinking,
			JITProvisioning: r.Settings.JITProvisioning,
		},
	}
}

func samlEntityMatchesConnection(rowIssuer, idpEntityID string) bool {
	rowIssuer = strings.TrimSpace(rowIssuer)
	if rowIssuer == "" {
		return true
	}
	if idpEntityID == rowIssuer {
		return true
	}
	return strings.TrimRight(idpEntityID, "/") == strings.TrimRight(rowIssuer, "/")
}

func (s *SAMLService) resolveSAMLConnection(ctx context.Context, q store.Querier, connectionRef, domain string, forUpdate bool) (*samlResolvedConnection, error) {
	normalizedDomain, err := NormalizeFederationDomain(domain)
	if err != nil {
		return nil, err
	}
	connectionRef = strings.TrimSpace(connectionRef)
	if connectionRef == "" {
		return nil, federationErr("federation.invalid_request", "connection_id is required")
	}
	var identityRow *store.IdentityConnectionRow
	if federationUUIDLike(connectionRef) {
		row, lookupErr := s.identityRepo.LookupIdentityConnectionForFederation(ctx, q, connectionRef, forUpdate)
		if lookupErr == nil {
			identityRow = row
		} else if !errors.Is(lookupErr, store.ErrIdentityConnectionNotFound) {
			return nil, mapProviderConnectionStoreError(lookupErr)
		}
		if identityRow == nil {
			providerRow, pErr := s.providerRepo.LookupProviderConnectionForFederation(ctx, q, connectionRef, forUpdate)
			if pErr == nil {
				return s.resolveProviderSAMLConnection(ctx, q, providerRow, normalizedDomain)
			}
			if !errors.Is(pErr, store.ErrProviderConnectionNotFound) {
				return nil, mapProviderConnectionStoreError(pErr)
			}
			return nil, federationErr("federation.connection_not_found", "connection was not found")
		}
	} else {
		row, lookupErr := s.identityRepo.FindIdentityConnectionByKey(ctx, q, connectionRef)
		if lookupErr != nil {
			if errors.Is(lookupErr, store.ErrIdentityConnectionNotFound) {
				return nil, federationErr("federation.connection_not_found", "connection was not found")
			}
			return nil, mapProviderConnectionStoreError(lookupErr)
		}
		identityRow = row
	}
	return s.resolveIdentitySAMLConnection(ctx, q, identityRow, normalizedDomain)
}

func (s *SAMLService) resolveIdentitySAMLConnection(ctx context.Context, q store.Querier, row *store.IdentityConnectionRow, domain string) (*samlResolvedConnection, error) {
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
	if strings.ToLower(strings.TrimSpace(row.Protocol)) != "saml" {
		return nil, federationErr("federation.unsupported_protocol", "identity connection protocol is not supported by the SAML adapter")
	}
	domainRow, err := s.providerRepo.LookupVerifiedConnectionDomainForConnection(ctx, q, row.ID, domain)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	if strings.TrimSpace(domainRow.TenantID) == "" {
		return nil, federationErr("federation.connection_scope_denied", "verified domain has no tenant ownership")
	}
	if s.resolver == nil {
		return nil, federationErr("federation.misconfigured", "SAML connection settings resolver is not configured")
	}
	settings, err := s.resolver(ctx, row)
	if err != nil {
		if FederationErrorCode(err) != "" {
			return nil, err
		}
		return nil, federationErrCause("federation.connection_invalid", "SAML connection settings are unavailable", errors.New("settings resolver failed"))
	}
	verified, err := normalizeSAMLSettings(settings)
	if err != nil {
		return nil, err
	}
	if !samlEntityMatchesConnection(row.Issuer, verified.IdPEntityID) {
		return nil, federationErr("federation.connection_invalid", "SAML IdP entity ID does not match connection issuer")
	}
	return &samlResolvedConnection{
		Kind: "identity", ID: row.ID, TenantID: strings.TrimSpace(domainRow.TenantID),
		ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		ConnectionKey: row.ConnectionKey, Protocol: "saml", Issuer: row.Issuer,
		Status: row.Status, DomainRow: domainRow,
		Settings: verified.SAMLConnectionSettings, Verified: verified,
	}, nil
}

func (s *SAMLService) resolveProviderSAMLConnection(ctx context.Context, q store.Querier, row *store.ProviderConnectionRow, domain string) (*samlResolvedConnection, error) {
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
	if strings.TrimSpace(row.Strategy) != "saml" {
		return nil, federationErr("federation.unsupported_protocol", "connection strategy is not supported by the SAML adapter")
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
	plain, openErr := mfaOpenValue(row.ConfigurationEncrypted, s.cfg.TokenSecret)
	if openErr != nil {
		return nil, federationErrCause("federation.connection_invalid", "provider connection configuration could not be opened", errors.New("configuration open failed"))
	}
	cfg, _, parseErr := ParseProviderConnectionConfig(row.Strategy, plain)
	if parseErr != nil {
		return nil, parseErr
	}
	if cfg.Kind != "saml" || cfg.SAML == nil {
		return nil, federationErr("federation.unsupported_protocol", "connection strategy is not supported by the SAML adapter")
	}
	settings, convErr := SAMLConnectionSettingsFromProviderConfig(*cfg.SAML)
	if convErr != nil {
		return nil, convErr
	}
	verified, normErr := normalizeSAMLSettings(settings)
	if normErr != nil {
		return nil, normErr
	}
	if !samlEntityMatchesConnection(verified.IdPEntityID, cfg.SAML.IdPEntityID) {
		return nil, federationErr("federation.connection_invalid", "SAML IdP entity ID configuration is inconsistent")
	}
	return &samlResolvedConnection{
		Kind: "provider", ID: row.ID, TenantID: row.TenantID,
		ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		ConnectionKey: row.Name, Protocol: "saml", Issuer: verified.IdPEntityID,
		Status: row.Status, DomainRow: domainRow,
		Settings: verified.SAMLConnectionSettings, Verified: verified,
	}, nil
}

// SAMLStartParams carries public SAML login start parameters. None of these
// fields select tenant/realm/application authority.
type SAMLStartParams struct {
	ConnectionID string
	Domain       string
	RedirectURI  string
	ClientID     string
	LoginHint    string
}

// SAMLStartResult is returned once with the IdP redirect URL, RelayState, and
// AuthnRequest correlation metadata.
type SAMLStartResult struct {
	AuthorizationURL string    `json:"authorization_url"`
	State            string    `json:"state"`
	RelayState       string    `json:"relay_state"`
	RequestID        string    `json:"request_id"`
	CorrelationID    string    `json:"correlation_id"`
	ConnectionID     string    `json:"connection_id"`
	ConnectionKind   string    `json:"connection_kind"`
	ExpiresAt        time.Time `json:"expires_at"`
}

// SAMLCallbackParams carries the SAML ACS POST form parameters.
type SAMLCallbackParams struct {
	SAMLResponse string
	RelayState   string
}

type samlStateMaterial struct {
	ConnectionKind string `json:"connection_kind"`
	ConnectionID   string `json:"connection_id"`
	TenantID       string `json:"tenant_id"`
	ApplicationID  string `json:"application_id"`
	RealmID        string `json:"realm_id"`
	ClientID       string `json:"client_id"`
	Domain         string `json:"domain"`
	RedirectURI    string `json:"redirect_uri"`
	RequestID      string `json:"request_id"`
	SPEntityID     string `json:"sp_entity_id"`
	IdPEntityID    string `json:"idp_entity_id"`
	ACSURL         string `json:"acs_url"`
}

func buildSAMLAuthnRequestXML(settings *samlVerifiedSettings, requestID string, issueInstant time.Time) []byte {
	var buf bytes.Buffer
	buf.WriteString(`<samlp:AuthnRequest xmlns:samlp="`)
	buf.WriteString(samlXMLNSProtocol)
	buf.WriteString(`" xmlns:saml="`)
	buf.WriteString(samlXMLNSAssertion)
	buf.WriteString(`" ID="`)
	writeSAMLXMLEscapedAttr(&buf, requestID)
	buf.WriteString(`" Version="2.0" IssueInstant="`)
	writeSAMLXMLEscapedAttr(&buf, issueInstant.UTC().Format(time.RFC3339))
	buf.WriteString(`" Destination="`)
	writeSAMLXMLEscapedAttr(&buf, settings.SSOURL)
	buf.WriteString(`" ProtocolBinding="`)
	buf.WriteString(samlBindingHTTPPost)
	buf.WriteString(`" AssertionConsumerServiceURL="`)
	writeSAMLXMLEscapedAttr(&buf, settings.ACSURL)
	buf.WriteString(`" ForceAuthn="false" IsPassive="false"><saml:Issuer>`)
	writeSAMLXMLEscapedText(&buf, settings.SPEntityID)
	buf.WriteString(`</saml:Issuer><samlp:NameIDPolicy Format="`)
	writeSAMLXMLEscapedAttr(&buf, settings.nameIDFormat)
	buf.WriteString(`" AllowCreate="true"/></samlp:AuthnRequest>`)
	return buf.Bytes()
}

func deflateSAMLRequest(xmlBytes []byte) (string, error) {
	var buf bytes.Buffer
	writer, err := flate.NewWriter(&buf, flate.DefaultCompression)
	if err != nil {
		return "", err
	}
	if _, err := writer.Write(xmlBytes); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func signSAMLRedirectQuery(rawQuery string, signer crypto.Signer, alg samlSignatureAlgorithm) ([]byte, error) {
	if signer == nil {
		return nil, errors.New("signing key is not configured")
	}
	digest, err := digestSAMLBytes(alg.hash, []byte(rawQuery))
	if err != nil {
		return nil, err
	}
	switch key := signer.(type) {
	case *rsa.PrivateKey:
		if !alg.rsa {
			return nil, errors.New("signing algorithm does not match key")
		}
		return rsa.SignPKCS1v15(rand.Reader, key, alg.hash, digest)
	case *ecdsa.PrivateKey:
		if !alg.ecdsa {
			return nil, errors.New("signing algorithm does not match key")
		}
		return ecdsa.SignASN1(rand.Reader, key, digest)
	default:
		return nil, errors.New("signing key type is unsupported")
	}
}

func buildSAMLAuthnRequestRedirectURL(settings *samlVerifiedSettings, samlRequest, relayState string) (string, error) {
	u, err := url.Parse(settings.SSOURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", federationErr("federation.connection_invalid", "SAML sso_url is invalid")
	}
	existing := url.Values{}
	if strings.TrimSpace(u.RawQuery) != "" {
		parsedExisting, parseErr := url.ParseQuery(u.RawQuery)
		if parseErr != nil {
			return "", federationErr("federation.connection_invalid", "SAML sso_url query is invalid")
		}
		existing = parsedExisting
	}
	delete(existing, "SAMLRequest")
	delete(existing, "RelayState")
	delete(existing, "SigAlg")
	delete(existing, "Signature")
	var parts []string
	keys := make([]string, 0, len(existing))
	for key := range existing {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		for _, value := range existing[key] {
			parts = append(parts, url.QueryEscape(key)+"="+url.QueryEscape(value))
		}
	}
	parts = append(parts, "SAMLRequest="+url.QueryEscape(samlRequest))
	parts = append(parts, "RelayState="+url.QueryEscape(relayState))
	rawQuery := strings.Join(parts, "&")
	if settings.spSigningKey != nil {
		sigAlg := settings.requestSigningAlg.uri
		rawQuery += "&SigAlg=" + url.QueryEscape(sigAlg)
		signature, signErr := signSAMLRedirectQuery(rawQuery, settings.spSigningKey, settings.requestSigningAlg)
		if signErr != nil {
			return "", federationErrCause("federation.internal_error", "SAML request signing failed", errors.New("signing failed"))
		}
		rawQuery += "&Signature=" + url.QueryEscape(base64.StdEncoding.EncodeToString(signature))
	}
	u.RawQuery = rawQuery
	return u.String(), nil
}

func (s *SAMLService) consumeSAMLState(ctx context.Context, relayState string, now time.Time) (*samlStateMaterial, error) {
	relayState = strings.TrimSpace(relayState)
	if relayState == "" {
		return nil, federationErr("federation.saml_unsolicited_denied", "SAML unsolicited or missing RelayState responses are rejected")
	}
	stateHash, err := tokenDigest(s.cfg.TokenSecret, "federation-saml-state", relayState)
	if err != nil {
		return nil, ErrMisconfigured
	}
	var material samlStateMaterial
	err = s.fed.withTx(ctx, func(tx pgx.Tx) error {
		row, lockErr := s.stateRepo.LockFederationStateByHash(ctx, tx, stateHash)
		if lockErr != nil {
			if errors.Is(lockErr, store.ErrFederationStateNotFound) || row == nil {
				return federationErr("federation.state_invalid", "SAML state is invalid")
			}
			return mapFederationStoreError(lockErr)
		}
		if row.Status == "consumed" || row.ConsumedAt != nil {
			return federationErr("federation.state_replayed", "SAML state was already used")
		}
		if row.Status == "expired" || !row.ExpiresAt.After(now) {
			return federationErr("federation.state_expired", "SAML state is expired")
		}
		if row.Status != "pending" {
			return federationErr("federation.state_invalid", "SAML state is invalid")
		}
		plain, openErr := mfaOpenValue(row.EncryptedMaterial, s.cfg.TokenSecret)
		if openErr != nil {
			return federationErrCause("federation.state_invalid", "SAML state material is invalid", errors.New("state open failed"))
		}
		dec := json.NewDecoder(strings.NewReader(plain))
		dec.DisallowUnknownFields()
		if decodeErr := dec.Decode(&material); decodeErr != nil {
			return federationErrCause("federation.state_invalid", "SAML state material contract failed", errors.New("state decode failed"))
		}
		if consumeErr := s.stateRepo.ConsumeFederationState(ctx, tx, row.ID, now); consumeErr != nil {
			if errors.Is(consumeErr, store.ErrFederationStateConsumed) {
				return federationErr("federation.state_replayed", "SAML state was already used")
			}
			return mapFederationStoreError(consumeErr)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if material.ConnectionID == "" || material.ClientID == "" || material.Domain == "" ||
		material.RedirectURI == "" || material.RequestID == "" || material.ACSURL == "" ||
		material.SPEntityID == "" || material.IdPEntityID == "" {
		return nil, federationErr("federation.state_invalid", "SAML state material is incomplete")
	}
	return &material, nil
}

// StartLogin builds and persists a single-use SP-initiated SAML AuthnRequest.
func (s *SAMLService) StartLogin(ctx context.Context, params SAMLStartParams) (*SAMLStartResult, error) {
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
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
	resolved, err := s.resolveSAMLConnection(ctx, s.st.Pool(), params.ConnectionID, domain, false)
	if err != nil {
		return nil, err
	}
	fedResolved := resolved.federationResolved()
	if err := s.fed.validateFederationClientRedirect(ctx, s.st.Pool(), fedResolved, params.ClientID, params.RedirectURI); err != nil {
		return nil, err
	}
	now := s.nowUTC()
	requestUUID, err := newV7(now)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML request id generation failed", errors.New("id generation failed"))
	}
	requestID := "_" + requestUUID
	correlationID, err := newV7(now)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML correlation id generation failed", errors.New("id generation failed"))
	}
	stateRaw, err := rawToken()
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML state generation failed", errors.New("state generation failed"))
	}
	expiresAt := now.Add(s.stateTTL)
	requestXML := buildSAMLAuthnRequestXML(resolved.Verified, requestID, now)
	compressed, err := deflateSAMLRequest(requestXML)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML request encoding failed", errors.New("deflate failed"))
	}
	redirectURL, err := buildSAMLAuthnRequestRedirectURL(resolved.Verified, compressed, stateRaw)
	if err != nil {
		return nil, err
	}
	material := samlStateMaterial{
		ConnectionKind: resolved.Kind, ConnectionID: resolved.ID,
		TenantID: resolved.TenantID, ApplicationID: resolved.ApplicationID,
		RealmID: resolved.RealmID, ClientID: params.ClientID,
		Domain: domain, RedirectURI: params.RedirectURI,
		RequestID: requestID, SPEntityID: resolved.Verified.SPEntityID,
		IdPEntityID: resolved.Verified.IdPEntityID, ACSURL: resolved.Verified.ACSURL,
	}
	rawMaterial, err := json.Marshal(material)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML state encoding failed", errors.New("state encode failed"))
	}
	sealed, err := mfaSealValue(string(rawMaterial), s.cfg.TokenSecret)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "SAML state sealing failed", errors.New("state seal failed"))
	}
	stateHash, err := tokenDigest(s.cfg.TokenSecret, "federation-saml-state", stateRaw)
	if err != nil {
		return nil, ErrMisconfigured
	}
	bindingDigest, err := tokenDigest(s.cfg.TokenSecret, "federation-saml-binding", params.RedirectURI+"|"+requestID)
	if err != nil {
		return nil, ErrMisconfigured
	}
	if err := s.fed.withTx(ctx, func(tx pgx.Tx) error {
		return mapFederationStoreError(s.stateRepo.InsertFederationState(ctx, tx, store.FederationStateInsert{
			ID: correlationID, RealmID: resolved.RealmID, ApplicationID: resolved.ApplicationID,
			ConnectionID: resolved.ID, StateHash: stateHash, BindingDigest: bindingDigest,
			EncryptedMaterial: sealed, ExpiresAt: expiresAt, Now: now,
		}))
	}); err != nil {
		return nil, err
	}
	return &SAMLStartResult{
		AuthorizationURL: redirectURL, State: stateRaw, RelayState: stateRaw,
		RequestID: requestID, CorrelationID: correlationID,
		ConnectionID: resolved.ID, ConnectionKind: resolved.Kind, ExpiresAt: expiresAt,
	}, nil
}

// SAMLResponseValidationParams carries pure XML response validation inputs.
type SAMLResponseValidationParams struct {
	RequestID   string
	Domain      string
	Settings    SAMLConnectionSettings
	Now         time.Time
	ClockSkew   time.Duration
	MaxXMLBytes int
}

// SAMLVerifiedIdentity is the typed, verified upstream identity projection.
// Only signed assertion content contributes to it.
type SAMLVerifiedIdentity struct {
	Issuer               string
	Subject              string
	SubjectFormat        string
	Email                string
	EmailVerified        bool
	DisplayName          string
	ResponseID           string
	AssertionID          string
	InResponseTo         string
	SessionIndex         string
	AuthnContextClassRef string
	AuthnInstant         time.Time
	SessionExpiresAt     *time.Time
	NotBefore            *time.Time
	NotOnOrAfter         time.Time
	SignedAssertion      bool
	SignedResponse       bool
}

func parseSAMLTimeValue(raw string) (time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || len(raw) > 64 || hasSAMLCtl(raw) {
		return time.Time{}, errors.New("time value is invalid")
	}
	parsed, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return time.Time{}, errors.New("time value is invalid")
	}
	return parsed.UTC(), nil
}

func parseRequiredSAMLTime(n *samlXMLNode, attr string) (time.Time, error) {
	value, ok := n.attr(attr)
	if !ok {
		return time.Time{}, federationErr("federation.saml_response_invalid", "SAML message is missing a required timestamp")
	}
	parsed, err := parseSAMLTimeValue(value)
	if err != nil {
		return time.Time{}, federationErr("federation.saml_response_invalid", "SAML message timestamp is invalid")
	}
	return parsed, nil
}

func checkSAMLIssueInstant(issue time.Time, now time.Time, skew time.Duration) error {
	if issue.After(now.Add(skew)) || issue.Before(now.Add(-skew)) {
		return federationErr("federation.saml_time_invalid", "SAML message IssueInstant is outside allowed clock skew")
	}
	return nil
}

func checkSAMLValidityWindow(notBefore *time.Time, notOnOrAfter time.Time, now time.Time, skew time.Duration) error {
	if notBefore != nil && now.Add(skew).Before(*notBefore) {
		return federationErr("federation.saml_time_invalid", "SAML assertion is not yet valid")
	}
	if !now.Before(notOnOrAfter.Add(skew)) {
		return federationErr("federation.saml_time_invalid", "SAML assertion is expired")
	}
	if notBefore != nil && !notBefore.Before(notOnOrAfter) && !notBefore.Equal(notOnOrAfter) {
		return federationErr("federation.saml_time_invalid", "SAML assertion validity window is invalid")
	}
	return nil
}

// ValidateSAMLResponseXML strictly parses and validates one base64-decoded SAML
// Response XML document against pinned settings and the expected request ID.
func ValidateSAMLResponseXML(rawXML []byte, params SAMLResponseValidationParams) (*SAMLVerifiedIdentity, error) {
	settings, err := normalizeSAMLSettings(params.Settings)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(params.RequestID)
	if requestID == "" || hasSAMLCtl(requestID) || len(requestID) > 512 {
		return nil, federationErr("federation.invalid_request", "SAML expected request ID is required")
	}
	domain, err := NormalizeFederationDomain(params.Domain)
	if err != nil {
		return nil, err
	}
	now := params.Now
	if now.IsZero() {
		now = time.Now().UTC()
	} else {
		now = now.UTC()
	}
	skew := params.ClockSkew
	if skew < 0 || skew > maxSAMLClockSkew {
		return nil, federationErr("federation.misconfigured", "SAML clock skew is out of bounds")
	}
	if skew == 0 {
		skew = defaultSAMLClockSkew
	}
	maxXML := params.MaxXMLBytes
	if maxXML < 0 || maxXML > maxSAMLXMLMaxBytes {
		return nil, federationErr("federation.misconfigured", "SAML XML size limit is out of bounds")
	}
	if maxXML == 0 {
		maxXML = defaultSAMLXMLMaxBytes
	}
	doc, err := parseSAMLXML(rawXML, samlXMLLimits{
		MaxBytes: maxXML, MaxDepth: defaultSAMLXMLMaxDepth,
		MaxElements: defaultSAMLXMLMaxElements, MaxAttrs: defaultSAMLXMLMaxAttrs,
	})
	if err != nil {
		return nil, err
	}
	return validateSAMLResponseDoc(doc, settings, requestID, domain, now, skew)
}

func rejectSAMLForbiddenElements(doc *samlXMLDoc) error {
	var forbidden error
	_ = walkSAMLNodes(doc.Root, func(n *samlXMLNode) error {
		if forbidden != nil {
			return nil
		}
		switch n.Local {
		case "EncryptedAssertion", "EncryptedID", "EncryptedData", "CipherData", "XInclude", "Include":
			forbidden = federationErr("federation.saml_response_invalid", "SAML encrypted or external-content elements are not supported")
		}
		return nil
	})
	return forbidden
}

func validateSAMLResponseDoc(doc *samlXMLDoc, settings *samlVerifiedSettings, expectedRequestID, domain string, now time.Time, skew time.Duration) (*SAMLVerifiedIdentity, error) {
	if doc == nil || doc.Root == nil {
		return nil, federationErr("federation.saml_response_invalid", "SAML response is missing")
	}
	if err := rejectSAMLForbiddenElements(doc); err != nil {
		return nil, err
	}
	response := doc.Root
	if response.Local != "Response" || response.Space != samlXMLNSProtocol {
		return nil, federationErr("federation.saml_response_invalid", "SAML root element is not a protocol Response")
	}
	if response.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML response contains unexpected text")
	}
	// Exactly one Assertion direct child and no other Assertion anywhere.
	directAssertions := response.directChildren(samlXMLNSAssertion, "Assertion")
	if len(directAssertions) != 1 {
		return nil, federationErr("federation.saml_response_invalid", "SAML response must contain exactly one assertion")
	}
	assertion := directAssertions[0]
	assertionCount := 0
	walkErr := walkSAMLNodes(doc.Root, func(n *samlXMLNode) error {
		if n.Local == "Assertion" && n.Space == samlXMLNSAssertion {
			assertionCount++
		}
		return nil
	})
	if walkErr != nil || assertionCount != 1 {
		return nil, federationErr("federation.saml_response_invalid", "SAML response contains nested or duplicate assertions")
	}
	sigState, err := verifySAMLSignatures(doc, response, assertion, settings.certs, now, settings.signatureAlg)
	if err != nil {
		return nil, err
	}

	// Response attribute validation.
	for _, a := range response.Attrs {
		if a.Space != "" {
			return nil, federationErr("federation.saml_response_invalid", "SAML response contains an unsupported attribute")
		}
		switch a.Local {
		case "ID", "Version", "IssueInstant", "Destination", "InResponseTo":
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML response contains an unsupported attribute")
		}
	}
	responseID, ok := response.attr("ID")
	if !ok || strings.TrimSpace(responseID) == "" {
		return nil, federationErr("federation.saml_response_invalid", "SAML response is missing an ID")
	}
	version, ok := response.attr("Version")
	if !ok || version != "2.0" {
		return nil, federationErr("federation.saml_response_invalid", "SAML response version is not 2.0")
	}
	responseIssueInstant, err := parseRequiredSAMLTime(response, "IssueInstant")
	if err != nil {
		return nil, err
	}
	if err := checkSAMLIssueInstant(responseIssueInstant, now, skew); err != nil {
		return nil, err
	}
	destination, ok := response.attr("Destination")
	if !ok || destination != settings.ACSURL {
		return nil, federationErr("federation.saml_destination_mismatch", "SAML response destination does not match the configured ACS URL")
	}
	inResponseTo, hasInResponseTo := response.attr("InResponseTo")
	if !hasInResponseTo || strings.TrimSpace(inResponseTo) == "" {
		return nil, federationErr("federation.saml_unsolicited_denied", "SAML unsolicited responses are rejected")
	}
	if subtle.ConstantTimeCompare([]byte(inResponseTo), []byte(expectedRequestID)) != 1 {
		return nil, federationErr("federation.saml_inresponse_mismatch", "SAML InResponseTo does not match the outstanding request")
	}

	// Response children: direct assertions plus Issuer/Status/signature only.
	var respIssuer, respStatus *samlXMLNode
	for _, child := range response.childElements() {
		if child.Local == "Signature" && child.Space == samlXMLNSDS {
			continue
		}
		if child.Space != samlXMLNSProtocol && child.Space != samlXMLNSAssertion {
			return nil, federationErr("federation.saml_response_invalid", "SAML response contains an unsupported element")
		}
		switch {
		case child.Local == "Issuer" && child.Space == samlXMLNSAssertion:
			if respIssuer != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML response has duplicate issuer elements")
			}
			respIssuer = child
		case child.Local == "Status" && child.Space == samlXMLNSProtocol:
			if respStatus != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML response has duplicate status elements")
			}
			respStatus = child
		case child.Local == "Assertion" && child.Space == samlXMLNSAssertion:
			// Already located above.
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML response contains an unsupported element")
		}
	}
	if respIssuer == nil || respStatus == nil {
		return nil, federationErr("federation.saml_response_invalid", "SAML response is missing issuer or status")
	}
	if len(respIssuer.Attrs) != 0 || len(respIssuer.childElements()) != 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAML response issuer is malformed")
	}
	respIssuerText, err := respIssuer.trimmedText()
	if err != nil || respIssuerText == "" {
		return nil, federationErr("federation.saml_response_invalid", "SAML response issuer is malformed")
	}
	if respIssuerText != settings.IdPEntityID {
		return nil, federationErr("federation.saml_issuer_mismatch", "SAML response issuer does not match configured IdP entity ID")
	}
	if err := validateSAMLStatus(respStatus); err != nil {
		return nil, err
	}

	// Assertion validation.
	for _, a := range assertion.Attrs {
		if a.Space != "" {
			return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains an unsupported attribute")
		}
		switch a.Local {
		case "ID", "Version", "IssueInstant":
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains an unsupported attribute")
		}
	}
	assertionID, ok := assertion.attr("ID")
	if !ok || strings.TrimSpace(assertionID) == "" {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion is missing an ID")
	}
	if version, ok := assertion.attr("Version"); !ok || version != "2.0" {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion version is not 2.0")
	}
	assertionIssueInstant, err := parseRequiredSAMLTime(assertion, "IssueInstant")
	if err != nil {
		return nil, err
	}
	if err := checkSAMLIssueInstant(assertionIssueInstant, now, skew); err != nil {
		return nil, err
	}
	if assertion.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains unexpected text")
	}
	var assertionIssuer, subject, conditions, authnStatement, attributeStatement *samlXMLNode
	for _, child := range assertion.childElements() {
		if child.Local == "Signature" && child.Space == samlXMLNSDS {
			continue
		}
		if child.Space != samlXMLNSAssertion {
			return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains an unsupported element")
		}
		switch child.Local {
		case "Issuer":
			if assertionIssuer != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion has duplicate issuer elements")
			}
			assertionIssuer = child
		case "Subject":
			if subject != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion has duplicate subject elements")
			}
			subject = child
		case "Conditions":
			if conditions != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion has duplicate conditions elements")
			}
			conditions = child
		case "AuthnStatement":
			if authnStatement != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion has duplicate authn statements")
			}
			authnStatement = child
		case "AttributeStatement":
			if attributeStatement != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion has duplicate attribute statements")
			}
			attributeStatement = child
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains an unsupported element")
		}
	}
	if assertionIssuer == nil || subject == nil || conditions == nil || authnStatement == nil {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion is missing required elements")
	}
	if len(assertionIssuer.Attrs) != 0 || len(assertionIssuer.childElements()) != 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion issuer is malformed")
	}
	assertionIssuerText, err := assertionIssuer.trimmedText()
	if err != nil || assertionIssuerText != settings.IdPEntityID {
		return nil, federationErr("federation.saml_issuer_mismatch", "SAML assertion issuer does not match configured IdP entity ID")
	}

	// Subject / NameID / SubjectConfirmation (bearer, recipient, request binding, expiry).
	if subject.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML subject contains unexpected text")
	}
	var nameID, subjectConfirmation *samlXMLNode
	for _, child := range subject.childElements() {
		if child.Space != samlXMLNSAssertion {
			return nil, federationErr("federation.saml_response_invalid", "SAML subject contains an unsupported element")
		}
		switch child.Local {
		case "NameID":
			if nameID != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML subject has duplicate NameID elements")
			}
			nameID = child
		case "SubjectConfirmation":
			if subjectConfirmation != nil {
				return nil, federationErr("federation.saml_response_invalid", "SAML subject has multiple confirmation elements")
			}
			subjectConfirmation = child
		case "EncryptedID":
			return nil, federationErr("federation.saml_response_invalid", "SAML encrypted identifiers are not supported")
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML subject contains an unsupported element")
		}
	}
	if nameID == nil || subjectConfirmation == nil {
		return nil, federationErr("federation.saml_response_invalid", "SAML subject is incomplete")
	}
	if len(nameID.childElements()) != 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAML NameID is malformed")
	}
	for _, a := range nameID.Attrs {
		if a.Space != "" || (a.Local != "Format" && a.Local != "NameQualifier" && a.Local != "SPNameQualifier" && a.Local != "SPProvidedID") {
			return nil, federationErr("federation.saml_response_invalid", "SAML NameID contains an unsupported attribute")
		}
	}
	nameIDText, err := nameID.trimmedText()
	if err != nil || nameIDText == "" || len(nameIDText) > 1024 || hasSAMLCtl(nameIDText) {
		return nil, federationErr("federation.saml_response_invalid", "SAML NameID is empty or invalid")
	}
	nameIDFormat := settings.nameIDFormat
	if format, hasFormat := nameID.attr("Format"); hasFormat && strings.TrimSpace(format) != "" {
		if !allowedSAMLNameIDFormats[format] || format != settings.nameIDFormat {
			return nil, federationErr("federation.saml_response_invalid", "SAML NameID format is not allowed for this connection")
		}
		nameIDFormat = format
	}
	if subjectConfirmation.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation contains unexpected text")
	}
	for _, a := range subjectConfirmation.Attrs {
		if a.Space != "" || a.Local != "Method" {
			return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation attributes are unsupported")
		}
	}
	method, ok := subjectConfirmation.attr("Method")
	if !ok || method != samlBearerMethod {
		return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation method is not bearer")
	}
	var confirmationData *samlXMLNode
	for _, child := range subjectConfirmation.childElements() {
		if child.Space != samlXMLNSAssertion || child.Local != "SubjectConfirmationData" || confirmationData != nil {
			return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation data is malformed")
		}
		confirmationData = child
	}
	if confirmationData == nil || len(confirmationData.childElements()) != 0 || confirmationData.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation data is missing")
	}
	for _, a := range confirmationData.Attrs {
		if a.Space != "" {
			return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation data contains an unsupported attribute")
		}
		switch a.Local {
		case "Recipient", "InResponseTo", "NotOnOrAfter", "NotBefore", "Address":
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation data contains an unsupported attribute")
		}
	}
	recipient, ok := confirmationData.attr("Recipient")
	if !ok || recipient != settings.ACSURL {
		return nil, federationErr("federation.saml_recipient_mismatch", "SAML subject confirmation recipient does not match the configured ACS URL")
	}
	scdInResponseTo, ok := confirmationData.attr("InResponseTo")
	if !ok || strings.TrimSpace(scdInResponseTo) == "" {
		return nil, federationErr("federation.saml_unsolicited_denied", "SAML unsolicited subject confirmation is rejected")
	}
	if subtle.ConstantTimeCompare([]byte(scdInResponseTo), []byte(expectedRequestID)) != 1 {
		return nil, federationErr("federation.saml_inresponse_mismatch", "SAML subject confirmation InResponseTo does not match the outstanding request")
	}
	scdNotOnOrAfter, err := parseRequiredSAMLTime(confirmationData, "NotOnOrAfter")
	if err != nil {
		return nil, err
	}
	var scdNotBefore *time.Time
	if raw, ok := confirmationData.attr("NotBefore"); ok {
		parsed, parseErr := parseSAMLTimeValue(raw)
		if parseErr != nil {
			return nil, federationErr("federation.saml_response_invalid", "SAML subject confirmation NotBefore is invalid")
		}
		scdNotBefore = &parsed
	}
	if err := checkSAMLValidityWindow(scdNotBefore, scdNotOnOrAfter, now, skew); err != nil {
		return nil, err
	}

	// Conditions: required NotOnOrAfter, optional NotBefore, exact audience.
	if conditions.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML conditions contain unexpected text")
	}
	for _, a := range conditions.Attrs {
		if a.Space != "" || (a.Local != "NotBefore" && a.Local != "NotOnOrAfter") {
			return nil, federationErr("federation.saml_response_invalid", "SAML conditions contain an unsupported attribute")
		}
	}
	notOnOrAfter, err := parseRequiredSAMLTime(conditions, "NotOnOrAfter")
	if err != nil {
		return nil, err
	}
	var notBefore *time.Time
	if raw, ok := conditions.attr("NotBefore"); ok {
		parsed, parseErr := parseSAMLTimeValue(raw)
		if parseErr != nil {
			return nil, federationErr("federation.saml_response_invalid", "SAML conditions NotBefore is invalid")
		}
		notBefore = &parsed
	}
	if err := checkSAMLValidityWindow(notBefore, notOnOrAfter, now, skew); err != nil {
		return nil, err
	}
	var audienceRestriction *samlXMLNode
	for _, child := range conditions.childElements() {
		if child.Space != samlXMLNSAssertion || child.Local != "AudienceRestriction" || audienceRestriction != nil {
			return nil, federationErr("federation.saml_response_invalid", "SAML conditions contain an unsupported element")
		}
		audienceRestriction = child
	}
	if audienceRestriction == nil || audienceRestriction.hasNonWhitespaceText() || len(audienceRestriction.Attrs) != 0 {
		return nil, federationErr("federation.saml_audience_mismatch", "SAML assertion is missing an audience restriction")
	}
	var audience *samlXMLNode
	for _, child := range audienceRestriction.childElements() {
		if child.Space != samlXMLNSAssertion || child.Local != "Audience" || audience != nil {
			return nil, federationErr("federation.saml_audience_mismatch", "SAML audience restriction is malformed")
		}
		audience = child
	}
	if audience == nil || len(audience.Attrs) != 0 || len(audience.childElements()) != 0 {
		return nil, federationErr("federation.saml_audience_mismatch", "SAML assertion audience is missing or malformed")
	}
	audienceText, err := audience.trimmedText()
	if err != nil || audienceText != settings.SPEntityID {
		return nil, federationErr("federation.saml_audience_mismatch", "SAML assertion audience does not match the SP entity ID")
	}

	// AuthnStatement: authn instant, optional session expiry, authn context.
	if authnStatement.hasNonWhitespaceText() {
		return nil, federationErr("federation.saml_response_invalid", "SAML authn statement contains unexpected text")
	}
	for _, a := range authnStatement.Attrs {
		if a.Space != "" || (a.Local != "AuthnInstant" && a.Local != "SessionIndex" && a.Local != "SessionNotOnOrAfter") {
			return nil, federationErr("federation.saml_response_invalid", "SAML authn statement contains an unsupported attribute")
		}
	}
	authnInstant, err := parseRequiredSAMLTime(authnStatement, "AuthnInstant")
	if err != nil {
		return nil, err
	}
	if authnInstant.After(now.Add(skew)) {
		return nil, federationErr("federation.saml_time_invalid", "SAML authentication instant is in the future")
	}
	sessionIndex, _ := authnStatement.attr("SessionIndex")
	if len(sessionIndex) > 512 || hasSAMLCtl(sessionIndex) {
		return nil, federationErr("federation.saml_response_invalid", "SAML session index is invalid")
	}
	var sessionExpiresAt *time.Time
	if raw, ok := authnStatement.attr("SessionNotOnOrAfter"); ok {
		parsed, parseErr := parseSAMLTimeValue(raw)
		if parseErr != nil {
			return nil, federationErr("federation.saml_response_invalid", "SAML session expiry is invalid")
		}
		if !now.Before(parsed.Add(skew)) {
			return nil, federationErr("federation.saml_time_invalid", "SAML assertion session is expired")
		}
		t := parsed
		sessionExpiresAt = &t
	}
	authnContextClassRef := ""
	for _, child := range authnStatement.childElements() {
		if child.Space != samlXMLNSAssertion {
			return nil, federationErr("federation.saml_response_invalid", "SAML authn statement contains an unsupported element")
		}
		switch child.Local {
		case "AuthnContext":
			for _, grand := range child.childElements() {
				if grand.Space != samlXMLNSAssertion || grand.Local != "AuthnContextClassRef" || len(grand.childElements()) != 0 || len(grand.Attrs) != 0 {
					return nil, federationErr("federation.saml_response_invalid", "SAML authn context is malformed")
				}
				if authnContextClassRef != "" {
					return nil, federationErr("federation.saml_response_invalid", "SAML authn context contains duplicate class references")
				}
				text, textErr := grand.trimmedText()
				if textErr != nil || text == "" || len(text) > 512 || hasSAMLCtl(text) {
					return nil, federationErr("federation.saml_response_invalid", "SAML authn context class reference is invalid")
				}
				authnContextClassRef = text
			}
		case "SubjectLocality":
			// Signed metadata only; not used for authority.
		default:
			return nil, federationErr("federation.saml_response_invalid", "SAML authn statement contains an unsupported element")
		}
	}

	attributes := map[string][]string{}
	if attributeStatement != nil {
		if attributeStatement.hasNonWhitespaceText() || len(attributeStatement.Attrs) != 0 {
			return nil, federationErr("federation.saml_response_invalid", "SAML attribute statement is malformed")
		}
		for _, attrNode := range attributeStatement.childElements() {
			if attrNode.Space != samlXMLNSAssertion || attrNode.Local != "Attribute" {
				return nil, federationErr("federation.saml_response_invalid", "SAML attribute statement contains an unsupported element")
			}
			for _, a := range attrNode.Attrs {
				if a.Space != "" || (a.Local != "Name" && a.Local != "NameFormat" && a.Local != "FriendlyName") {
					return nil, federationErr("federation.saml_response_invalid", "SAML attribute contains an unsupported attribute")
				}
			}
			name, ok := attrNode.attr("Name")
			name = strings.TrimSpace(name)
			if !ok || name == "" || len(name) > 512 || hasSAMLCtl(name) {
				return nil, federationErr("federation.saml_response_invalid", "SAML attribute is missing a valid name")
			}
			if _, exists := attributes[name]; exists {
				return nil, federationErr("federation.saml_response_invalid", "SAML assertion contains duplicate attributes")
			}
			if attrNode.hasNonWhitespaceText() {
				return nil, federationErr("federation.saml_response_invalid", "SAML attribute contains unexpected text")
			}
			var values []string
			for _, valNode := range attrNode.childElements() {
				if valNode.Space != samlXMLNSAssertion || valNode.Local != "AttributeValue" {
					return nil, federationErr("federation.saml_response_invalid", "SAML attribute contains an unsupported element")
				}
				if len(valNode.childElements()) != 0 {
					return nil, federationErr("federation.saml_response_invalid", "SAML complex attribute values are not supported")
				}
				value, valueErr := valNode.trimmedText()
				if valueErr != nil || len(value) > 1024 || hasSAMLCtl(value) {
					return nil, federationErr("federation.saml_response_invalid", "SAML attribute value is invalid")
				}
				values = append(values, value)
			}
			attributes[name] = values
		}
	}

	emailValues, ok := attributes[settings.emailAttr]
	if !ok || len(emailValues) != 1 || strings.TrimSpace(emailValues[0]) == "" {
		return nil, federationErr("federation.saml_response_invalid", "SAML assertion is missing a single verified email attribute")
	}
	verifiedValues, ok := attributes[settings.emailVerified]
	if !ok || len(verifiedValues) != 1 || !strings.EqualFold(strings.TrimSpace(verifiedValues[0]), "true") {
		return nil, ErrFederationEmailUnverified
	}
	email := strings.ToLower(strings.TrimSpace(emailValues[0]))
	if len(email) > 320 || strings.Count(email, "@") != 1 || hasSAMLCtl(email) {
		return nil, federationErr("federation.email_unverified", "SAML email attribute is invalid")
	}
	at := strings.LastIndex(email, "@")
	if at <= 0 || at == len(email)-1 || strings.ContainsAny(email[:at], " \t") || strings.ContainsAny(email[at+1:], " \t/\\") {
		return nil, federationErr("federation.email_unverified", "SAML email attribute is invalid")
	}
	if federationEmailDomain(email) != domain {
		return nil, federationErr("federation.email_domain_mismatch", "verified SAML email domain does not match connection domain")
	}
	displayName := ""
	if values, ok := attributes[settings.displayNameAttr]; ok && len(values) > 0 {
		displayName = strings.TrimSpace(values[0])
		if len(displayName) > 256 {
			displayName = displayName[:256]
		}
	}
	return &SAMLVerifiedIdentity{
		Issuer: settings.IdPEntityID, Subject: nameIDText, SubjectFormat: nameIDFormat,
		Email: email, EmailVerified: true, DisplayName: displayName,
		ResponseID: responseID, AssertionID: assertionID,
		InResponseTo: inResponseTo, SessionIndex: sessionIndex,
		AuthnContextClassRef: authnContextClassRef, AuthnInstant: authnInstant,
		SessionExpiresAt: sessionExpiresAt, NotBefore: notBefore,
		NotOnOrAfter: notOnOrAfter, SignedAssertion: sigState.AssertionSigned,
		SignedResponse: sigState.ResponseSigned,
	}, nil
}

func validateSAMLStatus(status *samlXMLNode) error {
	if status == nil || status.hasNonWhitespaceText() || len(status.Attrs) != 0 {
		return federationErr("federation.saml_response_invalid", "SAML response status is malformed")
	}
	var statusCode *samlXMLNode
	for _, child := range status.childElements() {
		if child.Space != samlXMLNSProtocol {
			return federationErr("federation.saml_response_invalid", "SAML status contains an unsupported element")
		}
		switch child.Local {
		case "StatusCode":
			if statusCode != nil {
				return federationErr("federation.saml_response_invalid", "SAML status has duplicate status codes")
			}
			statusCode = child
		case "StatusMessage":
			if len(child.childElements()) != 0 {
				return federationErr("federation.saml_response_invalid", "SAML status message is malformed")
			}
		default:
			return federationErr("federation.saml_response_invalid", "SAML status contains an unsupported element")
		}
	}
	if statusCode == nil || statusCode.hasNonWhitespaceText() || len(statusCode.childElements()) != 0 {
		return federationErr("federation.saml_response_invalid", "SAML response status code is missing")
	}
	for _, a := range statusCode.Attrs {
		if a.Space != "" || a.Local != "Value" {
			return federationErr("federation.saml_response_invalid", "SAML status code contains an unsupported attribute")
		}
	}
	value, ok := statusCode.attr("Value")
	if !ok || value != samlStatusSuccess {
		return federationErr("federation.saml_response_invalid", "SAML response status is not success")
	}
	return nil
}

func decodeSAMLResponseFormValue(raw string, maxXMLBytes int) ([]byte, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, federationErr("federation.invalid_request", "SAMLResponse is required")
	}
	maxB64 := ((maxXMLBytes + 2) / 3) * 4
	decoded, err := decodeSAMLBase64Strict(trimmed, maxXMLBytes)
	if err != nil {
		return nil, federationErr("federation.saml_response_invalid", "SAMLResponse is not valid base64")
	}
	if len(trimmed) > maxB64+4 || len(decoded) == 0 {
		return nil, federationErr("federation.saml_response_invalid", "SAMLResponse is empty or exceeds size limit")
	}
	return decoded, nil
}

// Callback consumes RelayState, validates the signed SAMLResponse, links or
// JIT-provisions a realm account under verified-email/membership rules, and
// issues a session using IssueSession.
func (s *SAMLService) Callback(ctx context.Context, params SAMLCallbackParams) (*FederationCallbackResult, error) {
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	now := s.nowUTC()
	material, err := s.consumeSAMLState(ctx, params.RelayState, now)
	if err != nil {
		return nil, err
	}
	xmlBytes, err := decodeSAMLResponseFormValue(params.SAMLResponse, s.maxXMLBytes)
	if err != nil {
		return nil, err
	}
	resolved, err := s.resolveSAMLConnection(ctx, s.st.Pool(), material.ConnectionID, material.Domain, false)
	if err != nil {
		return nil, err
	}
	if resolved.Kind != material.ConnectionKind || resolved.ID != material.ConnectionID ||
		resolved.TenantID != material.TenantID || resolved.ApplicationID != material.ApplicationID ||
		resolved.RealmID != material.RealmID {
		return nil, federationErr("federation.connection_scope_denied", "SAML connection ownership changed after login start")
	}
	if resolved.Verified.ACSURL != material.ACSURL || resolved.Verified.SPEntityID != material.SPEntityID ||
		resolved.Verified.IdPEntityID != material.IdPEntityID {
		return nil, federationErr("federation.connection_scope_denied", "SAML connection configuration changed after login start")
	}
	if err := s.fed.validateFederationClientRedirect(ctx, s.st.Pool(), resolved.federationResolved(), material.ClientID, material.RedirectURI); err != nil {
		return nil, err
	}
	parsedDoc, err := parseSAMLXML(xmlBytes, samlXMLLimits{
		MaxBytes: s.maxXMLBytes, MaxDepth: defaultSAMLXMLMaxDepth,
		MaxElements: defaultSAMLXMLMaxElements, MaxAttrs: defaultSAMLXMLMaxAttrs,
	})
	if err != nil {
		return nil, err
	}
	identity, err := validateSAMLResponseDoc(parsedDoc, resolved.Verified, material.RequestID, material.Domain, now, s.clockSkew)
	if err != nil {
		return nil, err
	}

	var result *FederationCallbackResult
	err = s.fed.withTx(ctx, func(tx pgx.Tx) error {
		txResolved, resolveErr := s.resolveSAMLConnection(ctx, tx, material.ConnectionID, material.Domain, true)
		if resolveErr != nil {
			return resolveErr
		}
		if txResolved.Kind != material.ConnectionKind || txResolved.ID != material.ConnectionID ||
			txResolved.TenantID != material.TenantID || txResolved.ApplicationID != material.ApplicationID ||
			txResolved.RealmID != material.RealmID {
			return federationErr("federation.connection_scope_denied", "SAML connection ownership changed after login start")
		}
		if txResolved.Verified.ACSURL != material.ACSURL || txResolved.Verified.SPEntityID != material.SPEntityID ||
			txResolved.Verified.IdPEntityID != material.IdPEntityID {
			return federationErr("federation.connection_scope_denied", "SAML connection configuration changed after login start")
		}
		if err := s.fed.validateFederationClientRedirect(ctx, tx, txResolved.federationResolved(), material.ClientID, material.RedirectURI); err != nil {
			return err
		}
		replayHash, hashErr := tokenDigest(s.cfg.TokenSecret, "federation-saml-assertion", txResolved.RealmID+"|"+txResolved.ID+"|"+identity.AssertionID)
		if hashErr != nil {
			return ErrMisconfigured
		}
		replayID, idErr := newV7(now)
		if idErr != nil {
			return federationErrCause("federation.internal_error", "SAML replay id generation failed", errors.New("id generation failed"))
		}
		replayExpiry := identity.NotOnOrAfter.Add(s.clockSkew)
		minExpiry := now.Add(s.stateTTL)
		if replayExpiry.Before(minExpiry) {
			replayExpiry = minExpiry
		}
		if err := s.replayRepo.InsertSAMLAssertionReplay(ctx, tx, store.SAMLAssertionReplayInsert{
			ID: replayID, RealmID: txResolved.RealmID, ApplicationID: txResolved.ApplicationID,
			ConnectionID: txResolved.ID, ReplayHash: replayHash, ExpiresAt: replayExpiry, Now: now,
		}); err != nil {
			if errors.Is(err, store.ErrSAMLAssertionReplay) {
				return federationErr("federation.saml_replay", "SAML assertion was already used")
			}
			return federationErrCause("federation.internal_error", "SAML replay persistence failed", errors.New("replay persist failed"))
		}
		subjectHash, err := HashFederationSubject(s.cfg.TokenSecret, txResolved.ID, identity.Subject)
		if err != nil {
			return err
		}
		linkKey := "federation-link:" + txResolved.Kind + ":" + txResolved.ID + ":" + subjectHash
		if err := s.fedRepo.LockFederationLink(ctx, tx, linkKey); err != nil {
			return federationErrCause("federation.internal_error", "SAML link lock failed", errors.New("lock failed"))
		}
		existing, err := s.fedRepo.LookupFederatedIdentityLoose(ctx, tx, txResolved.RealmID, txResolved.ID, subjectHash, true)
		if err != nil {
			return mapFederationStoreError(err)
		}
		var accountID, federatedIdentityID string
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
			if err := s.fed.requireFederationContextMembership(ctx, tx, txResolved.federationResolved(), accountID, ctxType, now); err != nil {
				return err
			}
			if err := s.fedRepo.MarkFederatedIdentityAuthenticated(ctx, tx, existing.ID, accountID, now); err != nil {
				return mapFederationStoreError(err)
			}
		} else {
			emailHash := HashAccountIdentifier(s.cfg.TokenSecret, identity.Email)
			if err := s.fedRepo.LockFederationLink(ctx, tx, "federation-email:"+txResolved.RealmID+":"+emailHash); err != nil {
				return federationErrCause("federation.internal_error", "SAML email link lock failed", errors.New("lock failed"))
			}
			accountIDs, lookupErr := s.fedRepo.LookupActiveAccountIDsByVerifiedEmail(ctx, tx, txResolved.RealmID, emailHash)
			if lookupErr != nil {
				return mapFederationStoreError(lookupErr)
			}
			switch len(accountIDs) {
			case 0:
				if !txResolved.Verified.JITProvisioning {
					return federationErr("federation.account_not_linked", "provider identity is not linked to a realm account")
				}
				accountID, federatedIdentityID, err = s.fed.provisionFederationJITAccount(
					ctx, tx, txResolved.federationResolved(), subjectHash, identity.Email,
					emailHash, identity.DisplayName, now)
				if err != nil {
					return err
				}
				jit = true
			case 1:
				if txResolved.Verified.emailLinking == "disabled" {
					return federationErr("federation.account_not_linked", "email linking is disabled for this connection")
				}
				accountID = accountIDs[0]
				if err := s.fed.requireFederationContextMembership(ctx, tx, txResolved.federationResolved(), accountID, ctxType, now); err != nil {
					return err
				}
				id, idErr := newV7(now)
				if idErr != nil {
					return federationErrCause("federation.internal_error", "federated identity id generation failed", errors.New("id generation failed"))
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
		account, lookupErr := s.st.LookupAccount(ctx, tx, accountID)
		if lookupErr != nil {
			return federationErrCause("federation.internal_error", "account lookup failed", errors.New("account lookup failed"))
		}
		if account == nil || account.DeletedAt != nil || account.Status != "active" {
			return ErrFederationAccountInactive
		}
		if account.RealmID != txResolved.RealmID {
			return federationErr("federation.account_not_linked", "account belongs to a different realm")
		}
		sessionCtxType := "app"
		if txResolved.TenantID != "" {
			sessionCtxType = "tenant"
		}
		sessionCfg := s.cfg.withDefaults()
		if identity.SessionExpiresAt != nil {
			remaining := identity.SessionExpiresAt.Sub(now)
			if remaining <= 0 {
				return federationErr("federation.saml_time_invalid", "SAML assertion session is expired")
			}
			if remaining < sessionCfg.SessionTTL {
				sessionCfg.SessionTTL = remaining
			}
		}
		pair, err := IssueSession(ctx, s.st, tx, sessionCfg, SessionParams{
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
			return federationErrCause("federation.internal_error", "session issuance failed", errors.New("session issuance failed"))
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

// ConsumeResponse is the ACS callback alias matching the accepted ADR port
// name; it delegates to Callback and issues sessions only via IssueSession.
func (s *SAMLService) ConsumeResponse(ctx context.Context, params SAMLCallbackParams) (*FederationCallbackResult, error) {
	return s.Callback(ctx, params)
}
