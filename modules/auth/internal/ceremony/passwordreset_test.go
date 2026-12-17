package ceremony_test

// Password-reset flow proofs on isolated scratch Postgres: uniform
// unknown/inactive/blocked responses, hashed single-use token, expiry/
// replay/attempt-limit, Argon2id rotation, password policy + history
// reuse rejection, first-credential creation, session/refresh-token
// revocation, and notifer-facing raw token return.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func passwordResetSetup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	ctx, pool, st := emailVerificationSetup(t)
	seedEmailIdentifier(t, ctx, pool, evTestAcct, "person@example.test", "verified")
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		evTestTenant, evTestAcct); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.authenticators
		(id, account_id, authenticator_type, profile_version, realm_id, secret_hash,
		 status, created_by, updated_by, force_change_required)
		VALUES (gen_random_uuid(), $1::uuid, 'password', 'v1', $2::uuid, $3,
		 'active', $1::uuid, $1::uuid, false)`, evTestAcct, evTestRealm, legacyVector); err != nil {
		t.Fatalf("seed authenticator: %v", err)
	}
	return ctx, pool, st
}

func prRequest(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, email string, now time.Time) ceremony.PasswordResetRequested {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	requested, err := ceremony.RequestPasswordReset(ctx, st, tx, cfg, ceremony.PasswordResetRequestParams{
		ApplicationID: evTestApp, AppSlug: "test-app", RealmID: evTestRealm,
		TenantID: evTestTenant, Email: email,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("request reset: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return requested
}

func prConfirm(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, ref, token, password string, now time.Time, commit bool) (ceremony.PasswordResetConfirmed, error) {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.ConfirmPasswordReset(ctx, st, tx, cfg, ceremony.PasswordResetConfirmParams{
		ResetRef: ref, ResetToken: token, NewPassword: password,
	}, now)
	if commit {
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	} else {
		tx.Rollback(ctx)
	}
	return res, err
}

func TestPasswordResetUniformUnknownBlockedInactive(t *testing.T) {
	ctx, pool, st := passwordResetSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Unknown email: zero result, nil error (uniform response).
	unknown := prRequest(t, ctx, pool, st, cfg, "nobody@example.test", now)
	if unknown.Token != "" || unknown.ResetRef != "" {
		t.Fatalf("unknown email must not issue token: %+v", unknown)
	}

	// Inactive account: zero result, nil error.
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended' WHERE id = $1::uuid`, evTestAcct); err != nil {
		t.Fatal(err)
	}
	inactive := prRequest(t, ctx, pool, st, cfg, "person@example.test", now)
	if inactive.Token != "" || inactive.ResetRef != "" {
		t.Fatalf("inactive account must not issue token: %+v", inactive)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'active' WHERE id = $1::uuid`, evTestAcct); err != nil {
		t.Fatal(err)
	}

	// Blocked identifier: zero result, nil error.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.blocked_identifiers
		(id, tenant_id, identifier_type, identifier_hash, reason, source)
		VALUES (gen_random_uuid(), $1::uuid, 'email', $2, 'abuse', 'risk')`,
		evTestTenant, ceremony.HashAccountIdentifier(wvSecret, "person@example.test")); err != nil {
		t.Fatal(err)
	}
	blocked := prRequest(t, ctx, pool, st, cfg, "person@example.test", now)
	if blocked.Token != "" || blocked.ResetRef != "" {
		t.Fatalf("blocked identifier must not issue token: %+v", blocked)
	}
}

