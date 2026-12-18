// Public auth rate-limit runtime wiring.
//
// This file is the only production bridge between the public auth route
// policy presets in internal/security and the serving binaries
// (irovee/app/cmd/serve and irovee-ee/app/cmd/ee). It constructs the
// configured limiter (in-memory by default, optional shared Postgres backend),
// trusted-proxy client-IP extractor, and net/http middleware from
// configuration. Config resolution performs no network or database I/O; the
// default in-memory middleware construction also performs no I/O. Selecting
// the postgres backend opens/verifies its pool during middleware construction
// and fails closed if the DSN or auth.rate_limit_buckets table is not ready.
//
// Configuration is resolved environment-over-file (irovee/app/config):
// explicit env vars win over irovee.conf keys. Unset values default to the
// conservative public auth presets enabled, 20000 tracked keys, 2h entry TTL,
// backend=memory, and no trusted proxies/headers (forwarding headers are
// ignored). Any malformed value or partial backend configuration fails closed
// at config load/boot.
//
// Route matching covers both module-local paths (for example
// /v1/oauth/token, /oauth/token) and toolchain/harness-prefixed paths
// (/auth/v1/oauth/token, /auth/password-resets/request-for-host), because the
// serving binaries wrap the outer HTTP handler before the harness strips the
// /auth module prefix.
package auth

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	iconfig "github.com/irovee/irovee/app/config"
	"github.com/irovee/irovee/modules/auth/internal/security"
)

const (
	// EnvAuthRateLimitEnabled toggles the public auth rate-limit middleware.
	// It accepts Go boolean values; unset defaults to true. An explicit false
	// disables the middleware (no-op pass-through).
	EnvAuthRateLimitEnabled = "IROVEE_AUTH_RATE_LIMIT_ENABLED"
	// EnvAuthRateLimitMaxEntries bounds the number of tracked limiter keys.
	EnvAuthRateLimitMaxEntries = "IROVEE_AUTH_RATE_LIMIT_MAX_ENTRIES"
	// EnvAuthRateLimitEntryTTL is the idle lifetime of a limiter key. It must
	// be at least the largest public auth route policy window.
	EnvAuthRateLimitEntryTTL = "IROVEE_AUTH_RATE_LIMIT_ENTRY_TTL"
	// EnvAuthTrustedProxyCIDRs is a CSV of CIDRs/single IPs whose forwarding
	// headers are trusted. Empty means trust no proxy (RemoteAddr only).
	EnvAuthTrustedProxyCIDRs = "IROVEE_AUTH_TRUSTED_PROXY_CIDRS"
	// EnvAuthTrustedClientIPHeaders is a CSV of ordered client-IP header names
	// honored only when the direct peer is inside TrustedProxyCIDRs.
	EnvAuthTrustedClientIPHeaders = "IROVEE_AUTH_TRUSTED_CLIENT_IP_HEADERS"
	// EnvAuthRateLimitBackend selects the limiter state backend: "memory"
	// (default, process-local) or "postgres" (shared atomic bucket table
	// auth.rate_limit_buckets for multi-replica deployments).
	EnvAuthRateLimitBackend = "IROVEE_AUTH_RATE_LIMIT_BACKEND"
	// EnvAuthRateLimitPostgresDSN optionally supplies the Postgres DSN used by
	// the postgres backend. When unset, postgres backend falls back to
	// IROVEE_PG_DSN / db_dsn. Setting it while backend=memory is a partial
	// configuration error.
	EnvAuthRateLimitPostgresDSN = "IROVEE_AUTH_RATE_LIMIT_POSTGRES_DSN"

	// RateLimitBackendMemory is the default process-local limiter backend.
	RateLimitBackendMemory = "memory"
	// RateLimitBackendPostgres is the shared Postgres-backed limiter backend.
	RateLimitBackendPostgres = "postgres"

	// DefaultAuthRateLimitMaxEntries is the default bounded limiter key count.
	DefaultAuthRateLimitMaxEntries = 20000
	// DefaultAuthRateLimitEntryTTL is the default limiter key idle lifetime.
	DefaultAuthRateLimitEntryTTL = 2 * time.Hour
)

