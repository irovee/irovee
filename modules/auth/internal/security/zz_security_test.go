package security

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type zzClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *zzClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *zzClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func zzMustLimiter(t *testing.T, cfg LimiterConfig) *Limiter {
	t.Helper()
	limiter, err := NewLimiter(cfg)
	if err != nil {
		t.Fatalf("NewLimiter: %v", err)
	}
	return limiter
}

func TestZZLimiterAdversarialKeysEvictionAndConcurrency(t *testing.T) {
	start := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	clock := &zzClock{now: start}
	limiter := zzMustLimiter(t, LimiterConfig{MaxEntries: 4, EntryTTL: 3 * time.Minute, Clock: clock.Now})
	policy := Policy{Name: "zz.adversarial", Limit: 2, Window: time.Minute, Burst: 2}

	if _, err := limiter.Allow("", policy); err == nil {
		t.Fatal("empty rate-limit key must fail closed")
	}
	if limiter.Size() != 0 {
		t.Fatalf("empty key mutated limiter size = %d", limiter.Size())
	}

	adversarial := []string{
		"a\x00b",
		"line\r\nbreak",
		"route=oauth.token|ip=1.2.3.4",
		"\"quoted\"",
		"   leading-and-trailing   ",
		"ключ-unicode-🔑",
		strings.Repeat("k", 32<<10),
		"client_id\x00" + strings.Repeat("x", 1024),
	}
	for _, key := range adversarial {
		for i := 0; i < 3; i++ {
			d, err := limiter.Allow(key, policy)
			if err != nil {
				t.Fatalf("Allow adversarial key: %v", err)
			}
			if limiter.Size() > 4 {
				t.Fatalf("limiter size = %d exceeds MaxEntries=4", limiter.Size())
			}
			if i < 2 && !d.Allowed {
				t.Fatalf("burst request %d unexpectedly denied", i)
			}
			if i == 2 && d.Allowed {
				t.Fatalf("third request unexpectedly allowed")
			}
		}
	}

	// Unique adversarial keys far beyond MaxEntries keep the map bounded.
	for i := 0; i < 256; i++ {
		key := fmt.Sprintf("unique\x00%d|%s", i, strings.Repeat("z", i%64))
		if _, err := limiter.Allow(key, policy); err != nil {
			t.Fatalf("Allow unique key %d: %v", i, err)
		}
		if limiter.Size() > 4 {
			t.Fatalf("limiter size = %d exceeds MaxEntries=4 after key %d", limiter.Size(), i)
		}
	}

	// Sliding-window event slices remain bounded by the policy limit even
	// under repeated denied requests.
	slidingLimiter := zzMustLimiter(t, LimiterConfig{MaxEntries: 4, EntryTTL: time.Hour, Clock: clock.Now})
	slidingPolicy := Policy{Name: "zz.sliding", Algorithm: AlgorithmSlidingWindow, Limit: 3, Window: time.Minute}
	for i := 0; i < 64; i++ {
		d, err := slidingLimiter.Allow("sliding-key", slidingPolicy)
		if err != nil {
			t.Fatalf("sliding Allow[%d]: %v", i, err)
		}
		if i < 3 && !d.Allowed {
			t.Fatalf("sliding request %d unexpectedly denied", i)
		}
		if i >= 3 && d.Allowed {
			t.Fatalf("sliding request %d unexpectedly allowed", i)
		}
	}
	slidingLimiter.mu.Lock()
	events := len(slidingLimiter.entries["sliding-key"].events)
	slidingLimiter.mu.Unlock()
	if events > slidingPolicy.Limit {
		t.Fatalf("sliding window retained %d events, limit %d", events, slidingPolicy.Limit)
	}

	// Concurrent same-key access admits exactly Burst requests.
	shared := zzMustLimiter(t, LimiterConfig{MaxEntries: 16, EntryTTL: time.Hour, Clock: clock.Now})
	sharePolicy := Policy{Name: "zz.concurrent", Limit: 100, Window: time.Minute, Burst: 8}
	const goroutines = 64
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed, denied := 0, 0
	errs := make(chan error, goroutines)
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			d, err := shared.Allow("same-key", sharePolicy)
			if err != nil {
				errs <- err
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
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent Allow: %v", err)
	}
	if allowed != 8 || denied != goroutines-8 {
		t.Fatalf("concurrent allowed=%d denied=%d, want 8/%d", allowed, denied, goroutines-8)
	}

	// Concurrent unique keys plus eviction/size observers must stay bounded
	// and race-free.
	bounded := zzMustLimiter(t, LimiterConfig{MaxEntries: 12, EntryTTL: time.Hour, Clock: clock.Now})
	var workersWG, observerWG sync.WaitGroup
	stopObserver := make(chan struct{})
	observerWG.Add(1)
	go func() {
		defer observerWG.Done()
		for {
			select {
			case <-stopObserver:
				return
			default:
				_ = bounded.EvictExpired()
				_ = bounded.Size()
			}
		}
	}()
	for i := 0; i < 64; i++ {
		workersWG.Add(1)
		go func(i int) {
			defer workersWG.Done()
			for j := 0; j < 16; j++ {
				if _, err := bounded.Allow(fmt.Sprintf("k-%d-%d", i, j), sharePolicy); err != nil {
					t.Errorf("bounded Allow: %v", err)
					return
				}
			}
		}(i)
	}
	workersWG.Wait()
	close(stopObserver)
	observerWG.Wait()
	if bounded.Size() > 12 {
		t.Fatalf("bounded limiter size = %d exceeds MaxEntries=12", bounded.Size())
	}
}

