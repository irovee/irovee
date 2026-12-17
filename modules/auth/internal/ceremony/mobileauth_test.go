package ceremony_test

// Mobile phone-OTP proofs on isolated scratch Postgres: send/verify with
// verified phone identifier + membership-resolved tenant context,
// session issuance through IssueSession, hash-at-rest, expiry, wrong
// code attempt budget/lockout, replay, unknown/unverified/inactive/
// blocked rejection, and app-membership context resolution.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	maTestClient = "0198f1a4-7c0e-7e5e-8e5e-8e5e8e5e8e5e"
	maTestPhone  = "+15550001111"
	maTestPhone2 = "+15550002222"
)

func mobileAuthSetup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	ctx, pool, st := passwordResetSetup(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients
		(id, application_id, name, secret_hash, status, disabled)
		VALUES ($1::uuid, $2::uuid, 'mobile-client', 'sealed', 'active', false)`,
		maTestClient, evTestApp); err != nil {
		t.Fatalf("seed client: %v", err)
	}
	seedPhoneIdentifier(t, ctx, pool, evTestAcct, maTestPhone, "verified")
	return ctx, pool, st
}

func seedPhoneIdentifier(t *testing.T, ctx context.Context, pool *pgxpool.Pool, accountID, phone, status string) {
	t.Helper()
	hash := ceremony.HashAccountIdentifier(wvSecret, phone)
	var verifiedAt any
	if status == "verified" {
		verifiedAt = time.Now().UTC().Truncate(time.Second)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, display_value_encrypted, identifier_type, normalized_hash,
		 realm_id, status, verified_at, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, 'sealed', 'phone', $2, $3::uuid, $4, $5, $1::uuid, $1::uuid)`,
		accountID, hash, evTestRealm, status, verifiedAt); err != nil {
		t.Fatalf("seed phone identifier: %v", err)
	}
}

func maSend(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, params ceremony.MobileAuthSendParams, now time.Time) ceremony.MobileAuthSendResult {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.SendMobileAuthCode(ctx, st, tx, cfg, params, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("send mobile code: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return res
}

func maVerify(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, params ceremony.MobileAuthVerifyParams, now time.Time, commitOnError bool) (ceremony.MobileAuthVerifyResult, error) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.VerifyMobileAuthCode(ctx, st, tx, cfg, params, now)
	if err != nil {
		if commitOnError {
			if cerr := tx.Commit(ctx); cerr != nil {
				t.Fatal(cerr)
			}
		} else {
			tx.Rollback(ctx)
		}
		return res, err
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return res, nil
}

func TestMobileAuthSendVerifyIssuesSession(t *testing.T) {
	ctx, pool, st := mobileAuthSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)
	sent := maSend(t, ctx, pool, st, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone}, now)
	if len(sent.Code) != 6 || sent.ContextType != "tenant" || sent.TenantID != evTestTenant || sent.ClientID != maTestClient {
		t.Fatalf("send result wrong: %+v", sent)
	}
	var storedHash string
	var metaAttempts float64
	if err := pool.QueryRow(ctx, `SELECT code_hash, COALESCE((metadata->>'attempt_count')::int,0)
		FROM auth.mobile_codes WHERE phone = $1 ORDER BY created_at DESC LIMIT 1`, maTestPhone).Scan(&storedHash, &metaAttempts); err != nil {
		t.Fatal(err)
	}
	if storedHash == sent.Code || storedHash == "" {
		t.Fatalf("raw otp persisted: %q", storedHash)
	}

	verified, err := maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone, Code: sent.Code}, now.Add(time.Minute), false)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if verified.Context.AccountID != evTestAcct || verified.Context.TenantID != evTestTenant ||
		verified.Context.ContextType != "tenant" || verified.Session.SessionToken == "" || verified.Session.RefreshToken == "" {
		t.Fatalf("verify result wrong: %+v", verified)
	}
	tx, _ := pool.Begin(ctx)
	sess, err := ceremony.ValidateSessionToken(ctx, st, tx, cfg, verified.Session.SessionToken, now.Add(2*time.Minute))
	tx.Rollback(ctx)
	if err != nil {
		t.Fatalf("issued session must validate: %v", err)
	}
	if sess.AccountID != evTestAcct {
		t.Fatalf("session account = %q", sess.AccountID)
	}

	// Replay fails consumed.
	_, err = maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone, Code: sent.Code}, now.Add(3*time.Minute), false)
	if !errors.Is(err, ceremony.ErrTokenConsumed) {
		t.Fatalf("replay err = %v, want consumed", err)
	}
}