// PublicAuthRateLimitConfig is the resolved runtime configuration for the
// public auth rate-limit middleware. It contains only standard-library types
// so EE binaries can resolve and pass it without importing auth internals.
// PostgresDSN is a secret and must never be logged or included in errors.
type PublicAuthRateLimitConfig struct {
	Enabled                bool
	MaxEntries             int
	EntryTTL               time.Duration
	TrustedProxyCIDRs      []string
	TrustedClientIPHeaders []string
	Backend                string
	PostgresDSN            string
}

// DefaultPublicAuthRateLimitConfig returns the fail-closed defaults: rate
// limiting enabled, 20000 tracked keys, 2h idle entry TTL, in-memory backend,
// and no trusted proxies or client-IP headers (forwarding headers ignored).
func DefaultPublicAuthRateLimitConfig() PublicAuthRateLimitConfig {
	return PublicAuthRateLimitConfig{
		Enabled:    true,
		MaxEntries: DefaultAuthRateLimitMaxEntries,
		EntryTTL:   DefaultAuthRateLimitEntryTTL,
		Backend:    RateLimitBackendMemory,
	}
}

func rateLimitSetting(file map[string]string, lookup func(string) (string, bool), envKey, fileKey, fallback string) string {
	if lookup != nil {
		if raw, ok := lookup(envKey); ok {
			if value := strings.TrimSpace(raw); value != "" {
				return value
			}
		}
	} else if raw := os.Getenv(envKey); strings.TrimSpace(raw) != "" {
		return strings.TrimSpace(raw)
	}
	if file != nil {
		if value := strings.TrimSpace(file[fileKey]); value != "" {
			return value
		}
	}
	return fallback
}

func splitRateLimitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.TrimSpace(part); value != "" {
			out = append(out, value)
		}
	}
	return out
}

func maxPublicAuthPresetWindow() time.Duration {
	var max time.Duration
	for _, rule := range security.PublicAuthRoutePolicies() {
		if rule.Policy.Window > max {
			max = rule.Policy.Window
		}
	}
	return max
}

// ResolvePublicAuthRateLimitConfig resolves rate-limit configuration from an
// env-only lookup function using defaults for unset keys.
func ResolvePublicAuthRateLimitConfig(lookup func(string) (string, bool)) (PublicAuthRateLimitConfig, error) {
	return PublicAuthRateLimitConfigFromLookup(nil, lookup)
}

// LoadPublicAuthRateLimitConfig loads irovee.conf via irovee/app/config and
// resolves rate-limit configuration env-over-file. Missing config files are
// allowed; malformed files fail closed.
func LoadPublicAuthRateLimitConfig() (PublicAuthRateLimitConfig, error) {
	file, err := iconfig.Load(iconfig.Path())
	if err != nil {
		return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %w", err)
	}
	return PublicAuthRateLimitConfigFrom(file)
}

// PublicAuthRateLimitConfigFrom resolves rate-limit configuration
// env-over-file using the process environment. Explicit environment variables
// win over irovee.conf keys.
func PublicAuthRateLimitConfigFrom(file map[string]string) (PublicAuthRateLimitConfig, error) {
	return PublicAuthRateLimitConfigFromLookup(file, os.LookupEnv)
}

