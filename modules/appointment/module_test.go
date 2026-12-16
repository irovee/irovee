package appointment_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	appointmentmod "github.com/irovee/irovee/modules/appointment"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAppointmentEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "appointment")
	mod, err := appointmentmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_appointment_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO appointment.services
		(id, tenant_id, code, name)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'SVC-1', 'Consult')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed service: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO appointment.scheduling_resources
		(id, tenant_id, code, name)
		VALUES ('0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'RES-1', 'Room A')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed resource: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/appointment/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/appointment/v1/services"), "SVC-1", "services")
	fx.MustGet(t, "/appointment/v1/scheduling-resources?limit=5")
}
