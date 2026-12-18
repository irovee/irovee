package auth

// Federation protocol runtime configuration (SAML, LDAP/AD, SCIM).
//
// Every protocol is disabled by default. A protocol group only activates when
// its *_enabled key is explicitly true; any other key in the group without the
// explicit enable flag fails load and -check-config closed. Env keys win over
// irovee.conf keys using the same precedence as the OIDC federation defaults.
//
// SAML keys (IROVEE_AUTH_FEDERATION_SAML_* / auth_federation_saml_*):
//
//	ENABLED / enabled
//	ALLOWED_CONNECTIONS / allowed_connections   optional comma id/key allowlist
//	SP_ENTITY_ID / sp_entity_id                 required when enabled
//	ACS_URL / acs_url                           required when enabled
//	SSO_URL / sso_url                           required when enabled
//	IDP_CERTIFICATE_PEM / idp_certificate_pem   required when enabled (public certs)
//	NAME_ID_FORMAT / name_id_format
//	REDIRECT_ORIGINS / redirect_origins
//	EMAIL_LINKING / email_linking
//	JIT_PROVISIONING / jit_provisioning
//	EMAIL_ATTRIBUTE / email_attribute
//	EMAIL_VERIFIED_ATTRIBUTE / email_verified_attribute
//	DISPLAY_NAME_ATTRIBUTE / display_name_attribute
//	SIGNATURE_ALGORITHM / signature_algorithm
//	SP_PRIVATE_KEY_SECRET_REF / sp_private_key_secret_ref
//	REQUEST_SIGNING_ALGORITHM / request_signing_algorithm
//
// LDAP keys (IROVEE_AUTH_FEDERATION_LDAP_* / auth_federation_ldap_*):
//
//	ENABLED / enabled
//	GATEWAY_URL / gateway_url                   required when enabled
//	TIMEOUT / timeout                           default 10s
//	MAX_REQUEST_BYTES / max_request_bytes
//	MAX_RESPONSE_BYTES / max_response_bytes
//	CREDENTIAL_SECRET_REF / credential_secret_ref
//	ALLOWED_CONNECTIONS / allowed_connections   required comma UUIDs
//	ALLOWED_APPLICATIONS / allowed_applications required comma UUIDs
//	PROFILE / profile                           ldap (default) or ad
//	SEARCH_BASE / search_base                   required
//	FILTER_KEY / filter_key                     required
//	STABLE_IDENTIFIER / stable_identifier       required
//	ATTRIBUTES / attributes                     required comma list
//	GROUP_ALLOWLIST / group_allowlist
//	EMAIL_LINKING / email_linking
//	JIT_PROVISIONING / jit_provisioning
//	REDIRECT_ORIGINS / redirect_origins
//
// SCIM keys (IROVEE_AUTH_FEDERATION_SCIM_* / auth_federation_scim_*):
//
//	ENABLED / enabled
//	ALLOWED_CONNECTIONS / allowed_connections   optional comma id/key allowlist
//
// Protocol adapters reuse the existing federation secret-reference backends
// (secrets_dir, vault_base_url, vault_token, vault_timeout,
// vault_max_response_bytes) for connection-bound secret_ref values. Secrets
// and secret reference values are never printed in summaries or errors.

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	envAuthFederationSAMLEnabled                 = "IROVEE_AUTH_FEDERATION_SAML_ENABLED"
	envAuthFederationSAMLAllowedConnections      = "IROVEE_AUTH_FEDERATION_SAML_ALLOWED_CONNECTIONS"
	envAuthFederationSAMLSPEntityID              = "IROVEE_AUTH_FEDERATION_SAML_SP_ENTITY_ID"
	envAuthFederationSAMLACSURL                  = "IROVEE_AUTH_FEDERATION_SAML_ACS_URL"
	envAuthFederationSAMLSSOURL                  = "IROVEE_AUTH_FEDERATION_SAML_SSO_URL"
	envAuthFederationSAMLIDPCertificatePEM       = "IROVEE_AUTH_FEDERATION_SAML_IDP_CERTIFICATE_PEM"
	envAuthFederationSAMLNameIDFormat            = "IROVEE_AUTH_FEDERATION_SAML_NAME_ID_FORMAT"
	envAuthFederationSAMLRedirectOrigins         = "IROVEE_AUTH_FEDERATION_SAML_REDIRECT_ORIGINS"
	envAuthFederationSAMLEmailLinking            = "IROVEE_AUTH_FEDERATION_SAML_EMAIL_LINKING"
	envAuthFederationSAMLJITProvisioning         = "IROVEE_AUTH_FEDERATION_SAML_JIT_PROVISIONING"
	envAuthFederationSAMLEmailAttribute          = "IROVEE_AUTH_FEDERATION_SAML_EMAIL_ATTRIBUTE"
	envAuthFederationSAMLEmailVerifiedAttribute  = "IROVEE_AUTH_FEDERATION_SAML_EMAIL_VERIFIED_ATTRIBUTE"
	envAuthFederationSAMLDisplayNameAttribute    = "IROVEE_AUTH_FEDERATION_SAML_DISPLAY_NAME_ATTRIBUTE"
	envAuthFederationSAMLSignatureAlgorithm      = "IROVEE_AUTH_FEDERATION_SAML_SIGNATURE_ALGORITHM"
	envAuthFederationSAMLSPPrivateKeySecretRef   = "IROVEE_AUTH_FEDERATION_SAML_SP_PRIVATE_KEY_SECRET_REF"
	envAuthFederationSAMLRequestSigningAlgorithm = "IROVEE_AUTH_FEDERATION_SAML_REQUEST_SIGNING_ALGORITHM"

	fileAuthFederationSAMLEnabled                 = "auth_federation_saml_enabled"
	fileAuthFederationSAMLAllowedConnections      = "auth_federation_saml_allowed_connections"
	fileAuthFederationSAMLSPEntityID              = "auth_federation_saml_sp_entity_id"
	fileAuthFederationSAMLACSURL                  = "auth_federation_saml_acs_url"
	fileAuthFederationSAMLSSOURL                  = "auth_federation_saml_sso_url"
	fileAuthFederationSAMLIDPCertificatePEM       = "auth_federation_saml_idp_certificate_pem"
	fileAuthFederationSAMLNameIDFormat            = "auth_federation_saml_name_id_format"
	fileAuthFederationSAMLRedirectOrigins         = "auth_federation_saml_redirect_origins"
	fileAuthFederationSAMLEmailLinking            = "auth_federation_saml_email_linking"
	fileAuthFederationSAMLJITProvisioning         = "auth_federation_saml_jit_provisioning"
	fileAuthFederationSAMLEmailAttribute          = "auth_federation_saml_email_attribute"
	fileAuthFederationSAMLEmailVerifiedAttribute  = "auth_federation_saml_email_verified_attribute"
	fileAuthFederationSAMLDisplayNameAttribute    = "auth_federation_saml_display_name_attribute"
	fileAuthFederationSAMLSignatureAlgorithm      = "auth_federation_saml_signature_algorithm"
	fileAuthFederationSAMLSPPrivateKeySecretRef   = "auth_federation_saml_sp_private_key_secret_ref"
	fileAuthFederationSAMLRequestSigningAlgorithm = "auth_federation_saml_request_signing_algorithm"

	envAuthFederationLDAPEnabled             = "IROVEE_AUTH_FEDERATION_LDAP_ENABLED"
	envAuthFederationLDAPGatewayURL          = "IROVEE_AUTH_FEDERATION_LDAP_GATEWAY_URL"
	envAuthFederationLDAPTimeout             = "IROVEE_AUTH_FEDERATION_LDAP_TIMEOUT"
	envAuthFederationLDAPMaxRequestBytes     = "IROVEE_AUTH_FEDERATION_LDAP_MAX_REQUEST_BYTES"
	envAuthFederationLDAPMaxResponseBytes    = "IROVEE_AUTH_FEDERATION_LDAP_MAX_RESPONSE_BYTES"
	envAuthFederationLDAPCredentialSecretRef = "IROVEE_AUTH_FEDERATION_LDAP_CREDENTIAL_SECRET_REF"
	envAuthFederationLDAPAllowedConnections  = "IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_CONNECTIONS"
	envAuthFederationLDAPAllowedApplications = "IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_APPLICATIONS"
	envAuthFederationLDAPProfile             = "IROVEE_AUTH_FEDERATION_LDAP_PROFILE"
	envAuthFederationLDAPSearchBase          = "IROVEE_AUTH_FEDERATION_LDAP_SEARCH_BASE"
	envAuthFederationLDAPFilterKey           = "IROVEE_AUTH_FEDERATION_LDAP_FILTER_KEY"
	envAuthFederationLDAPStableIdentifier    = "IROVEE_AUTH_FEDERATION_LDAP_STABLE_IDENTIFIER"
	envAuthFederationLDAPAttributes          = "IROVEE_AUTH_FEDERATION_LDAP_ATTRIBUTES"
	envAuthFederationLDAPGroupAllowlist      = "IROVEE_AUTH_FEDERATION_LDAP_GROUP_ALLOWLIST"
	envAuthFederationLDAPEmailLinking        = "IROVEE_AUTH_FEDERATION_LDAP_EMAIL_LINKING"
	envAuthFederationLDAPJITProvisioning     = "IROVEE_AUTH_FEDERATION_LDAP_JIT_PROVISIONING"
	envAuthFederationLDAPRedirectOrigins     = "IROVEE_AUTH_FEDERATION_LDAP_REDIRECT_ORIGINS"

	fileAuthFederationLDAPEnabled             = "auth_federation_ldap_enabled"
	fileAuthFederationLDAPGatewayURL          = "auth_federation_ldap_gateway_url"
	fileAuthFederationLDAPTimeout             = "auth_federation_ldap_timeout"
	fileAuthFederationLDAPMaxRequestBytes     = "auth_federation_ldap_max_request_bytes"
	fileAuthFederationLDAPMaxResponseBytes    = "auth_federation_ldap_max_response_bytes"
	fileAuthFederationLDAPCredentialSecretRef = "auth_federation_ldap_credential_secret_ref"
	fileAuthFederationLDAPAllowedConnections  = "auth_federation_ldap_allowed_connections"
	fileAuthFederationLDAPAllowedApplications = "auth_federation_ldap_allowed_applications"
	fileAuthFederationLDAPProfile             = "auth_federation_ldap_profile"
	fileAuthFederationLDAPSearchBase          = "auth_federation_ldap_search_base"
	fileAuthFederationLDAPFilterKey           = "auth_federation_ldap_filter_key"
	fileAuthFederationLDAPStableIdentifier    = "auth_federation_ldap_stable_identifier"
	fileAuthFederationLDAPAttributes          = "auth_federation_ldap_attributes"
	fileAuthFederationLDAPGroupAllowlist      = "auth_federation_ldap_group_allowlist"
	fileAuthFederationLDAPEmailLinking        = "auth_federation_ldap_email_linking"
	fileAuthFederationLDAPJITProvisioning     = "auth_federation_ldap_jit_provisioning"
	fileAuthFederationLDAPRedirectOrigins     = "auth_federation_ldap_redirect_origins"

	envAuthFederationSCIMEnabled             = "IROVEE_AUTH_FEDERATION_SCIM_ENABLED"
	envAuthFederationSCIMAllowedConnections  = "IROVEE_AUTH_FEDERATION_SCIM_ALLOWED_CONNECTIONS"
	fileAuthFederationSCIMEnabled            = "auth_federation_scim_enabled"
	fileAuthFederationSCIMAllowedConnections = "auth_federation_scim_allowed_connections"
)

