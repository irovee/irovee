package auth_test

import (
	"context"
	"strings"
	"testing"
	"time"

	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

var federationConfigEnvKeys = []string{
	"IROVEE_AUTH_FEDERATION_TIMEOUT",
	"IROVEE_AUTH_FEDERATION_MAX_RESPONSE_BYTES",
	"IROVEE_AUTH_FEDERATION_JWKS_CACHE_TTL",
	"IROVEE_AUTH_FEDERATION_ID_TOKEN_CLOCK_SKEW",
	"IROVEE_AUTH_FEDERATION_REQUIRE_VERIFIED_EMAIL",
	"IROVEE_AUTH_FEDERATION_METADATA_URL",
	"IROVEE_AUTH_FEDERATION_JWKS_URI",
	"IROVEE_AUTH_FEDERATION_CLIENT_ID",
	"IROVEE_AUTH_FEDERATION_CLIENT_SECRET",
	"IROVEE_FEDERATION_SECRETS_DIR",
	"IROVEE_FEDERATION_VAULT_BASE_URL",
	"IROVEE_FEDERATION_VAULT_TOKEN",
	"IROVEE_FEDERATION_VAULT_TIMEOUT",
	"IROVEE_FEDERATION_VAULT_MAX_RESPONSE_BYTES",
}

func clearFederationConfigEnv(t *testing.T) {
	t.Helper()
	for _, key := range federationConfigEnvKeys {
		t.Setenv(key, "")
	}
}

func TestRuntimeFederationConfigAbsentDefaultsAndOptions(t *testing.T) {
	clearFederationConfigEnv(t)
	cfg, err := authmod.RuntimeFederationConfigFrom(map[string]string{})
	if err != nil {
		t.Fatalf("absent federation config: %v", err)
	}
	if cfg.Enabled {
		t.Fatalf("absent federation config must stay disabled: %+v", cfg)
	}
	if cfg.Timeout != 10*time.Second || cfg.MaxResponseBytes != 1<<20 ||
		cfg.JWKSCacheTTL != 5*time.Minute || cfg.IDTokenClockSkew != 30*time.Second ||
		!cfg.RequireVerifiedEmail {
		t.Fatalf("federation defaults mismatch: %+v", cfg)
	}
	opts, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{})
	if err != nil {
		t.Fatalf("build absent federation options: %v", err)
	}
	if opts.FederationProvider != nil || opts.FederationIdentityProviderResolver != nil ||
		opts.FederationSecretResolver != nil || opts.FederationRequireVerifiedEmail != nil {
		t.Fatalf("absent federation config must keep nil provider/resolvers: %+v", opts)
	}
}

func TestRuntimeFederationConfigFileAndEnvPrecedence(t *testing.T) {
	clearFederationConfigEnv(t)
	file := map[string]string{
		"auth_federation_timeout":                "15s",
		"auth_federation_max_response_bytes":     "2048",
		"auth_federation_jwks_cache_ttl":         "2m",
		"auth_federation_id_token_clock_skew":    "45s",
		"auth_federation_require_verified_email": "true",
		"auth_federation_metadata_url":           "https://idp.file.example.test/.well-known/openid-configuration",
		"auth_federation_jwks_uri":               "https://idp.file.example.test/jwks",
		"auth_federation_client_id":              "file-client",
		"auth_federation_client_secret":          "file-secret-value",
	}
	cfg, err := authmod.RuntimeFederationConfigFrom(file)
	if err != nil {
		t.Fatalf("file federation config: %v", err)
	}
	if !cfg.Enabled || cfg.Timeout != 15*time.Second || cfg.MaxResponseBytes != 2048 ||
		cfg.JWKSCacheTTL != 2*time.Minute || cfg.IDTokenClockSkew != 45*time.Second ||
		!cfg.RequireVerifiedEmail || cfg.ClientID != "file-client" ||
		cfg.ClientSecret != "file-secret-value" ||
		cfg.MetadataURL != "https://idp.file.example.test/.well-known/openid-configuration" ||
		cfg.JWKSURI != "https://idp.file.example.test/jwks" {
		t.Fatalf("file federation config mismatch: %+v", cfg)
	}
	opts, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{Federation: cfg})
	if err != nil {
		t.Fatalf("build configured federation options: %v", err)
	}
	if opts.FederationProvider == nil || opts.FederationIdentityProviderResolver == nil ||
		opts.FederationSecretResolver == nil || opts.FederationRequireVerifiedEmail == nil ||
		!*opts.FederationRequireVerifiedEmail {
		t.Fatalf("configured federation options not populated: %+v", opts)
	}

	// Environment wins over file per key, including bypassing malformed file
	// values that the environment replaces.
	file["auth_federation_timeout"] = "not-a-duration"
	file["auth_federation_client_secret"] = "file-secret-value"
	t.Setenv("IROVEE_AUTH_FEDERATION_TIMEOUT", "20s")
	t.Setenv("IROVEE_AUTH_FEDERATION_JWKS_CACHE_TTL", "3m")
	t.Setenv("IROVEE_AUTH_FEDERATION_CLIENT_SECRET", "env-secret-value")
	cfg, err = authmod.RuntimeFederationConfigFrom(file)
	if err != nil {
		t.Fatalf("env-over-file federation config: %v", err)
	}
	if cfg.Timeout != 20*time.Second || cfg.JWKSCacheTTL != 3*time.Minute ||
		cfg.ClientSecret != "env-secret-value" || cfg.ClientID != "file-client" ||
		cfg.MaxResponseBytes != 2048 {
		t.Fatalf("env-over-file federation mismatch: %+v", cfg)
	}
}

