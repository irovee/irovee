package hr_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	hrmod "github.com/irovee/irovee/modules/hr"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestHrEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "hr")
	mod, err := hrmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_hr_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO hr.certification_types
		(id, tenant_id, code, name, requires_expiry, status, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'CERT-1',
			'First Aid', false, 'ACTIVE',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed certification type: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO hr.designations
		(id, tenant_id, code, name, effective_from, status, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'DES-1',
			'Senior Engineer', CURRENT_DATE, 'ACTIVE',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8ab1')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed designation: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/hr/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/hr/v1/certification-types"), "CERT-1", "certification types")
	harnesstest.Contains(t, fx.MustGet(t, "/hr/v1/designations?limit=5"), "DES-1", "designations")
}
