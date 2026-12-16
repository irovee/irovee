package auth_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/irovee/irovee/app/harness/harnesstest"
	authmod "github.com/irovee/irovee/modules/auth"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

// TestMaybeBootstrapAdminConfFile proves the irovee.conf route end to
// end on an isolated DB: trio from file (env unset) bootstraps
// exactly once and the genesis admin authenticates; re-run is a no-op.
func TestMaybeBootstrapAdminConfFile(t *testing.T) {
	fx := harnesstest.Boot(t, "inline-joint")
	defer fx.Close()
	ctx := context.Background()
	fx.Reset(t, "auth")
	if _, err := fx.Pool.Exec(ctx, harnesstest.ReadDDL(t, "db/migrations/0001_auth_core.up.sql")); err != nil {
		t.Fatalf("core migrate: %v", err)
	}
	p := filepath.Join(t.TempDir(), "irovee.conf")
	body := "[options]\nadmin_email = conf@example.com\nadmin_password = conf-secret-0123456789\nauth_pepper = conf-pepper-01\n"
	if err := os.WriteFile(p, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IROVEE_CONF", p)
	t.Setenv("IROVEE_BOOTSTRAP_ADMIN_EMAIL", "")
	t.Setenv("IROVEE_BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("IROVEE_BOOTSTRAP_PEPPER", "")
	if err := authmod.MaybeBootstrapAdmin(ctx, fx.Pool); err != nil {
		t.Fatalf("conf bootstrap: %v", err)
	}
	var n int
	if err := fx.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("conf bootstrap must create exactly one account, got %d", n)
	}
	var acct string
	if err := fx.Pool.QueryRow(ctx, `SELECT id::text FROM auth.accounts`).Scan(&acct); err != nil {
		t.Fatal(err)
	}
	tx, err := fx.Pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(fx.Pool)
	cfg := ceremony.Config{PasswordPepper: "conf-pepper-01"}
	if err := ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, acct, "conf-secret-0123456789", time.Now().UTC()); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("conf-bootstrapped admin must authenticate: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// Re-run is a no-op (same file, same DB).
	if err := authmod.MaybeBootstrapAdmin(ctx, fx.Pool); err != nil {
		t.Fatalf("re-run must not error: %v", err)
	}
	if err := fx.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("re-run must not duplicate, got %d accounts", n)
	}
}

// Env contract: unset trio is a no-op; any subset is a startup error.
// No DB touched on either path (pool may be nil).
func TestMaybeBootstrapAdminEnvContract(t *testing.T) {
	ctx := context.Background()
	t.Setenv("IROVEE_BOOTSTRAP_ADMIN_EMAIL", "")
	t.Setenv("IROVEE_BOOTSTRAP_ADMIN_PASSWORD", "")
	t.Setenv("IROVEE_BOOTSTRAP_PEPPER", "")
	t.Setenv("IROVEE_CONF", filepath.Join(t.TempDir(), "missing.conf"))
	if err := authmod.MaybeBootstrapAdmin(ctx, nil); err != nil {
		t.Fatalf("unset trio must no-op, got: %v", err)
	}
	for name, env := range map[string][3]string{
		"email only":     {"a@example.com", "", ""},
		"pw only":        {"", "long-enough-secret-1", ""},
		"pepper only":    {"", "", "pepper-1"},
		"missing pepper": {"a@example.com", "long-enough-secret-1", ""},
	} {
		t.Setenv("IROVEE_BOOTSTRAP_ADMIN_EMAIL", env[0])
		t.Setenv("IROVEE_BOOTSTRAP_ADMIN_PASSWORD", env[1])
		t.Setenv("IROVEE_BOOTSTRAP_PEPPER", env[2])
		if err := authmod.MaybeBootstrapAdmin(ctx, nil); err == nil {
			t.Fatalf("%s must fail closed", name)
		}
	}
}
