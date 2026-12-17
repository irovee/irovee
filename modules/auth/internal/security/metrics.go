package security

import (
	"fmt"
	"io"
	"sort"
	"sync"
)

// RouteCounters holds rate-limit counters for one route policy key.
type RouteCounters struct {
	Requests uint64 `json:"requests"`
	Limited  uint64 `json:"limited"`
	Errors   uint64 `json:"errors"`
}

// MetricsSnapshot is an immutable copy of rate-limit counters.
type MetricsSnapshot struct {
	Routes        map[string]RouteCounters `json:"routes"`
	TotalRequests uint64                   `json:"total_requests"`
	TotalLimited  uint64                   `json:"total_limited"`
	TotalErrors   uint64                   `json:"total_errors"`
}

// Metrics is a concurrency-safe in-memory counter set for rate-limit
// middleware. It stores only route policy keys and counters — never client
// IPs, emails, tokens, or raw request paths.
type Metrics struct {
	mu     sync.Mutex
	routes map[string]RouteCounters
	total  RouteCounters
}

// NewMetrics constructs an empty Metrics recorder.
func NewMetrics() *Metrics {
	return &Metrics{routes: make(map[string]RouteCounters)}
}

// RecordRequest increments the request counter for route.
func (m *Metrics) RecordRequest(route string) {
	if m == nil || route == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.routes[route]
	c.Requests++
	m.routes[route] = c
	m.total.Requests++
}

// RecordLimited increments the limited counter for route.
func (m *Metrics) RecordLimited(route string) {
	if m == nil || route == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.routes[route]
	c.Limited++
	m.routes[route] = c
	m.total.Limited++
}

// RecordError increments the internal-check/error counter for route.
func (m *Metrics) RecordError(route string) {
	if m == nil || route == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	c := m.routes[route]
	c.Errors++
	m.routes[route] = c
	m.total.Errors++
}

// Snapshot returns a deep copy of all counters.
func (m *Metrics) Snapshot() MetricsSnapshot {
	if m == nil {
		return MetricsSnapshot{Routes: map[string]RouteCounters{}}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := MetricsSnapshot{
		Routes:        make(map[string]RouteCounters, len(m.routes)),
		TotalRequests: m.total.Requests,
		TotalLimited:  m.total.Limited,
		TotalErrors:   m.total.Errors,
	}
	for route, counters := range m.routes {
		out.Routes[route] = counters
	}
	return out
}

// ExportText writes deterministic Prometheus-compatible text counters to w
// without requiring a Prometheus client dependency.
func (m *Metrics) ExportText(w io.Writer) error {
	if w == nil {
		return fmt.Errorf("security: metrics export writer is nil")
	}
	snap := m.Snapshot()
	routes := make([]string, 0, len(snap.Routes))
	for route := range snap.Routes {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	writeMetric := func(name, route string, value uint64) error {
		_, err := fmt.Fprintf(w, "%s{route=%q} %d\n", name, route, value)
		return err
	}
	for _, route := range routes {
		c := snap.Routes[route]
		if err := writeMetric("auth_rate_limit_requests_total", route, c.Requests); err != nil {
			return err
		}
		if err := writeMetric("auth_rate_limit_limited_total", route, c.Limited); err != nil {
			return err
		}
		if err := writeMetric("auth_rate_limit_errors_total", route, c.Errors); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "auth_rate_limit_requests_total %d\n", snap.TotalRequests); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "auth_rate_limit_limited_total %d\n", snap.TotalLimited); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "auth_rate_limit_errors_total %d\n", snap.TotalErrors); err != nil {
		return err
	}
	return nil
}
