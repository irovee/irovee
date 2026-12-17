package main

import (
	"net/http"
	"os"

	mod_auth "github.com/irovee/irovee/modules/auth"
)

// resolveServePublicAuthRateLimitMiddleware resolves the OSS public auth
// rate-limit config env-over-file and builds its net/http middleware.
// Malformed config fails closed before the HTTP server is constructed.
func resolveServePublicAuthRateLimitMiddleware(file map[string]string) (func(http.Handler) http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	return resolveServePublicAuthRateLimitMiddlewareWithLookup(file, os.LookupEnv)
}

func resolveServePublicAuthRateLimitMiddlewareWithLookup(file map[string]string, lookup func(string) (string, bool)) (func(http.Handler) http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	cfg, err := mod_auth.PublicAuthRateLimitConfigFromLookup(file, lookup)
	if err != nil {
		return nil, cfg, err
	}
	mw, err := mod_auth.NewPublicRateLimitMiddleware(cfg)
	if err != nil {
		return nil, cfg, err
	}
	return mw, cfg, nil
}

// buildServeServerHandler wraps the final OSS serving handler in the public
// auth rate limiter. Nil middleware leaves the base handler untouched.
func buildServeServerHandler(base http.Handler, rateLimit func(http.Handler) http.Handler) http.Handler {
	if base == nil {
		base = http.NotFoundHandler()
	}
	if rateLimit == nil {
		return base
	}
	return rateLimit(base)
}

// buildServeServingHandler resolves rate limiting from config and builds the
// complete outer serving handler for boot wiring and startup tests without
// opening a listener.
func buildServeServingHandler(
	base http.Handler,
	file map[string]string,
	lookup func(string) (string, bool),
) (http.Handler, mod_auth.PublicAuthRateLimitConfig, error) {
	rateLimitMW, cfg, err := resolveServePublicAuthRateLimitMiddlewareWithLookup(file, lookup)
	if err != nil {
		return nil, cfg, err
	}
	return buildServeServerHandler(base, rateLimitMW), cfg, nil
}
