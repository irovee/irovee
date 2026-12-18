package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	authmod "github.com/irovee/irovee/modules/auth"
)

var federationProtocolEnvKeys = []string{
	"IROVEE_AUTH_FEDERATION_SAML_ENABLED", "IROVEE_AUTH_FEDERATION_SAML_ALLOWED_CONNECTIONS",
	"IROVEE_AUTH_FEDERATION_SAML_SP_ENTITY_ID", "IROVEE_AUTH_FEDERATION_SAML_ACS_URL",
	"IROVEE_AUTH_FEDERATION_SAML_SSO_URL", "IROVEE_AUTH_FEDERATION_SAML_IDP_CERTIFICATE_PEM",
	"IROVEE_AUTH_FEDERATION_SAML_NAME_ID_FORMAT", "IROVEE_AUTH_FEDERATION_SAML_REDIRECT_ORIGINS",
	"IROVEE_AUTH_FEDERATION_SAML_EMAIL_LINKING", "IROVEE_AUTH_FEDERATION_SAML_JIT_PROVISIONING",
	"IROVEE_AUTH_FEDERATION_SAML_EMAIL_ATTRIBUTE", "IROVEE_AUTH_FEDERATION_SAML_EMAIL_VERIFIED_ATTRIBUTE",
	"IROVEE_AUTH_FEDERATION_SAML_DISPLAY_NAME_ATTRIBUTE", "IROVEE_AUTH_FEDERATION_SAML_SIGNATURE_ALGORITHM",
	"IROVEE_AUTH_FEDERATION_SAML_SP_PRIVATE_KEY_SECRET_REF", "IROVEE_AUTH_FEDERATION_SAML_REQUEST_SIGNING_ALGORITHM",
	"IROVEE_AUTH_FEDERATION_LDAP_ENABLED", "IROVEE_AUTH_FEDERATION_LDAP_GATEWAY_URL",
	"IROVEE_AUTH_FEDERATION_LDAP_TIMEOUT", "IROVEE_AUTH_FEDERATION_LDAP_MAX_REQUEST_BYTES",
	"IROVEE_AUTH_FEDERATION_LDAP_MAX_RESPONSE_BYTES", "IROVEE_AUTH_FEDERATION_LDAP_CREDENTIAL_SECRET_REF",
	"IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_CONNECTIONS", "IROVEE_AUTH_FEDERATION_LDAP_ALLOWED_APPLICATIONS",
	"IROVEE_AUTH_FEDERATION_LDAP_PROFILE", "IROVEE_AUTH_FEDERATION_LDAP_SEARCH_BASE",
	"IROVEE_AUTH_FEDERATION_LDAP_FILTER_KEY", "IROVEE_AUTH_FEDERATION_LDAP_STABLE_IDENTIFIER",
	"IROVEE_AUTH_FEDERATION_LDAP_ATTRIBUTES", "IROVEE_AUTH_FEDERATION_LDAP_GROUP_ALLOWLIST",
	"IROVEE_AUTH_FEDERATION_LDAP_EMAIL_LINKING", "IROVEE_AUTH_FEDERATION_LDAP_JIT_PROVISIONING",
	"IROVEE_AUTH_FEDERATION_LDAP_REDIRECT_ORIGINS",
	"IROVEE_AUTH_FEDERATION_SCIM_ENABLED", "IROVEE_AUTH_FEDERATION_SCIM_ALLOWED_CONNECTIONS",
	"IROVEE_AUTH_FEDERATION_CLIENT_ID", "IROVEE_AUTH_FEDERATION_CLIENT_SECRET",
	"IROVEE_AUTH_FEDERATION_METADATA_URL", "IROVEE_AUTH_FEDERATION_JWKS_URI",
	"IROVEE_FEDERATION_SECRETS_DIR", "IROVEE_FEDERATION_VAULT_BASE_URL",
	"IROVEE_FEDERATION_VAULT_TOKEN", "IROVEE_FEDERATION_VAULT_TIMEOUT",
	"IROVEE_FEDERATION_VAULT_MAX_RESPONSE_BYTES",
	"IROVEE_AUTH_TOKEN_SECRET", "IROVEE_AUTH_PEPPER", "IROVEE_BOOTSTRAP_PEPPER",
}

