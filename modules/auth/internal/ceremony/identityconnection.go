package ceremony

// Identity provider/connection management ceremonies for the pilot auth
// module. Two management surfaces are owned here:
//
//   - ProviderConnectionService: tenant-scoped auth.connections rows with
//     strict per-strategy JSON configuration (sealed under the ceremony token
//     secret), plus connection_clients and connection_domains lifecycle.
//   - IdentityConnectionService: realm/application-scoped
//     auth.identity_connections rows (protocol/issuer/key/client/secret
//     reference lifecycle) plus exact normalized domain bindings.
//
// Authority selectors (tenant_id/partner_id/realm_id/application_id) always
// arrive via the trusted FederationActor derived from authenticated claims,
// never from request bodies or query parameters. Unknown/malformed protocols,
// configurations, domains, and transitions fail closed.

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	providerConnectionConfigKeyReference = "auth-token-secret-v1"
	providerConnectionMaxConfigBytes     = 64 << 10
)

// FederationActor is the trusted caller identity/scoping context supplied by
// the HTTP layer from authenticated token claims.
type FederationActor struct {
	TenantID      string
	ApplicationID string
	RealmID       string
	Subject       string
}

// FederationConnectionProtocols are the identity_connections protocols.
var FederationConnectionProtocols = []string{"oidc", "saml", "scim", "ldap"}

// ProviderConnectionStrategies are the auth.connections strategies.
var ProviderConnectionStrategies = []string{
	"database", "google_oauth2", "microsoft", "github", "apple", "oidc",
	"saml", "ad", "ldap", "email_passwordless", "sms_passwordless",
}

// OAuth2ProviderConfig is the strict configuration shape for oidc and social
// OAuth2 provider connections.
type OAuth2ProviderConfig struct {
	MetadataURL           string   `json:"metadata_url,omitempty"`
	Issuer                string   `json:"issuer,omitempty"`
	AuthorizationEndpoint string   `json:"authorization_endpoint,omitempty"`
	TokenEndpoint         string   `json:"token_endpoint,omitempty"`
	UserinfoEndpoint      string   `json:"userinfo_endpoint,omitempty"`
	JWKSURI               string   `json:"jwks_uri,omitempty"`
	ClientID              string   `json:"client_id"`
	ClientSecret          string   `json:"client_secret"`
	Scopes                []string `json:"scopes,omitempty"`
	RedirectOrigins       []string `json:"redirect_origins,omitempty"`
	EmailLinking          string   `json:"email_linking,omitempty"`
	JITProvisioning       bool     `json:"jit_provisioning,omitempty"`
}

// SAMLProviderConfig is the strict configuration shape for SAML connections.
type SAMLProviderConfig struct {
	IdPEntityID     string   `json:"idp_entity_id"`
	SSOURL          string   `json:"sso_url"`
	SLOURL          string   `json:"slo_url,omitempty"`
	CertificatePEM  string   `json:"certificate_pem"`
	SPEntityID      string   `json:"sp_entity_id"`
	ACSURL          string   `json:"acs_url"`
	NameIDFormat    string   `json:"name_id_format,omitempty"`
	RedirectOrigins []string `json:"redirect_origins,omitempty"`
}

// LDAPProviderConfig is the strict configuration shape for ldap/ad.
type LDAPProviderConfig struct {
	Host          string `json:"host"`
	Port          int    `json:"port"`
	BaseDN        string `json:"base_dn"`
	BindDN        string `json:"bind_dn,omitempty"`
	BindSecretRef string `json:"bind_secret_ref,omitempty"`
	UseTLS        bool   `json:"use_tls,omitempty"`
}

// ProviderConnectionConfig is the parsed, normalized strict configuration.
type ProviderConnectionConfig struct {
	Strategy string
	Kind     string // oauth2 | saml | ldap | empty
	OAuth2   *OAuth2ProviderConfig
	SAML     *SAMLProviderConfig
	LDAP     *LDAPProviderConfig
}

func strictConfigDecode(raw string, dst any) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		trimmed = "{}"
	}
	if len(trimmed) > providerConnectionMaxConfigBytes {
		return errors.New("configuration exceeds size limit")
	}
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return errors.New("configuration must be a single json object")
	}
	dec := json.NewDecoder(bytes.NewReader([]byte(trimmed)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("configuration does not match strict protocol schema: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("configuration contains trailing json")
	}
	return nil
}

func providerStrategyKind(strategy string) (string, error) {
	switch strategy {
	case "oidc", "google_oauth2", "microsoft", "github", "apple":
		return "oauth2", nil
	case "saml":
		return "saml", nil
	case "ldap", "ad":
		return "ldap", nil
	case "database", "email_passwordless", "sms_passwordless":
		return "empty", nil
	default:
		return "", federationErrf("federation.unsupported_protocol", "unsupported connection strategy %q", strategy)
	}
}

// normalizeRedirectOrigin validates and canonicalizes one exact origin.
func normalizeRedirectOrigin(raw string) (string, error) {
	origin := strings.TrimSpace(raw)
	if origin == "" || strings.Contains(origin, "*") {
		return "", errors.New("redirect origin must be an exact origin without wildcards")
	}
	u, err := url.Parse(origin)
	if err != nil {
		return "", errors.New("redirect origin is malformed")
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return "", errors.New("redirect origin scheme must be https or http")
	}
	if u.Scheme == "http" && !isFederationLoopbackHost(u.Hostname()) {
		return "", errors.New("http redirect origin is allowed only for loopback hosts")
	}
	if u.Host == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("redirect origin is invalid")
	}
	if u.Path != "" && u.Path != "/" {
		return "", errors.New("redirect origin must not include a path")
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), nil
}

func normalizeRedirectOrigins(raw []string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		origin, err := normalizeRedirectOrigin(item)
		if err != nil {
			return nil, err
		}
		if seen[origin] {
			continue
		}
		seen[origin] = true
		out = append(out, origin)
	}
	return out, nil
}

func validateOAuth2ProviderConfig(cfg *OAuth2ProviderConfig) error {
	cfg.MetadataURL = strings.TrimSpace(cfg.MetadataURL)
	cfg.Issuer = strings.TrimRight(strings.TrimSpace(cfg.Issuer), "/")
	cfg.AuthorizationEndpoint = strings.TrimSpace(cfg.AuthorizationEndpoint)
	cfg.TokenEndpoint = strings.TrimSpace(cfg.TokenEndpoint)
	cfg.UserinfoEndpoint = strings.TrimSpace(cfg.UserinfoEndpoint)
	cfg.JWKSURI = strings.TrimSpace(cfg.JWKSURI)
	cfg.ClientID = strings.TrimSpace(cfg.ClientID)
	cfg.ClientSecret = strings.TrimSpace(cfg.ClientSecret)
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return federationErr("federation.connection_invalid", "oidc/social configuration requires client_id and client_secret")
	}
	if cfg.MetadataURL == "" && cfg.Issuer == "" {
		return federationErr("federation.connection_invalid", "provider configuration requires metadata_url or issuer")
	}
	for _, candidate := range []string{cfg.MetadataURL, cfg.Issuer, cfg.AuthorizationEndpoint, cfg.TokenEndpoint, cfg.UserinfoEndpoint, cfg.JWKSURI} {
		if candidate == "" {
			continue
		}
		if err := validateFederationProviderURL(candidate); err != nil {
			return federationErrCause("federation.connection_invalid", "provider configuration URL is invalid", err)
		}
	}
	cfg.Scopes = normalizeFederationScopes(cfg.Scopes)
	origins, err := normalizeRedirectOrigins(cfg.RedirectOrigins)
	if err != nil {
		return federationErrCause("federation.connection_invalid", "provider redirect_origins are invalid", err)
	}
	cfg.RedirectOrigins = origins
	cfg.EmailLinking = strings.ToLower(strings.TrimSpace(cfg.EmailLinking))
	if cfg.EmailLinking == "" {
		cfg.EmailLinking = "verified_existing_user_only"
	}
	switch cfg.EmailLinking {
	case "verified_existing_user_only", "disabled":
	default:
		return federationErr("federation.connection_invalid", "email_linking must be verified_existing_user_only or disabled")
	}
	return nil
}