func TestRuntimeFederationConfigPartialAndInvalidFailClosed(t *testing.T) {
	clearFederationConfigEnv(t)
	cases := []struct {
		name       string
		file       map[string]string
		wantSubstr string
	}{
		{"invalid timeout", map[string]string{"auth_federation_timeout": "soon"}, "auth_federation_timeout"},
		{"zero timeout", map[string]string{"auth_federation_timeout": "0s"}, "auth_federation_timeout"},
		{"negative timeout", map[string]string{"auth_federation_timeout": "-1s"}, "auth_federation_timeout"},
		{"timeout over bound", map[string]string{"auth_federation_timeout": "3m"}, "auth_federation_timeout"},
		{"invalid max bytes", map[string]string{"auth_federation_max_response_bytes": "lots"}, "auth_federation_max_response_bytes"},
		{"zero max bytes", map[string]string{"auth_federation_max_response_bytes": "0"}, "auth_federation_max_response_bytes"},
		{"max bytes over bound", map[string]string{"auth_federation_max_response_bytes": "999999999"}, "auth_federation_max_response_bytes"},
		{"invalid jwks ttl", map[string]string{"auth_federation_jwks_cache_ttl": "later"}, "auth_federation_jwks_cache_ttl"},
		{"zero jwks ttl", map[string]string{"auth_federation_jwks_cache_ttl": "0s"}, "auth_federation_jwks_cache_ttl"},
		{"jwks ttl over bound", map[string]string{"auth_federation_jwks_cache_ttl": "2h"}, "auth_federation_jwks_cache_ttl"},
		{"invalid skew", map[string]string{"auth_federation_id_token_clock_skew": "nope"}, "auth_federation_id_token_clock_skew"},
		{"zero skew", map[string]string{"auth_federation_id_token_clock_skew": "0s"}, "auth_federation_id_token_clock_skew"},
		{"skew over bound", map[string]string{"auth_federation_id_token_clock_skew": "6m"}, "auth_federation_id_token_clock_skew"},
		{"invalid require verified bool", map[string]string{"auth_federation_require_verified_email": "maybe"}, "auth_federation_require_verified_email"},
		{"require verified false", map[string]string{"auth_federation_require_verified_email": "false"}, "auth_federation_require_verified_email"},
		{"ftp metadata url", map[string]string{"auth_federation_metadata_url": "ftp://idp.example.test/meta"}, "auth_federation_metadata_url"},
		{"non-loopback http metadata", map[string]string{"auth_federation_metadata_url": "http://idp.example.test/meta"}, "auth_federation_metadata_url"},
		{"metadata userinfo", map[string]string{"auth_federation_metadata_url": "https://u:p@idp.example.test/meta"}, "auth_federation_metadata_url"},
		{"invalid jwks uri", map[string]string{"auth_federation_jwks_uri": "file:///tmp/jwks"}, "auth_federation_jwks_uri"},
		{"secret without client id", map[string]string{
			"auth_federation_client_secret": "super-secret-value",
		}, "auth_federation_client_id"},
		{"client secret control chars", map[string]string{
			"auth_federation_client_id":     "client-id",
			"auth_federation_client_secret": "super-secret-value\x01",
		}, "auth_federation_client_secret"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authmod.RuntimeFederationConfigFrom(tc.file)
			if err == nil {
				t.Fatalf("federation config %+v must fail load", tc.file)
			}
			if tc.wantSubstr != "" && !strings.Contains(err.Error(), tc.wantSubstr) {
				t.Fatalf("error %q must contain %q", err.Error(), tc.wantSubstr)
			}
			if strings.Contains(err.Error(), "super-secret-value") {
				t.Fatalf("error leaked secret value: %q", err.Error())
			}
		})
	}

	// Manually constructed enabled config also fails BuildWave5MountOptions
	// closed on partial/invalid values without leaking secrets.
	for _, fed := range []authmod.RuntimeFederationConfig{
		{Enabled: true, RequireVerifiedEmail: false},
		{Enabled: true, RequireVerifiedEmail: true, Timeout: -time.Second},
		{Enabled: true, RequireVerifiedEmail: true, Timeout: 3 * time.Minute},
		{Enabled: true, RequireVerifiedEmail: true, JWKSCacheTTL: 2 * time.Hour},
		{Enabled: true, RequireVerifiedEmail: true, ClientSecret: "manual-secret-value"},
		{Enabled: true, RequireVerifiedEmail: true, MetadataURL: "ftp://idp.example.test/meta"},
	} {
		_, err := authmod.BuildWave5MountOptions(authmod.RuntimeAuthConfig{Federation: fed})
		if err == nil {
			t.Fatalf("invalid manual federation config must fail build: %+v", fed)
		}
		if strings.Contains(err.Error(), "manual-secret-value") {
			t.Fatalf("manual federation build error leaked secret: %v", err)
		}
	}
}

