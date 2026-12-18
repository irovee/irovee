package security

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// DefaultPostgresLimiterSchema owns the shared rate-limit bucket table.
	DefaultPostgresLimiterSchema  = "auth"
	postgresLimiterTableName      = "rate_limit_buckets"
	defaultPostgresLimiterTimeout = 5 * time.Second
	unscopedTenantUUID            = "00000000-0000-0000-0000-000000000000"
)

var (
	postgresSchemaPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]{0,62}$`)
	postgresUUIDPattern   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// PostgresLimiterConfig configures the shared Postgres-backed rate limiter.
// MaxEntries and EntryTTL are validated fail-closed like the in-memory
// limiter; EntryTTL is also the bucket row expires_at idle lifetime. Schema
// defaults to "auth" and must match the migration that created
// rate_limit_buckets. OperationTimeout bounds each database attempt (default
// 5s).
type PostgresLimiterConfig struct {
	MaxEntries       int
	EntryTTL         time.Duration
	Clock            Clock
	Schema           string
	OperationTimeout time.Duration
}

type postgresLimiterBackend struct {
	pool     *pgxpool.Pool
	table    string
	entryTTL time.Duration
	clock    Clock
	timeout  time.Duration
	ownsPool bool
	ops      atomic.Uint64
}

// NewPostgresLimiter constructs a shared Limiter using an existing pool. It
// performs no database I/O; callers should apply the versioned Auth migration
// first. The caller retains ownership of pool.
func NewPostgresLimiter(pool *pgxpool.Pool, cfg PostgresLimiterConfig) (*Limiter, error) {
	limiter, backend, err := newPostgresLimiterBackend(pool, cfg, false)
	if err != nil {
		return nil, err
	}
	limiter.backend = backend
	return limiter, nil
}

// NewPostgresLimiterFromDSN opens a dedicated pool, verifies connectivity and
// that the bucket table is reachable, and returns a shared Limiter that owns
// and closes the pool via Limiter.Close. Parse/ping errors are sanitized so
// database credentials never appear in returned errors.
func NewPostgresLimiterFromDSN(dsn string, cfg PostgresLimiterConfig) (*Limiter, error) {
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return nil, errors.New("security: postgres rate-limit DSN is required")
	}
	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, errors.New("security: postgres rate-limit connection settings are invalid")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return nil, errors.New("security: postgres rate-limit connection pool could not be created")
	}
	limiter, backend, err := newPostgresLimiterBackend(pool, cfg, true)
	if err != nil {
		pool.Close()
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), backend.timeout)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("security: postgres rate-limit backend is unreachable: %w", err)
	}
	if _, err := pool.Exec(ctx, "SELECT 1 FROM "+backend.table+" LIMIT 0"); err != nil {
		pool.Close()
		return nil, fmt.Errorf("security: postgres rate-limit table %s is not ready: %w", backend.table, err)
	}
	limiter.backend = backend
	return limiter, nil
}

func newPostgresLimiterBackend(pool *pgxpool.Pool, cfg PostgresLimiterConfig, ownsPool bool) (*Limiter, *postgresLimiterBackend, error) {
	if pool == nil {
		return nil, nil, errors.New("security: postgres limiter requires a database pool")
	}
	if cfg.OperationTimeout < 0 {
		return nil, nil, errors.New("security: postgres limiter OperationTimeout must not be negative")
	}
	schema := strings.TrimSpace(cfg.Schema)
	if schema == "" {
		schema = DefaultPostgresLimiterSchema
	}
	if !postgresSchemaPattern.MatchString(schema) {
		return nil, nil, fmt.Errorf("security: invalid postgres limiter schema %q", schema)
	}
	limiter, err := NewLimiter(LimiterConfig{
		MaxEntries: cfg.MaxEntries,
		EntryTTL:   cfg.EntryTTL,
		Clock:      cfg.Clock,
	})
	if err != nil {
		return nil, nil, err
	}
	timeout := cfg.OperationTimeout
	if timeout == 0 {
		timeout = defaultPostgresLimiterTimeout
	}
	backend := &postgresLimiterBackend{
		pool:     pool,
		table:    schema + "." + postgresLimiterTableName,
		entryTTL: cfg.EntryTTL,
		clock:    cfg.Clock,
		timeout:  timeout,
		ownsPool: ownsPool,
	}
	if backend.clock == nil {
		backend.clock = systemClock
	}
	return limiter, backend, nil
}

func hashRateLimitKey(key string) string {
	sum := sha256.Sum256([]byte("irovee.auth.ratelimit.shared\x00" + key))
	return hex.EncodeToString(sum[:])
}

func (b *postgresLimiterBackend) Close() error {
	if b == nil || !b.ownsPool || b.pool == nil {
		return nil
	}
	b.pool.Close()
	return nil
}

func (b *postgresLimiterBackend) Allow(ctx context.Context, key string, policy Policy) (Decision, error) {
	if b == nil || b.pool == nil {
		return Decision{}, errors.New("security: postgres limiter backend is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if key == "" {
		return Decision{}, errors.New("security: rate-limit key is required")
	}
	if err := policy.Validate(); err != nil {
		return Decision{}, err
	}
	policy = policy.normalized()
	if policy.Window < time.Microsecond {
		return Decision{}, errors.New("security: shared rate-limit window must be >= 1us")
	}
	tenantID := strings.TrimSpace(RateLimitTenantFromContext(ctx))
	tenantUUID := unscopedTenantUUID
	if tenantID != "" {
		if !postgresUUIDPattern.MatchString(tenantID) {
			return Decision{}, errors.New("security: rate-limit tenant scope must be a uuid")
		}
		tenantUUID = tenantID
	}
	now := b.clock().UTC().Truncate(time.Microsecond)
	ctx, cancel, err := b.withTimeout(ctx)
	if err != nil {
		return Decision{}, err
	}
	defer cancel()

	route := policy.Name
	keyHash := hashRateLimitKey(key)
	sweep := b.ops.Add(1)%limiterSweepInterval == 0
	decision, err := b.allowTx(ctx, tenantUUID, route, keyHash, policy, now, sweep)
	if err != nil {
		return Decision{}, err
	}
	decision.Policy = policy.Name
	decision.Limit = policy.Limit
	decision.Burst = policy.Burst
	return decision, nil
}

func (b *postgresLimiterBackend) withTimeout(ctx context.Context) (context.Context, context.CancelFunc, error) {
	if err := ctx.Err(); err != nil {
		return ctx, nil, err
	}
	deadline, ok := ctx.Deadline()
	if ok {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return ctx, nil, context.DeadlineExceeded
		}
		if remaining <= b.timeout {
			return ctx, func() {}, nil
		}
	}
	child, cancel := context.WithTimeout(ctx, b.timeout)
	return child, cancel, nil
}

func freshPostgresEntry(policy Policy, now time.Time) limitEntry {
	entry := limitEntry{
		algorithm:  policy.Algorithm,
		limit:      policy.Limit,
		burst:      policy.Burst,
		window:     policy.Window,
		events:     []time.Time{},
		lastRefill: now,
		lastSeen:   now,
	}
	if policy.Algorithm == AlgorithmTokenBucket {
		entry.tokens = float64(policy.Burst)
	}
	return entry
}

func (b *postgresLimiterBackend) allowTx(ctx context.Context, tenantUUID, route, keyHash string, policy Policy, now time.Time, sweep bool) (Decision, error) {
	tx, err := b.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Decision{}, fmt.Errorf("security: shared rate-limit begin: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	windowMicros := policy.Window.Microseconds()
	expiresAt := now.Add(b.entryTTL)
	fresh := freshPostgresEntry(policy, now)

	// Insert the initial row if absent. Concurrent inserts serialize on the
	// primary key; the loser inserts zero rows and then locks the winner's row.
	var insertedMarker int
	err = tx.QueryRow(ctx, `INSERT INTO `+b.table+`
		(tenant_id, route, key_hash, algorithm, limit_value, burst, window_micros,
		 tokens, last_refill, events, last_seen, expires_at, updated_at)
		VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9, '{}'::timestamptz[], $9, $10, $9)
		ON CONFLICT (tenant_id, route, key_hash) DO NOTHING
		RETURNING 1`,
		tenantUUID, route, keyHash, string(policy.Algorithm), policy.Limit, policy.Burst,
		windowMicros, fresh.tokens, now, expiresAt).Scan(&insertedMarker)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Decision{}, fmt.Errorf("security: shared rate-limit insert bucket: %w", err)
	}
	inserted := err == nil

	entry := fresh
	if !inserted {
		var (
			algorithm   string
			limitValue  int
			burst       int
			windowValue int64
			tokens      float64
			lastRefill  time.Time
			events      []time.Time
			lastSeen    time.Time
		)
		if err := tx.QueryRow(ctx, `SELECT algorithm, limit_value, burst, window_micros,
			tokens, last_refill, events, last_seen
			FROM `+b.table+`
			WHERE tenant_id = $1::uuid AND route = $2 AND key_hash = $3
			FOR UPDATE`, tenantUUID, route, keyHash).
			Scan(&algorithm, &limitValue, &burst, &windowValue, &tokens, &lastRefill, &events, &lastSeen); err != nil {
			return Decision{}, fmt.Errorf("security: shared rate-limit lock bucket: %w", err)
		}
		entry = limitEntry{
			algorithm:  Algorithm(algorithm),
			limit:      limitValue,
			burst:      burst,
			window:     time.Duration(windowValue) * time.Microsecond,
			tokens:     tokens,
			lastRefill: lastRefill,
			events:     events,
			lastSeen:   lastSeen,
		}
		if entry.algorithm != policy.Algorithm || entry.limit != policy.Limit ||
			entry.burst != policy.Burst || entry.window != policy.Window {
			// Policy changed underneath an existing key: reset deterministically
			// rather than mixing algorithms or stale state.
			entry = fresh
		}
	}
	if entry.events == nil {
		entry.events = []time.Time{}
	}
	entry.lastSeen = now

	var decision Decision
	if policy.Algorithm == AlgorithmSlidingWindow {
		decision = allowSlidingWindow(&entry, policy, now)
	} else {
		decision = allowTokenBucket(&entry, policy, now)
	}

	if _, err := tx.Exec(ctx, `UPDATE `+b.table+`
		SET algorithm = $4,
		    limit_value = $5,
		    burst = $6,
		    window_micros = $7,
		    tokens = $8,
		    last_refill = $9,
		    events = $10,
		    last_seen = $11,
		    expires_at = $12,
		    updated_at = $11
		WHERE tenant_id = $1::uuid AND route = $2 AND key_hash = $3`,
		tenantUUID, route, keyHash, string(policy.Algorithm), policy.Limit, policy.Burst,
		windowMicros, entry.tokens, entry.lastRefill, entry.events, now, expiresAt); err != nil {
		return Decision{}, fmt.Errorf("security: shared rate-limit update bucket: %w", err)
	}
	if sweep {
		if _, err := tx.Exec(ctx, `DELETE FROM `+b.table+` WHERE expires_at <= $1`, now); err != nil {
			return Decision{}, fmt.Errorf("security: shared rate-limit cleanup: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return Decision{}, fmt.Errorf("security: shared rate-limit commit: %w", err)
	}
	return decision, nil
}

func (b *postgresLimiterBackend) EvictExpired(ctx context.Context) (int, error) {
	if b == nil || b.pool == nil {
		return 0, errors.New("security: postgres limiter backend is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	now := b.clock().UTC().Truncate(time.Microsecond)
	ctx, cancel, err := b.withTimeout(ctx)
	if err != nil {
		return 0, err
	}
	defer cancel()
	tag, err := b.pool.Exec(ctx, `DELETE FROM `+b.table+` WHERE expires_at <= $1`, now)
	if err != nil {
		return 0, fmt.Errorf("security: shared rate-limit cleanup: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

var (
	_ Backend = (*postgresLimiterBackend)(nil)
)