// RuntimeFederationProtocolConfig is the resolved SAML/LDAP/SCIM federation
// runtime configuration. All protocols default to disabled.
type RuntimeFederationProtocolConfig struct {
	SAML RuntimeSAMLProtocolConfig
	LDAP RuntimeLDAPProtocolConfig
	SCIM RuntimeSCIMProtocolConfig
}

// RuntimeSAMLProtocolConfig configures the deployment SAML Service Provider
// defaults and connection allowlist.
type RuntimeSAMLProtocolConfig struct {
	Enabled                 bool
	AllowedConnections      []string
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

// RuntimeLDAPProtocolConfig configures the strict LDAP/AD directory gateway
// adapter and deployment directory profile defaults.
type RuntimeLDAPProtocolConfig struct {
	Enabled               bool
	GatewayURL            string
	Timeout               time.Duration
	MaxRequestBytes       int64
	MaxResponseBytes      int64
	CredentialSecretRef   string
	AllowedConnectionIDs  []string
	AllowedApplicationIDs []string
	Profile               string
	SearchBase            string
	FilterKey             string
	StableIdentifier      string
	Attributes            []string
	GroupAllowlist        []string
	EmailLinking          string
	JITProvisioning       bool
	RedirectOrigins       []string
}

// RuntimeSCIMProtocolConfig configures the SCIM provisioning surface.
type RuntimeSCIMProtocolConfig struct {
	Enabled            bool
	AllowedConnections []string
}

type protocolKey struct {
	env  string
	file string
}

var (
	samlProtocolKeys = []protocolKey{
		{envAuthFederationSAMLSPEntityID, fileAuthFederationSAMLSPEntityID},
		{envAuthFederationSAMLACSURL, fileAuthFederationSAMLACSURL},
		{envAuthFederationSAMLSSOURL, fileAuthFederationSAMLSSOURL},
		{envAuthFederationSAMLIDPCertificatePEM, fileAuthFederationSAMLIDPCertificatePEM},
		{envAuthFederationSAMLNameIDFormat, fileAuthFederationSAMLNameIDFormat},
		{envAuthFederationSAMLRedirectOrigins, fileAuthFederationSAMLRedirectOrigins},
		{envAuthFederationSAMLEmailLinking, fileAuthFederationSAMLEmailLinking},
		{envAuthFederationSAMLJITProvisioning, fileAuthFederationSAMLJITProvisioning},
		{envAuthFederationSAMLEmailAttribute, fileAuthFederationSAMLEmailAttribute},
		{envAuthFederationSAMLEmailVerifiedAttribute, fileAuthFederationSAMLEmailVerifiedAttribute},
		{envAuthFederationSAMLDisplayNameAttribute, fileAuthFederationSAMLDisplayNameAttribute},
		{envAuthFederationSAMLSignatureAlgorithm, fileAuthFederationSAMLSignatureAlgorithm},
		{envAuthFederationSAMLSPPrivateKeySecretRef, fileAuthFederationSAMLSPPrivateKeySecretRef},
		{envAuthFederationSAMLRequestSigningAlgorithm, fileAuthFederationSAMLRequestSigningAlgorithm},
		{envAuthFederationSAMLAllowedConnections, fileAuthFederationSAMLAllowedConnections},
	}
	ldapProtocolKeys = []protocolKey{
		{envAuthFederationLDAPGatewayURL, fileAuthFederationLDAPGatewayURL},
		{envAuthFederationLDAPTimeout, fileAuthFederationLDAPTimeout},
		{envAuthFederationLDAPMaxRequestBytes, fileAuthFederationLDAPMaxRequestBytes},
		{envAuthFederationLDAPMaxResponseBytes, fileAuthFederationLDAPMaxResponseBytes},
		{envAuthFederationLDAPCredentialSecretRef, fileAuthFederationLDAPCredentialSecretRef},
		{envAuthFederationLDAPAllowedConnections, fileAuthFederationLDAPAllowedConnections},
		{envAuthFederationLDAPAllowedApplications, fileAuthFederationLDAPAllowedApplications},
		{envAuthFederationLDAPProfile, fileAuthFederationLDAPProfile},
		{envAuthFederationLDAPSearchBase, fileAuthFederationLDAPSearchBase},
		{envAuthFederationLDAPFilterKey, fileAuthFederationLDAPFilterKey},
		{envAuthFederationLDAPStableIdentifier, fileAuthFederationLDAPStableIdentifier},
		{envAuthFederationLDAPAttributes, fileAuthFederationLDAPAttributes},
		{envAuthFederationLDAPGroupAllowlist, fileAuthFederationLDAPGroupAllowlist},
		{envAuthFederationLDAPEmailLinking, fileAuthFederationLDAPEmailLinking},
		{envAuthFederationLDAPJITProvisioning, fileAuthFederationLDAPJITProvisioning},
		{envAuthFederationLDAPRedirectOrigins, fileAuthFederationLDAPRedirectOrigins},
	}
	scimProtocolKeys = []protocolKey{
		{envAuthFederationSCIMAllowedConnections, fileAuthFederationSCIMAllowedConnections},
	}
)

func protocolGroupEnabled(get func(envKey, fileKey string) string, enabledEnv, enabledFile string, otherKeys []protocolKey, groupName string) (bool, error) {
	raw := get(enabledEnv, enabledFile)
	anyOther := false
	for _, key := range otherKeys {
		if get(key.env, key.file) != "" {
			anyOther = true
			break
		}
	}
	if raw == "" {
		if anyOther {
			return false, fmt.Errorf("auth config: %s (%s) must be true when %s settings are configured",
				enabledFile, enabledEnv, groupName)
		}
		return false, nil
	}
	enabled, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("auth config: %s (%s) must be a boolean", enabledFile, enabledEnv)
	}
	if !enabled && anyOther {
		return false, fmt.Errorf("auth config: %s (%s) must be true when %s settings are configured",
			enabledFile, enabledEnv, groupName)
	}
	return enabled, nil
}