func clearFederationProtocolEnv(t *testing.T) {
	t.Helper()
	for _, key := range federationProtocolEnvKeys {
		t.Setenv(key, "")
	}
}

func testProtocolCertPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(now.UnixNano()),
		Subject:      pkix.Name{CommonName: "protocol-config-test-idp"},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestRuntimeFederationProtocolConfigAbsentDefaultsDisabled(t *testing.T) {
	clearFederationProtocolEnv(t)
	cfg, err := authmod.RuntimeAuthConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("empty config must load: %v", err)
	}
	protocols := cfg.FederationProtocols
	if protocols.SAML.Enabled || protocols.LDAP.Enabled || protocols.SCIM.Enabled {
		t.Fatalf("protocols must default disabled: %+v", protocols)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build absent protocol options: %v", err)
	}
	if opts.FederationProtocols.SAML.Enabled || opts.FederationProtocols.LDAP.Enabled ||
		opts.FederationProtocols.SCIM.Enabled {
		t.Fatalf("absent protocol config must stay disabled/disabled options: %+v", opts.FederationProtocols)
	}
}

func TestRuntimeFederationProtocolConfigFileEnvPrecedenceAndWiring(t *testing.T) {
	clearFederationProtocolEnv(t)
	const (
		connectionID  = "0198f1a4-7c0e-7f31-8f31-8f318f318f31"
		applicationID = "0198f1a4-7c0e-7b31-8b31-8b318b318b31"
	)
	cert := testProtocolCertPEM(t)
	file := map[string]string{
		"auth_token_secret":                         "protocol-config-secret",
		"auth_federation_saml_enabled":              "true",
		"auth_federation_saml_allowed_connections":  "saml-conn-key, " + connectionID,
		"auth_federation_saml_sp_entity_id":         "https://sp.file.example.test/metadata",
		"auth_federation_saml_acs_url":              "https://sp.file.example.test/acs",
		"auth_federation_saml_sso_url":              "https://idp.file.example.test/sso",
		"auth_federation_saml_idp_certificate_pem":  cert,
		"auth_federation_saml_redirect_origins":     "https://app.file.example.test",
		"auth_federation_saml_email_linking":        "disabled",
		"auth_federation_saml_jit_provisioning":     "true",
		"auth_federation_saml_signature_algorithm":  "rsa-sha256",
		"auth_federation_ldap_enabled":              "true",
		"auth_federation_ldap_gateway_url":          "http://127.0.0.1:8080",
		"auth_federation_ldap_timeout":              "5s",
		"auth_federation_ldap_max_request_bytes":    "4096",
		"auth_federation_ldap_max_response_bytes":   "8192",
		"auth_federation_ldap_allowed_connections":  connectionID,
		"auth_federation_ldap_allowed_applications": applicationID,
		"auth_federation_ldap_profile":              "ad",
		"auth_federation_ldap_search_base":          "ou=people,dc=example,dc=test",
		"auth_federation_ldap_filter_key":           "userPrincipalName",
		"auth_federation_ldap_stable_identifier":    "objectGUID",
		"auth_federation_ldap_attributes":           "dn,objectGUID,userPrincipalName,mail,displayName",
		"auth_federation_ldap_group_allowlist":      "cn=engineering,ou=groups,dc=example,dc=test",
		"auth_federation_ldap_email_linking":        "verified_existing_user_only",
		"auth_federation_ldap_jit_provisioning":     "false",
		"auth_federation_scim_enabled":              "true",
		"auth_federation_scim_allowed_connections":  "scim-key, " + connectionID,
	}
	t.Setenv("IROVEE_AUTH_FEDERATION_SAML_SP_ENTITY_ID", "https://sp.env.example.test/metadata")
	t.Setenv("IROVEE_AUTH_FEDERATION_LDAP_TIMEOUT", "7s")
	t.Setenv("IROVEE_AUTH_FEDERATION_SCIM_ALLOWED_CONNECTIONS", "env-scim-key")

	cfg, err := authmod.RuntimeAuthConfigFrom(file)
	if err != nil {
		t.Fatalf("protocol file/env config: %v", err)
	}
	if !cfg.FederationProtocols.SAML.Enabled || !cfg.FederationProtocols.LDAP.Enabled ||
		!cfg.FederationProtocols.SCIM.Enabled {
		t.Fatalf("protocols must be enabled: %+v", cfg.FederationProtocols)
	}
	if cfg.FederationProtocols.SAML.SPEntityID != "https://sp.env.example.test/metadata" {
		t.Fatalf("env-over-file SAML SP entity = %q", cfg.FederationProtocols.SAML.SPEntityID)
	}
	if len(cfg.FederationProtocols.SAML.AllowedConnections) != 2 ||
		cfg.FederationProtocols.SAML.JITProvisioning != true ||
		cfg.FederationProtocols.SAML.EmailLinking != "disabled" ||
		cfg.FederationProtocols.SAML.RedirectOrigins[0] != "https://app.file.example.test" {
		t.Fatalf("SAML config mismatch: %+v", cfg.FederationProtocols.SAML)
	}
	if cfg.FederationProtocols.LDAP.Timeout != 7*time.Second ||
		cfg.FederationProtocols.LDAP.MaxRequestBytes != 4096 ||
		cfg.FederationProtocols.LDAP.MaxResponseBytes != 8192 ||
		cfg.FederationProtocols.LDAP.Profile != "ad" ||
		cfg.FederationProtocols.LDAP.FilterKey != "userPrincipalName" ||
		cfg.FederationProtocols.LDAP.StableIdentifier != "objectGUID" ||
		len(cfg.FederationProtocols.LDAP.AllowedConnectionIDs) != 1 ||
		len(cfg.FederationProtocols.LDAP.AllowedApplicationIDs) != 1 {
		t.Fatalf("LDAP config mismatch: %+v", cfg.FederationProtocols.LDAP)
	}
	if len(cfg.FederationProtocols.SCIM.AllowedConnections) != 1 ||
		cfg.FederationProtocols.SCIM.AllowedConnections[0] != "env-scim-key" {
		t.Fatalf("SCIM config mismatch: %+v", cfg.FederationProtocols.SCIM)
	}
	opts, err := authmod.BuildWave5MountOptions(cfg)
	if err != nil {
		t.Fatalf("build configured protocol options: %v", err)
	}
	if !opts.FederationProtocols.SAML.Enabled || opts.FederationProtocols.SAML.SettingsResolver == nil {
		t.Fatalf("SAML options not wired: %+v", opts.FederationProtocols.SAML)
	}
	if !opts.FederationProtocols.LDAP.Enabled || opts.FederationProtocols.LDAP.ConfigResolver == nil ||
		opts.FederationProtocols.LDAP.SecretResolver == nil {
		t.Fatalf("LDAP options not wired: %+v", opts.FederationProtocols.LDAP)
	}
	if !opts.FederationProtocols.SCIM.Enabled || opts.FederationProtocols.SCIM.SecretResolver == nil {
		t.Fatalf("SCIM options not wired: %+v", opts.FederationProtocols.SCIM)
	}
}

