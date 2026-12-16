package finance_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	financemod "github.com/irovee/irovee/modules/finance"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestFinanceEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "finance")
	mod, err := financemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_finance_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	// banks is tenant-free in OSS (EE overlay adds tenant_id); seed the
	// NOT NULL legacy shape: code, country_code, name, country_id.
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO finance.banks
		(id, code, country_code, name, country_id)
		VALUES (gen_random_uuid(), 'HDFC', 'IN', 'HDFC Bank', gen_random_uuid())
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed bank: %v", err)
	}
	// bank_accounts carries tenant_id; secret_ref stays NULL on purpose.
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO finance.bank_accounts
		(id, tenant_id, account_mask, bank_name, code, currency, legal_entity_id, name, status)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'XXXX-1234', 'HDFC Bank', 'BA-1', 'INR', 'LE-1', 'Operating', 'active')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed bank account: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/finance/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/finance/v1/banks"), "HDFC", "banks")
	harnesstest.Contains(t, fx.MustGet(t, "/finance/v1/bank-accounts"), "BA-1", "bank-accounts")
	fx.MustGet(t, "/finance/v1/budgets?limit=5")
}
