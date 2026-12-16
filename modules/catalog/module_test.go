package catalog_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	catalogmod "github.com/irovee/irovee/modules/catalog"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestCatalogEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "catalog")
	mod, err := catalogmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_catalog_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO catalog.products
		(id, tenant_id, catalog_id, code, row_version, status, created_by, updated_by)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a',
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'SKU-1', 1, 'active',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/catalog/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/catalog/v1/products"), "SKU-1", "products")
	fx.MustGet(t, "/catalog/v1/catalogs?limit=5")
}
