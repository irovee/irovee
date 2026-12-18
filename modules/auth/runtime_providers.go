package auth

// Wave-5 provider adapter configuration and wiring.
//
// Values resolve env-over-irovee.conf through irovee/app/config: explicit
// environment variables win, irovee.conf fills the rest. Every provider group
// is optional; an entirely absent group leaves its adapter(s) nil so routes
// still mount and dependent operations fail closed. Partially specified
// groups (for example a S3 bucket without endpoint/credentials, or a token
// without a base URL) and malformed durations/integers fail closed at load.
// Adapter constructors perform no network I/O and no error message includes a
// configured token value.

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	iconfig "github.com/irovee/irovee/app/config"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
	"github.com/irovee/irovee/modules/auth/internal/providers"
)

const (
	defaultDNSTimeout       = 5 * time.Second
	defaultDNSCNAMEHops     = 8
	defaultPublisherTimeout = 10 * time.Second
	defaultRegistryTimeout  = 10 * time.Second
	defaultPartnerTimeout   = 10 * time.Second
	defaultS3Region         = "us-east-1"
)

// RuntimeBrandingAssetStoreConfig configures the branding asset store.
// Mode is "", "fs", or "s3"; empty leaves BrandingHTTPOptions.Assets nil.
type RuntimeBrandingAssetStoreConfig struct {
	Mode string
	FS   RuntimeFSAssetStoreConfig
	S3   RuntimeS3AssetStoreConfig
}

// RuntimeFSAssetStoreConfig configures the filesystem branding asset store.
type RuntimeFSAssetStoreConfig struct {
	Root     string
	MaxBytes int64
}

// RuntimeS3AssetStoreConfig configures the S3-compatible branding asset store.
type RuntimeS3AssetStoreConfig struct {
	Endpoint        string
	Bucket          string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	SessionToken    string
	VirtualHosted   bool
	Timeout         time.Duration
	MaxBytes        int64
}

// RuntimeBrandingDNSConfig configures the shared branding/tenant-domain DNS
// resolver. Enabled is true when any branding_dns_* setting is present; false
// leaves BrandingHTTPOptions.Resolver and TenantDomainHTTPOptions.Resolver nil.
type RuntimeBrandingDNSConfig struct {
	Enabled      bool
	Timeout      time.Duration
	Servers      []string
	MaxCNAMEHops int
}

// RuntimeBrandingPublisherConfig configures the strict branding visual
// projection publisher. Enabled is true when any publisher setting is present.
type RuntimeBrandingPublisherConfig struct {
	Enabled  bool
	Endpoint string
	Token    string
	Timeout  time.Duration
}

// RuntimeTenantDomainRegistryConfig configures the strict tenant-domain
// registry client. Enabled is true when any registry setting is present.
type RuntimeTenantDomainRegistryConfig struct {
	Enabled bool
	BaseURL string
	Token   string
	Timeout time.Duration
}

// RuntimePartnerParticipantConfig configures one strict partner participant
// HTTP client. Empty BaseURL leaves the corresponding port unwired.
type RuntimePartnerParticipantConfig struct {
	BaseURL string
	Token   string
	Timeout time.Duration
}

// RuntimePartnerParticipantsConfig groups the partner signup gateway, Billing
// activation, and Site partner-hub participant clients.
type RuntimePartnerParticipantsConfig struct {
	Signup  RuntimePartnerParticipantConfig
	Billing RuntimePartnerParticipantConfig
	Site    RuntimePartnerParticipantConfig
}

type runtimeProviderConfig struct {
	BrandingAssets       RuntimeBrandingAssetStoreConfig
	BrandingDNS          RuntimeBrandingDNSConfig
	BrandingPublisher    RuntimeBrandingPublisherConfig
	TenantDomainRegistry RuntimeTenantDomainRegistryConfig
	PartnerParticipants  RuntimePartnerParticipantsConfig
}

type providerKey struct {
	env  string
	file string
}

func (k providerKey) get(file map[string]string) string {
	return strings.TrimSpace(iconfig.Str(file, k.env, k.file, ""))
}

func anyProviderKeySet(file map[string]string, keys ...providerKey) bool {
	for _, key := range keys {
		if key.get(file) != "" {
			return true
		}
	}
	return false
}

