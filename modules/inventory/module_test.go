package inventory_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	inventorymod "github.com/irovee/irovee/modules/inventory"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestInventoryEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "inventory")
	mod, err := inventorymod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_inventory_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO inventory.locations
		(id, tenant_id, code, name, store_id)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'LOC-1', 'Main', 'store-1')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed location: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO inventory.transfers
		(id, tenant_id, from_location_id, number, store_id, to_location_id)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3d', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', 'T-1', 'store-1', '0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed transfer: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/inventory/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/inventory/v1/locations"), "LOC-1", "locations")
	harnesstest.Contains(t, fx.MustGet(t, "/inventory/v1/transfers?limit=5"), "T-1", "transfers")
}
