package main

import (
	"net/http"
	"os"

	mod_auth "github.com/irovee/irovee/modules/auth"
)

// serveRateLimitRuntime bundles the public auth rate-limit middleware with
// the shared in-memory metrics recorder so the status metrics endpoint observes
// the exact counters incremented by the middleware.
type serveRateLimitRuntime struct {
	Middleware func(http.Handler) http.Handler
	Metrics    *mod_auth.PublicRateLimitMetrics
	Config     mod_auth.PublicAuthRateLimitConfig
}

// resolveServePublicAuthRateLimitMiddleware resolves the OSS public auth
// rate-limit config env-over-file and builds its net/http middleware.
// Malformed config fails closed before the HTTP server is constructed.
func resolveServePublicAuthRateLimitMiddleware(file map[string]string) (func(http.Handler) http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	return resolveServePublicAuthRateLimitMiddlewareWithLookup(file, os.LookupEnv)
}

func resolveServePublicAuthRateLimitMiddlewareWithLookup(file map[string]string, lookup func(string) (string, bool)) (func(http.Handler) http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	runtime, err := resolveServePublicAuthRateLimitRuntimeWithLookup(file, lookup)
	if err != nil {
		return nil, runtime.Config, err
	}
	return runtime.Middleware, runtime.Config, nil
}

func resolveServePublicAuthRateLimitRuntimeWithLookup(file map[string]string, lookup func(string) (string, bool)) (serveRateLimitRuntime, error) {
	cfg, err := mod_auth.PublicAuthRateLimitConfigFromLookup(file, lookup)
	if err != nil {
		return serveRateLimitRuntime{}, err
	}
	mw, metrics, err := mod_auth.NewPublicRateLimitMiddlewareWithMetrics(cfg)
	if err != nil {
		return serveRateLimitRuntime{Config: cfg}, err
	}
	return serveRateLimitRuntime{Middleware: mw, Metrics: metrics, Config: cfg}, nil
}

// buildServeServerHandler wraps the final OSS serving handler in the public
// auth rate limiter. Nil middleware leaves the base handler untouched.
func buildServeServerHandler(base http.Handler, rateLimit func(http.Handler) http.Handler) http.Handler {
	return buildServeServerHandlerWithStatusMetrics(base, rateLimit, nil, statusMetricsConfig{})
}

func buildServeServerHandlerWithStatusMetrics(
	base http.Handler,
	rateLimit func(http.Handler) http.Handler,
	rateMetrics *mod_auth.PublicRateLimitMetrics,
	statusCfg statusMetricsConfig,
) http.Handler {
	if base == nil {
		base = http.NotFoundHandler()
	}
	base = statusMetricsMiddleware(base, statusCfg, rateMetrics)
	if rateLimit == nil {
		return base
	}
	return rateLimit(base)
}

// buildServeServingHandler resolves rate limiting and the opt-in status
// metrics endpoint from config and builds the complete outer serving handler
// for boot wiring and startup tests without opening a listener.
func buildServeServingHandler(
	base http.Handler,
	file map[string]string,
	lookup func(string) (string, bool),
) (http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	runtime, err := resolveServePublicAuthRateLimitRuntimeWithLookup(file, lookup)
	if err != nil {
		return nil, runtime.Config, err
	}
	statusCfg, err := resolveStatusMetricsConfig(file, lookup)
	if err != nil {
		return nil, runtime.Config, err
	}
	return buildServeServerHandlerWithStatusMetrics(base, runtime.Middleware, runtime.Metrics, statusCfg), runtime.Config, nil
}
