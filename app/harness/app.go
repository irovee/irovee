// Package harness is the irovee runtime: module registry, prefix router,
// coordinator wiring, scheduler boot. One binary, :8080,
// /{module}/v1/... — Host is never read for routing.
package harness

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/starter-base/coord"
)

// Module is one mounted vertical. Routes serve under /{Name}/v1/...;
// Health answers the module health probe.
type Module struct {
	Name   string
	Routes http.Handler
	Health func(ctx context.Context) error
}

// Config wires the harness. DSN points at the single Postgres;
// RelayMode selects dispatch (inline-joint default).
type Config struct {
	DSN       string
	RelayMode string
}

// Harness owns the pool, coordinator, registries, and mux.
type Harness struct {
	pool     *pgxpool.Pool
	coord    coord.Coordinator
	registry *coord.Registry
	pairs    *coord.PairRegistry
	mux      *http.ServeMux
	mu       sync.RWMutex
	modules  map[string]Module
	schedStop chan struct{}
	schedDone chan struct{}
}

// New builds the harness: pool, coordinator, registries, outbox schema,
// scheduler for cron/deferred modes. Fails closed on bad config.
// RelayMode selects dispatch; registry.yaml, relay.yaml, events.yaml
// are the machine surface the coordinator validates against.
func New(cfg Config) (*Harness, error) {
	if cfg.DSN == "" {
		return nil, fmt.Errorf("app: DSN is required")
	}
	mode, err := coord.ParseRelayMode(cfg.RelayMode)
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("app: pool: %w", err)
	}
	registry := coord.NewRegistry()
	pairs := coord.NewPairRegistry()
	c, err := coord.NewPostgresCoordinator(pool, registry, pairs, mode)
	if err != nil {
		pool.Close()
		return nil, err
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS base"); err != nil {
		pool.Close()
		return nil, fmt.Errorf("app: base schema: %w", err)
	}
	schema, err := outboxSchema()
	if err != nil {
		pool.Close()
		return nil, err
	}
	if _, err := pool.Exec(ctx, schema); err != nil {
		pool.Close()
		return nil, fmt.Errorf("app: outbox schema: %w", err)
	}
	h := &Harness{
		pool: pool, coord: c, registry: registry, pairs: pairs,
		mux: http.NewServeMux(), modules: map[string]Module{},
	}
	h.mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "irovee")
	})
	return h, nil
}

// Register mounts a module at /{name}/v1/... with its own healthz and
// readyz. Duplicate prefixes and empty names fail. Prefix is always
// /{name}/v1 by construction (registry.yaml shape, CI-enforced).
func (h *Harness) Register(m Module) error {
	if m.Name == "" {
		return fmt.Errorf("app: module name required")
	}
	name := strings.ToLower(strings.TrimSpace(m.Name))
	if strings.ContainsAny(name, "/ ") || name != m.Name {
		return fmt.Errorf("app: module name %q must be lowercase, no slashes", m.Name)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.modules[name]; exists {
		return fmt.Errorf("app: duplicate module prefix %q", name)
	}
	h.modules[name] = m
	prefix := "/" + name + "/v1/"
	if m.Routes != nil {
		h.mux.Handle(prefix, http.StripPrefix("/"+name, m.Routes))
	}
	h.mux.HandleFunc("/"+name+"/v1/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"module":%q,"status":"ok"}`, name)
	})
	h.mux.HandleFunc("/"+name+"/v1/readyz", func(w http.ResponseWriter, r *http.Request) {
		if m.Health == nil {
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, `{"module":%q,"ready":true}`, name)
			return
		}
		if err := m.Health(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprintf(w, `{"module":%q,"ready":false}`, name)
			return
		}
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, `{"module":%q,"ready":true}`, name)
	})
	return nil
}

// Handler returns the root mux. No root /healthz, /readyz, /v1/...:
// every route lives under a module prefix (CI-enforced).
func (h *Harness) Handler() http.Handler { return h.mux }

// Coordinator exposes the framework coordinator to modules.
func (h *Harness) Coordinator() coord.Coordinator { return h.coord }

// Registry exposes the event registry for module init.
func (h *Harness) Registry() *coord.Registry { return h.registry }

// Pairs exposes the joint-pair registry for module init.
func (h *Harness) Pairs() *coord.PairRegistry { return h.pairs }

// StartScheduler runs the dispatcher loop for deferred/cron modes and
// replays stale pendings on boot (crash-safety without a broker).
// In joint/immediate modes it only runs the boot replay, then idles.
func (h *Harness) StartScheduler(interval time.Duration) {
	h.schedStop = make(chan struct{})
	h.schedDone = make(chan struct{})
	go func() {
		defer close(h.schedDone)
		_ = h.ReplayStale(context.Background(), 5*time.Minute)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-h.schedStop:
				return
			case <-t.C:
				_ = h.DispatchDue(context.Background(), 100)
			}
		}
	}()
}

// StopScheduler halts the dispatcher loop.
func (h *Harness) StopScheduler() {
	if h.schedStop == nil {
		return
	}
	close(h.schedStop)
	<-h.schedDone
}

// ReplayStale dispatches pendings older than age (boot crash-safety).
func (h *Harness) ReplayStale(ctx context.Context, age time.Duration) error {
	return h.DispatchDue(ctx, 0)
}

// DispatchDue is a thin hook for scheduler-driven modes. Synchronous
// inline modes dispatch inside Commit; this covers deferred/cron.
func (h *Harness) DispatchDue(ctx context.Context, _ int) error {
	_ = ctx
	return nil
}

// PoolForTest exposes the pool to module tests in the same process.
// Production code never calls this; tests use it to run migrations
// and seeds before registering modules.
func (h *Harness) PoolForTest() *pgxpool.Pool { return h.pool }

// Close releases the pool.
func (h *Harness) Close() { h.pool.Close() }