func validateSAMLProviderConfig(cfg *SAMLProviderConfig) error {
	cfg.IdPEntityID = strings.TrimSpace(cfg.IdPEntityID)
	cfg.SSOURL = strings.TrimSpace(cfg.SSOURL)
	cfg.SLOURL = strings.TrimSpace(cfg.SLOURL)
	cfg.CertificatePEM = strings.TrimSpace(cfg.CertificatePEM)
	cfg.SPEntityID = strings.TrimSpace(cfg.SPEntityID)
	cfg.ACSURL = strings.TrimSpace(cfg.ACSURL)
	cfg.NameIDFormat = strings.TrimSpace(cfg.NameIDFormat)
	if cfg.IdPEntityID == "" || cfg.SSOURL == "" || cfg.CertificatePEM == "" || cfg.SPEntityID == "" || cfg.ACSURL == "" {
		return federationErr("federation.connection_invalid", "saml configuration requires idp_entity_id, sso_url, certificate_pem, sp_entity_id, and acs_url")
	}
	if err := validateFederationProviderURL(cfg.SSOURL); err != nil {
		return federationErrCause("federation.connection_invalid", "saml sso_url is invalid", err)
	}
	if cfg.SLOURL != "" {
		if err := validateFederationProviderURL(cfg.SLOURL); err != nil {
			return federationErrCause("federation.connection_invalid", "saml slo_url is invalid", err)
		}
	}
	if err := validateFederationProviderURL(cfg.ACSURL); err != nil {
		return federationErrCause("federation.connection_invalid", "saml acs_url is invalid", err)
	}
	origins, err := normalizeRedirectOrigins(cfg.RedirectOrigins)
	if err != nil {
		return federationErrCause("federation.connection_invalid", "saml redirect_origins are invalid", err)
	}
	cfg.RedirectOrigins = origins
	return nil
}

func validateLDAPProviderConfig(cfg *LDAPProviderConfig) error {
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.BaseDN = strings.TrimSpace(cfg.BaseDN)
	cfg.BindDN = strings.TrimSpace(cfg.BindDN)
	cfg.BindSecretRef = strings.TrimSpace(cfg.BindSecretRef)
	if cfg.Host == "" || strings.ContainsAny(cfg.Host, "/:@?# \t\r\n") || cfg.Port < 1 || cfg.Port > 65535 || cfg.BaseDN == "" {
		return federationErr("federation.connection_invalid", "ldap configuration requires valid host, port, and base_dn")
	}
	return nil
}

// ParseProviderConnectionConfig strictly validates strategy and JSON shape,
// returning the normalized config and canonical JSON to persist.
func ParseProviderConnectionConfig(strategy, rawJSON string) (ProviderConnectionConfig, string, error) {
	strategy = strings.ToLower(strings.TrimSpace(strategy))
	kind, err := providerStrategyKind(strategy)
	if err != nil {
		return ProviderConnectionConfig{}, "", err
	}
	cfg := ProviderConnectionConfig{Strategy: strategy, Kind: kind}
	trimmed := strings.TrimSpace(rawJSON)
	if trimmed == "" {
		trimmed = "{}"
	}
	switch kind {
	case "oauth2":
		var body OAuth2ProviderConfig
		if err := strictConfigDecode(trimmed, &body); err != nil {
			return ProviderConnectionConfig{}, "", federationErrCause("federation.connection_invalid", "invalid oidc/social configuration", err)
		}
		if err := validateOAuth2ProviderConfig(&body); err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		cfg.OAuth2 = &body
	case "saml":
		var body SAMLProviderConfig
		if err := strictConfigDecode(trimmed, &body); err != nil {
			return ProviderConnectionConfig{}, "", federationErrCause("federation.connection_invalid", "invalid saml configuration", err)
		}
		if err := validateSAMLProviderConfig(&body); err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		cfg.SAML = &body
	case "ldap":
		var body LDAPProviderConfig
		if err := strictConfigDecode(trimmed, &body); err != nil {
			return ProviderConnectionConfig{}, "", federationErrCause("federation.connection_invalid", "invalid ldap configuration", err)
		}
		if err := validateLDAPProviderConfig(&body); err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		cfg.LDAP = &body
	case "empty":
		var body struct{}
		if err := strictConfigDecode(trimmed, &body); err != nil {
			return ProviderConnectionConfig{}, "", federationErrCause("federation.connection_invalid", "configuration must be an empty json object", err)
		}
	default:
		return ProviderConnectionConfig{}, "", federationErr("federation.unsupported_protocol", "unsupported connection strategy")
	}
	canonical := trimmed
	if kind == "oauth2" {
		b, err := json.Marshal(cfg.OAuth2)
		if err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		canonical = string(b)
	} else if kind == "saml" {
		b, err := json.Marshal(cfg.SAML)
		if err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		canonical = string(b)
	} else if kind == "ldap" {
		b, err := json.Marshal(cfg.LDAP)
		if err != nil {
			return ProviderConnectionConfig{}, "", err
		}
		canonical = string(b)
	}
	return cfg, canonical, nil
}

// RedactProviderConnectionConfig renders a response-safe configuration with
// secret values removed.
func RedactProviderConnectionConfig(cfg ProviderConnectionConfig) map[string]any {
	switch cfg.Kind {
	case "oauth2":
		if cfg.OAuth2 == nil {
			return map[string]any{}
		}
		out := map[string]any{
			"metadata_url":             cfg.OAuth2.MetadataURL,
			"issuer":                   cfg.OAuth2.Issuer,
			"authorization_endpoint":   cfg.OAuth2.AuthorizationEndpoint,
			"token_endpoint":           cfg.OAuth2.TokenEndpoint,
			"userinfo_endpoint":        cfg.OAuth2.UserinfoEndpoint,
			"jwks_uri":                 cfg.OAuth2.JWKSURI,
			"client_id":                cfg.OAuth2.ClientID,
			"client_secret_configured": cfg.OAuth2.ClientSecret != "",
			"scopes":                   cfg.OAuth2.Scopes,
			"redirect_origins":         cfg.OAuth2.RedirectOrigins,
			"email_linking":            cfg.OAuth2.EmailLinking,
			"jit_provisioning":         cfg.OAuth2.JITProvisioning,
		}
		return out
	case "saml":
		if cfg.SAML == nil {
			return map[string]any{}
		}
		return map[string]any{
			"idp_entity_id": cfg.SAML.IdPEntityID, "sso_url": cfg.SAML.SSOURL,
			"slo_url": cfg.SAML.SLOURL, "certificate_configured": cfg.SAML.CertificatePEM != "",
			"sp_entity_id": cfg.SAML.SPEntityID, "acs_url": cfg.SAML.ACSURL,
			"name_id_format": cfg.SAML.NameIDFormat, "redirect_origins": cfg.SAML.RedirectOrigins,
		}
	case "ldap":
		if cfg.LDAP == nil {
			return map[string]any{}
		}
		return map[string]any{
			"host": cfg.LDAP.Host, "port": cfg.LDAP.Port, "base_dn": cfg.LDAP.BaseDN,
			"bind_dn": cfg.LDAP.BindDN, "bind_secret_ref": cfg.LDAP.BindSecretRef,
			"use_tls": cfg.LDAP.UseTLS,
		}
	default:
		return map[string]any{}
	}
}

