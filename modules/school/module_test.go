package school_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	schoolmod "github.com/irovee/irovee/modules/school"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestSchoolEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "school")
	mod, err := schoolmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_school_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO school.schools
		(id, tenant_id, code, default_currency_id, default_language_code, default_timezone, effective_from, name, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'SCH-1',
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'en', 'Asia/Kolkata', '2024-04-01', 'Pilot School',
			'0198f1a4-7c0e-7d1d-8d1d-8d1d8d1d8d1d', '0198f1a4-7c0e-7d1d-8d1d-8d1d8d1d8d1d')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed school: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/school/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/school/v1/schools"), "SCH-1", "schools")
	fx.MustGet(t, "/school/v1/campuses?limit=5")
}