func protocolListSetting(get func(string, string) string, envKey, fileKey string, required bool) ([]string, error) {
	raw := strings.TrimSpace(get(envKey, fileKey))
	if raw == "" {
		if required {
			return nil, fmt.Errorf("auth config: %s (%s) is required", fileKey, envKey)
		}
		return nil, nil
	}
	items := splitProviderList(raw)
	if len(items) == 0 {
		return nil, fmt.Errorf("auth config: %s (%s) must contain at least one entry", fileKey, envKey)
	}
	return items, nil
}

func protocolBoolSetting(get func(string, string) string, envKey, fileKey string) (bool, error) {
	raw := strings.TrimSpace(get(envKey, fileKey))
	if raw == "" {
		return false, nil
	}
	value, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("auth config: %s (%s) must be a boolean", fileKey, envKey)
	}
	return value, nil
}

func protocolSecretRefSetting(get func(string, string) string, envKey, fileKey string) (string, error) {
	ref := strings.TrimSpace(get(envKey, fileKey))
	if ref == "" {
		return "", nil
	}
	if err := validateProtocolSecretRef(ref); err != nil {
		return "", fmt.Errorf("auth config: %s (%s) is invalid", fileKey, envKey)
	}
	return ref, nil
}

func validateProtocolSecretRef(ref string) error {
	if ref == "" || len(ref) > 512 {
		return fmt.Errorf("invalid secret reference")
	}
	for _, r := range ref {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == ':' || r == '/' || r == '.' || r == '_' || r == '-') {
			return fmt.Errorf("invalid secret reference")
		}
	}
	switch {
	case strings.HasPrefix(ref, FederationSecretSchemeEnv),
		strings.HasPrefix(ref, FederationSecretSchemeFile),
		strings.HasPrefix(ref, FederationSecretSchemeVault),
		strings.HasPrefix(ref, FederationSecretSchemeHTTP):
		return nil
	default:
		return fmt.Errorf("unsupported secret reference scheme")
	}
}

