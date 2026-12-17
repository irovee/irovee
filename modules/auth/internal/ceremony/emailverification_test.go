package ceremony_test

// Email verification flow proofs on isolated scratch Postgres:
// issue/hash-at-rest/verify/mark-verified, expiry, replay, attempt
// limit, invalid identifier, wrong account, blocked identifier, and
// persisted resend rate limit.

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	evTestTenant = "0198f1a4-7c0e-7a1a-8a1a-8a1a8a1a8a1a"
	evTestApp    = "0198f1a4-7c0e-7b2b-8b2b-8b2b8b2b8b2b"
	evTestRealm  = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
	evTestAcct   = "0198f1a4-7c0e-7d4d-8d4d-8d4d8d4d8d4d"
	evTestAcct2  = "0198f1a4-7c0e-7d4e-8d4e-8d4e8d4e8d4e"
)

func emailVerificationSetup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	ctx := context.Background()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
		"../../db/migrations/0003_fix_auth_bulk_digest_types.up.sql",
	} {
		ddl, err := os.ReadFile(mig)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS auth"); err != nil {
			t.Fatal(err)
		}
		if _, err := pool.Exec(ctx, string(ddl)); err != nil {
			t.Fatalf("migrate %s: %v", mig, err)
		}
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.identity_realms
		(id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, 'us', 'https://issuer.test', 'Test Realm', 'test', 'Test', 'test-realm', 'active', $2::uuid, $2::uuid)`,
		evTestRealm, evTestAcct); err != nil {
		t.Fatalf("seed realm: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, realm_id, name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'test-app', 'test-app', 'active', $3::uuid, $3::uuid)`,
		evTestApp, evTestRealm, evTestAcct); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants
		(id, name, slug, app_id, active) VALUES ($1::uuid, 'Test Org', 'test-org', $2::uuid, true)`,
		evTestTenant, evTestApp); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	for _, acct := range []string{evTestAcct, evTestAcct2} {
		if _, err := pool.Exec(ctx, `INSERT INTO auth.accounts
			(id, principal_type, realm_id, status, created_by, updated_by)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`,
			acct, evTestRealm); err != nil {
			t.Fatalf("seed account: %v", err)
		}
	}
	return ctx, pool, store.New(pool)
}

func seedEmailIdentifier(t *testing.T, ctx context.Context, pool *pgxpool.Pool, accountID, email, status string) {
	t.Helper()
	hash := ceremony.HashAccountIdentifier(wvSecret, email)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, display_value_encrypted, identifier_type, normalized_hash,
		 realm_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'sealed', 'email', $2, $3::uuid, $4, $1::uuid, $1::uuid)`,
		accountID, hash, evTestRealm, status); err != nil {
		t.Fatalf("seed email identifier: %v", err)
	}
}

func evCfg() ceremony.Config {
	return ceremony.Config{PasswordPepper: cPep, TokenSecret: wvSecret, CodeAttempts: 5, MobileTTL: 300}
}

func evIssue(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, now time.Time) ceremony.EmailVerificationIssued {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	issued, err := ceremony.IssueEmailVerificationCode(ctx, st, tx, cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: evTestApp, AppSlug: "test-app", RealmID: evTestRealm,
		TenantID: evTestTenant, AccountID: evTestAcct, Email: "Person@Example.test",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return issued
}

func TestEmailVerificationIssueVerifyAndHashAtRest(t *testing.T) {
	ctx, pool, st := emailVerificationSetup(t)
	seedEmailIdentifier(t, ctx, pool, evTestAcct, "person@example.test", "pending")
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)
	issued := evIssue(t, ctx, pool, st, cfg, now)
	if len(issued.Code) != 6 || issued.VerificationRef == "" {
		t.Fatalf("issued incomplete: %+v", issued)
	}
	var storedHash string
	var attemptCount int
	if err := pool.QueryRow(ctx, `SELECT code_hash, attempt_count FROM auth.verification_codes WHERE id = $1::uuid`, issued.VerificationRef).Scan(&storedHash, &attemptCount); err != nil {
		t.Fatal(err)
	}
	if storedHash == issued.Code || storedHash == "" || attemptCount != 0 {
		t.Fatalf("raw code persisted or bad row: hash=%q attempts=%d", storedHash, attemptCount)
	}

	// Wrong code increments attempts without consuming.
	tx, _ := pool.Begin(ctx)
	_, err := ceremony.VerifyEmailVerificationCode(ctx, st, tx, cfg, ceremony.EmailVerificationVerifyParams{
		VerificationRef: issued.VerificationRef, Code: "000000",
	}, now.Add(time.Minute))
	if !errors.Is(err, ceremony.ErrTokenMismatch) {
		tx.Rollback(ctx)
		t.Fatalf("wrong code err = %v, want mismatch", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT attempt_count FROM auth.verification_codes WHERE id = $1::uuid`, issued.VerificationRef).Scan(&attemptCount); err != nil {
		t.Fatal(err)
	}
	if attemptCount != 1 {
		t.Fatalf("attempts = %d, want 1", attemptCount)
	}

	// Correct code verifies identifier and consumes single-use.
	tx2, _ := pool.Begin(ctx)
	verified, err := ceremony.VerifyEmailVerificationCode(ctx, st, tx2, cfg, ceremony.EmailVerificationVerifyParams{
		VerificationRef: issued.VerificationRef, Code: issued.Code,
	}, now.Add(2*time.Minute))
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("verify: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if verified.AccountID != evTestAcct || verified.ApplicationID != evTestApp {
		t.Fatalf("verified binding wrong: %+v", verified)
	}
	var status string
	var verifiedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, verified_at FROM auth.account_identifiers WHERE id = $1::uuid`, verified.IdentifierID).Scan(&status, &verifiedAt); err != nil {
		t.Fatal(err)
	}
	if status != "verified" || verifiedAt == nil {
		t.Fatalf("identifier not marked verified: status=%q verified_at=%v", status, verifiedAt)
	}

	// Replay fails closed as consumed.
	tx3, _ := pool.Begin(ctx)
	_, err = ceremony.VerifyEmailVerificationCode(ctx, st, tx3, cfg, ceremony.EmailVerificationVerifyParams{
		VerificationRef: issued.VerificationRef, Code: issued.Code,
	}, now.Add(3*time.Minute))
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrTokenConsumed) {
		t.Fatalf("replay err = %v, want consumed", err)
	}
}

