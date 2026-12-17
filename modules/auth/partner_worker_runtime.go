package auth

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/evidence"
	"github.com/irovee/irovee/modules/auth/internal/partnerworker"
)

// SetupPartnerWorker resolves partner onboarding worker config from env and,
// when enabled with a complete participant configuration, starts the worker
// loop. An unconfigured environment returns enabled=false with a no-op stop.
// Partial or invalid configuration fails closed.
func SetupPartnerWorker(pool *pgxpool.Pool, lookup func(string) (string, bool)) (func(), bool, error) {
	if pool == nil {
		return nil, false, fmt.Errorf("partner worker: database pool is required")
	}
	cfg, err := partnerworker.RuntimeConfigFromEnv(lookup)
	if err != nil {
		return nil, false, fmt.Errorf("partner worker config: %w", err)
	}
	if !cfg.Enabled {
		return func() {}, false, nil
	}
	ports, err := cfg.Ports()
	if err != nil {
		return nil, false, fmt.Errorf("partner worker ports: %w", err)
	}
	deps := partnerworker.Deps{
		Ports:          ports,
		DomainProbe:    cfg.DomainProbe(),
		PlatformSuffix: cfg.PlatformSuffix,
	}
	var present bool
	if err := pool.QueryRow(context.Background(),
		`SELECT to_regclass('base.outbox') IS NOT NULL`).Scan(&present); err == nil && present {
		deps.AuditHook = evidence.NewPartnerLifecycleAuditAdapter(pool)
	}
	worker, err := partnerworker.NewWorker(pool, deps, cfg.WorkerConfig())
	if err != nil {
		return nil, false, fmt.Errorf("partner worker: %w", err)
	}
	workerCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := worker.Run(workerCtx); err != nil {
			log.Printf("partner worker stopped with error: %v", err)
		}
	}()
	log.Printf("partner worker started (owner=%s)", cfg.OwnerID)
	var once sync.Once
	stop := func() {
		once.Do(func() {
			cancel()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				log.Print("partner worker shutdown timed out")
			}
		})
	}
	return stop, true, nil
}