func protocolUUIDLike(value string) bool {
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

func validateAllowlistEntries(entries []string, requireUUID bool, label string) ([]string, error) {
	out := make([]string, 0, len(entries))
	seen := map[string]bool{}
	for _, raw := range entries {
		item := strings.ToLower(strings.TrimSpace(raw))
		if item == "" || len(item) > 256 || invalidTokenChars(item) || strings.ContainsAny(item, " \t\r\n") {
			return nil, fmt.Errorf("auth config: %s allowlist contains an invalid entry", label)
		}
		if requireUUID && !protocolUUIDLike(item) {
			return nil, fmt.Errorf("auth config: %s allowlist contains an invalid uuid", label)
		}
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out, nil
}

// RuntimeFederationProtocolConfigFrom resolves protocol runtime configuration
// env-over-file (environment wins).
func RuntimeFederationProtocolConfigFrom(file map[string]string) (RuntimeFederationProtocolConfig, error) {
	return RuntimeFederationProtocolConfigFromLookup(file, os.LookupEnv)
}

// RuntimeFederationProtocolConfigFromLookup resolves protocol runtime
// configuration with an injectable lookup for deterministic config checks and
// tests. Construction performs no network or filesystem I/O and never prints
// secret values.
func RuntimeFederationProtocolConfigFromLookup(file map[string]string, lookup func(string) (string, bool)) (RuntimeFederationProtocolConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	get := func(envKey, fileKey string) string {
		return federationConfigSetting(file, lookup, envKey, fileKey)
	}
	var cfg RuntimeFederationProtocolConfig

	// SAML.
	samlEnabled, err := protocolGroupEnabled(get, envAuthFederationSAMLEnabled, fileAuthFederationSAMLEnabled, samlProtocolKeys, "SAML protocol")
	if err != nil {
		return RuntimeFederationProtocolConfig{}, err
	}
	cfg.SAML.Enabled = samlEnabled
	if samlEnabled {
		if cfg.SAML.AllowedConnections, err = protocolListSetting(get, envAuthFederationSAMLAllowedConnections, fileAuthFederationSAMLAllowedConnections, false); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.SAML.SPEntityID = get(envAuthFederationSAMLSPEntityID, fileAuthFederationSAMLSPEntityID)
		cfg.SAML.ACSURL = get(envAuthFederationSAMLACSURL, fileAuthFederationSAMLACSURL)
		cfg.SAML.SSOURL = get(envAuthFederationSAMLSSOURL, fileAuthFederationSAMLSSOURL)
		cfg.SAML.IdPCertificatePEM = get(envAuthFederationSAMLIDPCertificatePEM, fileAuthFederationSAMLIDPCertificatePEM)
		cfg.SAML.NameIDFormat = get(envAuthFederationSAMLNameIDFormat, fileAuthFederationSAMLNameIDFormat)
		if raw := strings.TrimSpace(get(envAuthFederationSAMLRedirectOrigins, fileAuthFederationSAMLRedirectOrigins)); raw != "" {
			cfg.SAML.RedirectOrigins = splitProviderList(raw)
			if len(cfg.SAML.RedirectOrigins) == 0 {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must contain at least one entry",
					fileAuthFederationSAMLRedirectOrigins, envAuthFederationSAMLRedirectOrigins)
			}
		}
		cfg.SAML.EmailLinking = get(envAuthFederationSAMLEmailLinking, fileAuthFederationSAMLEmailLinking)
		if cfg.SAML.JITProvisioning, err = protocolBoolSetting(get, envAuthFederationSAMLJITProvisioning, fileAuthFederationSAMLJITProvisioning); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.SAML.EmailAttribute = get(envAuthFederationSAMLEmailAttribute, fileAuthFederationSAMLEmailAttribute)
		cfg.SAML.EmailVerifiedAttribute = get(envAuthFederationSAMLEmailVerifiedAttribute, fileAuthFederationSAMLEmailVerifiedAttribute)
		cfg.SAML.DisplayNameAttribute = get(envAuthFederationSAMLDisplayNameAttribute, fileAuthFederationSAMLDisplayNameAttribute)
		cfg.SAML.SignatureAlgorithm = get(envAuthFederationSAMLSignatureAlgorithm, fileAuthFederationSAMLSignatureAlgorithm)
		if cfg.SAML.SPPrivateKeySecretRef, err = protocolSecretRefSetting(get, envAuthFederationSAMLSPPrivateKeySecretRef, fileAuthFederationSAMLSPPrivateKeySecretRef); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.SAML.RequestSigningAlgorithm = get(envAuthFederationSAMLRequestSigningAlgorithm, fileAuthFederationSAMLRequestSigningAlgorithm)
	}

	// LDAP.
	ldapEnabled, err := protocolGroupEnabled(get, envAuthFederationLDAPEnabled, fileAuthFederationLDAPEnabled, ldapProtocolKeys, "LDAP protocol")
	if err != nil {
		return RuntimeFederationProtocolConfig{}, err
	}
	cfg.LDAP.Enabled = ldapEnabled
	if ldapEnabled {
		cfg.LDAP.GatewayURL = get(envAuthFederationLDAPGatewayURL, fileAuthFederationLDAPGatewayURL)
		if raw := strings.TrimSpace(get(envAuthFederationLDAPTimeout, fileAuthFederationLDAPTimeout)); raw != "" {
			d, err := time.ParseDuration(raw)
			if err != nil {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be a duration",
					fileAuthFederationLDAPTimeout, envAuthFederationLDAPTimeout)
			}
			if d <= 0 || d > ceremony.MaxLDAPGatewayTimeout {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s",
					fileAuthFederationLDAPTimeout, envAuthFederationLDAPTimeout, ceremony.MaxLDAPGatewayTimeout)
			}
			cfg.LDAP.Timeout = d
		}
		if raw := strings.TrimSpace(get(envAuthFederationLDAPMaxRequestBytes, fileAuthFederationLDAPMaxRequestBytes)); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be an integer",
					fileAuthFederationLDAPMaxRequestBytes, envAuthFederationLDAPMaxRequestBytes)
			}
			if n <= 0 || n > ceremony.MaxLDAPGatewayMaxRequestBytes {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %d",
					fileAuthFederationLDAPMaxRequestBytes, envAuthFederationLDAPMaxRequestBytes, ceremony.MaxLDAPGatewayMaxRequestBytes)
			}
			cfg.LDAP.MaxRequestBytes = n
		}
		if raw := strings.TrimSpace(get(envAuthFederationLDAPMaxResponseBytes, fileAuthFederationLDAPMaxResponseBytes)); raw != "" {
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be an integer",
					fileAuthFederationLDAPMaxResponseBytes, envAuthFederationLDAPMaxResponseBytes)
			}
			if n <= 0 || n > ceremony.MaxLDAPGatewayMaxResponseBytes {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %d",
					fileAuthFederationLDAPMaxResponseBytes, envAuthFederationLDAPMaxResponseBytes, ceremony.MaxLDAPGatewayMaxResponseBytes)
			}
			cfg.LDAP.MaxResponseBytes = n
		}
		if cfg.LDAP.CredentialSecretRef, err = protocolSecretRefSetting(get, envAuthFederationLDAPCredentialSecretRef, fileAuthFederationLDAPCredentialSecretRef); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if cfg.LDAP.AllowedConnectionIDs, err = protocolListSetting(get, envAuthFederationLDAPAllowedConnections, fileAuthFederationLDAPAllowedConnections, true); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if cfg.LDAP.AllowedApplicationIDs, err = protocolListSetting(get, envAuthFederationLDAPAllowedApplications, fileAuthFederationLDAPAllowedApplications, true); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.LDAP.Profile = strings.TrimSpace(get(envAuthFederationLDAPProfile, fileAuthFederationLDAPProfile))
		if strings.Contains(cfg.LDAP.Profile, ",") {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be a single profile",
				fileAuthFederationLDAPProfile, envAuthFederationLDAPProfile)
		}
		cfg.LDAP.SearchBase = get(envAuthFederationLDAPSearchBase, fileAuthFederationLDAPSearchBase)
		cfg.LDAP.FilterKey = get(envAuthFederationLDAPFilterKey, fileAuthFederationLDAPFilterKey)
		cfg.LDAP.StableIdentifier = get(envAuthFederationLDAPStableIdentifier, fileAuthFederationLDAPStableIdentifier)
		if cfg.LDAP.Attributes, err = protocolListSetting(get, envAuthFederationLDAPAttributes, fileAuthFederationLDAPAttributes, true); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if cfg.LDAP.GroupAllowlist, err = protocolListSetting(get, envAuthFederationLDAPGroupAllowlist, fileAuthFederationLDAPGroupAllowlist, false); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.LDAP.EmailLinking = get(envAuthFederationLDAPEmailLinking, fileAuthFederationLDAPEmailLinking)
		if cfg.LDAP.JITProvisioning, err = protocolBoolSetting(get, envAuthFederationLDAPJITProvisioning, fileAuthFederationLDAPJITProvisioning); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if raw := strings.TrimSpace(get(envAuthFederationLDAPRedirectOrigins, fileAuthFederationLDAPRedirectOrigins)); raw != "" {
			cfg.LDAP.RedirectOrigins = splitProviderList(raw)
			if len(cfg.LDAP.RedirectOrigins) == 0 {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must contain at least one entry",
					fileAuthFederationLDAPRedirectOrigins, envAuthFederationLDAPRedirectOrigins)
			}
		}
	}

	// SCIM.
	scimEnabled, err := protocolGroupEnabled(get, envAuthFederationSCIMEnabled, fileAuthFederationSCIMEnabled, scimProtocolKeys, "SCIM protocol")
	if err != nil {
		return RuntimeFederationProtocolConfig{}, err
	}
	cfg.SCIM.Enabled = scimEnabled
	if scimEnabled {
		if cfg.SCIM.AllowedConnections, err = protocolListSetting(get, envAuthFederationSCIMAllowedConnections, fileAuthFederationSCIMAllowedConnections, false); err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
	}

	return normalizeRuntimeFederationProtocolConfig(cfg)
}

