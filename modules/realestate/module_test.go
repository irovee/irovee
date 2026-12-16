package realestate_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	realestatemod "github.com/irovee/irovee/modules/realestate"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestRealestateEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "realestate")
	mod, err := realestatemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_realestate_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO realestate.projects
		(id, tenant_id, code, name)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'PRJ-1', 'Sunrise Towers')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/realestate/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/realestate/v1/projects"), "Sunrise Towers", "projects")
	fx.MustGet(t, "/realestate/v1/units?limit=5")
}
