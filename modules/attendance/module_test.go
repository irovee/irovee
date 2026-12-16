package attendance_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	attendancemod "github.com/irovee/irovee/modules/attendance"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAttendanceEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "attendance")
	mod, err := attendancemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_attendance_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO attendance.shifts
		(id, tenant_id, code, name, status, end_minute, start_minute)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'S-1', 'Day', 'active', 1020, 540)
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed shift: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/attendance/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/attendance/v1/shifts"), "S-1", "shifts")
	fx.MustGet(t, "/attendance/v1/calendars?limit=5")
}