func samlProtocolHasSettings(cfg RuntimeSAMLProtocolConfig) bool {
	return len(cfg.AllowedConnections) > 0 || cfg.SPEntityID != "" || cfg.ACSURL != "" || cfg.SSOURL != "" ||
		cfg.IdPCertificatePEM != "" || cfg.NameIDFormat != "" || len(cfg.RedirectOrigins) > 0 ||
		cfg.EmailLinking != "" || cfg.JITProvisioning || cfg.EmailAttribute != "" ||
		cfg.EmailVerifiedAttribute != "" || cfg.DisplayNameAttribute != "" ||
		cfg.SignatureAlgorithm != "" || cfg.SPPrivateKeySecretRef != "" || cfg.RequestSigningAlgorithm != ""
}

func ldapProtocolHasSettings(cfg RuntimeLDAPProtocolConfig) bool {
	return cfg.GatewayURL != "" || cfg.Timeout != 0 || cfg.MaxRequestBytes != 0 || cfg.MaxResponseBytes != 0 ||
		cfg.CredentialSecretRef != "" || len(cfg.AllowedConnectionIDs) > 0 || len(cfg.AllowedApplicationIDs) > 0 ||
		cfg.Profile != "" || cfg.SearchBase != "" || cfg.FilterKey != "" || cfg.StableIdentifier != "" ||
		len(cfg.Attributes) > 0 || len(cfg.GroupAllowlist) > 0 || cfg.EmailLinking != "" ||
		cfg.JITProvisioning || len(cfg.RedirectOrigins) > 0
}

