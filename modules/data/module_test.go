package data_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	datamod "github.com/irovee/irovee/modules/data"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestDataEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "data")
	mod, err := datamod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_data_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO data.object_definitions
		(id, tenant_id, app_id, object_key, display_name, storage_strategy, current_version, status, version)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'app-1',
			'customer', 'Customer', 'DOCUMENT', 1, 'draft', 1)
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed definition: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO data.records
		(id, tenant_id, app_id, object_key, definition_version, values_json, created_by, updated_by, version, environment_key)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3d', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'app-1',
			'customer', 1, '{"name":"acme"}', 'seed', 'seed', 1, 'production')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed record: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/data/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/data/v1/object-definitions"), "Customer", "definitions")
	fx.MustGet(t, "/data/v1/records?limit=5")
}
