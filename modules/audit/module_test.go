package audit_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	auditmod "github.com/irovee/irovee/modules/audit"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAuditEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "audit")
	mod, err := auditmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_audit_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO audit.events
		(id, tenant_id, action, actor_type, category, event_number, module, occurred_at, resource)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'test.action', 'system', 'system', 'EVT-1', 'test', now(), 'test-resource')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed event: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/audit/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/audit/v1/events"), "test.action", "events")
	fx.MustGet(t, "/audit/v1/exports?limit=5")
}
