package masterdata_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	masterdatamod "github.com/irovee/irovee/modules/masterdata"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestMasterdataEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "masterdata")
	mod, err := masterdatamod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_masterdata_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO masterdata.countries
		(id, iso_alpha2, iso_alpha3, iso_numeric, name, status, timezone_json, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 'TL', 'TST', '999',
			'Testland', 'ACTIVE', '{}',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed country: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO masterdata.lookups
		(id, tenant_id, code, namespace, label, scope_type, effective_from, status, created_by, updated_by)
		VALUES ('0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'color', 'test', 'Color',
			'TENANT', '2024-01-01', 'ACTIVE',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed lookup: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/masterdata/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/masterdata/v1/countries"), "Testland", "countries")
	fx.MustGet(t, "/masterdata/v1/lookups?limit=5")
}
