package shopping_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	shoppingmod "github.com/irovee/irovee/modules/shopping"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestShoppingEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "shopping")
	mod, err := shoppingmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_shopping_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO shopping.stores
		(id, tenant_id, name, handle)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'Flagship', 'flagship')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed store: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO shopping.carts
		(id, tenant_id, store_id, status, currency_code)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ac1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1', 'open', 'USD')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed cart: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/shopping/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/shopping/v1/carts"), "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ac1", "carts")
	fx.MustGet(t, "/shopping/v1/stores?limit=5")
}
