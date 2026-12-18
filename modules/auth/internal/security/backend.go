package security

import "context"

// Backend is the pluggable rate-limit state engine used by Limiter. The
// built-in in-memory limiter does not need a Backend; the Postgres backend
// implements this interface for multi-replica shared limiting. Implementations
// must be safe for concurrent use and fail closed with an error when their
// state cannot be read or updated atomically.
type Backend interface {
	// Allow atomically checks and consumes one unit for key under policy.
	Allow(ctx context.Context, key string, policy Policy) (Decision, error)
	// EvictExpired removes state idle for at least the configured EntryTTL.
	EvictExpired(ctx context.Context) (int, error)
}

type rateLimitTenantContextKey struct{}

// WithRateLimitTenant attaches an optional tenant UUID scope to ctx for
// shared rate-limit backends. The tenant ID is a partition key for the bucket
// table; it is validated fail-closed by the Postgres backend. Callers must
// only supply tenant IDs derived from authenticated server-side context.
func WithRateLimitTenant(ctx context.Context, tenantID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, rateLimitTenantContextKey{}, tenantID)
}

// RateLimitTenantFromContext returns the tenant scope attached by
// WithRateLimitTenant, or "" for unscoped/public routes.
func RateLimitTenantFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	tenant, _ := ctx.Value(rateLimitTenantContextKey{}).(string)
	return tenant
}
