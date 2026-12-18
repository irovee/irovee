package partnerworker

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/partneradapters"
)

// Environment keys for the env-gated partner worker runtime configuration.
// Primary keys use the AUTH_PARTNER_WORKER_* namespace; the legacy
// AUTH_PARTNER_ONBOARDING_* aliases are accepted for URL/poll/batch/timeout/
// enabled so existing deployments can migrate without partial config.
const (
	EnvEnabled               = "AUTH_PARTNER_WORKER_ENABLED"
	EnvBillingBaseURL        = "AUTH_PARTNER_WORKER_BILLING_BASE_URL"
	EnvBillingToken          = "AUTH_PARTNER_WORKER_BILLING_TOKEN"
	EnvSiteBaseURL           = "AUTH_PARTNER_WORKER_SITE_BASE_URL"
	EnvSiteToken             = "AUTH_PARTNER_WORKER_SITE_TOKEN"
	EnvControlPlaneBaseURL   = "AUTH_PARTNER_WORKER_CONTROL_PLANE_BASE_URL"
	EnvControlPlaneToken     = "AUTH_PARTNER_WORKER_CONTROL_PLANE_TOKEN"
	EnvHTTPTimeout           = "AUTH_PARTNER_WORKER_HTTP_TIMEOUT"
	EnvPollInterval          = "AUTH_PARTNER_WORKER_POLL_INTERVAL"
	EnvBatchSize             = "AUTH_PARTNER_WORKER_BATCH_SIZE"
	EnvLeaseDuration         = "AUTH_PARTNER_WORKER_LEASE_DURATION"
	EnvAttemptTimeout        = "AUTH_PARTNER_WORKER_ATTEMPT_TIMEOUT"
	EnvMaxAttempts           = "AUTH_PARTNER_WORKER_MAX_ATTEMPTS"
	EnvRetryBaseDelay        = "AUTH_PARTNER_WORKER_RETRY_BASE_DELAY"
	EnvRetryMaxDelay         = "AUTH_PARTNER_WORKER_RETRY_MAX_DELAY"
	EnvErrorBackoff          = "AUTH_PARTNER_WORKER_ERROR_BACKOFF"
	EnvOwnerID               = "AUTH_PARTNER_WORKER_OWNER_ID"
	EnvActorID               = "AUTH_PARTNER_WORKER_ACTOR_ID"
	EnvERPDomainProbeEnabled = "AUTH_PARTNER_WORKER_ERP_DOMAIN_PROBE_ENABLED"

	// Legacy aliases carried from the deleted Auth partner-onboarding worker.
	legacyEnvEnabled      = "AUTH_PARTNER_ONBOARDING_WORKER_ENABLED"
	legacyEnvBillingURL   = "AUTH_PROVISIONING_BILLING_URL"
	legacyEnvSiteURL      = "AUTH_PARTNER_ONBOARDING_SITE_BASE_URL"
	legacyEnvAuthURL      = "AUTH_PARTNER_ONBOARDING_AUTH_BASE_URL"
	legacyEnvHTTPTimeout  = "AUTH_PARTNER_ONBOARDING_HTTP_TIMEOUT"
	legacyEnvPollInterval = "AUTH_PARTNER_ONBOARDING_POLL_INTERVAL"
	legacyEnvBatchSize    = "AUTH_PARTNER_ONBOARDING_BATCH_SIZE"
)

// RuntimeConfig is the env-gated configuration for the partner worker
// participants and loop. Construction of the strict clients performs no
// network or token calls. A partially configured environment fails closed.
type RuntimeConfig struct {
	Enabled bool

	BillingBaseURL          string
	BillingBearerToken      string
	SiteBaseURL             string
	SiteBearerToken         string
	ControlPlaneBaseURL     string
	ControlPlaneBearerToken string

	// TokenProvider optionally replaces static bearer tokens when building
	// clients directly from this struct. Environment loading uses static
	// tokens and requires them fail-closed.
	TokenProvider partneradapters.PartnerBearerTokenProvider
	// HTTPClient optionally injects the HTTP client used by strict adapters
	// (tests/local wiring). Nil uses a bounded timeout client per adapter.
	HTTPClient *http.Client

	HTTPTimeout           time.Duration
	PollInterval          time.Duration
	BatchSize             int
	LeaseDuration         time.Duration
	AttemptTimeout        time.Duration
	MaxAttempts           int
	RetryBaseDelay        time.Duration
	RetryMaxDelay         time.Duration
	ErrorBackoff          time.Duration
	OwnerID               string
	ActorID               string
	PlatformSuffix        string
	ERPDomainProbeEnabled bool
}

