package security

import (
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(t time.Time) *fakeClock { return &fakeClock{now: t} }

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Set(t time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = t
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestTokenBucketAllowDenyBurstRefillAndRetryAfter(t *testing.T) {
	start := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	limiter, err := NewLimiter(LimiterConfig{MaxEntries: 16, EntryTTL: time.Hour, Clock: clock.Now})
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	policy := Policy{Name: "oauth.token", Algorithm: AlgorithmTokenBucket, Limit: 10, Window: time.Minute, Burst: 3}

	for i := 0; i < 3; i++ {
		d, err := limiter.Allow("key-a", policy)
		if err != nil {
			t.Fatalf("Allow[%d]: %v", i, err)
		}
		if !d.Allowed {
			t.Fatalf("Allow[%d] denied unexpectedly: %+v", i, d)
		}
		if want := 2 - i; d.Remaining != want {
			t.Fatalf("Allow[%d] remaining = %d, want %d", i, d.Remaining, want)
		}
		if d.Burst != 3 || d.Limit != 10 || d.Policy != "oauth.token" {
			t.Fatalf("decision metadata unexpected: %+v", d)
		}
	}

	denied, err := limiter.Allow("key-a", policy)
	if err != nil {
		t.Fatalf("deny check: %v", err)
	}
	if denied.Allowed || denied.Remaining != 0 {
		t.Fatalf("4th request should be denied, got %+v", denied)
	}
	if denied.RetryAfter != 6*time.Second {
		t.Fatalf("RetryAfter = %s, want 6s (60s/10 tokens)", denied.RetryAfter)
	}

	// Refill partially: 3s grants 0.5 tokens, still denied with 3s left.
	clock.Advance(3 * time.Second)
	denied, err = limiter.Allow("key-a", policy)
	if err != nil {
		t.Fatalf("partial check: %v", err)
	}
	if denied.Allowed {
		t.Fatalf("expected denial at half token, got %+v", denied)
	}
	if denied.RetryAfter > 3*time.Second || denied.RetryAfter < 2900*time.Millisecond {
		t.Fatalf("RetryAfter = %s, want ~3s", denied.RetryAfter)
	}

	// Another 3s completes one token and allows exactly one request.
	clock.Advance(3 * time.Second)
	allowed, err := limiter.Allow("key-a", policy)
	if err != nil {
		t.Fatalf("refill check: %v", err)
	}
	if !allowed.Allowed || allowed.Remaining != 0 {
		t.Fatalf("expected token after full refill, got %+v", allowed)
	}
	// Different key has its own independent burst.
	other, err := limiter.Allow("key-b", policy)
	if err != nil {
		t.Fatalf("other key: %v", err)
	}
	if !other.Allowed || other.Remaining != 2 {
		t.Fatalf("other key should have full burst, got %+v", other)
	}
}

func TestSlidingWindowAllowDenyExpiry(t *testing.T) {
	start := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	limiter, err := NewLimiter(LimiterConfig{MaxEntries: 8, EntryTTL: time.Hour, Clock: clock.Now})
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	policy := Policy{Name: "reset", Algorithm: AlgorithmSlidingWindow, Limit: 2, Window: 10 * time.Second}

	if d, err := limiter.Allow("k", policy); err != nil || !d.Allowed {
		t.Fatalf("first allow: %+v err=%v", d, err)
	}
	clock.Advance(time.Second)
	if d, err := limiter.Allow("k", policy); err != nil || !d.Allowed {
		t.Fatalf("second allow: %+v err=%v", d, err)
	}
	d, err := limiter.Allow("k", policy)
	if err != nil {
		t.Fatalf("third check: %v", err)
	}
	if d.Allowed {
		t.Fatalf("third request should be denied: %+v", d)
	}
	if d.RetryAfter != 9*time.Second {
		t.Fatalf("RetryAfter = %s, want 9s until oldest expires", d.RetryAfter)
	}

	// At t=10s the first event ages out; one slot is free.
	clock.Advance(9 * time.Second)
	d, err = limiter.Allow("k", policy)
	if err != nil {
		t.Fatalf("after expiry: %v", err)
	}
	if !d.Allowed || d.Remaining != 0 {
		t.Fatalf("expected allow after oldest event expiry, got %+v", d)
	}
	// Still limited by the second event at t=1s (expires at t=11s).
	d, err = limiter.Allow("k", policy)
	if err != nil {
		t.Fatalf("limited check: %v", err)
	}
	if d.Allowed {
		t.Fatalf("expected deny while 2 events remain, got %+v", d)
	}
	if d.RetryAfter != time.Second {
		t.Fatalf("RetryAfter = %s, want 1s", d.RetryAfter)
	}
}

func TestLimiterEvictsExpiredAndBoundsMap(t *testing.T) {
	start := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	limiter, err := NewLimiter(LimiterConfig{MaxEntries: 2, EntryTTL: 5 * time.Second, Clock: clock.Now})
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	policy := Policy{Name: "evict", Limit: 5, Window: time.Minute, Burst: 5}

	if _, err := limiter.Allow("a", policy); err != nil {
		t.Fatal(err)
	}
	clock.Advance(time.Second)
	if _, err := limiter.Allow("b", policy); err != nil {
		t.Fatal(err)
	}
	if limiter.Size() != 2 {
		t.Fatalf("size = %d, want 2", limiter.Size())
	}
	clock.Advance(time.Second)
	if _, err := limiter.Allow("c", policy); err != nil {
		t.Fatal(err)
	}
	if limiter.Size() != 2 {
		t.Fatalf("size = %d, want bounded at 2", limiter.Size())
	}
	limiter.mu.Lock()
	_, hasA := limiter.entries["a"]
	_, hasB := limiter.entries["b"]
	_, hasC := limiter.entries["c"]
	limiter.mu.Unlock()
	if hasA || !hasB || !hasC {
		t.Fatalf("expected oldest key a evicted, got a=%v b=%v c=%v", hasA, hasB, hasC)
	}

	// Expired entries are purged before LRU eviction when room is needed.
	clock.Advance(6 * time.Second)
	if _, err := limiter.Allow("d", policy); err != nil {
		t.Fatal(err)
	}
	if limiter.Size() != 1 {
		t.Fatalf("size = %d, want 1 after TTL purge", limiter.Size())
	}
	if n := limiter.EvictExpired(); n != 0 {
		t.Fatalf("expected no further expired entries at same instant, got %d", n)
	}
	clock.Advance(5 * time.Second)
	if n := limiter.EvictExpired(); n != 1 || limiter.Size() != 0 {
		t.Fatalf("EvictExpired = %d size=%d, want 1/0", n, limiter.Size())
	}
}

func TestLimiterConcurrentAccess(t *testing.T) {
	start := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	clock := newFakeClock(start)
	policy := Policy{Name: "concurrent", Limit: 5, Window: time.Minute, Burst: 5}

	sharedLimiter, err := NewLimiter(LimiterConfig{MaxEntries: 64, EntryTTL: time.Hour, Clock: clock.Now})
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	denied := 0
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := sharedLimiter.Allow("shared", policy)
			if err != nil {
				t.Errorf("Allow: %v", err)
				return
			}
			mu.Lock()
			if d.Allowed {
				allowed++
			} else {
				denied++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()
	if allowed != 5 {
		t.Fatalf("allowed = %d, want exactly 5 (denied=%d)", allowed, denied)
	}
	if denied != 59 {
		t.Fatalf("denied = %d, want 59", denied)
	}

	// Unique keys beyond MaxEntries must remain bounded.
	bounded, err := NewLimiter(LimiterConfig{MaxEntries: 8, EntryTTL: time.Hour, Clock: clock.Now})
	if err != nil {
		t.Fatalf("NewLimiter bounded: %v", err)
	}
	var wg2 sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg2.Add(1)
		go func(i int) {
			defer wg2.Done()
			key := "unique-" + string(rune('A'+i%26)) + "-" + time.Duration(i).String()
			if _, err := bounded.Allow(key, policy); err != nil {
				t.Errorf("Allow unique: %v", err)
			}
		}(i)
	}
	wg2.Wait()
	if bounded.Size() > 8 {
		t.Fatalf("size = %d exceeds MaxEntries=8", bounded.Size())
	}
}

func TestLimiterConfigAndPolicyFailClosed(t *testing.T) {
	if _, err := NewLimiter(LimiterConfig{MaxEntries: 0, EntryTTL: time.Minute}); err == nil {
		t.Fatal("expected error for zero MaxEntries")
	}
	if _, err := NewLimiter(LimiterConfig{MaxEntries: 10, EntryTTL: 0}); err == nil {
		t.Fatal("expected error for zero EntryTTL")
	}
	limiter, err := NewLimiter(LimiterConfig{MaxEntries: 10, EntryTTL: time.Minute})
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	if _, err := limiter.Allow("", Policy{Name: "p", Limit: 1, Window: time.Minute}); err == nil {
		t.Fatal("expected error for empty key")
	}
	var nilLimiter *Limiter
	if _, err := nilLimiter.Allow("k", Policy{Name: "p", Limit: 1, Window: time.Minute}); err == nil {
		t.Fatal("expected error for nil limiter")
	}
	badPolicies := []Policy{
		{Name: "", Limit: 1, Window: time.Minute},
		{Name: "p", Algorithm: "bogus", Limit: 1, Window: time.Minute},
		{Name: "p", Limit: 0, Window: time.Minute},
		{Name: "p", Limit: 1, Window: 0},
		{Name: "p", Limit: 1, Window: time.Minute, Burst: -1},
		{Name: "p", Algorithm: AlgorithmSlidingWindow, Limit: 1, Window: time.Minute, Burst: 2},
		{Name: "bad name", Limit: 1, Window: time.Minute},
	}
	for i, p := range badPolicies {
		if err := p.Validate(); err == nil {
			t.Fatalf("bad policy[%d] %+v unexpectedly valid", i, p)
		}
		if _, err := limiter.Allow("k", p); err == nil {
			t.Fatalf("Allow accepted invalid policy[%d]: %+v", i, p)
		}
	}
	// Burst defaults to Limit when omitted.
	d, err := limiter.Allow("default-burst", Policy{Name: "p", Limit: 2, Window: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if !d.Allowed || d.Burst != 2 || d.Remaining != 1 {
		t.Fatalf("default burst decision = %+v", d)
	}
}