var (
	keyBrandingAssetsMode = providerKey{"IROVEE_BRANDING_ASSETS_MODE", "branding_assets_mode"}

	keyBrandingFSRoot     = providerKey{"IROVEE_BRANDING_FS_ROOT", "branding_fs_root"}
	keyBrandingFSMaxBytes = providerKey{"IROVEE_BRANDING_FS_MAX_BYTES", "branding_fs_max_bytes"}
	brandingFSKeys        = []providerKey{keyBrandingFSRoot, keyBrandingFSMaxBytes}

	keyBrandingS3Endpoint        = providerKey{"IROVEE_BRANDING_S3_ENDPOINT", "branding_s3_endpoint"}
	keyBrandingS3Bucket          = providerKey{"IROVEE_BRANDING_S3_BUCKET", "branding_s3_bucket"}
	keyBrandingS3Region          = providerKey{"IROVEE_BRANDING_S3_REGION", "branding_s3_region"}
	keyBrandingS3AccessKeyID     = providerKey{"IROVEE_BRANDING_S3_ACCESS_KEY_ID", "branding_s3_access_key_id"}
	keyBrandingS3SecretAccessKey = providerKey{"IROVEE_BRANDING_S3_SECRET_ACCESS_KEY", "branding_s3_secret_access_key"}
	keyBrandingS3SessionToken    = providerKey{"IROVEE_BRANDING_S3_SESSION_TOKEN", "branding_s3_session_token"}
	keyBrandingS3VirtualHosted   = providerKey{"IROVEE_BRANDING_S3_VIRTUAL_HOSTED", "branding_s3_virtual_hosted"}
	keyBrandingS3Timeout         = providerKey{"IROVEE_BRANDING_S3_TIMEOUT", "branding_s3_timeout"}
	keyBrandingS3MaxBytes        = providerKey{"IROVEE_BRANDING_S3_MAX_BYTES", "branding_s3_max_bytes"}
	brandingS3Keys               = []providerKey{
		keyBrandingS3Endpoint, keyBrandingS3Bucket, keyBrandingS3Region,
		keyBrandingS3AccessKeyID, keyBrandingS3SecretAccessKey, keyBrandingS3SessionToken,
		keyBrandingS3VirtualHosted, keyBrandingS3Timeout, keyBrandingS3MaxBytes,
	}

	keyBrandingDNSTimeout = providerKey{"IROVEE_BRANDING_DNS_TIMEOUT", "branding_dns_timeout"}
	keyBrandingDNSServers = providerKey{"IROVEE_BRANDING_DNS_SERVERS", "branding_dns_servers"}
	keyBrandingDNSMaxHops = providerKey{"IROVEE_BRANDING_DNS_MAX_HOPS", "branding_dns_max_hops"}
	brandingDNSKeys       = []providerKey{keyBrandingDNSTimeout, keyBrandingDNSServers, keyBrandingDNSMaxHops}

	keyBrandingPublisherEndpoint = providerKey{"IROVEE_BRANDING_PUBLISHER_ENDPOINT", "branding_publisher_endpoint"}
	keyBrandingPublisherToken    = providerKey{"IROVEE_BRANDING_PUBLISHER_TOKEN", "branding_publisher_token"}
	keyBrandingPublisherTimeout  = providerKey{"IROVEE_BRANDING_PUBLISHER_TIMEOUT", "branding_publisher_timeout"}
	brandingPublisherKeys        = []providerKey{keyBrandingPublisherEndpoint, keyBrandingPublisherToken, keyBrandingPublisherTimeout}

	keyTenantDomainRegistryBaseURL = providerKey{"IROVEE_TENANT_DOMAIN_REGISTRY_BASE_URL", "tenant_domain_registry_base_url"}
	keyTenantDomainRegistryToken   = providerKey{"IROVEE_TENANT_DOMAIN_REGISTRY_TOKEN", "tenant_domain_registry_token"}
	keyTenantDomainRegistryTimeout = providerKey{"IROVEE_TENANT_DOMAIN_REGISTRY_TIMEOUT", "tenant_domain_registry_timeout"}
	tenantDomainRegistryKeys       = []providerKey{keyTenantDomainRegistryBaseURL, keyTenantDomainRegistryToken, keyTenantDomainRegistryTimeout}

	keyPartnerSignupBaseURL = providerKey{"IROVEE_PARTNER_SIGNUP_BASE_URL", "partner_signup_base_url"}
	keyPartnerSignupToken   = providerKey{"IROVEE_PARTNER_SIGNUP_TOKEN", "partner_signup_token"}
	keyPartnerSignupTimeout = providerKey{"IROVEE_PARTNER_SIGNUP_TIMEOUT", "partner_signup_timeout"}

	keyPartnerBillingBaseURL = providerKey{"IROVEE_PARTNER_BILLING_BASE_URL", "partner_billing_base_url"}
	keyPartnerBillingToken   = providerKey{"IROVEE_PARTNER_BILLING_TOKEN", "partner_billing_token"}
	keyPartnerBillingTimeout = providerKey{"IROVEE_PARTNER_BILLING_TIMEOUT", "partner_billing_timeout"}

	keyPartnerSiteBaseURL = providerKey{"IROVEE_PARTNER_SITE_BASE_URL", "partner_site_base_url"}
	keyPartnerSiteToken   = providerKey{"IROVEE_PARTNER_SITE_TOKEN", "partner_site_token"}
	keyPartnerSiteTimeout = providerKey{"IROVEE_PARTNER_SITE_TIMEOUT", "partner_site_timeout"}
)

