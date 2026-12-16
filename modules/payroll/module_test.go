package payroll_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	payrollmod "github.com/irovee/irovee/modules/payroll"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestPayrollEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "payroll")
	mod, err := payrollmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_payroll_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO payroll.pay_groups
		(id, tenant_id, code, country_code, currency_id, effective_from, legal_entity_id,
		 name, pay_frequency_id, payment_day, payroll_cutoff_day, status)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'PG-1', 'US', 'USD',
			now(), 'LE-1', 'Monthly US', 'monthly', 25, 20, 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed pay group: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/payroll/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/payroll/v1/pay-groups"), "PG-1", "pay groups")
	fx.MustGet(t, "/payroll/v1/salary-components?limit=5")
}