func TestZZIPExtractorMalformedHeadersAndTrustPolicy(t *testing.T) {
	strict, err := NewIPExtractor(IPExtractorConfig{})
	if err != nil {
		t.Fatalf("strict extractor: %v", err)
	}
	if addr, ok := strict.Extract(nil); ok || addr.IsValid() {
		t.Fatalf("nil request must fail closed, got %v %v", addr, ok)
	}
	if got := strict.String(nil); got != "unknown" {
		t.Fatalf("nil request string = %q, want unknown", got)
	}

	trusted, err := NewIPExtractor(IPExtractorConfig{
		TrustedProxies: []string{"10.0.0.0/8"},
		TrustedHeaders: []string{"X-Forwarded-For", "X-Real-IP"},
	})
	if err != nil {
		t.Fatalf("trusted extractor: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.5:1234"
	req.Header.Set("X-Forwarded-For", "198.51.100.9")
	req.Header.Set("X-Real-IP", "198.51.100.10")
	if got := strict.String(req); got != "203.0.113.5" {
		t.Fatalf("strict extractor trusted forwarding header: %q", got)
	}
	if got := trusted.String(req); got != "203.0.113.5" {
		t.Fatalf("untrusted peer used forwarding header: %q", got)
	}

	malformed := []struct {
		name   string
		remote string
		xff    string
		xri    string
	}{
		{"empty", "", "", ""},
		{"garbage peer", "not-an-ip", "203.0.113.1", ""},
		{"garbage xff", "10.1.2.3:443", "not-an-ip", ""},
		{"empty xff hops", "10.1.2.3:443", ", , ,", ""},
		{"mixed malformed chain", "10.1.2.3:443", "198.51.100.7, garbage", ""},
		{"newline header", "10.1.2.3:443", "203.0.113.8\nX-Fake: 1", ""},
		{"nul header", "10.1.2.3:443", "203.0.113.8\x00", ""},
		{"bracket junk", "10.1.2.3:443", "[not-ip]:443", ""},
		{"port junk", "10.1.2.3:443", "203.0.113.8:bad", ""},
		{"malformed xri", "10.1.2.3:443", "", "garbage"},
		{"huge chain", "10.1.2.3:443", strings.Repeat("203.0.113.1, ", 500) + "203.0.113.9", ""},
		{"wildcard header", "10.1.2.3:443", "*", "*"},
		{"zone ipv6", "10.1.2.3:443", "fe80::1%en0", ""},
		{"quoted ip", "10.1.2.3:443", "\"203.0.113.10\"", ""},
	}
	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.RemoteAddr = tc.remote
			r.Header.Set("X-Forwarded-For", tc.xff)
			r.Header.Set("X-Real-IP", tc.xri)
			for label, extractor := range map[string]*IPExtractor{"strict": strict, "trusted": trusted} {
				addr, ok := extractor.Extract(r)
				if ok && !addr.IsValid() {
					t.Fatalf("%s: Extract returned ok with invalid addr %v", label, addr)
				}
				got := extractor.String(r)
				if strings.ContainsAny(got, "\r\n\x00") {
					t.Fatalf("%s: extractor produced control chars: %q", label, got)
				}
			}
			if got := strict.String(r); got != "unknown" && got != "10.1.2.3" &&
				got != "203.0.113.5" && !strings.HasPrefix(got, "10.") && got == tc.xff {
				t.Fatalf("strict extractor reflected forwarding header: %q", got)
			}
		})
	}

	// Valid trusted chain still resolves right-to-left to an untrusted hop.
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.1.2.3:443"
	r.Header.Set("X-Forwarded-For", "203.0.113.1, 198.51.100.7, 10.2.3.4")
	if got := trusted.String(r); got != "198.51.100.7" {
		t.Fatalf("trusted chain = %q, want rightmost untrusted hop", got)
	}
}