// ProviderSettingsFromConfig maps a validated provider connection config to
// federation runtime settings. Only OIDC/OAuth2 provider configs are
// supported by the OIDC federation ceremony; SAML/LDAP/empty fail closed.
func ProviderSettingsFromConfig(cfg ProviderConnectionConfig) (FederationProviderSettings, error) {
	if cfg.Kind != "oauth2" || cfg.OAuth2 == nil {
		return FederationProviderSettings{}, federationErr("federation.unsupported_protocol", "connection strategy is not supported by the federation ceremony")
	}
	o := cfg.OAuth2
	metadataURL := strings.TrimSpace(o.MetadataURL)
	if metadataURL == "" {
		if strings.TrimSpace(o.Issuer) == "" {
			return FederationProviderSettings{}, federationErr("federation.connection_invalid", "provider metadata_url or issuer is required")
		}
		metadataURL = strings.TrimRight(strings.TrimSpace(o.Issuer), "/") + "/.well-known/openid-configuration"
	}
	emailLinking := o.EmailLinking
	if emailLinking == "" {
		emailLinking = "verified_existing_user_only"
	}
	return FederationProviderSettings{
		MetadataURL: metadataURL, Issuer: strings.TrimRight(strings.TrimSpace(o.Issuer), "/"),
		ClientID: o.ClientID, ClientSecret: o.ClientSecret,
		Scopes:          normalizeFederationScopes(o.Scopes),
		RedirectOrigins: append([]string(nil), o.RedirectOrigins...),
		EmailLinking:    emailLinking, JITProvisioning: o.JITProvisioning,
	}, nil
}

func federationUUIDLike(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

// NormalizeFederationDomain canonicalizes an exact hostname/domain and
// rejects schemes, paths, ports, wildcards, and malformed labels.
func NormalizeFederationDomain(raw string) (string, error) {
	domain := strings.ToLower(strings.TrimSpace(raw))
	domain = strings.TrimSuffix(domain, ".")
	if domain == "" || len(domain) > 253 {
		return "", federationErr("federation.domain_invalid", "domain is required")
	}
	if strings.ContainsAny(domain, "/:@?#\\* \t\r\n") {
		return "", federationErr("federation.domain_invalid", "domain is invalid")
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return "", federationErr("federation.domain_invalid", "domain must be fully qualified")
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", federationErr("federation.domain_invalid", "domain label is invalid")
		}
		for _, ch := range label {
			if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '-') {
				return "", federationErr("federation.domain_invalid", "domain contains invalid characters")
			}
		}
	}
	return domain, nil
}

func validateFederationConnectionKey(raw string) (string, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if len(key) < 1 || len(key) > 128 {
		return "", federationErr("federation.connection_invalid", "connection_key is required and must be at most 128 characters")
	}
	for _, ch := range key {
		if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '.' || ch == '_' || ch == '-') {
			return "", federationErr("federation.connection_invalid", "connection_key contains invalid characters")
		}
	}
	return key, nil
}

func validateIdentityConnectionProtocol(raw string) (string, error) {
	protocol := strings.ToLower(strings.TrimSpace(raw))
	for _, allowed := range FederationConnectionProtocols {
		if protocol == allowed {
			return protocol, nil
		}
	}
	return "", federationErr("federation.unsupported_protocol", "unsupported identity connection protocol")
}

func validateIdentityConnectionIssuer(protocol, raw string) (string, error) {
	issuer := strings.TrimRight(strings.TrimSpace(raw), "/")
	if issuer == "" {
		return "", federationErr("federation.connection_invalid", "issuer is required")
	}
	u, err := url.Parse(issuer)
	if err != nil || u.Scheme == "" || u.Host == "" || u.User != nil || u.Fragment != "" {
		return "", federationErr("federation.connection_invalid", "issuer must be an absolute URL")
	}
	switch protocol {
	case "oauth2", "oidc", "saml", "scim":
		if u.Scheme != "https" && u.Scheme != "http" {
			return "", federationErr("federation.connection_invalid", "issuer scheme is invalid")
		}
		if u.Scheme == "http" && !isFederationLoopbackHost(u.Hostname()) {
			return "", federationErr("federation.connection_invalid", "http issuer is allowed only for loopback hosts")
		}
	case "ldap":
		if u.Scheme != "ldap" && u.Scheme != "ldaps" && u.Scheme != "https" && u.Scheme != "http" {
			return "", federationErr("federation.connection_invalid", "ldap issuer scheme is invalid")
		}
	default:
		if u.Scheme != "https" && u.Scheme != "http" {
			return "", federationErr("federation.connection_invalid", "issuer scheme is invalid")
		}
	}
	return issuer, nil
}

