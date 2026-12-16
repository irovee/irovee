package manufacturing_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	manufacturingmod "github.com/irovee/irovee/modules/manufacturing"
)

const (
	mfgTenant = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	mfgWO     = "0198f1a4-7c0e-7e1a-8e1a-8e1a8e1a8e1a"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestManufacturingEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "manufacturing")
	mod, err := manufacturingmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_manufacturing_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.boms
		(id, tenant_id, code, name) VALUES
		('0198f1a4-7c0e-7b1b-8b1b-8b1b8b1b8b1b', $1, 'BOM-1', 'Main BOM')
		ON CONFLICT DO NOTHING`, mfgTenant); err != nil {
		t.Fatalf("seed bom: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.work_orders
		(id, tenant_id, code, name) VALUES
		($2, $1, 'WO-1', 'First order')
		ON CONFLICT DO NOTHING`, mfgTenant, mfgWO); err != nil {
		t.Fatalf("seed work order: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.batches
		(id, tenant_id, code, name) VALUES
		('0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b', $1, 'BATCH-1', 'First batch')
		ON CONFLICT DO NOTHING`, mfgTenant); err != nil {
		t.Fatalf("seed batch: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.production_batchs
		(id, tenant_id, code, name) VALUES
		('0198f1a4-7c0e-7b3b-8b3b-8b3b8b3b8b3b', $1, 'PB-1', 'First production batch')
		ON CONFLICT DO NOTHING`, mfgTenant); err != nil {
		t.Fatalf("seed production batch: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.quality_checks
		(id, tenant_id, code, name) VALUES
		('0198f1a4-7c0e-7b4b-8b4b-8b4b8b4b8b4b', $1, 'QC-1', 'First check')
		ON CONFLICT DO NOTHING`, mfgTenant); err != nil {
		t.Fatalf("seed quality check: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO manufacturing.operation_evidence
		(id, tenant_id, code, name, operation_code, work_order_id, created_by, updated_by) VALUES
		('0198f1a4-7c0e-7b5b-8b5b-8b5b8b5b8b5b', $1, 'EV-1', 'Cure photo', 'OP-10', $2, $1, $1)
		ON CONFLICT DO NOTHING`, mfgTenant, mfgWO); err != nil {
		t.Fatalf("seed operation evidence: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/manufacturing/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/manufacturing/v1/boms"), "BOM-1", "boms")
	harnesstest.Contains(t, fx.MustGet(t, "/manufacturing/v1/work-orders?limit=5"), "WO-1", "work-orders")
	fx.MustGet(t, "/manufacturing/v1/batches?limit=5")
	fx.MustGet(t, "/manufacturing/v1/production-batchs?limit=5")
	fx.MustGet(t, "/manufacturing/v1/quality-checks?limit=5")
	fx.MustGet(t, "/manufacturing/v1/operation-evidences?limit=5")
}
