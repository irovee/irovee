package expense_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	expensemod "github.com/irovee/irovee/modules/expense"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestExpenseEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "expense")
	mod, err := expensemod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_expense_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO expense.policy_sets
		(id, tenant_id, policy_key, name, status, created_by_ref, updated_by_ref)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'TRAVEL-STD',
			'Travel Standard', 'active', 'seed', 'seed')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed policy_set: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/expense/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/expense/v1/policy-sets"), "TRAVEL-STD", "policy-sets")
	fx.MustGet(t, "/expense/v1/expense-claims?limit=5")
}