func validateConnectionMetadata(metadata map[string]any) (string, error) {
	if metadata == nil {
		metadata = map[string]any{}
	}
	var walk func(any) error
	walk = func(value any) error {
		switch v := value.(type) {
		case map[string]any:
			for key, child := range v {
				lower := strings.ToLower(strings.TrimSpace(key))
				switch lower {
				case "tenant_id", "tenant_ref_id", "tenant_slug", "partner_id", "realm_id", "application_id", "app_id", "user_id":
					return federationErrf("federation.connection_invalid", "metadata field %q is not accepted", key)
				}
				if err := walk(child); err != nil {
					return err
				}
			}
		case []any:
			for _, child := range v {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(metadata); err != nil {
		return "", err
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return "", federationErrCause("federation.connection_invalid", "metadata is invalid", err)
	}
	if len(raw) > providerConnectionMaxConfigBytes {
		return "", federationErr("federation.connection_invalid", "metadata exceeds size limit")
	}
	if string(raw) == "null" {
		return "{}", nil
	}
	return string(raw), nil
}

// --- provider connection service ---

// ProviderConnectionService manages tenant-scoped provider connections and
// their domain/client lifecycle.
type ProviderConnectionService struct {
	st   *store.Store
	cfg  Config
	repo *store.ProviderConnectionRepository
	now  func() time.Time
}

// NewProviderConnectionService builds the service.
func NewProviderConnectionService(st *store.Store, cfg Config, nowFunc ...func() time.Time) (*ProviderConnectionService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	svc := &ProviderConnectionService{st: st, cfg: cfg, repo: store.NewProviderConnectionRepository(st)}
	if len(nowFunc) > 0 && nowFunc[0] != nil {
		svc.now = nowFunc[0]
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc, nil
}

func (s *ProviderConnectionService) nowUTC() time.Time { return s.now().UTC() }

func (s *ProviderConnectionService) authenticateActor(ctx context.Context, q store.Querier, actor FederationActor) (FederationActor, error) {
	actor.TenantID = strings.TrimSpace(actor.TenantID)
	actor.ApplicationID = strings.TrimSpace(actor.ApplicationID)
	actor.RealmID = strings.TrimSpace(actor.RealmID)
	actor.Subject = strings.TrimSpace(actor.Subject)
	if actor.TenantID == "" || actor.Subject == "" {
		return actor, federationErr("federation.unauthorized", "authenticated tenant context is required")
	}
	if err := s.repo.CheckProviderConnectionTenantScope(ctx, q, actor.TenantID, actor.ApplicationID, actor.RealmID); err != nil {
		return actor, federationErrCause("federation.connection_scope_denied", "tenant scope is not valid", err)
	}
	return actor, nil
}

func (s *ProviderConnectionService) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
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

// ProviderConnectionCreateRequest creates a tenant provider connection.
type ProviderConnectionCreateRequest struct {
	Name               string          `json:"name"`
	Strategy           string          `json:"strategy"`
	DisplayName        string          `json:"display_name,omitempty"`
	IsDomainConnection bool            `json:"is_domain_connection,omitempty"`
	ShowAsButton       *bool           `json:"show_as_button,omitempty"`
	Configuration      json.RawMessage `json:"configuration,omitempty"`
	Metadata           map[string]any  `json:"metadata,omitempty"`
}

// ProviderConnectionUpdateRequest updates mutable connection fields.
type ProviderConnectionUpdateRequest struct {
	Name               *string         `json:"name,omitempty"`
	DisplayName        *string         `json:"display_name,omitempty"`
	IsDomainConnection *bool           `json:"is_domain_connection,omitempty"`
	ShowAsButton       *bool           `json:"show_as_button,omitempty"`
	Configuration      json.RawMessage `json:"configuration,omitempty"`
	Metadata           map[string]any  `json:"metadata,omitempty"`
	ExpectedVersion    *int64          `json:"expected_version,omitempty"`
}

// ProviderConnectionView is the response-safe connection projection.
type ProviderConnectionView struct {
	ID                 string         `json:"id"`
	Name               string         `json:"name"`
	Strategy           string         `json:"strategy"`
	DisplayName        string         `json:"display_name,omitempty"`
	Status             string         `json:"status"`
	IsDomainConnection bool           `json:"is_domain_connection"`
	ShowAsButton       bool           `json:"show_as_button"`
	Configuration      map[string]any `json:"configuration"`
	Metadata           map[string]any `json:"metadata"`
	Version            int64          `json:"version"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`
}

func (s *ProviderConnectionService) providerConnectionView(row *store.ProviderConnectionRow) (*ProviderConnectionView, error) {
	if row == nil {
		return nil, federationErr("federation.connection_not_found", "provider connection was not found")
	}
	if strings.TrimSpace(row.ConfigurationEncrypted) == "" {
		return &ProviderConnectionView{
			ID: row.ID, Name: row.Name, Strategy: row.Strategy, DisplayName: row.DisplayName,
			Status: row.Status, IsDomainConnection: row.IsDomainConnection,
			ShowAsButton: row.ShowAsButton, Configuration: map[string]any{},
			Metadata: row.Metadata, Version: row.Version,
			CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}, nil
	}
	if s.cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	plain, err := mfaOpenValue(row.ConfigurationEncrypted, s.cfg.TokenSecret)
	if err != nil {
		return nil, federationErrCause("federation.connection_invalid", "connection configuration could not be opened", err)
	}
	cfg, _, err := ParseProviderConnectionConfig(row.Strategy, plain)
	if err != nil {
		return nil, err
	}
	return &ProviderConnectionView{
		ID: row.ID, Name: row.Name, Strategy: row.Strategy, DisplayName: row.DisplayName,
		Status: row.Status, IsDomainConnection: row.IsDomainConnection,
		ShowAsButton: row.ShowAsButton, Configuration: RedactProviderConnectionConfig(cfg),
		Metadata: row.Metadata, Version: row.Version,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *ProviderConnectionService) sealProviderConfig(strategy string, raw json.RawMessage) (string, string, error) {
	if s.cfg.TokenSecret == "" {
		return "", "", ErrMisconfigured
	}
	cfg, canonical, err := ParseProviderConnectionConfig(strategy, string(raw))
	if err != nil {
		return "", "", err
	}
	sealed, err := mfaSealValue(canonical, s.cfg.TokenSecret)
	if err != nil {
		return "", "", federationErrCause("federation.internal_error", "connection configuration could not be sealed", err)
	}
	_ = cfg
	return sealed, providerConnectionConfigKeyReference, nil
}

// CreateProviderConnection creates one provider connection.
func (s *ProviderConnectionService) CreateProviderConnection(ctx context.Context, actor FederationActor, req ProviderConnectionCreateRequest) (*ProviderConnectionView, error) {
	var out *ProviderConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		name := strings.TrimSpace(req.Name)
		if name == "" || len(name) > 200 {
			return federationErr("federation.connection_invalid", "connection name is required and must be at most 200 characters")
		}
		strategy := strings.ToLower(strings.TrimSpace(req.Strategy))
		sealed, keyRef, err := s.sealProviderConfig(strategy, req.Configuration)
		if err != nil {
			return err
		}
		metadataJSON, err := validateConnectionMetadata(req.Metadata)
		if err != nil {
			return err
		}
		id, err := newV7(now)
		if err != nil {
			return federationErrCause("federation.internal_error", "connection id generation failed", err)
		}
		showAsButton := true
		if req.ShowAsButton != nil {
			showAsButton = *req.ShowAsButton
		}
		row, err := s.repo.CreateProviderConnection(ctx, tx, store.ProviderConnectionCreateInput{
			ID: id, TenantID: authActor.TenantID, Name: name, Strategy: strategy,
			DisplayName: strings.TrimSpace(req.DisplayName), Status: "active",
			IsDomainConnection: req.IsDomainConnection, ShowAsButton: showAsButton,
			ConfigurationEncrypted: sealed, ConfigurationKeyReference: keyRef,
			MetadataJSON: metadataJSON, CreatedBy: authActor.Subject, UpdatedBy: authActor.Subject, Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out, err = s.providerConnectionView(row)
		return err
	})
	return out, err
}

func (s *ProviderConnectionService) GetProviderConnection(ctx context.Context, actor FederationActor, id string) (*ProviderConnectionView, error) {
	if _, err := s.authenticateActor(ctx, s.st.Pool(), actor); err != nil {
		return nil, err
	}
	row, err := s.repo.GetProviderConnection(ctx, s.st.Pool(), strings.TrimSpace(actor.TenantID), strings.TrimSpace(id), "", false)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	return s.providerConnectionView(row)
}

// ListProviderConnections lists tenant connections with optional filters.
func (s *ProviderConnectionService) ListProviderConnections(ctx context.Context, actor FederationActor, strategy, status string) ([]ProviderConnectionView, error) {
	if _, err := s.authenticateActor(ctx, s.st.Pool(), actor); err != nil {
		return nil, err
	}
	strategy = strings.ToLower(strings.TrimSpace(strategy))
	status = strings.ToLower(strings.TrimSpace(status))
	if strategy != "" {
		if _, err := providerStrategyKind(strategy); err != nil {
			return nil, err
		}
	}
	if status != "" && status != "active" && status != "disabled" && status != "archived" {
		return nil, federationErr("federation.connection_invalid", "invalid connection status filter")
	}
	rows, err := s.repo.ListProviderConnections(ctx, s.st.Pool(), strings.TrimSpace(actor.TenantID), strategy, status)
	if err != nil {
		return nil, federationErrCause("federation.internal_error", "list connections failed", err)
	}
	out := make([]ProviderConnectionView, 0, len(rows))
	for i := range rows {
		view, err := s.providerConnectionView(&rows[i])
		if err != nil {
			return nil, err
		}
		out = append(out, *view)
	}
	return out, nil
}

// UpdateProviderConnection updates mutable fields with optimistic version.
func (s *ProviderConnectionService) UpdateProviderConnection(ctx context.Context, actor FederationActor, id string, req ProviderConnectionUpdateRequest) (*ProviderConnectionView, error) {
	var out *ProviderConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		existing, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(id), "", true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if existing.Status == "archived" {
			return federationErr("federation.connection_disabled", "archived connection cannot be updated")
		}
		name := existing.Name
		if req.Name != nil {
			name = strings.TrimSpace(*req.Name)
			if name == "" || len(name) > 200 {
				return federationErr("federation.connection_invalid", "connection name is required and must be at most 200 characters")
			}
		}
		displayName := existing.DisplayName
		if req.DisplayName != nil {
			displayName = strings.TrimSpace(*req.DisplayName)
		}
		isDomain := existing.IsDomainConnection
		if req.IsDomainConnection != nil {
			isDomain = *req.IsDomainConnection
		}
		showAsButton := existing.ShowAsButton
		if req.ShowAsButton != nil {
			showAsButton = *req.ShowAsButton
		}
		sealed := existing.ConfigurationEncrypted
		keyRef := existing.ConfigurationKeyReference
		if len(bytes.TrimSpace(req.Configuration)) > 0 {
			sealed, keyRef, err = s.sealProviderConfig(existing.Strategy, req.Configuration)
			if err != nil {
				return err
			}
		}
		metadataJSON := "{}"
		if req.Metadata == nil {
			if existing.Metadata != nil {
				b, mErr := json.Marshal(existing.Metadata)
				if mErr != nil {
					return federationErrCause("federation.connection_invalid", "metadata is invalid", mErr)
				}
				metadataJSON = string(b)
			}
		} else {
			metadataJSON, err = validateConnectionMetadata(req.Metadata)
			if err != nil {
				return err
			}
		}
		expected := existing.Version
		if req.ExpectedVersion != nil {
			if *req.ExpectedVersion != existing.Version {
				return federationErr("federation.connection_conflict", "connection version conflict")
			}
			expected = *req.ExpectedVersion
		}
		row, err := s.repo.UpdateProviderConnection(ctx, tx, store.ProviderConnectionUpdateInput{
			ID: existing.ID, TenantID: authActor.TenantID, Name: name, DisplayName: displayName,
			IsDomainConnection: isDomain, ShowAsButton: showAsButton,
			ConfigurationEncrypted: sealed, ConfigurationKeyReference: keyRef,
			MetadataJSON: metadataJSON, UpdatedBy: authActor.Subject,
			ExpectedVersion: expected, Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out, err = s.providerConnectionView(row)
		return err
	})
	return out, err
}

func (s *ProviderConnectionService) setProviderConnectionStatus(ctx context.Context, actor FederationActor, id, action string) (*ProviderConnectionView, error) {
	var out *ProviderConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		existing, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(id), "", true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if existing.Status == "archived" {
			return federationErr("federation.connection_disabled", "archived connection cannot change status")
		}
		target := "active"
		if action == "disable" {
			target = "disabled"
		}
		if existing.Status == target {
			out, err = s.providerConnectionView(existing)
			return err
		}
		if action == "enable" && existing.Status != "disabled" {
			return federationErr("federation.connection_invalid", "connection cannot be enabled from its current status")
		}
		if action == "disable" && existing.Status != "active" {
			return federationErr("federation.connection_invalid", "connection cannot be disabled from its current status")
		}
		row, err := s.repo.SetProviderConnectionStatus(ctx, tx, authActor.TenantID, existing.ID,
			existing.Status, target, authActor.Subject, now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out, err = s.providerConnectionView(row)
		return err
	})
	return out, err
}

// EnableProviderConnection enables a disabled connection.
func (s *ProviderConnectionService) EnableProviderConnection(ctx context.Context, actor FederationActor, id string) (*ProviderConnectionView, error) {
	return s.setProviderConnectionStatus(ctx, actor, id, "enable")
}

// DisableProviderConnection disables an active connection.
func (s *ProviderConnectionService) DisableProviderConnection(ctx context.Context, actor FederationActor, id string) (*ProviderConnectionView, error) {
	return s.setProviderConnectionStatus(ctx, actor, id, "disable")
}

func mapProviderConnectionStoreError(err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errors.Is(err, store.ErrProviderConnectionNotFound):
		return federationErrCause("federation.connection_not_found", "provider connection was not found", err)
	case errors.Is(err, store.ErrProviderConnectionNameConflict):
		return federationErrCause("federation.connection_conflict", "connection name already exists", err)
	case errors.Is(err, store.ErrProviderConnectionVersionConflict):
		return federationErrCause("federation.connection_conflict", "connection version conflict", err)
	case errors.Is(err, store.ErrProviderConnectionScopeDenied):
		return federationErrCause("federation.connection_scope_denied", "connection scope is not valid", err)
	case errors.Is(err, store.ErrConnectionClientNotFound):
		return federationErrCause("federation.connection_client_not_found", "connection client was not found", err)
	case errors.Is(err, store.ErrConnectionClientConflict):
		return federationErrCause("federation.connection_client_conflict", "connection client already exists", err)
	case errors.Is(err, store.ErrConnectionClientClientInvalid):
		return federationErrCause("federation.connection_client_invalid", "client is not owned by connection application", err)
	case errors.Is(err, store.ErrConnectionDomainNotFound):
		return federationErrCause("federation.domain_not_found", "connection domain was not found", err)
	case errors.Is(err, store.ErrConnectionDomainConflict):
		return federationErrCause("federation.domain_conflict", "connection domain is already claimed", err)
	case errors.Is(err, store.ErrConnectionDomainInvalid):
		return federationErrCause("federation.domain_invalid", "connection domain is invalid", err)
	case errors.Is(err, store.ErrIdentityConnectionNotFound):
		return federationErrCause("federation.connection_not_found", "identity connection was not found", err)
	case errors.Is(err, store.ErrIdentityConnectionKeyConflict):
		return federationErrCause("federation.connection_conflict", "identity connection key already exists", err)
	case errors.Is(err, store.ErrIdentityConnectionIssuerConflict):
		return federationErrCause("federation.connection_conflict", "identity connection issuer already exists in realm", err)
	case errors.Is(err, store.ErrIdentityConnectionScopeDenied):
		return federationErrCause("federation.connection_scope_denied", "identity connection scope is not valid", err)
	case errors.Is(err, store.ErrIdentityConnectionClientInvalid):
		return federationErrCause("federation.connection_client_invalid", "client is not owned by identity connection application", err)
	case errors.Is(err, store.ErrIdentityConnectionVersionConflict):
		return federationErrCause("federation.connection_conflict", "identity connection version conflict", err)
	case errors.Is(err, store.ErrIdentityConnectionAmbiguous):
		return federationErrCause("federation.connection_conflict", "identity connection key resolves ambiguously", err)
	case errors.Is(err, store.ErrFederationConnectionDomainAmbiguous):
		return federationErrCause("federation.domain_ambiguous", "connection domain resolves ambiguously", err)
	case errors.Is(err, store.ErrFederationConnectionDomainNotBound):
		return federationErrCause("federation.domain_not_verified", "connection domain is not verified", err)
	}
	if FederationErrorCode(err) != "" || errors.Is(err, ErrMisconfigured) {
		return err
	}
	return federationErrCause("federation.internal_error", "connection operation failed", err)
}

// --- connection clients / domains ---

// ConnectionClientView is the response projection for a connection client.
type ConnectionClientView struct {
	ID           string    `json:"id"`
	ConnectionID string    `json:"connection_id"`
	ClientID     string    `json:"client_id"`
	IsEnabled    bool      `json:"is_enabled"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func connectionClientView(row *store.ConnectionClientRow) *ConnectionClientView {
	if row == nil {
		return nil
	}
	return &ConnectionClientView{
		ID: row.ID, ConnectionID: row.ConnectionID, ClientID: row.ClientID,
		IsEnabled: row.IsEnabled, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// AddProviderConnectionClient associates a client with a provider connection.
func (s *ProviderConnectionService) AddProviderConnectionClient(ctx context.Context, actor FederationActor, connectionID, clientID string) (*ConnectionClientView, error) {
	var out *ConnectionClientView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		id, err := newV7(now)
		if err != nil {
			return federationErrCause("federation.internal_error", "connection client id generation failed", err)
		}
		row, err := s.repo.AddConnectionClient(ctx, tx, store.ConnectionClientCreateInput{
			ID: id, ConnectionID: conn.ID, ClientID: strings.TrimSpace(clientID),
			TenantID: authActor.TenantID, IsEnabled: true, CreatedBy: authActor.Subject, Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionClientView(row)
		return nil
	})
	return out, err
}

// ListProviderConnectionClients lists a connection's client links.
func (s *ProviderConnectionService) ListProviderConnectionClients(ctx context.Context, actor FederationActor, connectionID string) ([]ConnectionClientView, error) {
	authActor, err := s.authenticateActor(ctx, s.st.Pool(), actor)
	if err != nil {
		return nil, err
	}
	conn, err := s.repo.GetProviderConnection(ctx, s.st.Pool(), authActor.TenantID, strings.TrimSpace(connectionID), "", false)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	rows, err := s.repo.ListConnectionClients(ctx, s.st.Pool(), authActor.TenantID, conn.ID)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	out := make([]ConnectionClientView, 0, len(rows))
	for i := range rows {
		out = append(out, *connectionClientView(&rows[i]))
	}
	return out, nil
}

// SetProviderConnectionClientEnabled toggles one connection client link.
func (s *ProviderConnectionService) SetProviderConnectionClientEnabled(ctx context.Context, actor FederationActor, connectionID, clientID string, enabled bool) (*ConnectionClientView, error) {
	var out *ConnectionClientView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", false)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		row, err := s.repo.SetConnectionClientEnabled(ctx, tx, authActor.TenantID, conn.ID,
			strings.TrimSpace(clientID), enabled, now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionClientView(row)
		return nil
	})
	return out, err
}

// RemoveProviderConnectionClient removes one connection client link.
func (s *ProviderConnectionService) RemoveProviderConnectionClient(ctx context.Context, actor FederationActor, connectionID, clientID string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", false)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		return mapProviderConnectionStoreError(s.repo.RemoveConnectionClient(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(clientID)))
	})
}

// ConnectionDomainView is the response projection for a connection domain.
type ConnectionDomainView struct {
	ID                 string     `json:"id"`
	ConnectionID       string     `json:"connection_id"`
	Domain             string     `json:"domain"`
	VerificationStatus string     `json:"verification_status"`
	VerifiedAt         *time.Time `json:"verified_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	VerificationToken  string     `json:"verification_token,omitempty"`
}

func connectionDomainView(row *store.ConnectionDomainRow, token string) *ConnectionDomainView {
	if row == nil {
		return nil
	}
	return &ConnectionDomainView{
		ID: row.ID, ConnectionID: row.ConnectionID, Domain: row.Domain,
		VerificationStatus: row.VerificationStatus, VerifiedAt: row.VerifiedAt,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		VerificationToken: token,
	}
}

// AddProviderConnectionDomain adds a normalized pending domain and returns
// the raw verification token once.
func (s *ProviderConnectionService) AddProviderConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainRaw string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		domain, err := NormalizeFederationDomain(domainRaw)
		if err != nil {
			return err
		}
		tokenRaw, err := rawToken()
		if err != nil {
			return federationErrCause("federation.internal_error", "domain token generation failed", err)
		}
		id, err := newV7(now)
		if err != nil {
			return federationErrCause("federation.internal_error", "domain id generation failed", err)
		}
		row, err := s.repo.AddConnectionDomain(ctx, tx, store.ConnectionDomainCreateInput{
			ID: id, TenantID: authActor.TenantID, ConnectionID: conn.ID,
			Domain: domain, TokenHash: HashOAuthToken(tokenRaw), Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(row, tokenRaw)
		return nil
	})
	return out, err
}

// ListProviderConnectionDomains lists a connection's domains.
func (s *ProviderConnectionService) ListProviderConnectionDomains(ctx context.Context, actor FederationActor, connectionID string) ([]ConnectionDomainView, error) {
	authActor, err := s.authenticateActor(ctx, s.st.Pool(), actor)
	if err != nil {
		return nil, err
	}
	conn, err := s.repo.GetProviderConnection(ctx, s.st.Pool(), authActor.TenantID, strings.TrimSpace(connectionID), "", false)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	rows, err := s.repo.ListConnectionDomains(ctx, s.st.Pool(), authActor.TenantID, conn.ID)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	out := make([]ConnectionDomainView, 0, len(rows))
	for i := range rows {
		out = append(out, *connectionDomainView(&rows[i], ""))
	}
	return out, nil
}

// VerifyProviderConnectionDomain verifies a pending domain token.
func (s *ProviderConnectionService) VerifyProviderConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID, token string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", false)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		row, err := s.repo.LockConnectionDomainForUpdate(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID))
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if row.VerificationStatus != "pending" {
			return federationErr("federation.domain_invalid", "domain is not pending verification")
		}
		expected := HashOAuthToken(strings.TrimSpace(token))
		if subtle.ConstantTimeCompare([]byte(expected), []byte(row.VerificationTokenHash)) != 1 {
			return federationErr("federation.domain_invalid", "domain verification token is invalid")
		}
		updated, err := s.repo.MarkConnectionDomainVerified(ctx, tx, authActor.TenantID, conn.ID, row.ID, now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(updated, "")
		return nil
	})
	return out, err
}