func TestEnvFederationSecretResolverAllowlistAndFailClosed(t *testing.T) {
	lookup := func(key string) (string, bool) {
		switch key {
		case "IROVEE_FEDERATION_SECRET_OK":
			return "resolved-secret-value", true
		case "IROVEE_FEDERATION_SECRET_EMPTY":
			return "   ", true
		case "IROVEE_FEDERATION_SECRET_BAD":
			return "value\x01", true
		default:
			return "", false
		}
	}
	resolver := ceremony.NewEnvFederationSecretResolver(lookup)
	secret, err := resolver(context.Background(), "env:IROVEE_FEDERATION_SECRET_OK")
	if err != nil || secret != "resolved-secret-value" {
		t.Fatalf("allowlisted secret = %q err=%v", secret, err)
	}
	for _, ref := range []string{
		"",
		"IROVEE_FEDERATION_SECRET_OK",
		"env:",
		"env:AWS_SECRET_ACCESS_KEY",
		"env:irovee_federation_secret_ok",
		"env:IROVEE_FEDERATION_SECRET_MISSING",
		"env:IROVEE_FEDERATION_SECRET_EMPTY",
		"env:IROVEE_FEDERATION_SECRET_BAD",
		"arn:aws:secretsmanager:secret",
	} {
		_, err := resolver(context.Background(), ref)
		if err == nil {
			t.Fatalf("secret ref %q must fail closed", ref)
		}
		if strings.Contains(err.Error(), "resolved-secret-value") {
			t.Fatalf("secret resolver error leaked value: %v", err)
		}
	}
}

