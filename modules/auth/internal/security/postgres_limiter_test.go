package security

import (
	"context"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
)

func setupPostgresLimiterDB(t *testing.T) (string, *pgxpool.Pool) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)
	ddl, err := os.ReadFile("../../db/migrations/0004_runtime_durable_guards.up.sql")
	if err != nil {
		t.Fatalf("read runtime guards migration: %v", err)
	}
	if _, err := pool.Exec(context.Background(), string(ddl)); err != nil {
		t.Fatalf("apply runtime guards migration: %v", err)
	}
	return dsn, pool
}

func TestPostgresLimiterValidationAndSanitizedDSNError(t *testing.T) {
	ctx := context.Background()
	if _, err := NewPostgresLimiter(nil, PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour}); err == nil {
		t.Fatal("nil pool must fail")
	}
	_, pool := setupPostgresLimiterDB(t)
	if _, err := NewPostgresLimiter(pool, PostgresLimiterConfig{MaxEntries: 0, EntryTTL: time.Hour}); err == nil {
		t.Fatal("zero MaxEntries must fail")
	}
	if _, err := NewPostgresLimiter(pool, PostgresLimiterConfig{MaxEntries: 10, EntryTTL: 0}); err == nil {
		t.Fatal("zero EntryTTL must fail")
	}
	if _, err := NewPostgresLimiter(pool, PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour, Schema: "bad-schema"}); err == nil {
		t.Fatal("invalid schema must fail")
	}
	if _, err := NewPostgresLimiter(pool, PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour, OperationTimeout: -time.Second}); err == nil {
		t.Fatal("negative timeout must fail")
	}
	if _, err := NewPostgresLimiterFromDSN("", PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour}); err == nil {
		t.Fatal("empty DSN must fail")
	}
	_, err := NewPostgresLimiterFromDSN("postgres://user:supersecretpass@[bad", PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour})
	if err == nil {
		t.Fatal("malformed DSN must fail")
	}
	if strings.Contains(err.Error(), "supersecretpass") {
		t.Fatalf("DSN error leaked credentials: %v", err)
	}
	limiter, err := NewPostgresLimiter(pool, PostgresLimiterConfig{MaxEntries: 10, EntryTTL: time.Hour})
	if err != nil {
		t.Fatalf("new postgres limiter: %v", err)
	}
	if limiter.Size() != 0 || limiter.MaxEntries() != 10 || limiter.EntryTTL() != time.Hour {
		t.Fatalf("limiter metadata unexpected: size=%d max=%d ttl=%s", limiter.Size(), limiter.MaxEntries(), limiter.EntryTTL())
	}
	if err := limiter.Close(); err != nil {
		t.Fatalf("close external pool limiter must be no-op: %v", err)
	}
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("external pool must stay open after limiter close: %v", err)
	}
}