// RevokeProviderConnectionDomain revokes a bound domain.
func (s *ProviderConnectionService) RevokeProviderConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", false)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		row, err := s.repo.RevokeConnectionDomain(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID), now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(row, "")
		return nil
	})
	return out, err
}

// DeleteProviderConnectionDomain deletes a bound domain row.
func (s *ProviderConnectionService) DeleteProviderConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor)
		if err != nil {
			return err
		}
		conn, err := s.repo.GetProviderConnection(ctx, tx, authActor.TenantID, strings.TrimSpace(connectionID), "", false)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		return mapProviderConnectionStoreError(s.repo.DeleteConnectionDomain(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID)))
	})
}

// --- identity connection service ---

// IdentityConnectionService manages realm/application scoped identity
// connections and their domain lifecycle.
type IdentityConnectionService struct {
	st   *store.Store
	cfg  Config
	repo *store.IdentityConnectionRepository
	dom  *store.ProviderConnectionRepository
	now  func() time.Time
}

// NewIdentityConnectionService builds the service.
func NewIdentityConnectionService(st *store.Store, cfg Config, nowFunc ...func() time.Time) (*IdentityConnectionService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	svc := &IdentityConnectionService{
		st: st, cfg: cfg,
		repo: store.NewIdentityConnectionRepository(st),
		dom:  store.NewProviderConnectionRepository(st),
	}
	if len(nowFunc) > 0 && nowFunc[0] != nil {
		svc.now = nowFunc[0]
	}
	if svc.now == nil {
		svc.now = func() time.Time { return time.Now().UTC() }
	}
	return svc, nil
}

