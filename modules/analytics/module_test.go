package analytics_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	analyticsmod "github.com/irovee/irovee/modules/analytics"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAnalyticsEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "analytics")
	mod, err := analyticsmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_analytics_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO analytics.connections
		(id, tenant_id, base_url, code, credential_secret_ref, name, source_module, status)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1b', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a',
			'https://example.invalid', 'CONN-1', 'secret-ref', 'Conn One', 'billing', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/analytics/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/analytics/v1/connections"), "CONN-1", "connections")
	fx.MustGet(t, "/analytics/v1/dashboards?limit=5")
}