// Defaults mirroring the legacy partner worker polling cadence with bounded
// leases, attempts and backoff for the pilot worker.
const (
	DefaultHTTPTimeout    = 15 * time.Second
	DefaultPollInterval   = 10 * time.Second
	DefaultBatchSize      = 50
	DefaultLeaseDuration  = 30 * time.Second
	DefaultAttemptTimeout = 15 * time.Second
	DefaultMaxAttempts    = 5
	DefaultRetryBaseDelay = 5 * time.Second
	DefaultRetryMaxDelay  = 5 * time.Minute
)

func runtimeDefaults() RuntimeConfig {
	return RuntimeConfig{
		HTTPTimeout:           DefaultHTTPTimeout,
		PollInterval:          DefaultPollInterval,
		BatchSize:             DefaultBatchSize,
		LeaseDuration:         DefaultLeaseDuration,
		AttemptTimeout:        DefaultAttemptTimeout,
		MaxAttempts:           DefaultMaxAttempts,
		RetryBaseDelay:        DefaultRetryBaseDelay,
		RetryMaxDelay:         DefaultRetryMaxDelay,
		ErrorBackoff:          DefaultPollInterval,
		ERPDomainProbeEnabled: true,
	}
}

func envValue(lookup func(string) (string, bool), keys ...string) string {
	for _, key := range keys {
		if lookup == nil {
			continue
		}
		if value, ok := lookup(key); ok {
			if trimmed := strings.TrimSpace(value); trimmed != "" {
				return trimmed
			}
		}
	}
	return ""
}

func envPresent(lookup func(string) (string, bool), keys ...string) bool {
	for _, key := range keys {
		if lookup == nil {
			continue
		}
		if _, ok := lookup(key); ok {
			return true
		}
	}
	return false
}

// LoadRuntimeConfigFromEnv reads the worker configuration from the process
// environment.
func LoadRuntimeConfigFromEnv() (RuntimeConfig, error) {
	return RuntimeConfigFromEnv(os.LookupEnv)
}

