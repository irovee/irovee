package providers

// Configuration and environment loading for wave-5 branding/domain provider
// adapters. No secrets have defaults and constructors never perform network
// I/O.
//
// Environment keys (all optional unless noted):
//   IROVEE_BRANDING_S3_ENDPOINT           required S3-compatible endpoint URL
//   IROVEE_BRANDING_S3_BUCKET             required bucket name
//   IROVEE_BRANDING_S3_REGION             signing region (default us-east-1)
//   IROVEE_BRANDING_S3_ACCESS_KEY_ID      required access key id
//   IROVEE_BRANDING_S3_SECRET_ACCESS_KEY  required secret access key
//   IROVEE_BRANDING_S3_SESSION_TOKEN      optional temporary session token
//   IROVEE_BRANDING_S3_VIRTUAL_HOSTED     true for virtual-hosted style (default false/path-style)
//   IROVEE_BRANDING_S3_TIMEOUT            request timeout duration (default 15s)
//   IROVEE_BRANDING_S3_MAX_BYTES          max object bytes (default 2097152)
//
//   IROVEE_BRANDING_FS_ROOT               required filesystem store root directory
//   IROVEE_BRANDING_FS_MAX_BYTES          max object bytes (default 2097152)
//
//   IROVEE_BRANDING_DNS_TIMEOUT           lookup timeout duration (default 5s)
//   IROVEE_BRANDING_DNS_SERVERS           optional comma-separated host:port DNS servers
//   IROVEE_BRANDING_DNS_MAX_HOPS          max CNAME hops (default 8)
//
//   IROVEE_BRANDING_PUBLISHER_ENDPOINT    required strict webhook/site-projection URL
//   IROVEE_BRANDING_PUBLISHER_TOKEN       optional bearer token
//   IROVEE_BRANDING_PUBLISHER_TIMEOUT     request timeout duration (default 10s)
//
//   IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL required registry base URL
//   IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN    optional bearer token
//   IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT  request timeout duration (default 10s)

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultMaxAssetBytes = int64(2 << 20) // matches ceremony maxBrandAssetBytes (2 MiB)

	DefaultS3Timeout        = 15 * time.Second
	defaultDNSTimeout       = 5 * time.Second
	defaultPublisherTimeout = 10 * time.Second
	defaultRegistryTimeout  = 10 * time.Second
	defaultMaxCNAMEHops     = 8
)

const (
	EnvS3Endpoint        = "IROVEE_BRANDING_S3_ENDPOINT"
	EnvS3Bucket          = "IROVEE_BRANDING_S3_BUCKET"
	EnvS3Region          = "IROVEE_BRANDING_S3_REGION"
	EnvS3AccessKeyID     = "IROVEE_BRANDING_S3_ACCESS_KEY_ID"
	EnvS3SecretAccessKey = "IROVEE_BRANDING_S3_SECRET_ACCESS_KEY"
	EnvS3SessionToken    = "IROVEE_BRANDING_S3_SESSION_TOKEN"
	EnvS3VirtualHosted   = "IROVEE_BRANDING_S3_VIRTUAL_HOSTED"
	EnvS3Timeout         = "IROVEE_BRANDING_S3_TIMEOUT"
	EnvS3MaxBytes        = "IROVEE_BRANDING_S3_MAX_BYTES"
	EnvFSRoot            = "IROVEE_BRANDING_FS_ROOT"
	EnvFSMaxBytes        = "IROVEE_BRANDING_FS_MAX_BYTES"
	EnvDNSTimeout        = "IROVEE_BRANDING_DNS_TIMEOUT"
	EnvDNSServers        = "IROVEE_BRANDING_DNS_SERVERS"
	EnvDNSMaxHops        = "IROVEE_BRANDING_DNS_MAX_HOPS"
	EnvPublisherEndpoint = "IROVEE_BRANDING_PUBLISHER_ENDPOINT"
	EnvPublisherToken    = "IROVEE_BRANDING_PUBLISHER_TOKEN"
	EnvPublisherTimeout  = "IROVEE_BRANDING_PUBLISHER_TIMEOUT"
	EnvRegistryBaseURL   = "IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL"
	EnvRegistryToken     = "IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN"
	EnvRegistryTimeout   = "IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT"
)