func loadRuntimeProviderConfig(file map[string]string) (runtimeProviderConfig, error) {
	var cfg runtimeProviderConfig
	assets, err := loadBrandingAssetStoreConfig(file)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	cfg.BrandingAssets = assets
	dns, err := loadBrandingDNSConfig(file)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	cfg.BrandingDNS = dns
	publisher, err := loadBrandingPublisherConfig(file)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	cfg.BrandingPublisher = publisher
	registry, err := loadTenantDomainRegistryConfig(file)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	cfg.TenantDomainRegistry = registry
	signup, err := loadPartnerParticipantConfig(file, "signup", keyPartnerSignupBaseURL, keyPartnerSignupToken, keyPartnerSignupTimeout)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	billing, err := loadPartnerParticipantConfig(file, "billing", keyPartnerBillingBaseURL, keyPartnerBillingToken, keyPartnerBillingTimeout)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	site, err := loadPartnerParticipantConfig(file, "site", keyPartnerSiteBaseURL, keyPartnerSiteToken, keyPartnerSiteTimeout)
	if err != nil {
		return runtimeProviderConfig{}, err
	}
	cfg.PartnerParticipants = RuntimePartnerParticipantsConfig{Signup: signup, Billing: billing, Site: site}
	return cfg, nil
}

func loadBrandingAssetStoreConfig(file map[string]string) (RuntimeBrandingAssetStoreConfig, error) {
	allKeys := append([]providerKey{keyBrandingAssetsMode}, brandingFSKeys...)
	allKeys = append(allKeys, brandingS3Keys...)
	if !anyProviderKeySet(file, allKeys...) {
		return RuntimeBrandingAssetStoreConfig{}, nil
	}
	mode := strings.ToLower(strings.TrimSpace(keyBrandingAssetsMode.get(file)))
	if mode == "" {
		return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
			"auth config: branding_assets_mode must be set to \"fs\" or \"s3\" when branding asset store settings are present")
	}
	switch mode {
	case "fs":
		if anyProviderKeySet(file, brandingS3Keys...) {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_assets_mode=fs conflicts with configured branding_s3_* settings")
		}
		root := keyBrandingFSRoot.get(file)
		if root == "" {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_fs_root is required when branding_assets_mode=fs")
		}
		maxBytes, err := providerInt64(keyBrandingFSMaxBytes.file, keyBrandingFSMaxBytes.get(file), providers.DefaultMaxAssetBytes)
		if err != nil {
			return RuntimeBrandingAssetStoreConfig{}, err
		}
		if maxBytes == 0 {
			maxBytes = providers.DefaultMaxAssetBytes
		}
		return RuntimeBrandingAssetStoreConfig{
			Mode: "fs",
			FS:   RuntimeFSAssetStoreConfig{Root: root, MaxBytes: maxBytes},
		}, nil
	case "s3":
		if anyProviderKeySet(file, brandingFSKeys...) {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_assets_mode=s3 conflicts with configured branding_fs_* settings")
		}
		endpoint := keyBrandingS3Endpoint.get(file)
		if endpoint == "" {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_s3_endpoint is required when branding_assets_mode=s3")
		}
		bucket := keyBrandingS3Bucket.get(file)
		if bucket == "" {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_s3_bucket is required when branding_assets_mode=s3")
		}
		accessKeyID := keyBrandingS3AccessKeyID.get(file)
		if accessKeyID == "" {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_s3_access_key_id is required when branding_assets_mode=s3")
		}
		secretAccessKey := keyBrandingS3SecretAccessKey.get(file)
		if secretAccessKey == "" {
			return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
				"auth config: branding_s3_secret_access_key is required when branding_assets_mode=s3")
		}
		region := keyBrandingS3Region.get(file)
		if region == "" {
			region = defaultS3Region
		}
		virtualHosted, err := providerBool(keyBrandingS3VirtualHosted.file, keyBrandingS3VirtualHosted.get(file), false)
		if err != nil {
			return RuntimeBrandingAssetStoreConfig{}, err
		}
		timeout, err := providerDuration(keyBrandingS3Timeout.file, keyBrandingS3Timeout.get(file), providers.DefaultS3Timeout)
		if err != nil {
			return RuntimeBrandingAssetStoreConfig{}, err
		}
		if timeout == 0 {
			timeout = providers.DefaultS3Timeout
		}
		maxBytes, err := providerInt64(keyBrandingS3MaxBytes.file, keyBrandingS3MaxBytes.get(file), providers.DefaultMaxAssetBytes)
		if err != nil {
			return RuntimeBrandingAssetStoreConfig{}, err
		}
		if maxBytes == 0 {
			maxBytes = providers.DefaultMaxAssetBytes
		}
		sessionToken := keyBrandingS3SessionToken.get(file)
		if err := validateProviderToken(keyBrandingS3SessionToken.file, sessionToken); err != nil {
			return RuntimeBrandingAssetStoreConfig{}, err
		}
		return RuntimeBrandingAssetStoreConfig{
			Mode: "s3",
			S3: RuntimeS3AssetStoreConfig{
				Endpoint:        endpoint,
				Bucket:          bucket,
				Region:          region,
				AccessKeyID:     accessKeyID,
				SecretAccessKey: secretAccessKey,
				SessionToken:    sessionToken,
				VirtualHosted:   virtualHosted,
				Timeout:         timeout,
				MaxBytes:        maxBytes,
			},
		}, nil
	default:
		return RuntimeBrandingAssetStoreConfig{}, fmt.Errorf(
			"auth config: branding_assets_mode must be \"fs\" or \"s3\" (got %q)", mode)
	}
}

