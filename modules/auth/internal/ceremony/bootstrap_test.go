package ceremony_test

// BootstrapAdmin proofs: genesis creation on an empty auth schema,
// login through the standard ceremony, no-op on a non-empty schema,
// and fail-closed validation. Live Postgres, mirrors the ceremony
// suite's isolated-DB pattern.
import (
	"context"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

func TestBootstrapAdminGenesis(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	cfg := ceremony.Config{PasswordPepper: cPep}
	now := time.Now().UTC().Truncate(time.Second)

	acct, realm, created, err := ceremony.BootstrapAdmin(ctx, pool, cfg, "admin@example.com", "bootstrap-secret-1", now)
	if err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if !created || acct == "" || realm == "" {
		t.Fatal("empty schema must bootstrap exactly one admin")
	}
	// The seeded admin authenticates through the standard path —
	// no special case for genesis identities.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, acct, "bootstrap-secret-1", now); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("genesis admin must authenticate: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// Second run is a no-op: bootstrap can never mint another admin.
	_, _, created, err = ceremony.BootstrapAdmin(ctx, pool, cfg, "other@example.com", "bootstrap-secret-2", now)
	if err != nil {
		t.Fatalf("re-run must not error: %v", err)
	}
	if created {
		t.Fatal("non-empty schema must skip bootstrap (created=false)")
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("exactly one account must exist, got %d", n)
	}
}

func TestBootstrapAdminValidation(t *testing.T) {
	ctx := context.Background()
	pool, _ := ceremonyPool(t)
	cfg := ceremony.Config{PasswordPepper: cPep}
	now := time.Now().UTC().Truncate(time.Second)

	for name, v := range map[string][3]string{
		"bad email":   {"not-an-addr", "bootstrap-secret-1", cPep},
		"empty email": {"", "bootstrap-secret-1", cPep},
		"short pw":    {"admin@example.com", "short", cPep},
		"empty pw":    {"admin@example.com", "", cPep},
		"no pepper":   {"admin@example.com", "bootstrap-secret-1", ""},
	} {
		email, pass, pepper := v[0], v[1], v[2]
		c := cfg
		c.PasswordPepper = pepper
		if _, _, _, err := ceremony.BootstrapAdmin(ctx, pool, c, email, pass, now); err == nil {
			t.Fatalf("%s must fail closed", name)
		}
	}
	// Nothing was written by any rejected attempt.
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("failed validations must write nothing, got %d accounts", n)
	}
}