type S3AssetStoreConfig struct {
	Endpoint        string
	Bucket          string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	VirtualHosted   bool
	MaxBytes        int64
	Timeout         time.Duration
	HTTPClient      *http.Client
	Signer          Signer
	Logger          *slog.Logger
	Now             func() time.Time
}

type FSAssetStoreConfig struct {
	Root     string
	MaxBytes int64
}

type DNSResolverConfig struct {
	Timeout      time.Duration
	Servers      []string
	MaxCNAMEHops int
	Backend      DNSBackend
}

type BrandingPublisherConfig struct {
	Endpoint   string
	Token      string
	Timeout    time.Duration
	HTTPClient *http.Client
	Logger     *slog.Logger
}

type TenantDomainRegistryConfig struct {
	BaseURL    string
	Token      string
	Timeout    time.Duration
	HTTPClient *http.Client
	Logger     *slog.Logger
}

func envLookup(key string) (string, bool) {
	v, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", false
	}
	return v, true
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw, ok := envLookup(key)
	if !ok {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, configError("config", "invalid duration for "+key, err)
	}
	if d < 0 {
		return 0, configError("config", key+" must not be negative", nil)
	}
	return d, nil
}

func envInt64(key string, fallback int64) (int64, error) {
	raw, ok := envLookup(key)
	if !ok {
		return fallback, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, configError("config", "invalid integer for "+key, err)
	}
	return n, nil
}

