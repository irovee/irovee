package loyalty_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	loyaltymod "github.com/irovee/irovee/modules/loyalty"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestLoyaltyEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "loyalty")
	mod, err := loyaltymod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_loyalty_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO loyalty.members
		(id, tenant_id, program_id, status, subject_ref, subject_type, created_by, updated_by, joined_at)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a',
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'active', 'user-1', 'user',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', now())
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed member: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/loyalty/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/loyalty/v1/members"), "user-1", "members")
	fx.MustGet(t, "/loyalty/v1/programs?limit=5")
}