func TestPostgresLimiterTokenBucketSharedAcrossReplicas(t *testing.T) {
	_, pool := setupPostgresLimiterDB(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	cfg := PostgresLimiterConfig{MaxEntries: 100, EntryTTL: time.Hour, Clock: clock.Now}
	first, err := NewPostgresLimiter(pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewPostgresLimiter(pool, cfg)
	if err != nil {
		t.Fatal(err)
	}
	policy := Policy{Name: "oauth.token", Algorithm: AlgorithmTokenBucket, Limit: 10, Window: time.Minute, Burst: 3}
	key := "route=oauth.token|ip=203.0.113.9|"

	for i := 0; i < 3; i++ {
		limiter := first
		if i%2 == 1 {
			limiter = second
		}
		decision, err := limiter.AllowContext(ctx, key, policy)
		if err != nil {
			t.Fatalf("Allow[%d]: %v", i, err)
		}
		if !decision.Allowed || decision.Remaining != 2-i || decision.Policy != "oauth.token" ||
			decision.Limit != 10 || decision.Burst != 3 {
			t.Fatalf("Allow[%d] decision=%+v", i, decision)
		}
	}
	denied, err := first.AllowContext(ctx, key, policy)
	if err != nil {
		t.Fatalf("deny check: %v", err)
	}
	if denied.Allowed || denied.Remaining != 0 || denied.RetryAfter != 6*time.Second {
		t.Fatalf("4th must be denied with retry 6s, got %+v", denied)
	}
	// Shared state: the second replica sees the same refill timeline.
	clock.Advance(3 * time.Second)
	half, err := second.AllowContext(ctx, key, policy)
	if err != nil {
		t.Fatalf("partial check: %v", err)
	}
	if half.Allowed || half.RetryAfter > 3*time.Second || half.RetryAfter < 2900*time.Millisecond {
		t.Fatalf("half-token decision=%+v", half)
	}
	clock.Advance(3 * time.Second)
	refilled, err := second.AllowContext(ctx, key, policy)
	if err != nil {
		t.Fatalf("refill check: %v", err)
	}
	if !refilled.Allowed || refilled.Remaining != 0 {
		t.Fatalf("expected one refilled token, got %+v", refilled)
	}
	other, err := first.AllowContext(ctx, "route=oauth.token|ip=203.0.113.10|", policy)
	if err != nil {
		t.Fatalf("other key: %v", err)
	}
	if !other.Allowed || other.Remaining != 2 {
		t.Fatalf("other key independent burst decision=%+v", other)
	}

	// Policy change resets state deterministically rather than mixing limits.
	changed := policy
	changed.Burst = 1
	changed.Limit = 10
	resetDecision, err := first.AllowContext(ctx, key, changed)
	if err != nil || !resetDecision.Allowed || resetDecision.Remaining != 0 {
		t.Fatalf("policy change decision=%+v err=%v", resetDecision, err)
	}

	// Durable rows never store raw keys/IPs; only route and SHA-256 key hash.
	var route, keyHash, raw string
	if err := pool.QueryRow(ctx, `SELECT route, key_hash::text, (tenant_id::text || '|' || route || '|' || key_hash::text)
		FROM auth.rate_limit_buckets WHERE route = $1 AND key_hash = $2`, "oauth.token", hashRateLimitKey(key)).
		Scan(&route, &keyHash, &raw); err != nil {
		t.Fatalf("read bucket row: %v", err)
	}
	if route != "oauth.token" || len(keyHash) != 64 || strings.Contains(raw, "203.0.113.9") {
		t.Fatalf("bucket row stored unexpected data route=%q key_hash=%q raw=%q", route, keyHash, raw)
	}
	if keyHash != hashRateLimitKey(key) {
		t.Fatalf("stored key hash mismatch")
	}
}

func TestPostgresLimiterSlidingWindowConcurrentReplicasAtomic(t *testing.T) {
	_, pool := setupPostgresLimiterDB(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	cfg := PostgresLimiterConfig{MaxEntries: 100, EntryTTL: time.Hour, Clock: clock.Now}
	limiters := make([]*Limiter, 0, 4)
	for i := 0; i < 4; i++ {
		limiter, err := NewPostgresLimiter(pool, cfg)
		if err != nil {
			t.Fatal(err)
		}
		limiters = append(limiters, limiter)
	}
	policy := Policy{Name: "password_reset.request", Algorithm: AlgorithmSlidingWindow, Limit: 5, Window: time.Minute}
	const key = "route=password_reset.request|ip=203.0.113.50|"
	const workers = 40
	var allowed, denied atomic.Int32
	var wg sync.WaitGroup
	startGate := make(chan struct{})
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-startGate
			decision, err := limiters[i%len(limiters)].AllowContext(ctx, key, policy)
			if err != nil {
				errs <- err
				return
			}
			if decision.Allowed {
				allowed.Add(1)
			} else {
				denied.Add(1)
			}
		}(i)
	}
	close(startGate)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent allow: %v", err)
	}
	if allowed.Load() != 5 || denied.Load() != workers-5 {
		t.Fatalf("concurrent sliding window allowed=%d denied=%d want 5/%d", allowed.Load(), denied.Load(), workers-5)
	}

	// Sliding window expiry across replicas with deterministic clock.
	windowPolicy := Policy{Name: "password_reset.request", Algorithm: AlgorithmSlidingWindow, Limit: 2, Window: 10 * time.Second}
	key2 := "route=password_reset.request|ip=203.0.113.51|"
	if d, err := limiters[0].AllowContext(ctx, key2, windowPolicy); err != nil || !d.Allowed {
		t.Fatalf("window allow 1: %+v err=%v", d, err)
	}
	clock.Advance(time.Second)
	if d, err := limiters[1].AllowContext(ctx, key2, windowPolicy); err != nil || !d.Allowed {
		t.Fatalf("window allow 2: %+v err=%v", d, err)
	}
	clock.Advance(time.Second)
	if d, err := limiters[2].AllowContext(ctx, key2, windowPolicy); err != nil || d.Allowed || d.RetryAfter < time.Second {
		t.Fatalf("window deny 3: %+v err=%v", d, err)
	}
	clock.Advance(10 * time.Second)
	if d, err := limiters[3].AllowContext(ctx, key2, windowPolicy); err != nil || !d.Allowed {
		t.Fatalf("window allow after expiry: %+v err=%v", d, err)
	}
}

