package payment_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	paymentmod "github.com/irovee/irovee/modules/payment"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestPaymentEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "payment")
	mod, err := paymentmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_payment_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO payment.intents
		(id, tenant_id, owner_module, owner_type, owner_id, status, amount_minor, currency, purpose, merchant_mode)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'sales', 'order', 'ord-1', 'draft', 1000, 'USD', 'purchase', 'tenant_direct')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed intent: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/payment/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/payment/v1/intents"), "ord-1", "intents")
	fx.MustGet(t, "/payment/v1/providers?limit=5")
}
