package security

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"time"
)

// LimiterConfig configures the in-memory Limiter. Zero values fail closed:
// MaxEntries and EntryTTL must be explicitly positive. Clock defaults to
// time.Now when nil.
type LimiterConfig struct {
	// MaxEntries bounds the number of tracked keys. Required (> 0).
	MaxEntries int
	// EntryTTL is the idle lifetime of a key since its last check (allowed or
	// denied). Required (> 0). Should be at least the largest policy Window.
	EntryTTL time.Duration
	// Clock is the injectable time source. Nil uses time.Now.
	Clock Clock
}

const limiterSweepInterval = 64

// Limiter is a concurrency-safe rate limiter supporting token-bucket and
// sliding-window policies. By default it uses a bounded in-memory map; a
// shared Backend (for example the Postgres backend) can be injected for
// multi-replica deployments.
type Limiter struct {
	maxEntries int
	entryTTL   time.Duration
	clock      Clock
	backend    Backend

	mu      sync.Mutex
	entries map[string]*limitEntry
	ops     uint64
}

type limitEntry struct {
	algorithm Algorithm
	limit     int
	burst     int
	window    time.Duration

	// token bucket state
	tokens     float64
	lastRefill time.Time
	// sliding window state (oldest first), bounded by limit
	events []time.Time

	lastSeen time.Time
}

// Decision is the result of one rate-limit check.
type Decision struct {
	Allowed    bool
	Policy     string
	Limit      int
	Burst      int
	Remaining  int
	RetryAfter time.Duration
	ResetAt    time.Time
}

// NewLimiter validates cfg fail-closed and constructs a Limiter.
func NewLimiter(cfg LimiterConfig) (*Limiter, error) {
	if cfg.MaxEntries <= 0 {
		return nil, errors.New("security: limiter MaxEntries must be > 0")
	}
	if cfg.EntryTTL <= 0 {
		return nil, errors.New("security: limiter EntryTTL must be > 0")
	}
	clock := cfg.Clock
	if clock == nil {
		clock = systemClock
	}
	return &Limiter{
		maxEntries: cfg.MaxEntries,
		entryTTL:   cfg.EntryTTL,
		clock:      clock,
		entries:    make(map[string]*limitEntry),
	}, nil
}

// EntryTTL returns the configured idle TTL.
func (l *Limiter) EntryTTL() time.Duration {
	if l == nil {
		return 0
	}
	return l.entryTTL
}

// MaxEntries returns the configured key bound.
func (l *Limiter) MaxEntries() int {
	if l == nil {
		return 0
	}
	return l.maxEntries
}

// Now returns the limiter's current clock reading.
func (l *Limiter) Now() time.Time {
	if l == nil || l.clock == nil {
		return time.Now()
	}
	return l.clock()
}

// Size returns the number of tracked in-memory keys (for diagnostics and
// tests). Shared backends are database-bounded and return 0.
func (l *Limiter) Size() int {
	if l == nil || l.backend != nil {
		return 0
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.entries)
}

