package agri_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	agrimod "github.com/irovee/irovee/modules/agri"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAgriEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "agri")
	mod, err := agrimod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_agri_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO agri.farms
		(id, tenant_id, name, status)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'Green Acres', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed farm: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/agri/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/agri/v1/farms"), "Green Acres", "farms")
	fx.MustGet(t, "/agri/v1/fields?limit=5")
}