func loadBrandingDNSConfig(file map[string]string) (RuntimeBrandingDNSConfig, error) {
	if !anyProviderKeySet(file, brandingDNSKeys...) {
		return RuntimeBrandingDNSConfig{}, nil
	}
	timeout, err := providerDuration(keyBrandingDNSTimeout.file, keyBrandingDNSTimeout.get(file), defaultDNSTimeout)
	if err != nil {
		return RuntimeBrandingDNSConfig{}, err
	}
	if timeout == 0 {
		timeout = defaultDNSTimeout
	}
	maxHops, err := providerInt64(keyBrandingDNSMaxHops.file, keyBrandingDNSMaxHops.get(file), defaultDNSCNAMEHops)
	if err != nil {
		return RuntimeBrandingDNSConfig{}, err
	}
	if maxHops == 0 {
		maxHops = defaultDNSCNAMEHops
	}
	return RuntimeBrandingDNSConfig{
		Enabled:      true,
		Timeout:      timeout,
		Servers:      splitProviderList(keyBrandingDNSServers.get(file)),
		MaxCNAMEHops: int(maxHops),
	}, nil
}

func loadBrandingPublisherConfig(file map[string]string) (RuntimeBrandingPublisherConfig, error) {
	if !anyProviderKeySet(file, brandingPublisherKeys...) {
		return RuntimeBrandingPublisherConfig{}, nil
	}
	endpoint := keyBrandingPublisherEndpoint.get(file)
	if endpoint == "" {
		return RuntimeBrandingPublisherConfig{}, fmt.Errorf(
			"auth config: branding_publisher_endpoint is required when branding publisher settings are configured")
	}
	token := keyBrandingPublisherToken.get(file)
	if err := validateProviderToken(keyBrandingPublisherToken.file, token); err != nil {
		return RuntimeBrandingPublisherConfig{}, err
	}
	timeout, err := providerDuration(keyBrandingPublisherTimeout.file, keyBrandingPublisherTimeout.get(file), defaultPublisherTimeout)
	if err != nil {
		return RuntimeBrandingPublisherConfig{}, err
	}
	if timeout == 0 {
		timeout = defaultPublisherTimeout
	}
	return RuntimeBrandingPublisherConfig{Enabled: true, Endpoint: endpoint, Token: token, Timeout: timeout}, nil
}