func TestPasswordResetConfirmRotatesPasswordAndRevokesSessions(t *testing.T) {
	ctx, pool, st := passwordResetSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Issue an active session/refresh pair before reset.
	txS, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := ceremony.IssueSession(ctx, st, txS, cfg, ceremony.SessionParams{
		AccountID: evTestAcct, ApplicationID: evTestApp, RealmID: evTestRealm,
		TenantID: evTestTenant, UserID: evTestAcct, ClientID: evTestApp,
		ContextType: "tenant", AssuranceLevel: "aal1", AuthMethods: []string{"password"},
	}, now)
	if err != nil {
		txS.Rollback(ctx)
		t.Fatalf("issue session: %v", err)
	}
	if err := txS.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	const oldPassword = "OldStrongPass1"
	oldHash, err := ceremony.HashPassword(oldPassword, cPep)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.authenticators SET secret_hash = $2 WHERE account_id = $1::uuid`, evTestAcct, oldHash); err != nil {
		t.Fatal(err)
	}
	requested := prRequest(t, ctx, pool, st, cfg, "person@example.test", now)
	if requested.Token == "" || requested.ResetRef == "" || requested.AccountID != evTestAcct {
		t.Fatalf("request incomplete: %+v", requested)
	}
	var storedHash string
	if err := pool.QueryRow(ctx, `SELECT token_hash FROM auth.password_reset_tokens WHERE id = $1::uuid`, requested.ResetRef).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if storedHash == requested.Token || storedHash == "" {
		t.Fatalf("raw reset token persisted: %q", storedHash)
	}

	confirmed, err := prConfirm(t, ctx, pool, st, cfg, requested.ResetRef, requested.Token, "NewStrongPass1", now.Add(time.Minute), true)
	if err != nil {
		t.Fatalf("confirm: %v", err)
	}
	if confirmed.Status != "password_reset" || confirmed.NextAction != "login" {
		t.Fatalf("confirm result wrong: %+v", confirmed)
	}

	// New password authenticates; old one does not.
	tx1, _ := pool.Begin(ctx)
	err = ceremony.AuthenticateWithPassword(ctx, st, tx1, cfg, evTestAcct, "NewStrongPass1", now.Add(2*time.Minute))
	tx1.Rollback(ctx)
	if err != nil {
		t.Fatalf("new password must authenticate: %v", err)
	}
	tx2, _ := pool.Begin(ctx)
	err = ceremony.AuthenticateWithPassword(ctx, st, tx2, cfg, evTestAcct, oldPassword, now.Add(3*time.Minute))
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrInvalidCredentials) {
		t.Fatalf("old password err = %v, want invalid credentials", err)
	}

	// Session/refresh token/family revoked.
	tx3, _ := pool.Begin(ctx)
	_, err = ceremony.ValidateSessionToken(ctx, st, tx3, cfg, pair.SessionToken, now.Add(4*time.Minute))
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrSessionRevoked) {
		t.Fatalf("session validate err = %v, want revoked", err)
	}
	var activeRefresh, activeFamilies int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.refresh_tokens
		WHERE account_id = $1::uuid AND (revoked_at IS NULL OR status <> 'revoked')`, evTestAcct).Scan(&activeRefresh); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.refresh_families
		WHERE account_id = $1::uuid AND revoked_at IS NULL`, evTestAcct).Scan(&activeFamilies); err != nil {
		t.Fatal(err)
	}
	if activeRefresh != 0 || activeFamilies != 0 {
		t.Fatalf("refresh tokens/families not revoked: tokens=%d families=%d", activeRefresh, activeFamilies)
	}

	// Replay of consumed ref fails.
	_, err = prConfirm(t, ctx, pool, st, cfg, requested.ResetRef, requested.Token, "AnotherPass2", now.Add(5*time.Minute), false)
	if !errors.Is(err, ceremony.ErrTokenConsumed) {
		t.Fatalf("replay err = %v, want consumed", err)
	}

	// History reuse: reset again and try the original password.
	requested2 := prRequest(t, ctx, pool, st, cfg, "person@example.test", now.Add(6*time.Minute))
	if requested2.Token == "" {
		t.Fatal("second reset request should issue token")
	}
	_, err = prConfirm(t, ctx, pool, st, cfg, requested2.ResetRef, requested2.Token, oldPassword, now.Add(7*time.Minute), false)
	if !errors.Is(err, ceremony.ErrPasswordReused) {
		t.Fatalf("history reuse err = %v, want reused", err)
	}
	// Weak password rejected by default policy (upper/lower/number/min length).
	_, err = prConfirm(t, ctx, pool, st, cfg, requested2.ResetRef, requested2.Token, "weak", now.Add(7*time.Minute), false)
	if !errors.Is(err, ceremony.ErrPasswordPolicy) {
		t.Fatalf("weak password err = %v, want policy", err)
	}
	// Token still active after validation failures, then succeeds.
	if _, err := prConfirm(t, ctx, pool, st, cfg, requested2.ResetRef, requested2.Token, "ThirdStrongPass3", now.Add(8*time.Minute), true); err != nil {
		t.Fatalf("second valid confirm: %v", err)
	}
}

func TestPasswordResetExpiryAttemptsAndPolicy(t *testing.T) {
	ctx, pool, st := passwordResetSetup(t)
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)

	// Expired token rejected and marked expired.
	requested := prRequest(t, ctx, pool, st, cfg, "person@example.test", now)
	_, err := prConfirm(t, ctx, pool, st, cfg, requested.ResetRef, requested.Token, "NewStrongPass1", now.Add(cfgTtl(2*time.Hour)), true)
	if !errors.Is(err, ceremony.ErrTokenExpired) {
		t.Fatalf("expired err = %v, want expired", err)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.password_reset_tokens WHERE id = $1::uuid`, requested.ResetRef).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "expired" {
		t.Fatalf("expired token status = %q", status)
	}

	// Attempt budget invalidates after 5 wrong tokens.
	requested2 := prRequest(t, ctx, pool, st, cfg, "person@example.test", now.Add(3*time.Hour))
	for i := 0; i < cfg.CodeAttempts; i++ {
		_, err := prConfirm(t, ctx, pool, st, cfg, requested2.ResetRef, "wrong-token", "NewStrongPass1", now.Add(3*time.Hour+time.Duration(i)*time.Second), true)
		if i < cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTokenMismatch) {
			t.Fatalf("attempt %d err = %v, want mismatch", i+1, err)
		}
		if i == cfg.CodeAttempts-1 && !errors.Is(err, ceremony.ErrTooManyAttempts) {
			t.Fatalf("final attempt err = %v, want too many attempts", err)
		}
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.password_reset_tokens WHERE id = $1::uuid`, requested2.ResetRef).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "invalidated" {
		t.Fatalf("attempt-exhausted token status = %q", status)
	}

	// Configured tenant policy requires symbol + min length 12.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.password_policies
		(id, tenant_id, connection_id, minimum_length, maximum_length, require_uppercase, require_lowercase,
		 require_number, require_symbol, password_history_count, status, version)
		VALUES (gen_random_uuid(), $1::uuid, gen_random_uuid(), 12, 128, true, true, true, true, 5, 'active', 1)`,
		evTestTenant); err != nil {
		t.Fatal(err)
	}
	requested3 := prRequest(t, ctx, pool, st, cfg, "person@example.test", now.Add(4*time.Hour))
	_, err = prConfirm(t, ctx, pool, st, cfg, requested3.ResetRef, requested3.Token, "NoSymbolPass12", now.Add(4*time.Hour+time.Minute), false)
	if !errors.Is(err, ceremony.ErrPasswordPolicy) {
		t.Fatalf("policy symbol err = %v, want policy", err)
	}
	if _, err := prConfirm(t, ctx, pool, st, cfg, requested3.ResetRef, requested3.Token, "WithSymbolPass12!", now.Add(4*time.Hour+time.Minute), true); err != nil {
		t.Fatalf("policy compliant confirm: %v", err)
	}
}

func TestPasswordResetFirstCredentialCreation(t *testing.T) {
	ctx, pool, st := passwordResetSetup(t)
	// Remove the seeded authenticator so first-credential recovery must create one.
	if _, err := pool.Exec(ctx, `DELETE FROM auth.authenticators WHERE account_id = $1::uuid`, evTestAcct); err != nil {
		t.Fatal(err)
	}
	cfg := evCfg()
	now := time.Now().UTC().Truncate(time.Second)
	requested := prRequest(t, ctx, pool, st, cfg, "person@example.test", now)
	if requested.Token == "" {
		t.Fatal("first-credential reset must issue token")
	}
	if _, err := prConfirm(t, ctx, pool, st, cfg, requested.ResetRef, requested.Token, "FreshPass123", now.Add(time.Minute), true); err != nil {
		t.Fatalf("first-credential confirm: %v", err)
	}
	tx, _ := pool.Begin(ctx)
	err := ceremony.AuthenticateWithPassword(ctx, st, tx, cfg, evTestAcct, "FreshPass123", now.Add(2*time.Minute))
	tx.Rollback(ctx)
	if err != nil {
		t.Fatalf("first credential must authenticate: %v", err)
	}
}
