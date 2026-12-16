package workflow_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	workflowmod "github.com/irovee/irovee/modules/workflow"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestWorkflowEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "workflow")
	mod, err := workflowmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_workflow_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO workflow.definitions
		(id, tenant_id, workflow_key, name, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'holiday-request', 'Holiday Request', 'seed', 'seed')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed definition: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/workflow/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/workflow/v1/definitions"), "holiday-request", "definitions")
	fx.MustGet(t, "/workflow/v1/tasks?limit=5")
}
