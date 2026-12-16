package asset_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	assetmod "github.com/irovee/irovee/modules/asset"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAssetEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "asset")
	mod, err := assetmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_asset_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO asset.classes
		(id, tenant_id, created_by, updated_by, class_code, name, status)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1',
			'CLS-1', 'Heavy Machinery', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed class: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/asset/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/asset/v1/classs"), "CLS-1", "classes")
	fx.MustGet(t, "/asset/v1/models?limit=5")
}