func TestMobileAuthAttemptLockoutAndExpiry(t *testing.T) {
	ctx, pool, st := mobileAuthSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	sent := maSend(t, ctx, pool, st, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone}, now)
	wrong := "000000"
	if sent.Code == wrong {
		wrong = "111111"
	}
	for i := 0; i < cfg.CodeAttempts; i++ {
		_, err := maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone, Code: wrong}, now.Add(time.Duration(i+1)*time.Second), true)
		if i < cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTokenMismatch) {
			t.Fatalf("attempt %d err = %v, want mismatch", i+1, err)
		}
		if i == cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTooManyAttempts) {
			t.Fatalf("final attempt err = %v, want too many attempts", err)
		}
	}
	// Correct code after lockout still fails closed as too many attempts.
	_, err := maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone, Code: sent.Code}, now.Add(time.Minute), false)
	if !errors.Is(err, ceremony.ErrTooManyAttempts) {
		t.Fatalf("post-lockout err = %v, want too many attempts", err)
	}

	// Expiry rejects and does not issue a session.
	sent2 := maSend(t, ctx, pool, st, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone}, now.Add(2*time.Minute))
	_, err = maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone, Code: sent2.Code}, now.Add(2*time.Minute+time.Duration(cfg.MobileTTL+5)*time.Second), false)
	if !errors.Is(err, ceremony.ErrTokenExpired) {
		t.Fatalf("expired err = %v, want expired", err)
	}
}

func TestMobileAuthRejectsUnknownInactiveBlockedAndResolvesAppContext(t *testing.T) {
	ctx, pool, st := mobileAuthSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Unknown phone.
	tx, _ := pool.Begin(ctx)
	_, err := ceremony.SendMobileAuthCode(ctx, st, tx, cfg, ceremony.MobileAuthSendParams{Phone: "+15559999999"}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrTokenUnknown) {
		t.Fatalf("unknown phone err = %v, want unknown", err)
	}

	// Unverified identifier does not resolve.
	seedPhoneIdentifier(t, ctx, pool, evTestAcct2, maTestPhone2, "pending")
	tx2, _ := pool.Begin(ctx)
	_, err = ceremony.SendMobileAuthCode(ctx, st, tx2, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone2}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrTokenUnknown) {
		t.Fatalf("unverified phone err = %v, want unknown", err)
	}

	// Inactive account fails closed.
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended' WHERE id = $1::uuid`, evTestAcct); err != nil {
		t.Fatal(err)
	}
	tx3, _ := pool.Begin(ctx)
	_, err = ceremony.SendMobileAuthCode(ctx, st, tx3, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone}, now)
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrAccountInactive) {
		t.Fatalf("inactive err = %v, want inactive", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'active' WHERE id = $1::uuid`, evTestAcct); err != nil {
		t.Fatal(err)
	}

	// Blocked identifier fails closed.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.blocked_identifiers
		(id, tenant_id, identifier_type, identifier_hash, reason, source)
		VALUES (gen_random_uuid(), $1::uuid, 'phone', $2, 'abuse', 'risk')`,
		evTestTenant, ceremony.HashAccountIdentifier(wvSecret, maTestPhone)); err != nil {
		t.Fatal(err)
	}
	tx4, _ := pool.Begin(ctx)
	_, err = ceremony.SendMobileAuthCode(ctx, st, tx4, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone}, now)
	tx4.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrIdentifierBlocked) {
		t.Fatalf("blocked err = %v, want blocked", err)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM auth.blocked_identifiers WHERE identifier_hash = $1`,
		ceremony.HashAccountIdentifier(wvSecret, maTestPhone)); err != nil {
		t.Fatal(err)
	}

	// App-membership context resolution: account2 has active application
	// membership and no tenant membership, so public login resolves app
	// context and issues a session with empty tenant.
	if _, err := pool.Exec(ctx, `UPDATE auth.account_identifiers
		SET status = 'verified', verified_at = $2
		WHERE account_id = $1::uuid AND identifier_type = 'phone'`, evTestAcct2, now); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.application_memberships
		(id, application_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		evTestApp, evTestAcct2); err != nil {
		t.Fatal(err)
	}
	sent := maSend(t, ctx, pool, st, cfg, ceremony.MobileAuthSendParams{Phone: maTestPhone2}, now)
	if sent.ContextType != "app" || sent.TenantID != "" {
		t.Fatalf("app context send wrong: %+v", sent)
	}
	verified, err := maVerify(t, ctx, pool, st, cfg, ceremony.MobileAuthVerifyParams{Phone: maTestPhone2, Code: sent.Code}, now.Add(time.Minute), false)
	if err != nil {
		t.Fatalf("app context verify: %v", err)
	}
	if verified.Context.ContextType != "app" || verified.Context.AccountID != evTestAcct2 || verified.Session.SessionToken == "" {
		t.Fatalf("app context verify wrong: %+v", verified)
	}
}
