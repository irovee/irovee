package billing_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	billingmod "github.com/irovee/irovee/modules/billing"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestBillingEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "billing")
	mod, err := billingmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_billing_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO billing.invoices
		(id, tenant_id, currency_code, discount_cents, number, row_version, status)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'USD', 0, 'INV-1', 1, 'draft')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed invoice: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/billing/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/billing/v1/invoices"), "INV-1", "invoices")
	fx.MustGet(t, "/billing/v1/accounts?limit=5")
}