func TestEmailVerificationExpiryAttemptLimitAndResendRateLimit(t *testing.T) {
	ctx, pool, st := emailVerificationSetup(t)
	seedEmailIdentifier(t, ctx, pool, evTestAcct, "person@example.test", "pending")
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Expiry rejects and marks expired.
	issued := evIssue(t, ctx, pool, st, cfg, now)
	tx, _ := pool.Begin(ctx)
	_, err := ceremony.VerifyEmailVerificationCode(ctx, st, tx, cfg, ceremony.EmailVerificationVerifyParams{
		VerificationRef: issued.VerificationRef, Code: issued.Code,
	}, now.Add(cfgTtl(15*time.Minute)+time.Second))
	if !errors.Is(err, ceremony.ErrTokenExpired) {
		tx.Rollback(ctx)
		t.Fatalf("expired err = %v, want expired", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.verification_codes WHERE id = $1::uuid`, issued.VerificationRef).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "expired" {
		t.Fatalf("expired code status = %q", status)
	}

	// Attempt budget: 5 wrong guesses invalidate the code.
	cfg = evCfg()
	now2 := now.Add(time.Hour)
	tx2, _ := pool.Begin(ctx)
	issued2, err := ceremony.IssueEmailVerificationCode(ctx, st, tx2, cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: evTestApp, AppSlug: "test-app", RealmID: evTestRealm,
		TenantID: evTestTenant, AccountID: evTestAcct, Email: "person@example.test",
		ResendLimit: 100,
	}, now2)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if issued2.Code == wrong {
		wrong = "111111"
	}
	for i := 0; i < cfg.CodeAttempts; i++ {
		txW, _ := pool.Begin(ctx)
		_, err := ceremony.VerifyEmailVerificationCode(ctx, st, txW, cfg, ceremony.EmailVerificationVerifyParams{
			VerificationRef: issued2.VerificationRef, Code: wrong,
		}, now2.Add(time.Duration(i+1)*time.Second))
		if i < cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTokenMismatch) {
			txW.Rollback(ctx)
			t.Fatalf("guess %d err = %v", i+1, err)
		}
		if i == cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTooManyAttempts) {
			txW.Rollback(ctx)
			t.Fatalf("final guess err = %v, want too many attempts", err)
		}
		if err := txW.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.verification_codes WHERE id = $1::uuid`, issued2.VerificationRef).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "invalidated" {
		t.Fatalf("attempt-exhausted code status = %q, want invalidated", status)
	}

	// Resend rate limit uses persisted count over the window.
	cfg = evCfg()
	tx3, _ := pool.Begin(ctx)
	now3 := now2.Add(time.Minute)
	if _, err := ceremony.IssueEmailVerificationCode(ctx, st, tx3, cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: evTestApp, AppSlug: "test-app", RealmID: evTestRealm,
		TenantID: evTestTenant, AccountID: evTestAcct, Email: "person@example.test",
		ResendLimit: 1,
	}, now3); !errors.Is(err, ceremony.ErrRateLimited) {
		tx3.Rollback(ctx)
		t.Fatalf("rate limit err = %v, want ErrRateLimited", err)
	}
	tx3.Rollback(ctx)
}

func cfgTtl(d time.Duration) time.Duration { return d }

func TestEmailVerificationRejectsWrongAccountAndBlocked(t *testing.T) {
	ctx, pool, st := emailVerificationSetup(t)
	seedEmailIdentifier(t, ctx, pool, evTestAcct, "person@example.test", "pending")
	seedEmailIdentifier(t, ctx, pool, evTestAcct2, "other@example.test", "pending")
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Authenticated account cannot issue for another account's email.
	tx, _ := pool.Begin(ctx)
	_, err := ceremony.IssueEmailVerificationCode(ctx, st, tx, cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: evTestApp, RealmID: evTestRealm, TenantID: evTestTenant,
		AccountID: evTestAcct2, Email: "person@example.test",
	}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrTokenUnknown) {
		t.Fatalf("cross-account issue err = %v, want unknown", err)
	}

	// Blocked identifier rejects issue.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.blocked_identifiers
		(id, tenant_id, identifier_type, identifier_hash, reason, source)
		VALUES (gen_random_uuid(), $1::uuid, 'email', $2, 'abuse', 'risk')`,
		evTestTenant, ceremony.HashAccountIdentifier(wvSecret, "person@example.test")); err != nil {
		t.Fatal(err)
	}
	tx2, _ := pool.Begin(ctx)
	_, err = ceremony.IssueEmailVerificationCode(ctx, st, tx2, cfg, ceremony.EmailVerificationIssueParams{
		ApplicationID: evTestApp, RealmID: evTestRealm, TenantID: evTestTenant,
		AccountID: evTestAcct, Email: "person@example.test",
	}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrIdentifierBlocked) {
		t.Fatalf("blocked issue err = %v, want blocked", err)
	}
}
