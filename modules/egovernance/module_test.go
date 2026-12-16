package egovernance_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	egovernancemod "github.com/irovee/irovee/modules/egovernance"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestEgovernanceEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "egovernance")
	mod, err := egovernancemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_egovernance_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO egovernance.citizens
		(id, tenant_id, full_name, verification, status)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'Asha Devi', 'verified', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed citizen: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/egovernance/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/egovernance/v1/citizens"), "Asha Devi", "citizens")
	fx.MustGet(t, "/egovernance/v1/service-catalogs?limit=5")
}