func (s *IdentityConnectionService) nowUTC() time.Time { return s.now().UTC() }

func (s *IdentityConnectionService) authenticateActor(ctx context.Context, q store.Querier, actor FederationActor, requireSubjectUUID bool) (FederationActor, error) {
	actor.TenantID = strings.TrimSpace(actor.TenantID)
	actor.ApplicationID = strings.TrimSpace(actor.ApplicationID)
	actor.RealmID = strings.TrimSpace(actor.RealmID)
	actor.Subject = strings.TrimSpace(actor.Subject)
	if actor.ApplicationID == "" || actor.RealmID == "" || actor.Subject == "" {
		return actor, federationErr("federation.unauthorized", "authenticated application/realm context is required")
	}
	if requireSubjectUUID && !federationUUIDLike(actor.Subject) {
		return actor, federationErr("federation.unauthorized", "authenticated subject must be a uuid")
	}
	if actor.TenantID != "" && !federationUUIDLike(actor.TenantID) {
		return actor, federationErr("federation.connection_scope_denied", "tenant scope is invalid")
	}
	if err := s.repo.CheckIdentityConnectionScope(ctx, q, actor.ApplicationID, actor.RealmID, ""); err != nil {
		return actor, mapProviderConnectionStoreError(err)
	}
	return actor, nil
}

