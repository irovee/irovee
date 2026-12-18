package auth

// Federation runtime configuration resolution.
//
// Federation defaults resolve env-over-irovee.conf using the same precedence
// as the wave-5 provider adapters: explicit environment variables win and
// irovee.conf fills the rest. Every key is optional; complete absence leaves
// the federation provider/resolver options unset so MountFederation keeps its
// previous default provider client and fail-closed identity-connection
// behavior. Any present federation key enables the group and malformed,
// out-of-bounds, or partial settings fail closed here and in
// BuildWave5MountOptions.
//
// Supported keys (environment / irovee.conf):
//
//	IROVEE_AUTH_FEDERATION_TIMEOUT / auth_federation_timeout
//	IROVEE_AUTH_FEDERATION_MAX_RESPONSE_BYTES / auth_federation_max_response_bytes
//	IROVEE_AUTH_FEDERATION_JWKS_CACHE_TTL / auth_federation_jwks_cache_ttl
//	IROVEE_AUTH_FEDERATION_ID_TOKEN_CLOCK_SKEW / auth_federation_id_token_clock_skew
//	IROVEE_AUTH_FEDERATION_REQUIRE_VERIFIED_EMAIL / auth_federation_require_verified_email
//	IROVEE_AUTH_FEDERATION_METADATA_URL / auth_federation_metadata_url
//	IROVEE_AUTH_FEDERATION_JWKS_URI / auth_federation_jwks_uri
//	IROVEE_AUTH_FEDERATION_CLIENT_ID / auth_federation_client_id
//	IROVEE_AUTH_FEDERATION_CLIENT_SECRET / auth_federation_client_secret
//
// Construction performs no network I/O. Error messages name keys and never
// include configured secret values.

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	EnvAuthFederationTimeout              = "IROVEE_AUTH_FEDERATION_TIMEOUT"
	EnvAuthFederationMaxResponseBytes     = "IROVEE_AUTH_FEDERATION_MAX_RESPONSE_BYTES"
	EnvAuthFederationJWKSCacheTTL         = "IROVEE_AUTH_FEDERATION_JWKS_CACHE_TTL"
	EnvAuthFederationIDTokenClockSkew     = "IROVEE_AUTH_FEDERATION_ID_TOKEN_CLOCK_SKEW"
	EnvAuthFederationRequireVerifiedEmail = "IROVEE_AUTH_FEDERATION_REQUIRE_VERIFIED_EMAIL"
	EnvAuthFederationMetadataURL          = "IROVEE_AUTH_FEDERATION_METADATA_URL"
	EnvAuthFederationJWKSURI              = "IROVEE_AUTH_FEDERATION_JWKS_URI"
	EnvAuthFederationClientID             = "IROVEE_AUTH_FEDERATION_CLIENT_ID"
	EnvAuthFederationClientSecret         = "IROVEE_AUTH_FEDERATION_CLIENT_SECRET"

	fileAuthFederationTimeout              = "auth_federation_timeout"
	fileAuthFederationMaxResponseBytes     = "auth_federation_max_response_bytes"
	fileAuthFederationJWKSCacheTTL         = "auth_federation_jwks_cache_ttl"
	fileAuthFederationIDTokenClockSkew     = "auth_federation_id_token_clock_skew"
	fileAuthFederationRequireVerifiedEmail = "auth_federation_require_verified_email"
	fileAuthFederationMetadataURL          = "auth_federation_metadata_url"
	fileAuthFederationJWKSURI              = "auth_federation_jwks_uri"
	fileAuthFederationClientID             = "auth_federation_client_id"
	fileAuthFederationClientSecret         = "auth_federation_client_secret"
)

// RuntimeFederationConfig is the resolved federation/provider default
// configuration. It never prints secrets in summaries or errors.
type RuntimeFederationConfig struct {
	Enabled              bool
	Timeout              time.Duration
	MaxResponseBytes     int64
	JWKSCacheTTL         time.Duration
	IDTokenClockSkew     time.Duration
	RequireVerifiedEmail bool
	MetadataURL          string
	JWKSURI              string
	ClientID             string
	ClientSecret         string
}

// DefaultRuntimeFederationConfig returns the fail-closed defaults used when
// federation keys are configured without explicit overrides.
func DefaultRuntimeFederationConfig() RuntimeFederationConfig {
	return RuntimeFederationConfig{
		Timeout:              ceremony.DefaultFederationProviderTimeout,
		MaxResponseBytes:     ceremony.DefaultFederationProviderMaxBytes,
		JWKSCacheTTL:         ceremony.DefaultFederationJWKSCacheTTL,
		IDTokenClockSkew:     ceremony.DefaultFederationIDTokenClockSkew,
		RequireVerifiedEmail: true,
	}
}

func federationConfigSetting(file map[string]string, lookup func(string) (string, bool), envKey, fileKey string) string {
	if lookup != nil {
		if raw, ok := lookup(envKey); ok && raw != "" {
			return strings.TrimSpace(raw)
		}
	} else if raw := os.Getenv(envKey); raw != "" {
		return strings.TrimSpace(raw)
	}
	if file != nil {
		return strings.TrimSpace(file[fileKey])
	}
	return ""
}

