package ceremony_test

// Login ceremony proofs on live Postgres: argon2id vector from the
// real legacy hasher, password login with lockout, session issue,
// validate, refresh rotation, reuse detection with family revocation,
// verification/reset/mobile challenge lifecycles, and attempt rows.
import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	cOrg   = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	cApp   = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	cRealm = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	cAcct  = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	cPep   = "test-pepper-1"
	cPass  = "test-password-1"
)

// Legacy-generated vector: HashPassword("test-password-1",
// "test-pepper-1") from modules/auth/internal/credential. Locks the
// carried algorithm byte-for-byte (including the HMAC pepper mix).
const legacyVector = `$argon2id$v=19$m=65536,t=3,p=2$0Z4b/M2Xs70QMcz3sP3nqQ$fVNX4fAJAIjfm7omL1p19o4oaI4dEERDBTBsQm4YpkU`

func ceremonyPool(t *testing.T) (*pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	ddl, err := os.ReadFile("../../db/migrations/0001_auth_core.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, string(ddl)); err != nil {
		t.Fatalf("oss migrate: %v", err)
	}
	return pool, store.New(pool)
}

func seedAccount(t *testing.T, ctx context.Context, pool *pgxpool.Pool, hash string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.accounts
		(id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, cAcct, cRealm); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, profile_version, realm_id, secret_hash,
		 status, created_by, updated_by, force_change_required)
		VALUES (gen_random_uuid(), $1::uuid, 'password', 'v1', $2::uuid, $3,
		 'active', $1::uuid, $1::uuid, false)`, cAcct, cRealm, hash); err != nil {
		t.Fatalf("seed authenticator: %v", err)
	}
}

func TestPasswordVector(t *testing.T) {
	if !ceremony.VerifyPassword(legacyVector, cPass, cPep) {
		t.Fatal("legacy argon2id vector must verify")
	}
	if ceremony.VerifyPassword(legacyVector, "wrong", cPep) {
		t.Fatal("wrong password must not verify")
	}
	if ceremony.VerifyPassword("$argon2id$v=19$m=1000,t=3,p=2$AAAAAAAAAAAAAAAAAAAAAA$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA", cPass, cPep) {
		t.Fatal("non-canonical params must fail closed")
	}
	h, err := ceremony.HashPassword(cPass, cPep)
	if err != nil {
		t.Fatal(err)
	}
	if !ceremony.VerifyPassword(h, cPass, cPep) {
		t.Fatal("fresh hash must verify")
	}
}

func TestPasswordLoginFlow(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	cfg := ceremony.Config{PasswordPepper: cPep, TokenSecret: "test-secret"}
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, cAcct, cPass, now); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("login: %v", err)
	}
	pair, err := ceremony.IssueSession(ctx, st, tx, cfg, ceremony.SessionParams{
		AccountID: cAcct, ApplicationID: cApp, RealmID: cRealm, ClientID: cApp,
		ContextType: "app", AssuranceLevel: "aal1", AuthMethods: []string{"password"},
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if pair.SessionToken == "" || pair.RefreshToken == "" {
		t.Fatal("issuance must return bearer tokens")
	}

	// Validate + touch.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	sess, err := ceremony.ValidateSessionToken(ctx, st, tx2, cfg, pair.SessionToken, now.Add(time.Minute))
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("validate: %v", err)
	}
	if sess.AccountID != cAcct {
		t.Fatalf("session bound to wrong account: %s", sess.AccountID)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Refresh rotation: new pair, old refresh consumed.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pair2, err := ceremony.RefreshSessionToken(ctx, st, tx3, cfg, pair.RefreshToken, now.Add(2*time.Minute))
	if err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("refresh: %v", err)
	}
	if err := tx3.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if pair2.RefreshToken == pair.RefreshToken {
		t.Fatal("rotation must mint a new refresh token")
	}

	// Reuse of the consumed token: flagged, family revoked, no tokens.
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.RefreshSessionToken(ctx, st, tx4, cfg, pair.RefreshToken, now.Add(3*time.Minute))
	if err != ceremony.ErrReuseDetected {
		tx4.Rollback(ctx)
		t.Fatalf("reuse must be detected, got: %v", err)
	}
	if err := tx4.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx5, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ValidateSessionToken(ctx, st, tx5, cfg, pair.SessionToken, now.Add(4*time.Minute))
	tx5.Rollback(ctx)
	if err != ceremony.ErrSessionRevoked {
		t.Fatalf("family revocation must kill the session, got: %v", err)
	}

	// Revoke the rotated session (logout).
	tx6, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.RevokeSessionToken(ctx, st, tx6, cfg, pair2.SessionToken, "", now.Add(5*time.Minute)); err != nil {
		tx6.Rollback(ctx)
		t.Fatalf("revoke: %v", err)
	}
	if err := tx6.Commit(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordLockout(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	cfg := ceremony.Config{PasswordPepper: cPep, TokenSecret: "test-secret"}
	now := time.Now().UTC().Truncate(time.Second)

	for i := 0; i < 5; i++ {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		err = ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, cAcct, "wrong", now.Add(time.Duration(i)*time.Second))
		if err2 := tx.Commit(ctx); err2 != nil {
			t.Fatal(err2)
		}
		if i < 4 && err != ceremony.ErrInvalidCredentials {
			t.Fatalf("attempt %d must fail invalid, got: %v", i, err)
		}
		if i == 4 && err != ceremony.ErrAccountLocked {
			t.Fatalf("5th failure must lock, got: %v", err)
		}
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, cAcct, cPass, now.Add(time.Minute))
	tx.Rollback(ctx)
	if err != ceremony.ErrAccountLocked {
		t.Fatalf("locked account must reject even the right password, got: %v", err)
	}
}

func TestVerificationCodeLifecycle(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	cfg := ceremony.Config{PasswordPepper: cPep, TokenSecret: "test-secret"}
	now := time.Now().UTC().Truncate(time.Second)

	var raw string
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = ceremony.IssueVerificationCode(ctx, st, tx, cfg, cApp, cRealm, cAcct, cAcct, "admin@example.com", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if len(raw) != 6 {
		tx.Rollback(ctx)
		t.Fatalf("otp must be 6 digits, got %q", raw)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// Wrong guess does not consume.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.ConsumeVerificationCode(ctx, st, tx2, cfg, "000000", now.Add(time.Minute)); err != ceremony.ErrTokenUnknown {
		tx2.Rollback(ctx)
		t.Fatalf("unknown code must fail unknown, got: %v", err)
	}
	tx2.Rollback(ctx)
	// Correct code consumes.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.ConsumeVerificationCode(ctx, st, tx3, cfg, raw, now.Add(2*time.Minute)); err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("consume: %v", err)
	}
	if err := tx3.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// Replay fails consumed.
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.ConsumeVerificationCode(ctx, st, tx4, cfg, raw, now.Add(3*time.Minute))
	tx4.Rollback(ctx)
	if err != ceremony.ErrTokenConsumed {
		t.Fatalf("replay must fail consumed, got: %v", err)
	}
}

func TestPasswordResetLifecycle(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	cfg := ceremony.Config{PasswordPepper: cPep, TokenSecret: "test-secret"}
	now := time.Now().UTC().Truncate(time.Second)

	var raw string
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, err = ceremony.IssuePasswordResetToken(ctx, st, tx, cfg, cApp, cRealm, cAcct, "admin@example.com", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	accountID, err := ceremony.ConsumePasswordResetToken(ctx, st, tx2, cfg, raw, now.Add(time.Minute))
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("consume: %v", err)
	}
	if accountID != cAcct {
		tx2.Rollback(ctx)
		t.Fatalf("reset bound to wrong account: %s", accountID)
	}
	if err := ceremony.SetPassword(ctx, st, tx2, cfg, cAcct, cOrg, "brand-new-password-9", now.Add(time.Minute)); err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("set password: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// New password logs in; old one does not.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.AuthenticateWithPassword(ctx, st, tx3, cfg, cAcct, "brand-new-password-9", now.Add(2*time.Minute))
	tx3.Rollback(ctx)
	if err != nil {
		t.Fatalf("new password must authenticate: %v", err)
	}
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.AuthenticateWithPassword(ctx, st, tx4, cfg, cAcct, cPass, now.Add(3*time.Minute))
	tx4.Rollback(ctx)
	if err != ceremony.ErrInvalidCredentials {
		t.Fatalf("old password must fail, got: %v", err)
	}
}

func TestMobileCodeLifecycle(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	cfg := ceremony.Config{PasswordPepper: cPep, TokenSecret: "test-secret", MobileTTL: 300}
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := ceremony.IssueMobileCode(ctx, st, tx, cfg, cOrg, cApp, "+15550001111", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.VerifyMobileCode(ctx, st, tx2, cfg, cOrg, cApp, "+15550001111", "000000", now.Add(time.Minute)); err != ceremony.ErrTokenMismatch {
		tx2.Rollback(ctx)
		t.Fatalf("wrong otp must mismatch, got: %v", err)
	}
	tx2.Rollback(ctx)
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.VerifyMobileCode(ctx, st, tx3, cfg, cOrg, cApp, "+15550001111", raw, now.Add(2*time.Minute)); err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("verify: %v", err)
	}
	if err := tx3.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.VerifyMobileCode(ctx, st, tx4, cfg, cOrg, cApp, "+15550001111", raw, now.Add(3*time.Minute))
	tx4.Rollback(ctx)
	if err != ceremony.ErrTokenMismatch {
		t.Fatalf("consumed otp must not verify again, got: %v", err)
	}
}

func TestRecordLoginAttempt(t *testing.T) {
	ctx := context.Background()
	pool, st := ceremonyPool(t)
	seedAccount(t, ctx, pool, legacyVector)
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.RecordLoginAttempt(ctx, st, tx, ceremony.AttemptParams{
		TenantID: cOrg, EmailHash: "abc123", IpAddress: "10.0.0.1",
		Result: "failed", ErrorCode: "auth.invalid_login",
	}, now); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("record: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.login_attempts WHERE email_hash = 'abc123'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("attempt row must persist")
	}
}
