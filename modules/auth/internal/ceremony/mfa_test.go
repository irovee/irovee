package ceremony_test

// Wave-3b MFA behavior proofs on isolated scratch Postgres: TOTP
// enrollment/provisioning URI, valid/invalid/skew/replay semantics,
// recovery-code single use, tenant policy required/enrolled/grace
// evaluation, authenticator lifecycle, and lockout interplay with
// wave-2 accounts/login_attempts state.

import (
	"context"
	"encoding/base32"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

func mfaTestConfig() ceremony.Config {
	return ceremony.Config{PasswordPepper: cPep, TokenSecret: wvSecret}
}

// mfaWave3Setup returns an isolated migrated DB with one active
// application + account + tenant + active membership.
func mfaWave3Setup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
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
	if _, err := pool.Exec(ctx, `INSERT INTO auth.applications
		(id, realm_id, name, slug, status, created_by, updated_by)
		VALUES ($1::uuid, $2::uuid, 'test-app', 'test-app', 'active', $3::uuid, $3::uuid)`,
		cApp, cRealm, cAcct); err != nil {
		t.Fatalf("seed application: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.accounts
		(id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`,
		cAcct, cRealm); err != nil {
		t.Fatalf("seed account: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenants
		(id, name, slug, app_id, active) VALUES ($1::uuid, 'Test Org', 'test-org', $2::uuid, true)`,
		cOrg, cApp); err != nil {
		t.Fatalf("seed tenant: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		cOrg, cAcct); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
	return ctx, pool, store.New(pool)
}

func mfaEnrollAndVerify(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, now time.Time) ceremony.MFAEnrollResult {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	enrolled, err := ceremony.EnrollMFATOTP(ctx, st, tx, cfg, ceremony.MFAEnrollParams{
		TenantID: cOrg, AccountID: cAcct, Email: "admin@example.test", DisplayName: "phone",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("enroll: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	code := ceremony.MFATOTPCode(enrolled.Secret, now)
	if _, err := ceremony.VerifyMFAChallenge(ctx, st, tx2, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: enrolled.ChallengeID,
		FactorID: enrolled.FactorID, Code: code,
	}, now); err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("verify enrollment: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return enrolled
}

func mfaNewChallenge(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, cfg ceremony.Config, factorID string, now time.Time) string {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.CreateMFAChallenge(ctx, st, tx, cfg, cOrg, cAcct, factorID, "login", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("challenge: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return res.ChallengeID
}

func TestMFATOTPEnrollVerifySkewReplay(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	enrolled, err := ceremony.EnrollMFATOTP(ctx, st, tx, cfg, ceremony.MFAEnrollParams{
		TenantID: cOrg, AccountID: cAcct, Email: "admin@example.test", DisplayName: "phone",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("enroll: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if enrolled.Secret == "" || enrolled.FactorID == "" || enrolled.ChallengeID == "" {
		t.Fatalf("enroll result incomplete: %+v", enrolled)
	}
	if _, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(enrolled.Secret); err != nil {
		t.Fatalf("secret is not canonical base32: %v", err)
	}
	if !strings.HasPrefix(enrolled.OTPAuthURI, "otpauth://totp/") ||
		!strings.Contains(enrolled.OTPAuthURI, "secret="+enrolled.Secret) ||
		!strings.Contains(enrolled.OTPAuthURI, "digits=6") ||
		!strings.Contains(enrolled.OTPAuthURI, "period=30") ||
		!strings.Contains(enrolled.OTPAuthURI, "algorithm=SHA1") {
		t.Fatalf("provisioning URI wrong: %q", enrolled.OTPAuthURI)
	}
	if enrolled.Provider != "authy_compatible_totp" || enrolled.Period != 30 || enrolled.Digits != 6 || enrolled.Algorithm != "SHA1" {
		t.Fatalf("enroll metadata wrong: %+v", enrolled)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT encrypted_material FROM auth.authenticators WHERE id = $1::uuid`, enrolled.FactorID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "" || strings.Contains(stored, enrolled.Secret) || !strings.HasPrefix(stored, "sv1.") {
		t.Fatalf("secret must be sealed at rest, got %q", stored)
	}

	// Verify enrollment challenge with the current TOTP code.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	code := ceremony.MFATOTPCode(enrolled.Secret, now)
	if code == "" {
		t.Fatal("totp code empty")
	}
	verified, err := ceremony.VerifyMFAChallenge(ctx, st, tx2, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: enrolled.ChallengeID,
		FactorID: enrolled.FactorID, Code: code,
	}, now)
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("verify enrollment: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if verified.Status != "verified" || verified.MFALevel != "totp" || verified.StepUpExpiresAt == nil {
		t.Fatalf("verify result wrong: %+v", verified)
	}
	var factorStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.authenticators WHERE id = $1::uuid`, enrolled.FactorID).Scan(&factorStatus); err != nil {
		t.Fatal(err)
	}
	if factorStatus != "active" {
		t.Fatalf("pending factor must activate after verify, got %q", factorStatus)
	}

	// Same-step replay: second challenge with the identical code fails.
	replayChallenge := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx3, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: replayChallenge,
		FactorID: enrolled.FactorID, Code: code,
	}, now)
	if !errors.Is(err, ceremony.ErrMFAReplay) {
		tx3.Rollback(ctx)
		t.Fatalf("same-step replay must fail replay, got %v", err)
	}
	tx3.Rollback(ctx)

	// Next-step code inside +1 skew accepted.
	nextCode := ceremony.MFATOTPCode(enrolled.Secret, now.Add(30*time.Second))
	challenge2 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.VerifyMFAChallenge(ctx, st, tx4, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge2,
		FactorID: enrolled.FactorID, Code: nextCode,
	}, now)
	if err != nil {
		tx4.Rollback(ctx)
		t.Fatalf("+1 skew code must verify: %v", err)
	}
	if err := tx4.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if res.MFALevel != "totp" {
		t.Fatalf("skew verify level wrong: %+v", res)
	}

	// Outside skew (+2 steps) rejected.
	farCode := ceremony.MFATOTPCode(enrolled.Secret, now.Add(60*time.Second))
	challenge3 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx5, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx5, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge3,
		FactorID: enrolled.FactorID, Code: farCode,
	}, now)
	if !errors.Is(err, ceremony.ErrMFAInvalidCode) {
		tx5.Rollback(ctx)
		t.Fatalf("outside-skew code must fail invalid, got %v", err)
	}
	tx5.Rollback(ctx)

	// Wrong code rejected.
	challenge4 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx6, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	wrong := "000000"
	if code == wrong {
		wrong = "111111"
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx6, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge4,
		FactorID: enrolled.FactorID, Code: wrong,
	}, now)
	if !errors.Is(err, ceremony.ErrMFAInvalidCode) {
		tx6.Rollback(ctx)
		t.Fatalf("wrong code must fail invalid, got %v", err)
	}
	tx6.Rollback(ctx)

	// Stateless ±1 skew helper proof.
	if !ceremony.MFAVerifyTOTP(enrolled.Secret, ceremony.MFATOTPCode(enrolled.Secret, now.Add(-30*time.Second)), now) {
		t.Fatal("-1 skew code must be accepted")
	}
	if !ceremony.MFAVerifyTOTP(enrolled.Secret, ceremony.MFATOTPCode(enrolled.Secret, now.Add(30*time.Second)), now) {
		t.Fatal("+1 skew code must be accepted")
	}
	if ceremony.MFAVerifyTOTP(enrolled.Secret, ceremony.MFATOTPCode(enrolled.Secret, now.Add(60*time.Second)), now) {
		t.Fatal("+2 skew code must be rejected")
	}
}

func TestMFARecoveryCodeSingleUse(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	enrolled := mfaEnrollAndVerify(t, ctx, pool, st, cfg, now)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	generated, err := ceremony.GenerateMFARecoveryCodes(ctx, st, tx, cfg, cOrg, cAcct, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("generate recovery codes: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if len(generated.Codes) != 10 || generated.Count != 10 {
		t.Fatalf("expected 10 recovery codes, got %+v", generated)
	}
	seen := map[string]bool{}
	for _, c := range generated.Codes {
		if c == "" || seen[c] {
			t.Fatalf("duplicate/empty recovery code %q", c)
		}
		seen[c] = true
	}
	var active int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.authenticators
		WHERE account_id = $1::uuid AND authenticator_type = 'recovery' AND status = 'active'`, cAcct).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 10 {
		t.Fatalf("expected 10 active recovery rows, got %d", active)
	}
	var rawHits int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.authenticators
		WHERE account_id = $1::uuid AND authenticator_type = 'recovery' AND secret_hash = $2`, cAcct, generated.Codes[0]).Scan(&rawHits); err != nil {
		t.Fatal(err)
	}
	if rawHits != 0 {
		t.Fatal("raw recovery code persisted in plaintext")
	}
	var storedHash string
	if err := pool.QueryRow(ctx, `SELECT secret_hash FROM auth.authenticators
		WHERE account_id = $1::uuid AND authenticator_type = 'recovery' AND status = 'active'
		ORDER BY created_at LIMIT 1`, cAcct).Scan(&storedHash); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(storedHash, "$argon2id-secret$v=19$") {
		t.Fatalf("recovery hash must use purpose-bound profile, got %q", storedHash)
	}

	challenge1 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := ceremony.VerifyMFAChallenge(ctx, st, tx2, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge1,
		FactorID: enrolled.FactorID, Code: generated.Codes[0],
	}, now)
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("verify recovery code: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if verified.MFALevel != "recovery_code" {
		t.Fatalf("expected recovery_code level, got %+v", verified)
	}
	var retired int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.authenticators
		WHERE account_id = $1::uuid AND authenticator_type = 'recovery' AND status = 'retired'`, cAcct).Scan(&retired); err != nil {
		t.Fatal(err)
	}
	if retired != 1 {
		t.Fatalf("used recovery code must retire, got %d retired", retired)
	}

	// Same code on a second challenge fails.
	challenge2 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx3, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge2,
		FactorID: enrolled.FactorID, Code: generated.Codes[0],
	}, now)
	if !errors.Is(err, ceremony.ErrMFAInvalidCode) {
		tx3.Rollback(ctx)
		t.Fatalf("reused recovery code must be rejected, got %v", err)
	}
	tx3.Rollback(ctx)

	// Regenerate revokes old active set and issues 10 new.
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	regen, err := ceremony.GenerateMFARecoveryCodes(ctx, st, tx4, cfg, cOrg, cAcct, now.Add(time.Minute))
	if err != nil {
		tx4.Rollback(ctx)
		t.Fatalf("regenerate: %v", err)
	}
	if err := tx4.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if len(regen.Codes) != 10 {
		t.Fatalf("regenerate count: %d", len(regen.Codes))
	}
	var active2, revoked int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FILTER (WHERE status='active'), COUNT(*) FILTER (WHERE status='revoked')
		FROM auth.authenticators WHERE account_id = $1::uuid AND authenticator_type = 'recovery'`, cAcct).Scan(&active2, &revoked); err != nil {
		t.Fatal(err)
	}
	if active2 != 10 || revoked != 9 {
		t.Fatalf("regenerate active=%d revoked=%d, want 10/9", active2, revoked)
	}
}

func TestMFAPolicyEvaluation(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)

	eval, err := ceremony.EvaluateMFAPolicy(ctx, st, pool, cOrg, cAcct, now)
	if err != nil {
		t.Fatal(err)
	}
	if eval.Required || !eval.AllowedWithoutMFA || eval.MustChallenge || eval.MustEnroll {
		t.Fatalf("default policy evaluation wrong: %+v", eval)
	}
	def, err := ceremony.GetMFAPolicy(ctx, st, pool, cOrg, now)
	if err != nil {
		t.Fatal(err)
	}
	if def.Required || len(def.AllowedFactors) == 0 || len(def.StepUpActions) == 0 {
		t.Fatalf("default policy response wrong: %+v", def)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	policy, err := ceremony.UpsertMFAPolicy(ctx, st, tx, cOrg, cAcct, ceremony.MFAPolicyRequest{
		Required: true, AllowedFactors: []string{"authy_compatible_totp"},
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("upsert policy: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if !policy.Required {
		t.Fatalf("policy must be required: %+v", policy)
	}

	eval, err = ceremony.EvaluateMFAPolicy(ctx, st, pool, cOrg, cAcct, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !eval.Required || eval.Enrolled || !eval.WithinGrace || !eval.AllowedWithoutMFA || eval.MustEnroll {
		t.Fatalf("within-grace evaluation wrong: %+v", eval)
	}
	if eval.GraceUntil == nil || !eval.GraceUntil.After(now) {
		t.Fatalf("grace deadline missing: %+v", eval)
	}

	eval, err = ceremony.EvaluateMFAPolicy(ctx, st, pool, cOrg, cAcct, now.Add(8*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !eval.Required || eval.Enrolled || eval.WithinGrace || !eval.MustEnroll || eval.AllowedWithoutMFA {
		t.Fatalf("past-grace evaluation wrong: %+v", eval)
	}

	eval, err = ceremony.EvaluateMFAPolicyWithGrace(ctx, st, pool, cOrg, cAcct, 0, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !eval.MustEnroll || eval.WithinGrace {
		t.Fatalf("zero grace window must require enrollment: %+v", eval)
	}

	// Enroll + activate a factor: policy now requires a challenge.
	_ = mfaEnrollAndVerify(t, ctx, pool, st, cfg, now)
	eval, err = ceremony.EvaluateMFAPolicy(ctx, st, pool, cOrg, cAcct, now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !eval.Required || !eval.Enrolled || !eval.MustChallenge || eval.MustEnroll || eval.AllowedWithoutMFA {
		t.Fatalf("enrolled evaluation wrong: %+v", eval)
	}
	req, err := ceremony.MFAPolicyRequiresMFA(ctx, st, pool, cOrg, cAcct, now.Add(time.Hour))
	if err != nil || !req {
		t.Fatalf("MFAPolicyRequiresMFA = %v, %v", req, err)
	}

	// Unsupported legacy Authy provider is rejected.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.UpsertMFAPolicy(ctx, st, tx2, cOrg, cAcct, ceremony.MFAPolicyRequest{
		Required: true, AllowedFactors: []string{"legacy_authy_api"},
	}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrMFAUnsupportedFactor) {
		t.Fatalf("legacy authy provider must be rejected, got %v", err)
	}

	// Missing tenant / non-member fails closed.
	if _, err := ceremony.GetMFAPolicy(ctx, st, pool, "", now); err == nil {
		t.Fatal("empty tenant must fail closed")
	}
	if _, err := ceremony.EvaluateMFAPolicy(ctx, st, pool, cOrg, cApp, now); err == nil {
		t.Fatal("non-member evaluation must fail closed")
	}
}

func TestMFAAuthenticatorLifecycle(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	enrolled := mfaEnrollAndVerify(t, ctx, pool, st, cfg, now)

	// List shows active factor with safe projection (no secret/hash).
	items, err := ceremony.ListMFAAuthenticators(ctx, st, pool, cfg, cOrg, cAcct)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].ID != enrolled.FactorID || items[0].Type != "totp" || items[0].Status != "active" {
		t.Fatalf("listed factors wrong: %+v", items)
	}
	if items[0].Nickname != "phone" || items[0].FactorRef == "" {
		t.Fatalf("listed factor metadata missing: %+v", items[0])
	}

	// Rename active factor.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := ceremony.RenameMFAAuthenticator(ctx, st, tx, cfg, cOrg, cAcct, enrolled.FactorID, "work-phone", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("rename: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if renamed.Nickname != "work-phone" {
		t.Fatalf("rename projection wrong: %+v", renamed)
	}

	// Fresh step-up exists after verification; revoking invalidates it.
	fresh, err := ceremony.HasFreshMFAStepUp(ctx, st, pool, cOrg, cAcct, now)
	if err != nil || !fresh {
		t.Fatalf("fresh step-up = %v, %v", fresh, err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := ceremony.RevokeMFAAuthenticator(ctx, st, tx2, cfg, cOrg, cAcct, cAcct, enrolled.FactorID, "test", now)
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("revoke: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if revoked.Status != "revoked" {
		t.Fatalf("revoke projection wrong: %+v", revoked)
	}
	fresh, err = ceremony.HasFreshMFAStepUp(ctx, st, pool, cOrg, cAcct, now)
	if err != nil || fresh {
		t.Fatalf("revoke must invalidate step-up: fresh=%v err=%v", fresh, err)
	}
	// Revoked factor cannot create new challenges.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.CreateMFAChallenge(ctx, st, tx3, cfg, cOrg, cAcct, enrolled.FactorID, "login", now)
	tx3.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrMFAFactorNotFound) {
		t.Fatalf("revoked factor challenge must fail not found, got %v", err)
	}
}

func TestMFALockoutInterplay(t *testing.T) {
	ctx, pool, st := mfaWave3Setup(t)
	cfg := mfaTestConfig()
	now := time.Date(2026, 6, 13, 12, 0, 0, 0, time.UTC)
	enrolled := mfaEnrollAndVerify(t, ctx, pool, st, cfg, now)

	wrong := "000000"
	if ceremony.MFATOTPCode(enrolled.Secret, now) == wrong {
		wrong = "111111"
	}
	emailHash := "email-hash-lockout"
	for i := 0; i < 5; i++ {
		challenge := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = ceremony.VerifyMFAChallenge(ctx, st, tx, cfg, ceremony.MFAVerifyParams{
			TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge,
			FactorID: enrolled.FactorID, Code: wrong, EmailHash: emailHash,
		}, now)
		if err == nil {
			tx.Rollback(ctx)
			t.Fatalf("attempt %d: wrong code accepted", i)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
		if i == 4 && !errors.Is(err, ceremony.ErrAccountLocked) {
			t.Fatalf("fifth failure must lock account, got %v", err)
		}
	}
	var failedAttempts int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.login_attempts
		WHERE tenant_id = $1::uuid AND email_hash = $2 AND result = 'failed'`, cOrg, emailHash).Scan(&failedAttempts); err != nil {
		t.Fatal(err)
	}
	if failedAttempts != 5 {
		t.Fatalf("expected 5 failed login_attempts, got %d", failedAttempts)
	}

	// Even a valid code is denied while locked.
	challenge := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge,
		FactorID: enrolled.FactorID, Code: ceremony.MFATOTPCode(enrolled.Secret, now.Add(30*time.Second)),
		EmailHash: emailHash,
	}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrAccountLocked) {
		t.Fatalf("locked account must deny valid code, got %v", err)
	}

	// Unlock account then prove login_attempts lockout row denies.
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET failed_attempts = 0, locked_until = NULL WHERE id = $1::uuid`, cAcct); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.login_attempts
		(id, tenant_id, email_hash, result, locked_until)
		VALUES (gen_random_uuid(), $1::uuid, $2, 'failed', $3)`, cOrg, emailHash, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	challenge2 := mfaNewChallenge(t, ctx, pool, st, cfg, enrolled.FactorID, now)
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.VerifyMFAChallenge(ctx, st, tx2, cfg, ceremony.MFAVerifyParams{
		TenantID: cOrg, AccountID: cAcct, ChallengeID: challenge2,
		FactorID: enrolled.FactorID, Code: ceremony.MFATOTPCode(enrolled.Secret, now.Add(30*time.Second)),
		EmailHash: emailHash,
	}, now)
	tx2.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrAccountLocked) {
		t.Fatalf("login_attempts lockout must deny, got %v", err)
	}
}