func (s *IdentityConnectionService) withTx(ctx context.Context, fn func(pgx.Tx) error) error {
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

// IdentityConnectionCreateRequest creates a canonical identity connection.
type IdentityConnectionCreateRequest struct {
	ConnectionKey string `json:"connection_key"`
	Protocol      string `json:"protocol"`
	Issuer        string `json:"issuer"`
	ClientID      string `json:"client_id"`
	SecretRef     string `json:"secret_ref,omitempty"`
	Status        string `json:"status,omitempty"`
}

// IdentityConnectionUpdateRequest updates mutable fields.
type IdentityConnectionUpdateRequest struct {
	ConnectionKey   *string `json:"connection_key,omitempty"`
	Protocol        *string `json:"protocol,omitempty"`
	Issuer          *string `json:"issuer,omitempty"`
	ClientID        *string `json:"client_id,omitempty"`
	SecretRef       *string `json:"secret_ref,omitempty"`
	ExpectedVersion *int    `json:"expected_version,omitempty"`
}

// IdentityConnectionView is the response-safe identity connection projection.
type IdentityConnectionView struct {
	ID            string    `json:"id"`
	ApplicationID string    `json:"application_id"`
	RealmID       string    `json:"realm_id"`
	ClientID      string    `json:"client_id"`
	ConnectionKey string    `json:"connection_key"`
	Protocol      string    `json:"protocol"`
	Issuer        string    `json:"issuer"`
	SecretRef     string    `json:"secret_ref,omitempty"`
	Status        string    `json:"status"`
	ConfigVersion int       `json:"config_version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func identityConnectionView(row *store.IdentityConnectionRow) *IdentityConnectionView {
	if row == nil {
		return nil
	}
	return &IdentityConnectionView{
		ID: row.ID, ApplicationID: row.ApplicationID, RealmID: row.RealmID,
		ClientID: row.ClientID, ConnectionKey: row.ConnectionKey,
		Protocol: row.Protocol, Issuer: row.Issuer, SecretRef: row.SecretRef,
		Status: row.Status, ConfigVersion: row.ConfigVersion,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// CreateIdentityConnection creates one realm-scoped connection.
func (s *IdentityConnectionService) CreateIdentityConnection(ctx context.Context, actor FederationActor, req IdentityConnectionCreateRequest) (*IdentityConnectionView, error) {
	var out *IdentityConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, true)
		if err != nil {
			return err
		}
		key, err := validateFederationConnectionKey(req.ConnectionKey)
		if err != nil {
			return err
		}
		protocol, err := validateIdentityConnectionProtocol(req.Protocol)
		if err != nil {
			return err
		}
		issuer, err := validateIdentityConnectionIssuer(protocol, req.Issuer)
		if err != nil {
			return err
		}
		clientID := strings.TrimSpace(req.ClientID)
		if clientID == "" {
			return federationErr("federation.connection_invalid", "client_id is required")
		}
		if err := s.repo.CheckIdentityConnectionScope(ctx, tx, authActor.ApplicationID, authActor.RealmID, clientID); err != nil {
			return mapProviderConnectionStoreError(err)
		}
		status := strings.ToLower(strings.TrimSpace(req.Status))
		if status == "" {
			status = "draft"
		}
		if status != "draft" && status != "active" {
			return federationErr("federation.connection_invalid", "new connection status must be draft or active")
		}
		secretRef := strings.TrimSpace(req.SecretRef)
		if len(secretRef) > 512 {
			return federationErr("federation.connection_invalid", "secret_ref must be at most 512 characters")
		}
		id, err := newV7(now)
		if err != nil {
			return federationErrCause("federation.internal_error", "identity connection id generation failed", err)
		}
		row, err := s.repo.CreateIdentityConnection(ctx, tx, store.IdentityConnectionCreateInput{
			ID: id, ApplicationID: authActor.ApplicationID, ClientID: clientID,
			ConfigVersion: 1, ConnectionKey: key, Issuer: issuer, Protocol: protocol,
			RealmID: authActor.RealmID, SecretRef: secretRef, Status: status,
			CreatedBy: authActor.Subject, UpdatedBy: authActor.Subject, Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = identityConnectionView(row)
		return nil
	})
	return out, err
}

// GetIdentityConnection loads one scoped identity connection.
func (s *IdentityConnectionService) GetIdentityConnection(ctx context.Context, actor FederationActor, id string) (*IdentityConnectionView, error) {
	authActor, err := s.authenticateActor(ctx, s.st.Pool(), actor, false)
	if err != nil {
		return nil, err
	}
	row, err := s.repo.GetIdentityConnection(ctx, s.st.Pool(), authActor.ApplicationID, authActor.RealmID, strings.TrimSpace(id), false)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	return identityConnectionView(row), nil
}

// ListIdentityConnections lists scoped identity connections.
func (s *IdentityConnectionService) ListIdentityConnections(ctx context.Context, actor FederationActor, protocol, status string) ([]IdentityConnectionView, error) {
	authActor, err := s.authenticateActor(ctx, s.st.Pool(), actor, false)
	if err != nil {
		return nil, err
	}
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	status = strings.ToLower(strings.TrimSpace(status))
	if protocol != "" {
		if _, err := validateIdentityConnectionProtocol(protocol); err != nil {
			return nil, err
		}
	}
	if status != "" && status != "draft" && status != "active" && status != "suspended" && status != "retired" {
		return nil, federationErr("federation.connection_invalid", "invalid identity connection status filter")
	}
	rows, err := s.repo.ListIdentityConnections(ctx, s.st.Pool(), authActor.ApplicationID, authActor.RealmID, protocol, status)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	out := make([]IdentityConnectionView, 0, len(rows))
	for i := range rows {
		out = append(out, *identityConnectionView(&rows[i]))
	}
	return out, nil
}

// UpdateIdentityConnection updates mutable fields and bumps config_version.
func (s *IdentityConnectionService) UpdateIdentityConnection(ctx context.Context, actor FederationActor, id string, req IdentityConnectionUpdateRequest) (*IdentityConnectionView, error) {
	var out *IdentityConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, true)
		if err != nil {
			return err
		}
		existing, err := s.repo.GetIdentityConnection(ctx, tx, authActor.ApplicationID, authActor.RealmID, strings.TrimSpace(id), true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if existing.Status == "retired" {
			return federationErr("federation.connection_disabled", "retired identity connection cannot be updated")
		}
		key := existing.ConnectionKey
		if req.ConnectionKey != nil {
			key, err = validateFederationConnectionKey(*req.ConnectionKey)
			if err != nil {
				return err
			}
		}
		protocol := existing.Protocol
		if req.Protocol != nil {
			protocol, err = validateIdentityConnectionProtocol(*req.Protocol)
			if err != nil {
				return err
			}
		}
		issuer := existing.Issuer
		if req.Issuer != nil {
			issuer, err = validateIdentityConnectionIssuer(protocol, *req.Issuer)
			if err != nil {
				return err
			}
		}
		clientID := existing.ClientID
		if req.ClientID != nil {
			clientID = strings.TrimSpace(*req.ClientID)
			if clientID == "" {
				return federationErr("federation.connection_invalid", "client_id is required")
			}
		}
		secretRef := existing.SecretRef
		if req.SecretRef != nil {
			secretRef = strings.TrimSpace(*req.SecretRef)
			if len(secretRef) > 512 {
				return federationErr("federation.connection_invalid", "secret_ref must be at most 512 characters")
			}
		}
		if err := s.repo.CheckIdentityConnectionScope(ctx, tx, authActor.ApplicationID, authActor.RealmID, clientID); err != nil {
			return mapProviderConnectionStoreError(err)
		}
		expected := existing.ConfigVersion
		if req.ExpectedVersion != nil {
			if *req.ExpectedVersion != existing.ConfigVersion {
				return federationErr("federation.connection_conflict", "identity connection version conflict")
			}
			expected = *req.ExpectedVersion
		}
		row, err := s.repo.UpdateIdentityConnection(ctx, tx, store.IdentityConnectionUpdateInput{
			ID: existing.ID, ApplicationID: authActor.ApplicationID, RealmID: authActor.RealmID,
			ClientID: clientID, ConnectionKey: key, Issuer: issuer, Protocol: protocol,
			SecretRef: secretRef, UpdatedBy: authActor.Subject, ExpectedVersion: expected, Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = identityConnectionView(row)
		return nil
	})
	return out, err
}

func (s *IdentityConnectionService) setIdentityConnectionStatus(ctx context.Context, actor FederationActor, id, action string) (*IdentityConnectionView, error) {
	var out *IdentityConnectionView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, true)
		if err != nil {
			return err
		}
		existing, err := s.repo.GetIdentityConnection(ctx, tx, authActor.ApplicationID, authActor.RealmID, strings.TrimSpace(id), true)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if existing.Status == "retired" {
			return federationErr("federation.connection_disabled", "retired identity connection cannot change status")
		}
		var target string
		var allowed []string
		switch action {
		case "enable":
			target = "active"
			if existing.Status == "active" {
				out = identityConnectionView(existing)
				return nil
			}
			allowed = []string{"draft", "suspended"}
		case "disable":
			target = "suspended"
			if existing.Status == "suspended" {
				out = identityConnectionView(existing)
				return nil
			}
			allowed = []string{"draft", "active"}
		default:
			return federationErr("federation.connection_invalid", "invalid status action")
		}
		row, err := s.repo.SetIdentityConnectionStatus(ctx, tx, authActor.ApplicationID, authActor.RealmID,
			existing.ID, allowed, target, authActor.Subject, now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = identityConnectionView(row)
		return nil
	})
	return out, err
}

// EnableIdentityConnection activates a draft/suspended connection.
func (s *IdentityConnectionService) EnableIdentityConnection(ctx context.Context, actor FederationActor, id string) (*IdentityConnectionView, error) {
	return s.setIdentityConnectionStatus(ctx, actor, id, "enable")
}

// DisableIdentityConnection suspends an active/draft connection.
func (s *IdentityConnectionService) DisableIdentityConnection(ctx context.Context, actor FederationActor, id string) (*IdentityConnectionView, error) {
	return s.setIdentityConnectionStatus(ctx, actor, id, "disable")
}

func (s *IdentityConnectionService) identityConnectionForDomains(ctx context.Context, q store.Querier, authActor FederationActor, connectionID string, forUpdate bool) (*store.IdentityConnectionRow, error) {
	conn, err := s.repo.GetIdentityConnection(ctx, q, authActor.ApplicationID, authActor.RealmID, strings.TrimSpace(connectionID), forUpdate)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	return conn, nil
}

// AddIdentityConnectionDomain binds a normalized pending domain to an
// identity connection row using the actor tenant partition.
func (s *IdentityConnectionService) AddIdentityConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainRaw string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, false)
		if err != nil {
			return err
		}
		if !federationUUIDLike(authActor.TenantID) {
			return federationErr("federation.connection_scope_denied", "tenant context is required for domain lifecycle")
		}
		conn, err := s.identityConnectionForDomains(ctx, tx, authActor, connectionID, true)
		if err != nil {
			return err
		}
		domain, err := NormalizeFederationDomain(domainRaw)
		if err != nil {
			return err
		}
		tokenRaw, err := rawToken()
		if err != nil {
			return federationErrCause("federation.internal_error", "domain token generation failed", err)
		}
		id, err := newV7(now)
		if err != nil {
			return federationErrCause("federation.internal_error", "domain id generation failed", err)
		}
		row, err := s.dom.AddConnectionDomain(ctx, tx, store.ConnectionDomainCreateInput{
			ID: id, TenantID: authActor.TenantID, ConnectionID: conn.ID,
			Domain: domain, TokenHash: HashOAuthToken(tokenRaw), Now: now,
		})
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(row, tokenRaw)
		return nil
	})
	return out, err
}

// ListIdentityConnectionDomains lists domains bound to an identity connection.
func (s *IdentityConnectionService) ListIdentityConnectionDomains(ctx context.Context, actor FederationActor, connectionID string) ([]ConnectionDomainView, error) {
	authActor, err := s.authenticateActor(ctx, s.st.Pool(), actor, false)
	if err != nil {
		return nil, err
	}
	if !federationUUIDLike(authActor.TenantID) {
		return nil, federationErr("federation.connection_scope_denied", "tenant context is required for domain lifecycle")
	}
	conn, err := s.identityConnectionForDomains(ctx, s.st.Pool(), authActor, connectionID, false)
	if err != nil {
		return nil, err
	}
	rows, err := s.dom.ListConnectionDomains(ctx, s.st.Pool(), authActor.TenantID, conn.ID)
	if err != nil {
		return nil, mapProviderConnectionStoreError(err)
	}
	out := make([]ConnectionDomainView, 0, len(rows))
	for i := range rows {
		out = append(out, *connectionDomainView(&rows[i], ""))
	}
	return out, nil
}

// VerifyIdentityConnectionDomain verifies a pending identity-connection domain.
func (s *IdentityConnectionService) VerifyIdentityConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID, token string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, false)
		if err != nil {
			return err
		}
		if !federationUUIDLike(authActor.TenantID) {
			return federationErr("federation.connection_scope_denied", "tenant context is required for domain lifecycle")
		}
		conn, err := s.identityConnectionForDomains(ctx, tx, authActor, connectionID, false)
		if err != nil {
			return err
		}
		row, err := s.dom.LockConnectionDomainForUpdate(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID))
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		if row.VerificationStatus != "pending" {
			return federationErr("federation.domain_invalid", "domain is not pending verification")
		}
		expected := HashOAuthToken(strings.TrimSpace(token))
		if subtle.ConstantTimeCompare([]byte(expected), []byte(row.VerificationTokenHash)) != 1 {
			return federationErr("federation.domain_invalid", "domain verification token is invalid")
		}
		updated, err := s.dom.MarkConnectionDomainVerified(ctx, tx, authActor.TenantID, conn.ID, row.ID, now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(updated, "")
		return nil
	})
	return out, err
}

// RevokeIdentityConnectionDomain revokes a domain binding.
func (s *IdentityConnectionService) RevokeIdentityConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID string) (*ConnectionDomainView, error) {
	var out *ConnectionDomainView
	now := s.nowUTC()
	err := s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, false)
		if err != nil {
			return err
		}
		if !federationUUIDLike(authActor.TenantID) {
			return federationErr("federation.connection_scope_denied", "tenant context is required for domain lifecycle")
		}
		conn, err := s.identityConnectionForDomains(ctx, tx, authActor, connectionID, false)
		if err != nil {
			return err
		}
		row, err := s.dom.RevokeConnectionDomain(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID), now)
		if err != nil {
			return mapProviderConnectionStoreError(err)
		}
		out = connectionDomainView(row, "")
		return nil
	})
	return out, err
}

// DeleteIdentityConnectionDomain deletes a domain binding.
func (s *IdentityConnectionService) DeleteIdentityConnectionDomain(ctx context.Context, actor FederationActor, connectionID, domainID string) error {
	return s.withTx(ctx, func(tx pgx.Tx) error {
		authActor, err := s.authenticateActor(ctx, tx, actor, false)
		if err != nil {
			return err
		}
		if !federationUUIDLike(authActor.TenantID) {
			return federationErr("federation.connection_scope_denied", "tenant context is required for domain lifecycle")
		}
		conn, err := s.identityConnectionForDomains(ctx, tx, authActor, connectionID, false)
		if err != nil {
			return err
		}
		return mapProviderConnectionStoreError(s.dom.DeleteConnectionDomain(ctx, tx, authActor.TenantID, conn.ID, strings.TrimSpace(domainID)))
	})
}