func loadTenantDomainRegistryConfig(file map[string]string) (RuntimeTenantDomainRegistryConfig, error) {
	if !anyProviderKeySet(file, tenantDomainRegistryKeys...) {
		return RuntimeTenantDomainRegistryConfig{}, nil
	}
	baseURL := keyTenantDomainRegistryBaseURL.get(file)
	if baseURL == "" {
		return RuntimeTenantDomainRegistryConfig{}, fmt.Errorf(
			"auth config: tenant_domain_registry_base_url is required when tenant domain registry settings are configured")
	}
	token := keyTenantDomainRegistryToken.get(file)
	if err := validateProviderToken(keyTenantDomainRegistryToken.file, token); err != nil {
		return RuntimeTenantDomainRegistryConfig{}, err
	}
	timeout, err := providerDuration(keyTenantDomainRegistryTimeout.file, keyTenantDomainRegistryTimeout.get(file), defaultRegistryTimeout)
	if err != nil {
		return RuntimeTenantDomainRegistryConfig{}, err
	}
	if timeout == 0 {
		timeout = defaultRegistryTimeout
	}
	return RuntimeTenantDomainRegistryConfig{Enabled: true, BaseURL: baseURL, Token: token, Timeout: timeout}, nil
}

func loadPartnerParticipantConfig(file map[string]string, label string, baseKey, tokenKey, timeoutKey providerKey) (RuntimePartnerParticipantConfig, error) {
	if !anyProviderKeySet(file, baseKey, tokenKey, timeoutKey) {
		return RuntimePartnerParticipantConfig{}, nil
	}
	baseURL := baseKey.get(file)
	if baseURL == "" {
		return RuntimePartnerParticipantConfig{}, fmt.Errorf(
			"auth config: %s is required when partner %s settings are configured", baseKey.file, label)
	}
	token := tokenKey.get(file)
	if err := validateProviderToken(tokenKey.file, token); err != nil {
		return RuntimePartnerParticipantConfig{}, err
	}
	timeout, err := providerDuration(timeoutKey.file, timeoutKey.get(file), defaultPartnerTimeout)
	if err != nil {
		return RuntimePartnerParticipantConfig{}, err
	}
	if timeout == 0 {
		timeout = defaultPartnerTimeout
	}
	return RuntimePartnerParticipantConfig{BaseURL: baseURL, Token: token, Timeout: timeout}, nil
}

func providerDuration(key, raw string, fallback time.Duration) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("auth config: %s must be a duration (got %q)", key, raw)
	}
	if d < 0 {
		return 0, fmt.Errorf("auth config: %s must not be negative", key)
	}
	return d, nil
}

func providerInt64(key, raw string, fallback int64) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("auth config: %s must be an integer (got %q)", key, raw)
	}
	if n < 0 {
		return 0, fmt.Errorf("auth config: %s must not be negative", key)
	}
	return n, nil
}

func providerBool(key, raw string, fallback bool) (bool, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	b, err := strconv.ParseBool(raw)
	if err != nil {
		return false, fmt.Errorf("auth config: %s must be a boolean (got %q)", key, raw)
	}
	return b, nil
}

