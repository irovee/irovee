package project_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	projectmod "github.com/irovee/irovee/modules/project"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestProjectEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "project")
	mod, err := projectmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_project_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO project.projects
		(id, tenant_id, code, name, status)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a01', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'PRJ-1',
			'Pilot Project', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO project.milestones
		(id, tenant_id, code, name, status, project_id)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a02', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'MS-1',
			'Kickoff', 'certified', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a01')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed milestone: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/project/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/project/v1/projects"), "PRJ-1", "projects")
	harnesstest.Contains(t, fx.MustGet(t, "/project/v1/milestones"), "MS-1", "milestones")
	fx.MustGet(t, "/project/v1/tasks?limit=5")
	fx.MustGet(t, "/project/v1/timesheets?limit=5")
	fx.MustGet(t, "/project/v1/milestone-certification-events?limit=5")
}