func TestZZHashIdentifierBoundsAndDoesNotLeakInput(t *testing.T) {
	values := []string{"", "  User@Example.test ", strings.Repeat("a", 16<<10), "\x00\xff"}
	for _, value := range values {
		for _, secret := range [][]byte{nil, []byte{}, []byte("secret")} {
			got := HashIdentifier(secret, value)
			if len(got) != 64 {
				t.Fatalf("hash length = %d, want 64", len(got))
			}
			if strings.Contains(got, "@") {
				t.Fatalf("hash leaked raw identifier: %q", got)
			}
		}
	}
}

func TestZZRateLimitMetricsCardinalityAndNoPIILeak(t *testing.T) {
	start := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	clock := &zzClock{now: start}
	limiter := zzMustLimiter(t, LimiterConfig{MaxEntries: 32, EntryTTL: time.Hour, Clock: clock.Now})
	metrics := NewMetrics()
	mw, err := NewRateLimit(RateLimitConfig{
		Limiter:    limiter,
		Rules:      PublicAuthRoutePolicies(),
		Metrics:    metrics,
		HashSecret: []byte("zz-metrics-secret"),
		AccountIdentifierExtractor: func(r *http.Request) string {
			return r.Header.Get("X-Test-Email")
		},
	})
	if err != nil {
		t.Fatalf("NewRateLimit: %v", err)
	}
	handler := mw.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))

	const total = 180
	const burstPhase = 120
	allowedCount := 0
	for i := 0; i < total; i++ {
		email := fmt.Sprintf("load-user-%d@example.test", i)
		// Phase one (120 requests over 16 IPs) exercises allowed + 429
		// counters. Phase two (60 unique IPs) proves the limiter map remains
		// bounded even with many distinct keys.
		ip := fmt.Sprintf("198.51.100.%d", (i%16)+1)
		if i >= burstPhase {
			ip = fmt.Sprintf("203.0.113.%d", i-burstPhase+1)
		}
		req := httptest.NewRequest(http.MethodPost,
			fmt.Sprintf("/v1/password-resets/request-for-host?email=%s&probe=%d", email, i), nil)
		req.RemoteAddr = ip + ":1234"
		req.Header.Set("Host", fmt.Sprintf("tenant-%d.example.test", i))
		req.Header.Set("X-Forwarded-For", "203.0.113.200")
		req.Header.Set("X-Test-Email", email)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("request %d status = %d body=%s", i, rec.Code, rec.Body.String())
		}
		if rec.Code == http.StatusOK {
			allowedCount++
		}
		if body := rec.Body.String(); strings.Contains(body, email) || strings.Contains(body, ip) || strings.Contains(body, "203.0.113.200") {
			t.Fatalf("response %d leaked request PII: %s", i, body)
		}
	}
	if allowedCount != 92 {
		t.Fatalf("allowed count = %d, want 92 (32 in burst phase + 60 phase-two single requests)", allowedCount)
	}
	if limiter.Size() > 32 {
		t.Fatalf("limiter size = %d exceeds MaxEntries=32", limiter.Size())
	}
	snap := metrics.Snapshot()
	if len(snap.Routes) != 1 {
		t.Fatalf("metrics route cardinality = %d, want 1: %+v", len(snap.Routes), snap.Routes)
	}
	counters, ok := snap.Routes["password_reset.request"]
	if !ok {
		t.Fatalf("missing expected route metrics: %+v", snap.Routes)
	}
	if snap.TotalRequests != total || counters.Requests != total {
		t.Fatalf("request totals = total:%d route:%d, want %d", snap.TotalRequests, counters.Requests, total)
	}
	if counters.Limited == 0 || snap.TotalLimited != counters.Limited {
		t.Fatalf("limited counters unexpected: %+v", snap)
	}

	// Unmatched paths/methods pass through without creating new metric keys.
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet,
			fmt.Sprintf("/v1/password-resets/request-for-host/extra/%d", i), nil)
		req.RemoteAddr = "198.51.100.77:1234"
		handler.ServeHTTP(httptest.NewRecorder(), req)
		req = httptest.NewRequest(http.MethodPost, fmt.Sprintf("/unmatched/%d", i), nil)
		req.RemoteAddr = "198.51.100.77:1234"
		handler.ServeHTTP(httptest.NewRecorder(), req)
	}
	after := metrics.Snapshot()
	if len(after.Routes) != 1 || after.TotalRequests != total {
		t.Fatalf("unmatched requests changed metrics cardinality: %+v", after)
	}

	var text strings.Builder
	if err := metrics.ExportText(&text); err != nil {
		t.Fatalf("ExportText: %v", err)
	}
	exported := text.String()
	for _, forbidden := range []string{
		"198.51.100.", "203.0.113.200", "load-user-", "example.test",
		"probe=", "tenant-", "zz-metrics-secret",
	} {
		if strings.Contains(exported, forbidden) {
			t.Fatalf("exported metrics leaked %q:\n%s", forbidden, exported)
		}
	}
	if !strings.Contains(exported, `auth_rate_limit_requests_total{route="password_reset.request"}`) {
		t.Fatalf("exported metrics missing bounded route label:\n%s", exported)
	}
}

