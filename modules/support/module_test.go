package support_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	supportmod "github.com/irovee/irovee/modules/support"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestSupportEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "support")
	mod, err := supportmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_support_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO support.cases
		(id, tenant_id, case_number, case_type_id, subject, priority, status, source_channel, external_dedupe_key)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'C-1',
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'Help', 'normal', 'new', 'email', 'dedupe-1')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed case: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/support/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/support/v1/support-cases"), "C-1", "cases")
	fx.MustGet(t, "/support/v1/queues?limit=5")
}
