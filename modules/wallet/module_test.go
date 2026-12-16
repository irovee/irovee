package wallet_test

import (
	"context"
	"testing"

	"github.com/irovee/irovee/app/harness/harnesstest"
	walletmod "github.com/irovee/irovee/modules/wallet"
)

// End to end on the shared scaffold: boot, migrate, seed, register,
// serve, assert. Module code here is seed + assertions only.
func TestWalletEndToEnd(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()

	fx.Reset(t, "wallet")
	mod, err := walletmod.New(ctx, fx.Pool, harnesstest.ReadDDL(t, "db/migrations/0001_wallet_bulk.up.sql"))
	if err != nil {
		t.Fatalf("module: %v", err)
	}
	if _, err := fx.Pool.Exec(ctx, `INSERT INTO wallet.accounts
		(id, tenant_id, available_minor, currency, held_minor, program_id, row_version,
		 status, subject_ref, subject_type, created_by, updated_by)
		VALUES (gen_random_uuid(), '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', 5000, 'USD', 0,
			'0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c', 1, 'active', 'user-7', 'user',
			'0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a', '0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a')
		ON CONFLICT DO NOTHING`); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if err := fx.Harness.Register(mod.HarnessModule()); err != nil {
		t.Fatalf("register: %v", err)
	}
	fx.Serve(t)

	fx.MustGet(t, "/wallet/v1/healthz")
	harnesstest.Contains(t, fx.MustGet(t, "/wallet/v1/accounts"), "user-7", "accounts")
	fx.MustGet(t, "/wallet/v1/holds?limit=5")
}
