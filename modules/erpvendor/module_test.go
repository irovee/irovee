package erpvendor_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	erpvendormod "github.com/irovee/irovee/modules/erpvendor"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestErpvendorEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "erpvendor")
	mod, err := erpvendormod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_erpvendor_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO erpvendor.suppliers
		(id, tenant_id, created_by_ref, updated_by_ref, supplier_number, party_ref, supplier_type, legal_name_snapshot)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'seed', 'seed', 'SUP-1', 'party-1', 'goods', 'Acme Goods')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed supplier: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/erpvendor/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/erpvendor/v1/suppliers"), "SUP-1", "suppliers")
	fx.MustGet(t, "/erpvendor/v1/vendor-vendors?limit=5")
}