// PublicAuthRateLimitConfigFromLookup resolves rate-limit configuration with
// an injectable environment lookup for deterministic config checks and tests.
func PublicAuthRateLimitConfigFromLookup(file map[string]string, lookup func(string) (string, bool)) (PublicAuthRateLimitConfig, error) {
	if lookup == nil {
		lookup = os.LookupEnv
	}
	cfg := DefaultPublicAuthRateLimitConfig()

	enabledRaw := rateLimitSetting(file, lookup, EnvAuthRateLimitEnabled, "auth_rate_limit_enabled", "")
	if enabledRaw != "" {
		parsed, err := strconv.ParseBool(strings.ToLower(enabledRaw))
		if err != nil {
			return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s must be a boolean (got %q)", EnvAuthRateLimitEnabled, enabledRaw)
		}
		cfg.Enabled = parsed
	}

	maxEntriesRaw := rateLimitSetting(file, lookup, EnvAuthRateLimitMaxEntries, "auth_rate_limit_max_entries", "")
	if maxEntriesRaw != "" {
		parsed, err := strconv.Atoi(maxEntriesRaw)
		if err != nil || parsed <= 0 {
			return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s must be a positive integer (got %q)", EnvAuthRateLimitMaxEntries, maxEntriesRaw)
		}
		cfg.MaxEntries = parsed
	}

	entryTTLRaw := rateLimitSetting(file, lookup, EnvAuthRateLimitEntryTTL, "auth_rate_limit_entry_ttl", "")
	if entryTTLRaw != "" {
		parsed, err := time.ParseDuration(entryTTLRaw)
		if err != nil || parsed <= 0 {
			return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s must be a positive Go duration (got %q)", EnvAuthRateLimitEntryTTL, entryTTLRaw)
		}
		cfg.EntryTTL = parsed
	}

	cfg.TrustedProxyCIDRs = splitRateLimitCSV(rateLimitSetting(file, lookup, EnvAuthTrustedProxyCIDRs, "auth_trusted_proxy_cidrs", ""))
	cfg.TrustedClientIPHeaders = splitRateLimitCSV(rateLimitSetting(file, lookup, EnvAuthTrustedClientIPHeaders, "auth_trusted_client_ip_headers", ""))

	backendRaw := strings.ToLower(rateLimitSetting(file, lookup, EnvAuthRateLimitBackend, "auth_rate_limit_backend", ""))
	if backendRaw == "" {
		backendRaw = RateLimitBackendMemory
	}
	switch backendRaw {
	case RateLimitBackendMemory, RateLimitBackendPostgres:
		cfg.Backend = backendRaw
	default:
		return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s must be %q or %q (got %q)",
			EnvAuthRateLimitBackend, RateLimitBackendMemory, RateLimitBackendPostgres, backendRaw)
	}
	explicitPostgresDSN := rateLimitSetting(file, lookup, EnvAuthRateLimitPostgresDSN, "auth_rate_limit_postgres_dsn", "")
	if cfg.Backend == RateLimitBackendPostgres {
		cfg.PostgresDSN = explicitPostgresDSN
		if cfg.PostgresDSN == "" {
			cfg.PostgresDSN = rateLimitSetting(file, lookup, "IROVEE_PG_DSN", "db_dsn", "")
		}
		if strings.TrimSpace(cfg.PostgresDSN) == "" {
			return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s requires %s or IROVEE_PG_DSN/db_dsn",
				EnvAuthRateLimitBackend, EnvAuthRateLimitPostgresDSN)
		}
	} else if explicitPostgresDSN != "" {
		return PublicAuthRateLimitConfig{}, fmt.Errorf("auth rate limit config: %s is only valid when %s=%s",
			EnvAuthRateLimitPostgresDSN, EnvAuthRateLimitBackend, RateLimitBackendPostgres)
	}

	if err := validatePublicAuthRateLimitConfig(cfg); err != nil {
		return PublicAuthRateLimitConfig{}, err
	}
	return cfg, nil
}

func maxWindowForRules(rules []security.RouteRule) time.Duration {
	var max time.Duration
	for _, rule := range rules {
		if rule.Policy.Window > max {
			max = rule.Policy.Window
		}
	}
	return max
}