func scimProtocolHasSettings(cfg RuntimeSCIMProtocolConfig) bool {
	return len(cfg.AllowedConnections) > 0
}

func normalizeRuntimeFederationProtocolConfig(cfg RuntimeFederationProtocolConfig) (RuntimeFederationProtocolConfig, error) {
	// SAML.
	if !cfg.SAML.Enabled {
		if samlProtocolHasSettings(cfg.SAML) {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be true when SAML protocol settings are configured",
				fileAuthFederationSAMLEnabled, envAuthFederationSAMLEnabled)
		}
		cfg.SAML = RuntimeSAMLProtocolConfig{}
	} else {
		cfg.SAML.SPEntityID = strings.TrimSpace(cfg.SAML.SPEntityID)
		cfg.SAML.ACSURL = strings.TrimSpace(cfg.SAML.ACSURL)
		cfg.SAML.SSOURL = strings.TrimSpace(cfg.SAML.SSOURL)
		cfg.SAML.IdPCertificatePEM = strings.TrimSpace(cfg.SAML.IdPCertificatePEM)
		cfg.SAML.NameIDFormat = strings.TrimSpace(cfg.SAML.NameIDFormat)
		cfg.SAML.EmailLinking = strings.ToLower(strings.TrimSpace(cfg.SAML.EmailLinking))
		if cfg.SAML.EmailLinking == "" {
			cfg.SAML.EmailLinking = "verified_existing_user_only"
		}
		cfg.SAML.EmailAttribute = strings.TrimSpace(cfg.SAML.EmailAttribute)
		cfg.SAML.EmailVerifiedAttribute = strings.TrimSpace(cfg.SAML.EmailVerifiedAttribute)
		cfg.SAML.DisplayNameAttribute = strings.TrimSpace(cfg.SAML.DisplayNameAttribute)
		cfg.SAML.SignatureAlgorithm = strings.TrimSpace(cfg.SAML.SignatureAlgorithm)
		cfg.SAML.SPPrivateKeySecretRef = strings.TrimSpace(cfg.SAML.SPPrivateKeySecretRef)
		cfg.SAML.RequestSigningAlgorithm = strings.TrimSpace(cfg.SAML.RequestSigningAlgorithm)
		if cfg.SAML.SPPrivateKeySecretRef != "" {
			if err := validateProtocolSecretRef(cfg.SAML.SPPrivateKeySecretRef); err != nil {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is invalid",
					fileAuthFederationSAMLSPPrivateKeySecretRef, envAuthFederationSAMLSPPrivateKeySecretRef)
			}
		}
		allowed, err := validateAllowlistEntries(cfg.SAML.AllowedConnections, false, "SAML connection")
		if err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.SAML.AllowedConnections = allowed
		if err := ceremony.ValidateSAMLDeploymentConfig(ceremony.SAMLDeploymentConfig{
			SPEntityID: cfg.SAML.SPEntityID, ACSURL: cfg.SAML.ACSURL, SSOURL: cfg.SAML.SSOURL,
			IdPCertificatePEM: cfg.SAML.IdPCertificatePEM, NameIDFormat: cfg.SAML.NameIDFormat,
			RedirectOrigins: cfg.SAML.RedirectOrigins, EmailLinking: cfg.SAML.EmailLinking,
			JITProvisioning: cfg.SAML.JITProvisioning, EmailAttribute: cfg.SAML.EmailAttribute,
			EmailVerifiedAttribute: cfg.SAML.EmailVerifiedAttribute, DisplayNameAttribute: cfg.SAML.DisplayNameAttribute,
			SignatureAlgorithm: cfg.SAML.SignatureAlgorithm, SPPrivateKeySecretRef: cfg.SAML.SPPrivateKeySecretRef,
			RequestSigningAlgorithm: cfg.SAML.RequestSigningAlgorithm,
		}); err != nil {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: SAML protocol defaults are invalid: %w", err)
		}
	}

	// LDAP.
	if !cfg.LDAP.Enabled {
		if ldapProtocolHasSettings(cfg.LDAP) {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be true when LDAP protocol settings are configured",
				fileAuthFederationLDAPEnabled, envAuthFederationLDAPEnabled)
		}
		cfg.LDAP = RuntimeLDAPProtocolConfig{}
	} else {
		cfg.LDAP.GatewayURL = strings.TrimSpace(cfg.LDAP.GatewayURL)
		if cfg.LDAP.GatewayURL == "" {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is required when LDAP protocol is enabled",
				fileAuthFederationLDAPGatewayURL, envAuthFederationLDAPGatewayURL)
		}
		if cfg.LDAP.Timeout < 0 || cfg.LDAP.Timeout > ceremony.MaxLDAPGatewayTimeout {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s",
				fileAuthFederationLDAPTimeout, envAuthFederationLDAPTimeout, ceremony.MaxLDAPGatewayTimeout)
		}
		if cfg.LDAP.Timeout == 0 {
			cfg.LDAP.Timeout = ceremony.DefaultLDAPGatewayTimeout
		}
		if cfg.LDAP.MaxRequestBytes < 0 || cfg.LDAP.MaxRequestBytes > ceremony.MaxLDAPGatewayMaxRequestBytes {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound",
				fileAuthFederationLDAPMaxRequestBytes, envAuthFederationLDAPMaxRequestBytes)
		}
		if cfg.LDAP.MaxResponseBytes < 0 || cfg.LDAP.MaxResponseBytes > ceremony.MaxLDAPGatewayMaxResponseBytes {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound",
				fileAuthFederationLDAPMaxResponseBytes, envAuthFederationLDAPMaxResponseBytes)
		}
		cfg.LDAP.CredentialSecretRef = strings.TrimSpace(cfg.LDAP.CredentialSecretRef)
		if cfg.LDAP.CredentialSecretRef != "" {
			if err := validateProtocolSecretRef(cfg.LDAP.CredentialSecretRef); err != nil {
				return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is invalid",
					fileAuthFederationLDAPCredentialSecretRef, envAuthFederationLDAPCredentialSecretRef)
			}
		}
		var err error
		cfg.LDAP.AllowedConnectionIDs, err = validateAllowlistEntries(cfg.LDAP.AllowedConnectionIDs, true, "LDAP connection")
		if err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if len(cfg.LDAP.AllowedConnectionIDs) == 0 {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is required when LDAP protocol is enabled",
				fileAuthFederationLDAPAllowedConnections, envAuthFederationLDAPAllowedConnections)
		}
		cfg.LDAP.AllowedApplicationIDs, err = validateAllowlistEntries(cfg.LDAP.AllowedApplicationIDs, true, "LDAP application")
		if err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		if len(cfg.LDAP.AllowedApplicationIDs) == 0 {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is required when LDAP protocol is enabled",
				fileAuthFederationLDAPAllowedApplications, envAuthFederationLDAPAllowedApplications)
		}
		profile, err := ceremony.NormalizeLDAPDirectoryProfile(cfg.LDAP.Profile)
		if err != nil {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) is invalid",
				fileAuthFederationLDAPProfile, envAuthFederationLDAPProfile)
		}
		cfg.LDAP.Profile = string(profile)
		cfg.LDAP.SearchBase = strings.TrimSpace(cfg.LDAP.SearchBase)
		cfg.LDAP.FilterKey = strings.TrimSpace(cfg.LDAP.FilterKey)
		cfg.LDAP.StableIdentifier = strings.TrimSpace(cfg.LDAP.StableIdentifier)
		cfg.LDAP.EmailLinking = strings.ToLower(strings.TrimSpace(cfg.LDAP.EmailLinking))
		if cfg.LDAP.EmailLinking == "" {
			cfg.LDAP.EmailLinking = "verified_existing_user_only"
		}
		if _, err := ceremony.NewLDAPDirectoryGatewayClient(ceremony.LDAPGatewayClientConfig{
			Enabled: true, GatewayURL: cfg.LDAP.GatewayURL, Timeout: cfg.LDAP.Timeout,
			MaxRequestBytes: cfg.LDAP.MaxRequestBytes, MaxResponseBytes: cfg.LDAP.MaxResponseBytes,
			CredentialSecretRef: cfg.LDAP.CredentialSecretRef,
			SecretResolver:      func(context.Context, string) (string, error) { return "", nil },
		}); err != nil {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: LDAP gateway configuration is invalid: %w", err)
		}
		if err := ceremony.ValidateLDAPDeploymentConfig(ceremony.LDAPDeploymentConfig{
			Profile: profile, SearchBase: cfg.LDAP.SearchBase, FilterKey: cfg.LDAP.FilterKey,
			StableIdentifier: cfg.LDAP.StableIdentifier, Attributes: cfg.LDAP.Attributes,
			GroupAllowlist: cfg.LDAP.GroupAllowlist, EmailLinking: cfg.LDAP.EmailLinking,
			JITProvisioning: cfg.LDAP.JITProvisioning, RedirectOrigins: cfg.LDAP.RedirectOrigins,
		}); err != nil {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: LDAP protocol defaults are invalid: %w", err)
		}
	}

	// SCIM.
	if !cfg.SCIM.Enabled {
		if scimProtocolHasSettings(cfg.SCIM) {
			return RuntimeFederationProtocolConfig{}, fmt.Errorf("auth config: %s (%s) must be true when SCIM protocol settings are configured",
				fileAuthFederationSCIMEnabled, envAuthFederationSCIMEnabled)
		}
		cfg.SCIM = RuntimeSCIMProtocolConfig{}
	} else {
		allowed, err := validateAllowlistEntries(cfg.SCIM.AllowedConnections, false, "SCIM connection")
		if err != nil {
			return RuntimeFederationProtocolConfig{}, err
		}
		cfg.SCIM.AllowedConnections = allowed
	}
	return cfg, nil
}
