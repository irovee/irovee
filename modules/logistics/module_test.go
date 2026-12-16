package logistics_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	logisticsmod "github.com/irovee/irovee/modules/logistics"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestLogisticsEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "logistics")
	mod, err := logisticsmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_logistics_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO logistics.carriers
		(id, tenant_id, code, name, status)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'UPS', 'UPS Carrier', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed carrier: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/logistics/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/logistics/v1/carriers"), "UPS Carrier", "carriers")
	fx.MustGet(t, "/logistics/v1/shipping-profiles?limit=5")
}