func validatePublicAuthRateLimitConfig(cfg PublicAuthRateLimitConfig) error {
	if cfg.MaxEntries <= 0 {
		return fmt.Errorf("auth rate limit config: %s must be a positive integer (got %d)", EnvAuthRateLimitMaxEntries, cfg.MaxEntries)
	}
	if cfg.EntryTTL <= 0 {
		return fmt.Errorf("auth rate limit config: %s must be a positive Go duration (got %s)", EnvAuthRateLimitEntryTTL, cfg.EntryTTL)
	}
	maxWindow := maxPublicAuthPresetWindow()
	if maxWindow > 0 && cfg.EntryTTL < maxWindow {
		return fmt.Errorf("auth rate limit config: %s must be >= largest public auth route policy window %s (got %s)",
			EnvAuthRateLimitEntryTTL, maxWindow, cfg.EntryTTL)
	}
	if _, err := security.NewIPExtractor(security.IPExtractorConfig{
		TrustedProxies: append([]string(nil), cfg.TrustedProxyCIDRs...),
		TrustedHeaders: append([]string(nil), cfg.TrustedClientIPHeaders...),
	}); err != nil {
		return fmt.Errorf("auth rate limit config: trusted proxy/client IP settings: %w", err)
	}
	if _, err := security.NewLimiter(security.LimiterConfig{
		MaxEntries: cfg.MaxEntries,
		EntryTTL:   cfg.EntryTTL,
	}); err != nil {
		return fmt.Errorf("auth rate limit config: %w", err)
	}
	backend := strings.ToLower(strings.TrimSpace(cfg.Backend))
	if backend == "" {
		backend = RateLimitBackendMemory
	}
	switch backend {
	case RateLimitBackendMemory:
	case RateLimitBackendPostgres:
		if strings.TrimSpace(cfg.PostgresDSN) == "" {
			return fmt.Errorf("auth rate limit config: %s backend requires a Postgres DSN", RateLimitBackendPostgres)
		}
	default:
		return fmt.Errorf("auth rate limit config: %s must be %q or %q (got %q)",
			EnvAuthRateLimitBackend, RateLimitBackendMemory, RateLimitBackendPostgres, cfg.Backend)
	}
	return nil
}

// publicAuthRateLimitRules returns the canonical public auth preset rules plus
// /auth-prefixed aliases matching the harness mount (external requests arrive
// at the outer server handler as /auth/v1/... while module-local handlers see
// /v1/... after prefix stripping).
func publicAuthRateLimitRules() []security.RouteRule {
	base := security.PublicAuthRoutePolicies()
	rules := make([]security.RouteRule, 0, len(base)*2)
	for _, rule := range base {
		rules = append(rules, rule)
		if strings.HasPrefix(rule.Path, "/") {
			prefixed := rule
			prefixed.Path = "/auth" + rule.Path
			prefixed.Dimensions = append([]security.Dimension(nil), rule.Dimensions...)
			rules = append(rules, prefixed)
		}
	}
	return rules
}

func noopRateLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		if next == nil {
			return http.NotFoundHandler()
		}
		return next
	}
}

// PublicRateLimitMetrics is the concurrency-safe in-memory counter set owned by
// the public auth rate-limit runtime. It contains only route policy keys and
// counters — never client IPs, emails, tokens, or raw request paths.
type PublicRateLimitMetrics = security.Metrics

// PublicRateLimitRouteCounters holds rate-limit counters for one route key.
type PublicRateLimitRouteCounters = security.RouteCounters

// PublicRateLimitMetricsSnapshot is an immutable copy of PublicRateLimitMetrics.
type PublicRateLimitMetricsSnapshot = security.MetricsSnapshot