func envInt(key string, fallback int) (int, error) {
	n, err := envInt64(key, int64(fallback))
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func envBool(key string, fallback bool) (bool, error) {
	raw, ok := envLookup(key)
	if !ok {
		return fallback, nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return false, configError("config", "invalid boolean for "+key, err)
	}
	return b, nil
}

func envList(key string) []string {
	raw, ok := envLookup(key)
	if !ok {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// LoadS3AssetStoreConfigFromEnv loads S3-compatible asset store settings from
// the documented IROVEE_BRANDING_S3_* environment keys.
func LoadS3AssetStoreConfigFromEnv() (S3AssetStoreConfig, error) {
	endpoint, _ := envLookup(EnvS3Endpoint)
	bucket, _ := envLookup(EnvS3Bucket)
	region, ok := envLookup(EnvS3Region)
	if !ok {
		region = "us-east-1"
	}
	accessKey, _ := envLookup(EnvS3AccessKeyID)
	secretKey, _ := envLookup(EnvS3SecretAccessKey)
	sessionToken, _ := envLookup(EnvS3SessionToken)
	virtualHosted, err := envBool(EnvS3VirtualHosted, false)
	if err != nil {
		return S3AssetStoreConfig{}, err
	}
	timeout, err := envDuration(EnvS3Timeout, DefaultS3Timeout)
	if err != nil {
		return S3AssetStoreConfig{}, err
	}
	maxBytes, err := envInt64(EnvS3MaxBytes, DefaultMaxAssetBytes)
	if err != nil {
		return S3AssetStoreConfig{}, err
	}
	cfg := S3AssetStoreConfig{
		Endpoint: endpoint, Bucket: bucket, Region: region,
		AccessKeyID: accessKey, SecretAccessKey: secretKey,
		SessionToken: sessionToken, VirtualHosted: virtualHosted,
		MaxBytes: maxBytes, Timeout: timeout,
	}
	if _, err := normalizeS3Config(cfg); err != nil {
		return S3AssetStoreConfig{}, err
	}
	return cfg, nil
}

// LoadFSAssetStoreConfigFromEnv loads filesystem asset store settings from
// IROVEE_BRANDING_FS_ROOT and IROVEE_BRANDING_FS_MAX_BYTES.
func LoadFSAssetStoreConfigFromEnv() (FSAssetStoreConfig, error) {
	root, _ := envLookup(EnvFSRoot)
	maxBytes, err := envInt64(EnvFSMaxBytes, DefaultMaxAssetBytes)
	if err != nil {
		return FSAssetStoreConfig{}, err
	}
	cfg := FSAssetStoreConfig{Root: root, MaxBytes: maxBytes}
	if _, err := normalizeFSConfig(cfg); err != nil {
		return FSAssetStoreConfig{}, err
	}
	return cfg, nil
}

// LoadDNSResolverConfigFromEnv loads DNS resolver settings from
// IROVEE_BRANDING_DNS_TIMEOUT, IROVEE_BRANDING_DNS_SERVERS, and
// IROVEE_BRANDING_DNS_MAX_HOPS.
func LoadDNSResolverConfigFromEnv() (DNSResolverConfig, error) {
	timeout, err := envDuration(EnvDNSTimeout, defaultDNSTimeout)
	if err != nil {
		return DNSResolverConfig{}, err
	}
	maxHops, err := envInt(EnvDNSMaxHops, defaultMaxCNAMEHops)
	if err != nil {
		return DNSResolverConfig{}, err
	}
	cfg := DNSResolverConfig{
		Timeout:      timeout,
		Servers:      envList(EnvDNSServers),
		MaxCNAMEHops: maxHops,
	}
	if _, err := normalizeDNSConfig(cfg); err != nil {
		return DNSResolverConfig{}, err
	}
	return cfg, nil
}

// LoadBrandingPublisherConfigFromEnv loads publisher settings from
// IROVEE_BRANDING_PUBLISHER_ENDPOINT, IROVEE_BRANDING_PUBLISHER_TOKEN, and
// IROVEE_BRANDING_PUBLISHER_TIMEOUT.
func LoadBrandingPublisherConfigFromEnv() (BrandingPublisherConfig, error) {
	endpoint, _ := envLookup(EnvPublisherEndpoint)
	token, _ := envLookup(EnvPublisherToken)
	timeout, err := envDuration(EnvPublisherTimeout, defaultPublisherTimeout)
	if err != nil {
		return BrandingPublisherConfig{}, err
	}
	cfg := BrandingPublisherConfig{Endpoint: endpoint, Token: token, Timeout: timeout}
	if _, err := normalizePublisherConfig(cfg); err != nil {
		return BrandingPublisherConfig{}, err
	}
	return cfg, nil
}

// LoadTenantDomainRegistryConfigFromEnv loads registry settings from
// IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL, IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN,
// and IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT.
func LoadTenantDomainRegistryConfigFromEnv() (TenantDomainRegistryConfig, error) {
	baseURL, _ := envLookup(EnvRegistryBaseURL)
	token, _ := envLookup(EnvRegistryToken)
	timeout, err := envDuration(EnvRegistryTimeout, defaultRegistryTimeout)
	if err != nil {
		return TenantDomainRegistryConfig{}, err
	}
	cfg := TenantDomainRegistryConfig{BaseURL: baseURL, Token: token, Timeout: timeout}
	if _, err := normalizeRegistryConfig(cfg); err != nil {
		return TenantDomainRegistryConfig{}, err
	}
	return cfg, nil
}

func normalizeMaxBytes(maxBytes int64) (int64, error) {
	if maxBytes < 0 {
		return 0, configError("config", "max bytes must not be negative", nil)
	}
	if maxBytes == 0 {
		return DefaultMaxAssetBytes, nil
	}
	return maxBytes, nil
}

func normalizeTimeout(timeout, fallback time.Duration, provider string) (time.Duration, error) {
	if timeout < 0 {
		return 0, configError(provider, "timeout must not be negative", nil)
	}
	if timeout == 0 {
		return fallback, nil
	}
	return timeout, nil
}

func checkConfigError(provider string, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := err.(*ProviderError); ok {
		return err
	}
	return fmt.Errorf("providers.%s: %w", provider, err)
}
