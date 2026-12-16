package purchase_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	purchasemod "github.com/irovee/irovee/modules/purchase"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestPurchaseEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "purchase")
	mod, err := purchasemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_purchase_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO purchase.purchase_orders
		(id, tenant_id, code, name, status, amount)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'PO-1',
			'First order', 'draft', 100)
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed order: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/purchase/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/purchase/v1/purchase-orders"), "PO-1", "orders")
	fx.MustGet(t, "/purchase/v1/goods-receipts?limit=5")
}
