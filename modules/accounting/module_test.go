package accounting_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	accountingmod "github.com/irovee/irovee/modules/accounting"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestAccountingEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "accounting")
	mod, err := accountingmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_accounting_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO accounting.chart_accounts
		(id, tenant_id, code, name, status)
		VALUES ('0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8aa1', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 'CASH-100', 'Cash', 'draft')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed chart account: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/accounting/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/accounting/v1/chart-accounts"), "CASH-100", "chart-accounts")
	fx.MustGet(t, "/accounting/v1/accounts?limit=5")
}
