package site_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/site"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestSiteEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "site")
	mod, err := site.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_site_core.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO site.domains
		(id, hostname, site_id, environment_id, kind, role, verification_status,
		 routing_status, tls_status, created_by, updated_by)
		VALUES (gen_random_uuid(), 'shop.example.com',
			'0198f1a4-7c0e-7d00-8000-000000000001', '0198f1a4-7c0e-7d00-8000-000000000002',
			'custom', 'alias', 'pending', 'pending', 'pending', 'op', 'op')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed domain: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/site/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/site/v1/domains"), "shop.example.com", "domains list")
}