func TestPostgresLimiterTenantScopeAndTTLCleanup(t *testing.T) {
	_, pool := setupPostgresLimiterDB(t)
	ctx := context.Background()
	start := time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	limiter, err := NewPostgresLimiter(pool, PostgresLimiterConfig{
		MaxEntries: 100, EntryTTL: 30 * time.Second, Clock: clock.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	policy := Policy{Name: "hosted_login.session", Algorithm: AlgorithmSlidingWindow, Limit: 1, Window: 10 * time.Second}
	key := "route=hosted_login.session|ip=203.0.113.60|"
	tenantA := "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8b01"
	tenantB := "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8b02"
	ctxA := WithRateLimitTenant(ctx, tenantA)
	ctxB := WithRateLimitTenant(ctx, tenantB)
	if d, err := limiter.AllowContext(ctxA, key, policy); err != nil || !d.Allowed {
		t.Fatalf("tenant A first: %+v err=%v", d, err)
	}
	if d, err := limiter.AllowContext(ctxA, key, policy); err != nil || d.Allowed {
		t.Fatalf("tenant A second must deny: %+v err=%v", d, err)
	}
	if d, err := limiter.AllowContext(ctxB, key, policy); err != nil || !d.Allowed {
		t.Fatalf("tenant B independent bucket: %+v err=%v", d, err)
	}
	if _, err := limiter.AllowContext(WithRateLimitTenant(ctx, "not-a-uuid"), key, policy); err == nil {
		t.Fatal("invalid tenant scope must fail closed")
	}
	var tenantRows int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.rate_limit_buckets WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB).Scan(&tenantRows); err != nil || tenantRows != 2 {
		t.Fatalf("tenant bucket rows=%d err=%v want 2", tenantRows, err)
	}
	var unscopedRows int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.rate_limit_buckets WHERE tenant_id = '00000000-0000-0000-0000-000000000000'::uuid`).Scan(&unscopedRows); err != nil || unscopedRows != 0 {
		t.Fatalf("unscoped rows=%d err=%v want 0", unscopedRows, err)
	}

	// Explicit TTL cleanup removes buckets whose expires_at <= now. The most
	// recent tenant B check was at start; EntryTTL is 30s.
	clock.Advance(31 * time.Second)
	removed, err := limiter.EvictExpiredContext(ctx)
	if err != nil {
		t.Fatalf("evict expired: %v", err)
	}
	if removed != 2 {
		t.Fatalf("evicted=%d want 2", removed)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.rate_limit_buckets`).Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("remaining buckets=%d err=%v want 0", remaining, err)
	}
}

func TestPostgresLimiterFromDSNVerifiesReadyTable(t *testing.T) {
	dsn, pool := setupPostgresLimiterDB(t)
	cfg := PostgresLimiterConfig{
		MaxEntries: 100,
		EntryTTL:   time.Hour,
		Clock:      newFakeClock(time.Date(2026, 12, 17, 15, 0, 0, 0, time.UTC)).Now,
	}
	limiter, err := NewPostgresLimiterFromDSN(dsn, cfg)
	if err != nil {
		t.Fatalf("from DSN: %v", err)
	}
	policy := Policy{Name: "oauth.token", Limit: 2, Window: time.Minute, Burst: 1}
	if d, err := limiter.AllowContext(context.Background(), "key-dsn", policy); err != nil || !d.Allowed {
		t.Fatalf("from DSN allow: %+v err=%v", d, err)
	}
	if err := limiter.Close(); err != nil {
		t.Fatalf("close owned pool: %v", err)
	}

	// Missing table fails closed at construction.
	if _, err := pool.Exec(context.Background(), `DROP TABLE auth.rate_limit_buckets`); err != nil {
		t.Fatalf("drop bucket table: %v", err)
	}
	if _, err := NewPostgresLimiterFromDSN(dsn, cfg); err == nil {
		t.Fatal("missing bucket table must fail closed")
	} else if strings.Contains(err.Error(), "postgres://") {
		t.Fatalf("table readiness error leaked DSN: %v", err)
	}
}