type federationConfigKey struct {
	env  string
	file string
}

var federationConfigKeys = []federationConfigKey{
	{EnvAuthFederationTimeout, fileAuthFederationTimeout},
	{EnvAuthFederationMaxResponseBytes, fileAuthFederationMaxResponseBytes},
	{EnvAuthFederationJWKSCacheTTL, fileAuthFederationJWKSCacheTTL},
	{EnvAuthFederationIDTokenClockSkew, fileAuthFederationIDTokenClockSkew},
	{EnvAuthFederationRequireVerifiedEmail, fileAuthFederationRequireVerifiedEmail},
	{EnvAuthFederationMetadataURL, fileAuthFederationMetadataURL},
	{EnvAuthFederationJWKSURI, fileAuthFederationJWKSURI},
	{EnvAuthFederationClientID, fileAuthFederationClientID},
	{EnvAuthFederationClientSecret, fileAuthFederationClientSecret},
}

// RuntimeFederationConfigFrom resolves federation runtime configuration using
// the process environment over a parsed config file.
func RuntimeFederationConfigFrom(file map[string]string) (RuntimeFederationConfig, error) {
	return RuntimeFederationConfigFromLookup(file, os.LookupEnv)
}

// RuntimeFederationConfigFromLookup resolves federation runtime configuration
// with an injectable environment lookup for deterministic config checks and
// tests.
func RuntimeFederationConfigFromLookup(file map[string]string, lookup func(string) (string, bool)) (RuntimeFederationConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	cfg := DefaultRuntimeFederationConfig()
	get := func(envKey, fileKey string) string {
		return federationConfigSetting(file, lookup, envKey, fileKey)
	}
	anySet := false
	for _, key := range federationConfigKeys {
		if get(key.env, key.file) != "" {
			anySet = true
			break
		}
	}
	if !anySet {
		return cfg, nil
	}
	cfg.Enabled = true

	if raw := get(EnvAuthFederationTimeout, fileAuthFederationTimeout); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be a duration", fileAuthFederationTimeout, EnvAuthFederationTimeout)
		}
		if d <= 0 || d > ceremony.MaxFederationProviderTimeout {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s", fileAuthFederationTimeout, EnvAuthFederationTimeout, ceremony.MaxFederationProviderTimeout)
		}
		cfg.Timeout = d
	}

	if raw := get(EnvAuthFederationMaxResponseBytes, fileAuthFederationMaxResponseBytes); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be an integer", fileAuthFederationMaxResponseBytes, EnvAuthFederationMaxResponseBytes)
		}
		if n <= 0 || n > ceremony.MaxFederationProviderMaxBytes {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %d", fileAuthFederationMaxResponseBytes, EnvAuthFederationMaxResponseBytes, ceremony.MaxFederationProviderMaxBytes)
		}
		cfg.MaxResponseBytes = n
	}

	if raw := get(EnvAuthFederationJWKSCacheTTL, fileAuthFederationJWKSCacheTTL); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be a duration", fileAuthFederationJWKSCacheTTL, EnvAuthFederationJWKSCacheTTL)
		}
		if d <= 0 || d > ceremony.MaxFederationJWKSCacheTTL {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s", fileAuthFederationJWKSCacheTTL, EnvAuthFederationJWKSCacheTTL, ceremony.MaxFederationJWKSCacheTTL)
		}
		cfg.JWKSCacheTTL = d
	}

	if raw := get(EnvAuthFederationIDTokenClockSkew, fileAuthFederationIDTokenClockSkew); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be a duration", fileAuthFederationIDTokenClockSkew, EnvAuthFederationIDTokenClockSkew)
		}
		if d <= 0 || d > ceremony.MaxFederationIDTokenClockSkew {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be greater than 0 and at most %s", fileAuthFederationIDTokenClockSkew, EnvAuthFederationIDTokenClockSkew, ceremony.MaxFederationIDTokenClockSkew)
		}
		cfg.IDTokenClockSkew = d
	}

	if raw := get(EnvAuthFederationRequireVerifiedEmail, fileAuthFederationRequireVerifiedEmail); raw != "" {
		requireVerified, err := strconv.ParseBool(raw)
		if err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be a boolean", fileAuthFederationRequireVerifiedEmail, EnvAuthFederationRequireVerifiedEmail)
		}
		if !requireVerified {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be true; federation requires verified provider email", fileAuthFederationRequireVerifiedEmail, EnvAuthFederationRequireVerifiedEmail)
		}
		cfg.RequireVerifiedEmail = true
	}

	if raw := get(EnvAuthFederationMetadataURL, fileAuthFederationMetadataURL); raw != "" {
		if err := ceremony.ValidateFederationProviderURL(raw); err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid: %w", fileAuthFederationMetadataURL, EnvAuthFederationMetadataURL, err)
		}
		cfg.MetadataURL = raw
	}

	if raw := get(EnvAuthFederationJWKSURI, fileAuthFederationJWKSURI); raw != "" {
		if err := ceremony.ValidateFederationProviderURL(raw); err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid: %w", fileAuthFederationJWKSURI, EnvAuthFederationJWKSURI, err)
		}
		cfg.JWKSURI = raw
	}

	if raw := get(EnvAuthFederationClientID, fileAuthFederationClientID); raw != "" {
		if invalidTokenChars(raw) {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationClientID, EnvAuthFederationClientID)
		}
		cfg.ClientID = raw
	}

	if raw := get(EnvAuthFederationClientSecret, fileAuthFederationClientSecret); raw != "" {
		if invalidTokenChars(raw) {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationClientSecret, EnvAuthFederationClientSecret)
		}
		cfg.ClientSecret = raw
	}

	normalized, err := normalizeRuntimeFederationConfig(cfg)
	if err != nil {
		return RuntimeFederationConfig{}, err
	}
	return normalized, nil
}