// FuzzRateLimiterAdversarialKeys asserts arbitrary keys never panic and the
// limiter map stays bounded by MaxEntries.
func FuzzRateLimiterAdversarialKeys(f *testing.F) {
	now := time.Unix(1_800_000_000, 0).UTC()
	limiter, err := NewLimiter(LimiterConfig{
		MaxEntries: 4, EntryTTL: time.Hour,
		Clock: func() time.Time { return now },
	})
	if err != nil {
		f.Fatalf("NewLimiter: %v", err)
	}
	policy := Policy{Name: "zz.fuzz", Limit: 2, Window: time.Minute, Burst: 2}
	for _, seed := range []string{
		"", "a", "a\x00b", "line\r\nbreak", "route|ip=1.2.3.4",
		"email@example.test", strings.Repeat("k", 1024), "ключ🔑",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, key string) {
		if len(key) > 8<<10 {
			return
		}
		if _, err := limiter.Allow(key, policy); err != nil && key != "" {
			t.Fatalf("Allow(%q): %v", key, err)
		}
		if limiter.Size() > 4 {
			t.Fatalf("limiter size = %d exceeds MaxEntries=4", limiter.Size())
		}
		if got := HashIdentifier([]byte("fuzz-secret"), key); len(got) != 64 {
			t.Fatalf("HashIdentifier length = %d", len(got))
		}
		if got := HashIdentifier(nil, key); len(got) != 64 {
			t.Fatalf("HashIdentifier(nil) length = %d", len(got))
		}
	})
}

// FuzzSecurityIPExtractor fuzzes arbitrary RemoteAddr and forwarding header
// values against strict and trusted-proxy extractor configurations.
func FuzzSecurityIPExtractor(f *testing.F) {
	strict, err := NewIPExtractor(IPExtractorConfig{})
	if err != nil {
		f.Fatalf("strict extractor: %v", err)
	}
	trusted, err := NewIPExtractor(IPExtractorConfig{
		TrustedProxies: []string{"10.0.0.0/8"},
		TrustedHeaders: []string{"X-Forwarded-For", "X-Real-IP"},
	})
	if err != nil {
		f.Fatalf("trusted extractor: %v", err)
	}
	f.Add("203.0.113.5:1234", "198.51.100.7", "")
	f.Add("10.1.2.3:443", "198.51.100.7, 10.2.3.4", "203.0.113.9")
	f.Add("not-an-ip", "garbage", "garbage")
	f.Add("", "", "")
	f.Add("[2001:db8::1]:443", "2001:db9::dead, 2001:db8::1", "")
	f.Add("10.1.2.3:443", strings.Repeat("198.51.100.1, ", 100), "!")
	f.Add("10.1.2.3:443", "203.0.113.8\nX-Fake: 1", "203.0.113.8\x00")
	f.Fuzz(func(t *testing.T, remoteAddr, xff, xri string) {
		if len(remoteAddr)+len(xff)+len(xri) > 8<<10 {
			return
		}
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = remoteAddr
		req.Header.Set("X-Forwarded-For", xff)
		req.Header.Set("X-Real-IP", xri)
		for _, extractor := range []*IPExtractor{strict, trusted} {
			addr, ok := extractor.Extract(req)
			if ok && !addr.IsValid() {
				t.Fatalf("Extract returned ok with invalid addr %v", addr)
			}
			got := extractor.String(req)
			if strings.ContainsAny(got, "\r\n\x00") {
				t.Fatalf("String returned control chars: %q", got)
			}
		}
		if _, ok := strict.Extract(nil); ok {
			t.Fatalf("nil request unexpectedly extracted")
		}
		if got := trusted.String(nil); got != "unknown" {
			t.Fatalf("nil request string = %q", got)
		}
	})
}
