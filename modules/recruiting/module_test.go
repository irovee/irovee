package recruiting_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	recruitingmod "github.com/irovee/irovee/modules/recruiting"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestRecruitingEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "recruiting")
	mod, err := recruitingmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_recruiting_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO recruiting.candidates
		(id, tenant_id, candidate_number, email, name)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'CAND-1',
			'jane@example.com', 'Jane Doe')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed candidate: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/recruiting/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/recruiting/v1/candidates"), "CAND-1", "candidates")
	fx.MustGet(t, "/recruiting/v1/job-requisitions?limit=5")
}