// RuntimeConfigFromEnv parses and validates the env-gated worker
// configuration from lookup. When the worker is disabled and no participant
// keys are present it returns Enabled=false with no error. If any participant
// key is present the full billing/site/control-plane configuration is
// required, and malformed durations/URLs/numbers fail closed.
func RuntimeConfigFromEnv(lookup func(string) (string, bool)) (RuntimeConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	cfg := runtimeDefaults()
	cfg.BillingBaseURL = envValue(lookup, EnvBillingBaseURL, legacyEnvBillingURL)
	cfg.BillingBearerToken = envValue(lookup, EnvBillingToken)
	cfg.SiteBaseURL = envValue(lookup, EnvSiteBaseURL, legacyEnvSiteURL)
	cfg.SiteBearerToken = envValue(lookup, EnvSiteToken)
	cfg.ControlPlaneBaseURL = envValue(lookup, EnvControlPlaneBaseURL, legacyEnvAuthURL)
	cfg.ControlPlaneBearerToken = envValue(lookup, EnvControlPlaneToken)
	cfg.OwnerID = envValue(lookup, EnvOwnerID)
	cfg.ActorID = envValue(lookup, EnvActorID)
	cfg.PlatformSuffix = envValue(lookup, "AUTH_PARTNER_WORKER_PLATFORM_SUFFIX", "AUTH_PARTNER_PLATFORM_SUFFIX")

	enabledSet := false
	enabledRaw := envValue(lookup, EnvEnabled, legacyEnvEnabled)
	if enabledRaw != "" {
		enabled, err := strconv.ParseBool(strings.ToLower(enabledRaw))
		if err != nil {
			return RuntimeConfig{}, fmt.Errorf("partnerworker: %s must be a boolean", EnvEnabled)
		}
		cfg.Enabled = enabled
		enabledSet = true
	}
	participantKeys := []string{
		EnvBillingBaseURL, EnvBillingToken,
		EnvSiteBaseURL, EnvSiteToken,
		EnvControlPlaneBaseURL, EnvControlPlaneToken,
		legacyEnvBillingURL, legacyEnvSiteURL, legacyEnvAuthURL,
	}
	anyParticipantSet := false
	for _, key := range participantKeys {
		if envPresent(lookup, key) {
			anyParticipantSet = true
			break
		}
	}
	if !cfg.Enabled && !anyParticipantSet {
		return RuntimeConfig{Enabled: false}, nil
	}

	var err error
	if cfg.HTTPTimeout, err = envPositiveDuration(lookup, EnvHTTPTimeout, legacyEnvHTTPTimeout, DefaultHTTPTimeout); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.PollInterval, err = envPositiveDuration(lookup, EnvPollInterval, legacyEnvPollInterval, DefaultPollInterval); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.LeaseDuration, err = envPositiveDuration(lookup, EnvLeaseDuration, "", DefaultLeaseDuration); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.AttemptTimeout, err = envPositiveDuration(lookup, EnvAttemptTimeout, "", minDuration(DefaultAttemptTimeout, cfg.LeaseDuration)); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.RetryBaseDelay, err = envPositiveDuration(lookup, EnvRetryBaseDelay, "", DefaultRetryBaseDelay); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.RetryMaxDelay, err = envPositiveDuration(lookup, EnvRetryMaxDelay, "", DefaultRetryMaxDelay); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.ErrorBackoff, err = envPositiveDuration(lookup, EnvErrorBackoff, "", cfg.PollInterval); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.BatchSize, err = envInt(lookup, EnvBatchSize, legacyEnvBatchSize, DefaultBatchSize); err != nil {
		return RuntimeConfig{}, err
	}
	if cfg.MaxAttempts, err = envInt(lookup, EnvMaxAttempts, "", DefaultMaxAttempts); err != nil {
		return RuntimeConfig{}, err
	}
	if probeRaw := envValue(lookup, EnvERPDomainProbeEnabled); probeRaw != "" {
		probe, parseErr := strconv.ParseBool(strings.ToLower(probeRaw))
		if parseErr != nil {
			return RuntimeConfig{}, fmt.Errorf("partnerworker: %s must be a boolean", EnvERPDomainProbeEnabled)
		}
		cfg.ERPDomainProbeEnabled = probe
	}
	if field, missing := firstBlank(
		EnvBillingBaseURL, cfg.BillingBaseURL,
		EnvBillingToken, cfg.BillingBearerToken,
		EnvSiteBaseURL, cfg.SiteBaseURL,
		EnvSiteToken, cfg.SiteBearerToken,
		EnvControlPlaneBaseURL, cfg.ControlPlaneBaseURL,
		EnvControlPlaneToken, cfg.ControlPlaneBearerToken,
	); missing {
		return RuntimeConfig{}, fmt.Errorf("partnerworker: partial or incomplete participant configuration: %s is required", field)
	}
	if err := validateRuntimeConfig(cfg); err != nil {
		return RuntimeConfig{}, err
	}
	if !enabledSet {
		// Complete participant configuration gates the worker on by default;
		// an explicit *_ENABLED=false remains an opt-out.
		cfg.Enabled = true
	}
	return cfg, nil
}

func firstBlank(fields ...string) (string, bool) {
	for i := 0; i+1 < len(fields); i += 2 {
		name := fields[i]
		value := fields[i+1]
		if strings.TrimSpace(value) == "" {
			return name, true
		}
	}
	return "", false
}

func envPositiveDuration(lookup func(string) (string, bool), key, legacyKey string, fallback time.Duration) (time.Duration, error) {
	raw := envValue(lookup, key, legacyKey)
	if raw == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(raw)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("partnerworker: %s must be a positive Go duration", key)
	}
	return parsed, nil
}

func envInt(lookup func(string) (string, bool), key, legacyKey string, fallback int) (int, error) {
	raw := envValue(lookup, key, legacyKey)
	if raw == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(raw)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("partnerworker: %s must be a positive integer", key)
	}
	return parsed, nil
}

func minDuration(a, b time.Duration) time.Duration {
	if a <= 0 {
		return b
	}
	if b <= 0 || a <= b {
		return a
	}
	return b
}

func validateBaseURL(key, raw string) error {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return fmt.Errorf("partnerworker: %s is required", key)
	}
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("partnerworker: %s must be an absolute http(s) URL", key)
	}
	return nil
}