func TestRuntimeFederationProtocolConfigPartialAndMalformedFailClosed(t *testing.T) {
	clearFederationProtocolEnv(t)
	cert := testProtocolCertPEM(t)
	validSAML := map[string]string{
		"auth_federation_saml_enabled":             "true",
		"auth_federation_saml_sp_entity_id":        "https://sp.example.test/metadata",
		"auth_federation_saml_acs_url":             "https://sp.example.test/acs",
		"auth_federation_saml_sso_url":             "https://idp.example.test/sso",
		"auth_federation_saml_idp_certificate_pem": cert,
	}
	validLDAP := map[string]string{
		"auth_federation_ldap_enabled":              "true",
		"auth_federation_ldap_gateway_url":          "https://gateway.example.test",
		"auth_federation_ldap_allowed_connections":  "0198f1a4-7c0e-7f31-8f31-8f318f318f31",
		"auth_federation_ldap_allowed_applications": "0198f1a4-7c0e-7b31-8b31-8b318b318b31",
		"auth_federation_ldap_search_base":          "ou=people,dc=example,dc=test",
		"auth_federation_ldap_filter_key":           "uid",
		"auth_federation_ldap_stable_identifier":    "entryUUID",
		"auth_federation_ldap_attributes":           "dn,entryUUID,uid,mail,displayName",
	}
	override := func(base map[string]string, changes map[string]string) map[string]string {
		out := make(map[string]string, len(base)+len(changes))
		for k, v := range base {
			out[k] = v
		}
		for k, v := range changes {
			out[k] = v
		}
		return out
	}
	cases := []struct {
		name       string
		file       map[string]string
		wantSubstr string
		secret     string
	}{
		{"saml settings without enabled", map[string]string{"auth_federation_saml_sp_entity_id": "https://sp.example.test/metadata"}, "auth_federation_saml_enabled", ""},
		{"saml invalid enabled bool", map[string]string{"auth_federation_saml_enabled": "maybe"}, "auth_federation_saml_enabled", ""},
		{"saml enabled false with settings", override(validSAML, map[string]string{"auth_federation_saml_enabled": "false"}), "auth_federation_saml_enabled", ""},
		{"saml missing sp", override(validSAML, map[string]string{"auth_federation_saml_sp_entity_id": ""}), "SAML", ""},
		{"saml missing acs", override(validSAML, map[string]string{"auth_federation_saml_acs_url": ""}), "SAML", ""},
		{"saml missing sso", override(validSAML, map[string]string{"auth_federation_saml_sso_url": ""}), "SAML", ""},
		{"saml missing cert", override(validSAML, map[string]string{"auth_federation_saml_idp_certificate_pem": ""}), "SAML", ""},
		{"saml invalid cert", override(validSAML, map[string]string{"auth_federation_saml_idp_certificate_pem": "not-a-cert"}), "SAML", ""},
		{"saml invalid email linking", override(validSAML, map[string]string{"auth_federation_saml_email_linking": "auto"}), "SAML", ""},
		{"saml invalid jit bool", override(validSAML, map[string]string{"auth_federation_saml_jit_provisioning": "perhaps"}), "auth_federation_saml_jit_provisioning", ""},
		{"saml invalid signature alg", override(validSAML, map[string]string{"auth_federation_saml_signature_algorithm": "rsa-sha1"}), "SAML", ""},
		{"saml secret ref inline scheme", override(validSAML, map[string]string{"auth_federation_saml_sp_private_key_secret_ref": "inline:super-secret-ref-value"}), "auth_federation_saml_sp_private_key_secret_ref", "super-secret-ref-value"},
		{"ldap settings without enabled", map[string]string{"auth_federation_ldap_gateway_url": "https://gateway.example.test"}, "auth_federation_ldap_enabled", ""},
		{"ldap missing gateway", override(validLDAP, map[string]string{"auth_federation_ldap_gateway_url": ""}), "auth_federation_ldap_gateway_url", ""},
		{"ldap plaintext non-loopback gateway", override(validLDAP, map[string]string{"auth_federation_ldap_gateway_url": "http://gateway.example.test"}), "LDAP gateway", ""},
		{"ldap missing allowed connections", override(validLDAP, map[string]string{"auth_federation_ldap_allowed_connections": ""}), "auth_federation_ldap_allowed_connections", ""},
		{"ldap invalid allowed connection id", override(validLDAP, map[string]string{"auth_federation_ldap_allowed_connections": "not-a-uuid"}), "LDAP connection", ""},
		{"ldap missing allowed applications", override(validLDAP, map[string]string{"auth_federation_ldap_allowed_applications": ""}), "auth_federation_ldap_allowed_applications", ""},
		{"ldap invalid timeout", override(validLDAP, map[string]string{"auth_federation_ldap_timeout": "soon"}), "auth_federation_ldap_timeout", ""},
		{"ldap zero timeout", override(validLDAP, map[string]string{"auth_federation_ldap_timeout": "0s"}), "auth_federation_ldap_timeout", ""},
		{"ldap timeout over bound", override(validLDAP, map[string]string{"auth_federation_ldap_timeout": "3m"}), "auth_federation_ldap_timeout", ""},
		{"ldap invalid max request bytes", override(validLDAP, map[string]string{"auth_federation_ldap_max_request_bytes": "lots"}), "auth_federation_ldap_max_request_bytes", ""},
		{"ldap max request bytes over bound", override(validLDAP, map[string]string{"auth_federation_ldap_max_request_bytes": "99999999"}), "auth_federation_ldap_max_request_bytes", ""},
		{"ldap invalid max response bytes", override(validLDAP, map[string]string{"auth_federation_ldap_max_response_bytes": "0"}), "auth_federation_ldap_max_response_bytes", ""},
		{"ldap invalid credential secret ref", override(validLDAP, map[string]string{"auth_federation_ldap_credential_secret_ref": "inline:credential-secret-value"}), "auth_federation_ldap_credential_secret_ref", "credential-secret-value"},
		{"ldap invalid profile", override(validLDAP, map[string]string{"auth_federation_ldap_profile": "active_directory"}), "auth_federation_ldap_profile", ""},
		{"ldap invalid search base", override(validLDAP, map[string]string{"auth_federation_ldap_search_base": "not-a-dn"}), "LDAP protocol defaults", ""},
		{"ldap filter not allowlisted", override(validLDAP, map[string]string{"auth_federation_ldap_filter_key": "objectGUID"}), "LDAP protocol defaults", ""},
		{"ldap stable identifier not allowlisted", override(validLDAP, map[string]string{"auth_federation_ldap_stable_identifier": "objectGUID"}), "LDAP protocol defaults", ""},
		{"ldap missing attributes", override(validLDAP, map[string]string{"auth_federation_ldap_attributes": ""}), "auth_federation_ldap_attributes", ""},
		{"ldap attributes not allowlisted", override(validLDAP, map[string]string{"auth_federation_ldap_attributes": "dn,entryUUID,uid,secretPassword"}), "LDAP protocol defaults", ""},
		{"scim settings without enabled", map[string]string{"auth_federation_scim_allowed_connections": "scim-conn"}, "auth_federation_scim_enabled", ""},
		{"scim invalid allowed entry", map[string]string{"auth_federation_scim_enabled": "true", "auth_federation_scim_allowed_connections": "bad entry"}, "SCIM connection", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authmod.RuntimeAuthConfigFrom(tc.file)
			if err == nil {
				t.Fatalf("protocol config %+v must fail load", tc.file)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Fatalf("error leaked secret value: %q", err.Error())
			}
		})
	}

	// Manually constructed invalid protocol configs fail BuildWave5MountOptions
	// closed without leaking secret references.
	manual := []authmod.RuntimeFederationProtocolConfig{
		{SAML: authmod.RuntimeSAMLProtocolConfig{Enabled: true}},
		{SAML: authmod.RuntimeSAMLProtocolConfig{SPEntityID: "https://sp.example.test/metadata"}},
		{LDAP: authmod.RuntimeLDAPProtocolConfig{Enabled: true}},
		{LDAP: authmod.RuntimeLDAPProtocolConfig{GatewayURL: "https://gateway.example.test"}},
		{LDAP: authmod.RuntimeLDAPProtocolConfig{Enabled: true, GatewayURL: "https://gateway.example.test", Timeout: -time.Second}},
		{SCIM: authmod.RuntimeSCIMProtocolConfig{AllowedConnections: []string{"scim-conn"}}},
	}
	for _, protocols := range manual {
		_, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{FederationProtocols: protocols})
		if err == nil {
			t.Fatalf("invalid manual protocol config must fail build: %+v", protocols)
		}
	}
	if _, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{
		FederationProtocols: authmod.RuntimeFederationProtocolConfig{
			SCIM: authmod.RuntimeSCIMProtocolConfig{Enabled: true, AllowedConnections: []string{"manual-secret-scim"}},
		},
	}); err != nil {
		t.Fatalf("valid manual SCIM config must build: %v", err)
	}
}
