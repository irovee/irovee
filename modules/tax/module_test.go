package tax_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	taxmod "github.com/irovee/irovee/modules/tax"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestTaxEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "tax")
	mod, err := taxmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_tax_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO tax.categories
		(id, tenant_id, code, kind, name, status, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a',
			'TAX-STD', 'service', 'Standard', 'active',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed category: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/tax/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/tax/v1/categories"), "TAX-STD", "categories")
	fx.MustGet(t, "/tax/v1/quotes?limit=5")
}