func validateRuntimeConfig(cfg RuntimeConfig) error {
	if cfg.HTTPTimeout < 0 || cfg.PollInterval < 0 || cfg.LeaseDuration < 0 || cfg.AttemptTimeout < 0 ||
		cfg.RetryBaseDelay < 0 || cfg.RetryMaxDelay < 0 || cfg.ErrorBackoff < 0 || cfg.BatchSize < 0 || cfg.MaxAttempts < 0 {
		return errors.New("partnerworker: durations, batch size, and attempts must not be negative")
	}
	if cfg.RetryMaxDelay > 0 && cfg.RetryBaseDelay > cfg.RetryMaxDelay {
		return fmt.Errorf("partnerworker: retry base delay must not exceed max delay")
	}
	if cfg.BillingBearerToken == "" && cfg.TokenProvider == nil {
		return fmt.Errorf("partnerworker: %s is required", EnvBillingToken)
	}
	if cfg.SiteBearerToken == "" && cfg.TokenProvider == nil {
		return fmt.Errorf("partnerworker: %s is required", EnvSiteToken)
	}
	if cfg.ControlPlaneBearerToken == "" && cfg.TokenProvider == nil {
		return fmt.Errorf("partnerworker: %s is required", EnvControlPlaneToken)
	}
	if err := validateBaseURL(EnvBillingBaseURL, cfg.BillingBaseURL); err != nil {
		return err
	}
	if err := validateBaseURL(EnvSiteBaseURL, cfg.SiteBaseURL); err != nil {
		return err
	}
	if err := validateBaseURL(EnvControlPlaneBaseURL, cfg.ControlPlaneBaseURL); err != nil {
		return err
	}
	return nil
}

// WorkerConfig converts the runtime configuration into normalized worker
// options.
func (c RuntimeConfig) WorkerConfig() WorkerConfig {
	return WorkerConfig{
		OwnerID:        c.OwnerID,
		ActorID:        c.ActorID,
		PollInterval:   c.PollInterval,
		BatchSize:      c.BatchSize,
		LeaseDuration:  c.LeaseDuration,
		AttemptTimeout: c.AttemptTimeout,
		MaxAttempts:    c.MaxAttempts,
		RetryBaseDelay: c.RetryBaseDelay,
		RetryMaxDelay:  c.RetryMaxDelay,
		ErrorBackoff:   c.ErrorBackoff,
		PlatformSuffix: c.PlatformSuffix,
	}
}

// Ports builds the strict participant HTTP clients from the configuration.
// It validates the full configuration and never performs a network or token
// call.
func (c RuntimeConfig) Ports() (Ports, error) {
	if err := validateRuntimeConfig(c); err != nil {
		return Ports{}, err
	}
	timeout := c.HTTPTimeout
	if timeout <= 0 {
		timeout = DefaultHTTPTimeout
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	baseCfg := partneradapters.PartnerHTTPClientConfig{
		HTTPClient:    client,
		Timeout:       timeout,
		TokenProvider: c.TokenProvider,
	}
	billingCfg := baseCfg
	billingCfg.BaseURL = c.BillingBaseURL
	billingCfg.BearerToken = c.BillingBearerToken
	billing, err := partneradapters.NewPartnerBillingHTTPClient(billingCfg)
	if err != nil {
		return Ports{}, err
	}
	siteCfg := baseCfg
	siteCfg.BaseURL = c.SiteBaseURL
	siteCfg.BearerToken = c.SiteBearerToken
	site, err := partneradapters.NewPartnerSiteHTTPClient(siteCfg)
	if err != nil {
		return Ports{}, err
	}
	controlPlane, err := NewControlPlaneHTTPClient(ControlPlaneHTTPClientConfig{
		BaseURL:       c.ControlPlaneBaseURL,
		HTTPClient:    client,
		Timeout:       timeout,
		BearerToken:   c.ControlPlaneBearerToken,
		TokenProvider: c.TokenProvider,
	})
	if err != nil {
		return Ports{}, err
	}
	return Ports{
		Billing:      billing,
		Site:         site,
		ControlPlane: controlPlane,
	}, nil
}

// DomainProbe optionally builds the default ERP-domain HTTP probe when the
// env gate is enabled.
func (c RuntimeConfig) DomainProbe() ERPDomainProbe {
	if !c.ERPDomainProbeEnabled {
		return nil
	}
	timeout := c.HTTPTimeout
	if timeout <= 0 {
		timeout = DefaultHTTPTimeout
	}
	client := c.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return NewHTTPDomainProbe(client, timeout)
}