func splitProviderList(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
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

func validateProviderToken(key, token string) error {
	for _, r := range token {
		if r < 0x20 || r == 0x7f {
			return fmt.Errorf("auth config: %s is invalid", key)
		}
	}
	return nil
}

// BuildWave5MountOptions constructs concrete provider adapters and partner
// participant clients from resolved runtime config. Constructors perform no
// network I/O. Absent config yields nil ports (fail-closed at request time);
// the unconfigured partner signup gateway defaults to the in-process seam.
// Errors never include configured token values.
func BuildWave5MountOptions(cfg RuntimeAuthConfig) (api.Wave5MountOptions, error) {
	var opts api.Wave5MountOptions
	protocolCfg, err := normalizeRuntimeFederationProtocolConfig(cfg.FederationProtocols)
	if err != nil {
		return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation protocols: %w", err)
	}

	switch strings.ToLower(strings.TrimSpace(cfg.BrandingAssets.Mode)) {
	case "":
	case "fs":
		store, err := providers.NewFSAssetStore(providers.FSAssetStoreConfig{
			Root:     cfg.BrandingAssets.FS.Root,
			MaxBytes: cfg.BrandingAssets.FS.MaxBytes,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 branding asset store: %w", err)
		}
		opts.BrandingAssets = store
	case "s3":
		store, err := providers.NewS3AssetStore(providers.S3AssetStoreConfig{
			Endpoint:        cfg.BrandingAssets.S3.Endpoint,
			Bucket:          cfg.BrandingAssets.S3.Bucket,
			Region:          cfg.BrandingAssets.S3.Region,
			AccessKeyID:     cfg.BrandingAssets.S3.AccessKeyID,
			SecretAccessKey: cfg.BrandingAssets.S3.SecretAccessKey,
			SessionToken:    cfg.BrandingAssets.S3.SessionToken,
			VirtualHosted:   cfg.BrandingAssets.S3.VirtualHosted,
			Timeout:         cfg.BrandingAssets.S3.Timeout,
			MaxBytes:        cfg.BrandingAssets.S3.MaxBytes,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 branding asset store: %w", err)
		}
		opts.BrandingAssets = store
	default:
		return api.Wave5MountOptions{}, fmt.Errorf(
			"auth wave5 branding asset store: unsupported mode %q", cfg.BrandingAssets.Mode)
	}

	if cfg.BrandingDNS.Enabled {
		resolver, err := providers.NewDNSResolver(providers.DNSResolverConfig{
			Timeout:      cfg.BrandingDNS.Timeout,
			Servers:      append([]string(nil), cfg.BrandingDNS.Servers...),
			MaxCNAMEHops: cfg.BrandingDNS.MaxCNAMEHops,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 dns resolver: %w", err)
		}
		opts.BrandingResolver = resolver
		opts.TenantDomainResolver = resolver
	}

	if cfg.BrandingPublisher.Enabled {
		publisher, err := providers.NewBrandingPublisher(providers.BrandingPublisherConfig{
			Endpoint: cfg.BrandingPublisher.Endpoint,
			Token:    cfg.BrandingPublisher.Token,
			Timeout:  cfg.BrandingPublisher.Timeout,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 branding publisher: %w", err)
		}
		opts.BrandingPublisher = publisher
	}

	if cfg.TenantDomainRegistry.Enabled {
		registry, err := providers.NewTenantDomainRegistry(providers.TenantDomainRegistryConfig{
			BaseURL: cfg.TenantDomainRegistry.BaseURL,
			Token:   cfg.TenantDomainRegistry.Token,
			Timeout: cfg.TenantDomainRegistry.Timeout,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 tenant domain registry: %w", err)
		}
		opts.TenantDomainRegistry = registry
	}

	if cfg.PartnerParticipants.Signup.BaseURL != "" {
		signup, err := partneradapters.NewPartnerSignupHTTPClient(partneradapters.PartnerHTTPClientConfig{
			BaseURL:     cfg.PartnerParticipants.Signup.BaseURL,
			BearerToken: cfg.PartnerParticipants.Signup.Token,
			Timeout:     cfg.PartnerParticipants.Signup.Timeout,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 partner signup gateway: %w", err)
		}
		opts.PartnerSignupGateway = signup
	} else {
		opts.PartnerSignupGateway = ceremony.NewInProcessPartnerSignupGateway()
	}

	if cfg.PartnerParticipants.Billing.BaseURL != "" {
		billing, err := partneradapters.NewPartnerBillingHTTPClient(partneradapters.PartnerHTTPClientConfig{
			BaseURL:     cfg.PartnerParticipants.Billing.BaseURL,
			BearerToken: cfg.PartnerParticipants.Billing.Token,
			Timeout:     cfg.PartnerParticipants.Billing.Timeout,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 partner billing participant: %w", err)
		}
		opts.PartnerBilling = billing
	}

	if cfg.PartnerParticipants.Site.BaseURL != "" {
		site, err := partneradapters.NewPartnerSiteHTTPClient(partneradapters.PartnerHTTPClientConfig{
			BaseURL:     cfg.PartnerParticipants.Site.BaseURL,
			BearerToken: cfg.PartnerParticipants.Site.Token,
			Timeout:     cfg.PartnerParticipants.Site.Timeout,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 partner site participant: %w", err)
		}
		opts.PartnerSite = site
	}

	if cfg.Notifier.Enabled || cfg.Notifier.hasAny() {
		gateway, err := buildNotifierGateway(cfg.Notifier)
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 notifier gateway: %w", err)
		}
		opts.EmailVerificationNotifier = gateway
		opts.PasswordResetNotifier = gateway
		opts.MobileOTPNotifier = gateway
	}

	federationCfg, err := normalizeRuntimeFederationConfig(cfg.Federation)
	if err != nil {
		return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation: %w", err)
	}
	var federationSecretResolver ceremony.FederationSecretResolver
	if federationCfg.Enabled {
		provider, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
			MetadataURL:         federationCfg.MetadataURL,
			Timeout:             federationCfg.Timeout,
			MaxResponseBytes:    federationCfg.MaxResponseBytes,
			ClientID:            federationCfg.ClientID,
			ClientSecret:        federationCfg.ClientSecret,
			JWKSURI:             federationCfg.JWKSURI,
			IDTokenClockSkew:    federationCfg.IDTokenClockSkew,
			IDTokenJWKSCacheTTL: federationCfg.JWKSCacheTTL,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation provider: %w", err)
		}
		secretResolver, err := NewFederationSecretResolver(FederationSecretResolverConfig{
			EnvLookup:             os.LookupEnv,
			FileRoot:              federationCfg.SecretsDir,
			VaultBaseURL:          federationCfg.VaultBaseURL,
			VaultToken:            federationCfg.VaultToken,
			VaultTimeout:          federationCfg.VaultTimeout,
			VaultMaxResponseBytes: federationCfg.VaultMaxResponseBytes,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation secret resolver: %w", err)
		}
		federationSecretResolver = secretResolver
		identityResolver, err := ceremony.NewIdentityConnectionProviderResolver(ceremony.IdentityConnectionProviderResolverConfig{
			MetadataURL:    federationCfg.MetadataURL,
			JWKSURI:        federationCfg.JWKSURI,
			ClientID:       federationCfg.ClientID,
			ClientSecret:   federationCfg.ClientSecret,
			SecretResolver: secretResolver,
		})
		if err != nil {
			return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation identity resolver: %w", err)
		}
		requireVerifiedEmail := federationCfg.RequireVerifiedEmail
		opts.FederationProvider = provider
		opts.FederationIdentityProviderResolver = identityResolver
		opts.FederationSecretResolver = secretResolver
		opts.FederationRequireVerifiedEmail = &requireVerifiedEmail
	}

	if protocolCfg.SAML.Enabled || protocolCfg.LDAP.Enabled || protocolCfg.SCIM.Enabled {
		protocolSecretResolver := federationSecretResolver
		if protocolSecretResolver == nil {
			built, err := NewFederationSecretResolver(FederationSecretResolverConfig{
				EnvLookup:             os.LookupEnv,
				FileRoot:              federationCfg.SecretsDir,
				VaultBaseURL:          federationCfg.VaultBaseURL,
				VaultToken:            federationCfg.VaultToken,
				VaultTimeout:          federationCfg.VaultTimeout,
				VaultMaxResponseBytes: federationCfg.VaultMaxResponseBytes,
			})
			if err != nil {
				return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 federation protocol secret resolver: %w", err)
			}
			protocolSecretResolver = built
		}
		if protocolCfg.SAML.Enabled {
			resolver, err := ceremony.NewSAMLDeploymentSettingsResolver(ceremony.SAMLDeploymentConfig{
				SPEntityID: protocolCfg.SAML.SPEntityID, ACSURL: protocolCfg.SAML.ACSURL,
				SSOURL: protocolCfg.SAML.SSOURL, IdPCertificatePEM: protocolCfg.SAML.IdPCertificatePEM,
				NameIDFormat: protocolCfg.SAML.NameIDFormat, RedirectOrigins: protocolCfg.SAML.RedirectOrigins,
				EmailLinking: protocolCfg.SAML.EmailLinking, JITProvisioning: protocolCfg.SAML.JITProvisioning,
				EmailAttribute: protocolCfg.SAML.EmailAttribute, EmailVerifiedAttribute: protocolCfg.SAML.EmailVerifiedAttribute,
				DisplayNameAttribute: protocolCfg.SAML.DisplayNameAttribute, SignatureAlgorithm: protocolCfg.SAML.SignatureAlgorithm,
				SPPrivateKeySecretRef:   protocolCfg.SAML.SPPrivateKeySecretRef,
				RequestSigningAlgorithm: protocolCfg.SAML.RequestSigningAlgorithm,
			}, protocolSecretResolver)
			if err != nil {
				return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 SAML protocol resolver: %w", err)
			}
			opts.FederationProtocols.SAML = api.FederationSAMLHTTPOptions{
				Enabled:            true,
				AllowedConnections: append([]string(nil), protocolCfg.SAML.AllowedConnections...),
				SettingsResolver:   resolver,
			}
		}
		if protocolCfg.LDAP.Enabled {
			resolver, err := ceremony.NewLDAPDirectoryDeploymentConfigResolver(ceremony.LDAPDeploymentConfig{
				Profile:          ceremony.LDAPDirectoryProfile(protocolCfg.LDAP.Profile),
				SearchBase:       protocolCfg.LDAP.SearchBase,
				FilterKey:        protocolCfg.LDAP.FilterKey,
				StableIdentifier: protocolCfg.LDAP.StableIdentifier,
				Attributes:       protocolCfg.LDAP.Attributes,
				GroupAllowlist:   protocolCfg.LDAP.GroupAllowlist,
				EmailLinking:     protocolCfg.LDAP.EmailLinking,
				JITProvisioning:  protocolCfg.LDAP.JITProvisioning,
				RedirectOrigins:  protocolCfg.LDAP.RedirectOrigins,
			})
			if err != nil {
				return api.Wave5MountOptions{}, fmt.Errorf("auth wave5 LDAP protocol resolver: %w", err)
			}
			opts.FederationProtocols.LDAP = api.FederationLDAPHTTPOptions{
				Enabled:               true,
				GatewayURL:            protocolCfg.LDAP.GatewayURL,
				Timeout:               protocolCfg.LDAP.Timeout,
				MaxRequestBytes:       protocolCfg.LDAP.MaxRequestBytes,
				MaxResponseBytes:      protocolCfg.LDAP.MaxResponseBytes,
				CredentialSecretRef:   protocolCfg.LDAP.CredentialSecretRef,
				SecretResolver:        protocolSecretResolver,
				ConfigResolver:        resolver,
				AllowedConnectionIDs:  append([]string(nil), protocolCfg.LDAP.AllowedConnectionIDs...),
				AllowedApplicationIDs: append([]string(nil), protocolCfg.LDAP.AllowedApplicationIDs...),
			}
		}
		if protocolCfg.SCIM.Enabled {
			opts.FederationProtocols.SCIM = api.SCIMHTTPOptions{
				Enabled:            true,
				AllowedConnections: append([]string(nil), protocolCfg.SCIM.AllowedConnections...),
				SecretResolver:     protocolSecretResolver,
			}
		}
	}

	return opts, nil
}
