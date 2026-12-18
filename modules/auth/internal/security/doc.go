// Package security provides public auth security hardening primitives:
// rate limiting (in-memory default plus optional shared Postgres backend),
// trusted-proxy client IP extraction, PII-safe identifier hashing, route
// policy presets, and in-memory metrics.
//
// The package is deliberately isolated from the auth api and domain packages
// so it can be wired at the HTTP edge (or per-route) without import cycles.
// The default Limiter is purely in-memory; NewPostgresLimiter/
// NewPostgresLimiterFromDSN provide the optional multi-replica backend.
//
// # Relationship to durable login lockout
//
// The auth ceremony package records durable login_attempts rows and enforces
// account lockout semantics in the database. This package is a complementary
// pre-database abuse guard (per process, keyed by route/client dimensions). It
// does not replace, duplicate, or weaken DB-backed lockout: a request denied
// here never reaches the ceremony, and a request allowed here is still subject
// to ceremony lockout, attempt limits, and rate limits.
//
// # Limiter semantics
//
// Limiter is concurrency-safe, bounded, and clock-injectable. It supports:
//
//   - token_bucket: capacity = Burst (default Limit), refill = Limit tokens per
//     Window. Allows an immediate burst of Burst requests, then sustains Limit
//     requests per Window. Denied requests return RetryAfter until one token is
//     available.
//   - sliding_window: at most Limit requests in any rolling Window. Denied
//     requests return RetryAfter until the oldest recorded request ages out.
//
// The backing map never grows without bound: expired entries are purged on
// capacity pressure and periodically, and if still at MaxEntries the least
// recently seen entry is evicted. EntryTTL must be positive and should be at
// least the largest policy Window (NewRateLimit enforces EntryTTL >= Window so
// eviction never resets an active window).
//
// # Shared multi-replica backend
//
// Supplying a Backend (PostgresLimiterConfig via NewPostgresLimiter or
// NewPostgresLimiterFromDSN) stores one row per tenant/route/key-hash bucket in
// auth.rate_limit_buckets and performs each check in one transaction: insert
// if absent, SELECT ... FOR UPDATE the bucket row, apply the same token-bucket
// or sliding-window calculation as memory, then update state and expires_at.
// Concurrent replicas therefore serialize atomically on the bucket row.
// Raw keys/client IPs are never stored; key_hash is a domain-separated SHA-256
// digest and route is the bounded policy name. An optional tenant UUID may be
// attached via WithRateLimitTenant; unscoped public routes use the nil-UUID
// global partition. expires_at = last_seen + EntryTTL drives TTL cleanup:
// every 64th check per replica opportunistically deletes expired rows inside
// the check transaction, and ops/tests can call EvictExpiredContext for
// explicit bounded cleanup. Invalid config, missing table, or backend errors
// fail closed (middleware returns 503).
//
// # Client IP trust policy
//
// IPExtractor trusts forwarding headers only when the direct peer
// (RemoteAddr) is inside an explicitly configured TrustedProxies CIDR and the
// header is explicitly listed in TrustedHeaders. With no TrustedProxies,
// forwarding headers are ignored entirely and RemoteAddr is used. Configuring
// TrustedHeaders without TrustedProxies is a configuration error.
//
// # Middleware envelope
//
// RateLimit writes 429 Too Many Requests with a numeric Retry-After header
// and a JSON body using the auth error envelope conventions:
//
//   - default/nested: {"error":{"code":"rate_limit_exceeded","message":"Too many requests"}}
//   - oauth:          {"error":"rate_limit_exceeded","error_description":"Too many requests"}
//   - code:           {"error":"rate_limit_exceeded"}
//
// Responses never include raw rate-limit keys, client IPs, emails, secrets,
// or internal errors.
//
// # Wiring
//
// Typical wiring from the auth api/bootstrap layer (once approved by the
// owning worker):
//
//	extractor, err := security.NewIPExtractor(security.IPExtractorConfig{
//	    TrustedProxies: []string{"10.0.0.0/8"},
//	    TrustedHeaders: []string{"X-Forwarded-For"},
//	})
//	if err != nil { ... }
//	limiter, err := security.NewLimiter(security.LimiterConfig{
//	    MaxEntries: 20000,
//	    EntryTTL:   2 * time.Hour,
//	})
//	if err != nil { ... }
//	mw, err := security.NewRateLimit(security.RateLimitConfig{
//	    Limiter:      limiter,
//	    Rules:        security.PublicAuthRoutePolicies(),
//	    IPExtractor:  extractor,
//	    Metrics:      security.NewMetrics(),
//	})
//	if err != nil { ... }
//	handler = mw.Wrap(mux)
//
// See PublicAuthRoutePolicies for conservative per-route defaults.
package security