func buildPublicRateLimiter(cfg PublicAuthRateLimitConfig) (*security.RateLimit, *security.Metrics, error) {
	extractor, err := security.NewIPExtractor(security.IPExtractorConfig{
		TrustedProxies: append([]string(nil), cfg.TrustedProxyCIDRs...),
		TrustedHeaders: append([]string(nil), cfg.TrustedClientIPHeaders...),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("auth rate limit config: trusted proxy/client IP settings: %w", err)
	}
	if err := validatePublicAuthRateLimitConfig(cfg); err != nil {
		return nil, nil, err
	}
	var limiter *security.Limiter
	backend := strings.ToLower(strings.TrimSpace(cfg.Backend))
	if backend == RateLimitBackendPostgres {
		limiter, err = security.NewPostgresLimiterFromDSN(cfg.PostgresDSN, security.PostgresLimiterConfig{
			MaxEntries: cfg.MaxEntries,
			EntryTTL:   cfg.EntryTTL,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("auth rate limit config: %w", err)
		}
	} else {
		limiter, err = security.NewLimiter(security.LimiterConfig{
			MaxEntries: cfg.MaxEntries,
			EntryTTL:   cfg.EntryTTL,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("auth rate limit config: %w", err)
		}
	}
	rules := publicAuthRateLimitRules()
	maxWindow := maxWindowForRules(rules)
	if maxWindow > 0 && cfg.EntryTTL < maxWindow {
		return nil, nil, fmt.Errorf("auth rate limit config: %s must be >= largest public auth route policy window %s (got %s)",
			EnvAuthRateLimitEntryTTL, maxWindow, cfg.EntryTTL)
	}
	metrics := security.NewMetrics()
	rl, err := security.NewRateLimit(security.RateLimitConfig{
		Limiter:     limiter,
		Rules:       rules,
		IPExtractor: extractor,
		Metrics:     metrics,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("auth rate limit config: %w", err)
	}
	return rl, metrics, nil
}

// NewPublicRateLimitMiddlewareWithMetrics constructs the standard net/http
// middleware and returns the shared in-memory rate-limit metrics recorder used
// by the middleware. A disabled config returns a no-op middleware together with
// a fresh non-nil metrics recorder whose snapshot is empty (zeros), so serving
// binaries can always expose a stable combined snapshot without nil checks.
// Invalid configuration fails closed with an error; construction performs no
// network or database I/O and errors never contain secrets.
func NewPublicRateLimitMiddlewareWithMetrics(cfg PublicAuthRateLimitConfig) (func(http.Handler) http.Handler, *security.Metrics, error) {
	if !cfg.Enabled {
		return noopRateLimitMiddleware(), security.NewMetrics(), nil
	}
	rl, metrics, err := buildPublicRateLimiter(cfg)
	if err != nil {
		return nil, nil, err
	}
	return rl.Middleware(), metrics, nil
}

// NewPublicRateLimitMiddleware constructs the standard net/http middleware for
// the resolved config. A disabled config returns a no-op middleware. Invalid
// configuration (non-positive bounds, EntryTTL below the largest preset
// window, invalid trusted proxy CIDRs, or trusted headers without trusted
// proxies) fails closed with an error. Construction performs no network or
// database I/O and errors never contain secrets.
func NewPublicRateLimitMiddleware(cfg PublicAuthRateLimitConfig) (func(http.Handler) http.Handler, error) {
	mw, _, err := NewPublicRateLimitMiddlewareWithMetrics(cfg)
	if err != nil {
		return nil, err
	}
	return mw, nil
}

// PublicRateLimitMiddleware resolves rate-limit configuration from lookup
// (env-only; unset keys use defaults) and returns the net/http middleware. It
// returns a no-op middleware when explicitly disabled and an error on any
// malformed configuration. Construction performs no network or database I/O.
func PublicRateLimitMiddleware(lookup func(string) (string, bool)) (func(http.Handler) http.Handler, error) {
	cfg, err := ResolvePublicAuthRateLimitConfig(lookup)
	if err != nil {
		return nil, err
	}
	return NewPublicRateLimitMiddleware(cfg)
}

// WrapPublicRateLimit resolves middleware from lookup and wraps next.
func WrapPublicRateLimit(next http.Handler, lookup func(string) (string, bool)) (http.Handler, error) {
	mw, err := PublicRateLimitMiddleware(lookup)
	if err != nil {
		return nil, err
	}
	return mw(next), nil
}