// EvictExpired removes entries idle for at least EntryTTL and returns the
// number removed. For a shared backend it uses a background context; callers
// needing cancellation/error handling should use EvictExpiredContext.
func (l *Limiter) EvictExpired() int {
	if l == nil {
		return 0
	}
	if l.backend != nil {
		removed, _ := l.EvictExpiredContext(context.Background())
		return removed
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.evictExpiredLocked(l.clock())
}

// EvictExpiredContext removes expired state through the configured backend
// and returns the number removed.
func (l *Limiter) EvictExpiredContext(ctx context.Context) (int, error) {
	if l == nil {
		return 0, errors.New("security: nil limiter")
	}
	if l.backend != nil {
		return l.backend.EvictExpired(ctx)
	}
	return l.EvictExpired(), nil
}

// Close releases backend resources (for example a Postgres connection pool).
// It is a no-op for the in-memory limiter and nil receivers.
func (l *Limiter) Close() error {
	if l == nil || l.backend == nil {
		return nil
	}
	if closer, ok := l.backend.(interface{ Close() error }); ok {
		return closer.Close()
	}
	return nil
}

// NewLimiterWithBackend validates cfg and constructs a Limiter using the
// supplied shared Backend. A nil backend behaves like NewLimiter (in-memory).
func NewLimiterWithBackend(cfg LimiterConfig, backend Backend) (*Limiter, error) {
	limiter, err := NewLimiter(cfg)
	if err != nil {
		return nil, err
	}
	limiter.backend = backend
	return limiter, nil
}

// Allow checks and consumes one unit for key under policy. Invalid policies
// return an error (fail closed) and do not mutate limiter state.
func (l *Limiter) Allow(key string, policy Policy) (Decision, error) {
	return l.AllowContext(context.Background(), key, policy)
}

// AllowContext is Allow with an explicit request context. The built-in
// in-memory limiter ignores ctx beyond cancellation-free compatibility; a
// shared backend (for example Postgres) uses it for query deadlines,
// cancellation, and optional tenant scoping via WithRateLimitTenant.
func (l *Limiter) AllowContext(ctx context.Context, key string, policy Policy) (Decision, error) {
	if l == nil {
		return Decision{}, errors.New("security: nil limiter")
	}
	if key == "" {
		return Decision{}, errors.New("security: rate-limit key is required")
	}
	if err := policy.Validate(); err != nil {
		return Decision{}, err
	}
	policy = policy.normalized()
	if l.backend != nil {
		return l.backend.Allow(ctx, key, policy)
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.clock()
	l.ops++

	entry, exists := l.entries[key]
	if exists && (entry.algorithm != policy.Algorithm || entry.limit != policy.Limit ||
		entry.burst != policy.Burst || entry.window != policy.Window) {
		// Policy changed underneath an existing key (configuration reload):
		// reset state deterministically rather than mixing algorithms.
		delete(l.entries, key)
		entry = nil
		exists = false
	}
	if !exists {
		l.makeRoomLocked(now)
		entry = &limitEntry{
			algorithm: policy.Algorithm,
			limit:     policy.Limit,
			burst:     policy.Burst,
			window:    policy.Window,
		}
		if policy.Algorithm == AlgorithmTokenBucket {
			entry.tokens = float64(policy.Burst)
			entry.lastRefill = now
		}
		l.entries[key] = entry
	}

	entry.lastSeen = now
	var decision Decision
	if policy.Algorithm == AlgorithmSlidingWindow {
		decision = allowSlidingWindow(entry, policy, now)
	} else {
		decision = allowTokenBucket(entry, policy, now)
	}
	decision.Policy = policy.Name
	decision.Limit = policy.Limit
	decision.Burst = policy.Burst
	l.sweepLocked(now)
	return decision, nil
}

func allowTokenBucket(entry *limitEntry, policy Policy, now time.Time) Decision {
	elapsed := now.Sub(entry.lastRefill)
	if elapsed < 0 {
		elapsed = 0
	}
	if elapsed > 0 {
		refill := elapsed.Seconds() * float64(policy.Limit) / policy.Window.Seconds()
		entry.tokens += refill
		if entry.tokens > float64(policy.Burst) {
			entry.tokens = float64(policy.Burst)
		}
		entry.lastRefill = now
	}
	if entry.tokens >= 1 {
		entry.tokens--
		remaining := int(math.Floor(entry.tokens))
		if remaining < 0 {
			remaining = 0
		}
		nextToken := time.Duration(0)
		if entry.tokens < float64(policy.Burst) {
			// Time until the bucket is full again (informational reset).
			missing := float64(policy.Burst) - entry.tokens
			nextToken = time.Duration(math.Ceil(missing * policy.Window.Seconds() / float64(policy.Limit) * float64(time.Second)))
		}
		return Decision{
			Allowed:    true,
			Remaining:  remaining,
			ResetAt:    now.Add(nextToken),
			RetryAfter: 0,
		}
	}
	// Denied: compute time until one token is available.
	needed := 1 - entry.tokens
	if needed < 0 {
		needed = 0
	}
	wait := time.Duration(math.Ceil(needed * policy.Window.Seconds() / float64(policy.Limit) * float64(time.Second)))
	if wait < time.Millisecond {
		wait = time.Millisecond
	}
	return Decision{
		Allowed:    false,
		Remaining:  0,
		RetryAfter: wait,
		ResetAt:    now.Add(wait),
	}
}

func allowSlidingWindow(entry *limitEntry, policy Policy, now time.Time) Decision {
	cutoff := now.Add(-policy.Window)
	// Prune timestamps that have aged out. Events are appended in clock order.
	pruned := entry.events[:0]
	for _, at := range entry.events {
		if at.After(cutoff) {
			pruned = append(pruned, at)
		}
	}
	entry.events = pruned
	if len(entry.events) >= policy.Limit {
		oldest := entry.events[0]
		wait := oldest.Add(policy.Window).Sub(now)
		if wait < time.Millisecond {
			wait = time.Millisecond
		}
		if wait > policy.Window {
			wait = policy.Window
		}
		return Decision{
			Allowed:    false,
			Remaining:  0,
			RetryAfter: wait,
			ResetAt:    now.Add(wait),
		}
	}
	entry.events = append(entry.events, now)
	remaining := policy.Limit - len(entry.events)
	if remaining < 0 {
		remaining = 0
	}
	resetAt := now
	if len(entry.events) > 0 {
		resetAt = entry.events[0].Add(policy.Window)
	}
	return Decision{
		Allowed:   true,
		Remaining: remaining,
		ResetAt:   resetAt,
	}
}

// makeRoomLocked guarantees room for one additional entry, using expiry first
// and least-recently-seen eviction second. Caller holds l.mu.
func (l *Limiter) makeRoomLocked(now time.Time) {
	if len(l.entries) < l.maxEntries {
		return
	}
	l.evictExpiredLocked(now)
	for len(l.entries) >= l.maxEntries {
		var oldestKey string
		var oldestSeen time.Time
		first := true
		for key, entry := range l.entries {
			if first || entry.lastSeen.Before(oldestSeen) {
				oldestKey = key
				oldestSeen = entry.lastSeen
				first = false
			}
		}
		if oldestKey == "" {
			break
		}
		delete(l.entries, oldestKey)
	}
}

func (l *Limiter) evictExpiredLocked(now time.Time) int {
	removed := 0
	for key, entry := range l.entries {
		idle := now.Sub(entry.lastSeen)
		if idle >= l.entryTTL {
			delete(l.entries, key)
			removed++
		}
	}
	return removed
}

// sweepLocked opportunistically purges expired entries without a background
// goroutine. Caller holds l.mu.
func (l *Limiter) sweepLocked(now time.Time) {
	if l.ops%limiterSweepInterval == 0 {
		l.evictExpiredLocked(now)
	}
}

// String formats a Policy for diagnostics without exposing per-key state.
func (p Policy) String() string {
	alg := p.Algorithm
	if alg == "" {
		alg = AlgorithmTokenBucket
	}
	burst := p.Burst
	if alg == AlgorithmTokenBucket && burst == 0 {
		burst = p.Limit
	}
	return fmt.Sprintf("%s(%s limit=%d window=%s burst=%d)", p.Name, alg, p.Limit, p.Window, burst)
}