func invalidTokenChars(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func normalizeRuntimeFederationConfig(cfg RuntimeFederationConfig) (RuntimeFederationConfig, error) {
	if !cfg.Enabled {
		return cfg, nil
	}
	cfg.MetadataURL = strings.TrimSpace(cfg.MetadataURL)
	cfg.JWKSURI = strings.TrimSpace(cfg.JWKSURI)
	cfg.ClientID = strings.TrimSpace(cfg.ClientID)
	cfg.ClientSecret = strings.TrimSpace(cfg.ClientSecret)

	if cfg.Timeout < 0 {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must not be negative", fileAuthFederationTimeout, EnvAuthFederationTimeout)
	}
	if cfg.Timeout == 0 {
		cfg.Timeout = ceremony.DefaultFederationProviderTimeout
	}
	if cfg.Timeout > ceremony.MaxFederationProviderTimeout {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound", fileAuthFederationTimeout, EnvAuthFederationTimeout)
	}

	if cfg.MaxResponseBytes < 0 {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must not be negative", fileAuthFederationMaxResponseBytes, EnvAuthFederationMaxResponseBytes)
	}
	if cfg.MaxResponseBytes == 0 {
		cfg.MaxResponseBytes = ceremony.DefaultFederationProviderMaxBytes
	}
	if cfg.MaxResponseBytes > ceremony.MaxFederationProviderMaxBytes {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound", fileAuthFederationMaxResponseBytes, EnvAuthFederationMaxResponseBytes)
	}

	if cfg.JWKSCacheTTL < 0 {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must not be negative", fileAuthFederationJWKSCacheTTL, EnvAuthFederationJWKSCacheTTL)
	}
	if cfg.JWKSCacheTTL == 0 {
		cfg.JWKSCacheTTL = ceremony.DefaultFederationJWKSCacheTTL
	}
	if cfg.JWKSCacheTTL > ceremony.MaxFederationJWKSCacheTTL {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound", fileAuthFederationJWKSCacheTTL, EnvAuthFederationJWKSCacheTTL)
	}

	if cfg.IDTokenClockSkew < 0 {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must not be negative", fileAuthFederationIDTokenClockSkew, EnvAuthFederationIDTokenClockSkew)
	}
	if cfg.IDTokenClockSkew == 0 {
		cfg.IDTokenClockSkew = ceremony.DefaultFederationIDTokenClockSkew
	}
	if cfg.IDTokenClockSkew > ceremony.MaxFederationIDTokenClockSkew {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) exceeds bound", fileAuthFederationIDTokenClockSkew, EnvAuthFederationIDTokenClockSkew)
	}

	if !cfg.RequireVerifiedEmail {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) must be true; federation requires verified provider email", fileAuthFederationRequireVerifiedEmail, EnvAuthFederationRequireVerifiedEmail)
	}

	if cfg.MetadataURL != "" {
		if err := ceremony.ValidateFederationProviderURL(cfg.MetadataURL); err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationMetadataURL, EnvAuthFederationMetadataURL)
		}
	}
	if cfg.JWKSURI != "" {
		if err := ceremony.ValidateFederationProviderURL(cfg.JWKSURI); err != nil {
			return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationJWKSURI, EnvAuthFederationJWKSURI)
		}
	}
	if invalidTokenChars(cfg.ClientID) {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationClientID, EnvAuthFederationClientID)
	}
	if invalidTokenChars(cfg.ClientSecret) {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is invalid", fileAuthFederationClientSecret, EnvAuthFederationClientSecret)
	}
	if cfg.ClientSecret != "" && cfg.ClientID == "" {
		return RuntimeFederationConfig{}, fmt.Errorf("auth config: %s (%s) is required when %s (%s) is configured",
			fileAuthFederationClientID, EnvAuthFederationClientID,
			fileAuthFederationClientSecret, EnvAuthFederationClientSecret)
	}
	return cfg, nil
}