func TestIdentityConnectionProviderResolverConfigAndFailClosed(t *testing.T) {
	lookup := func(key string) (string, bool) {
		if key == "IROVEE_FEDERATION_SECRET_ROW" {
			return "row-secret-value", true
		}
		return "", false
	}
	secretResolver := ceremony.NewEnvFederationSecretResolver(lookup)
	resolver, err := ceremony.NewIdentityConnectionProviderResolver(ceremony.IdentityConnectionProviderResolverConfig{
		MetadataURL:    "https://idp.example.test/.well-known/openid-configuration",
		JWKSURI:        "https://idp.example.test/jwks",
		ClientID:       "provider-client",
		SecretResolver: secretResolver,
	})
	if err != nil {
		t.Fatalf("resolver build: %v", err)
	}
	row := &store.IdentityConnectionRow{
		ID: "0198f1a4-7c0e-7c31-8c31-8c318c318c31", Protocol: "oidc",
		Issuer: "https://idp.example.test/", SecretRef: "env:IROVEE_FEDERATION_SECRET_ROW",
	}
	settings, err := resolver(context.Background(), row)
	if err != nil {
		t.Fatalf("resolve row: %v", err)
	}
	if settings.Issuer != "https://idp.example.test" ||
		settings.MetadataURL != "https://idp.example.test/.well-known/openid-configuration" ||
		settings.JWKSURI != "https://idp.example.test/jwks" ||
		settings.ClientID != "provider-client" || settings.ClientSecret != "row-secret-value" ||
		settings.EmailLinking != "verified_existing_user_only" {
		t.Fatalf("resolved settings mismatch: %+v", settings)
	}

	// Derived metadata URL when no default is configured.
	derivedResolver, err := ceremony.NewIdentityConnectionProviderResolver(ceremony.IdentityConnectionProviderResolverConfig{
		ClientID:        "provider-client",
		ClientSecret:    "default-secret",
		EmailLinking:    "disabled",
		JITProvisioning: true,
		Scopes:          []string{"openid", "email"},
	})
	if err != nil {
		t.Fatalf("derived resolver build: %v", err)
	}
	derived, err := derivedResolver(context.Background(), &store.IdentityConnectionRow{
		ID: "0198f1a4-7c0e-7c31-8c31-8c318c318c31", Protocol: "oidc",
		Issuer: "https://idp2.example.test",
	})
	if err != nil {
		t.Fatalf("resolve derived row: %v", err)
	}
	if derived.MetadataURL != "https://idp2.example.test/.well-known/openid-configuration" ||
		derived.ClientSecret != "default-secret" || derived.EmailLinking != "disabled" ||
		!derived.JITProvisioning {
		t.Fatalf("derived settings mismatch: %+v", derived)
	}

	// Missing secret ref, unsupported protocol, missing client id, and
	// nil rows fail closed without leaking values.
	missingSecret, err := resolver(context.Background(), &store.IdentityConnectionRow{
		ID: "0198f1a4-7c0e-7c31-8c31-8c318c318c31", Protocol: "oidc",
		Issuer: "https://idp.example.test", SecretRef: "env:IROVEE_FEDERATION_SECRET_MISSING",
	})
	if err == nil || missingSecret.ClientSecret != "" {
		t.Fatalf("missing secret must fail closed: %+v err=%v", missingSecret, err)
	}
	if strings.Contains(err.Error(), "row-secret-value") {
		t.Fatalf("resolver error leaked secret: %v", err)
	}
	if _, err := resolver(context.Background(), &store.IdentityConnectionRow{Protocol: "saml", Issuer: "https://idp.example.test"}); err == nil {
		t.Fatal("non-oidc protocol must fail closed")
	}
	if _, err := resolver(context.Background(), nil); err == nil {
		t.Fatal("nil row must fail closed")
	}
	noClientResolver, err := ceremony.NewIdentityConnectionProviderResolver(ceremony.IdentityConnectionProviderResolverConfig{
		SecretResolver: secretResolver,
	})
	if err != nil {
		t.Fatalf("no-client resolver build: %v", err)
	}
	if _, err := noClientResolver(context.Background(), row); err == nil {
		t.Fatal("missing provider client_id must fail closed")
	}
	for _, cfg := range []ceremony.IdentityConnectionProviderResolverConfig{
		{ClientSecret: "orphan-secret"},
		{ClientID: "cid", MetadataURL: "ftp://idp.example.test/meta"},
		{ClientID: "cid", JWKSURI: "ftp://idp.example.test/jwks"},
		{ClientID: "cid", EmailLinking: "always"},
	} {
		if _, err := ceremony.NewIdentityConnectionProviderResolver(cfg); err == nil {
			t.Fatalf("invalid resolver config must fail build: %+v", cfg)
		}
	}
}
