package sales_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	salesmod "github.com/irovee/irovee/modules/sales"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestSalesEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "sales")
	mod, err := salesmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_sales_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO sales.customers
		(id, tenant_id, email, store_id)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'buyer@example.com', 'store-1')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/sales/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/sales/v1/customers"), "buyer@example.com", "customers")
	fx.MustGet(t, "/sales/v1/orders?limit=5")
}
