package ceremony_test

// Wave-2 behavior proofs on isolated scratch Postgres: identifier
// resolution with deleted_at/status predicates and normalized-hash
// matching, blocked/breached/IP-risk checks, security events,
// API-key issue/validate/revoke with legacy hash compat, client
// secret issue/rotate/validate, tenant-scoped session admin, and
// full refresh-family revocation on reuse. Skips when
// IROVEE_TEST_PG_DSN is unset, like every pilot DB test.
import (
	"context"
	"crypto/hmac"
	cryptorand "crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	wvTenant = cOrg
	wvUser   = cAcct
	wvSecret = "test-secret"
	wvEmail  = "Admin@Example.com"
)

func wave2Pool(t *testing.T) (*pgxpool.Pool, *store.Store) {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../../db/migrations/0001_auth_core.up.sql",
		"../../db/migrations/0002_auth_bulk.up.sql",
	} {
		ddl, err := readWave2DDL(t, mig)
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
	return pool, store.New(pool)
}

func wave2Cfg() ceremony.Config {
	return ceremony.Config{PasswordPepper: cPep, TokenSecret: wvSecret}
}

// wave2Setup builds an isolated DB with both auth migrations applied
// and returns the context, pool, and store (same *store.Store the
// ceremonies take).
func wave2Setup(t *testing.T) (context.Context, *pgxpool.Pool, *store.Store) {
	t.Helper()
	pool, st := wave2Pool(t)
	return context.Background(), pool, st
}

func readWave2DDL(t *testing.T, path string) ([]byte, error) {
	t.Helper()
	return os.ReadFile(path)
}

func TestIdentifierHashCompat(t *testing.T) {
	// Exact carried construction: HMAC-SHA256(secret,
	// "account-identifier|"+lower(trim(value))), lowercase hex.
	want := ceremony.HashAccountIdentifier("secret", "person@example.test")
	if got := ceremony.HashAccountIdentifier("secret", " Person@Example.Test "); got != want {
		t.Fatalf("normalized identifier hash = %q, want %q", got, want)
	}
	if got := ceremony.HashAccountIdentifier("different", "person@example.test"); got == want {
		t.Fatal("identifier hash did not change with its realm secret")
	}
	if len(want) != 64 {
		t.Fatalf("identifier hash must be 64 hex chars, got %d", len(want))
	}
}

func TestClientSecretProfile(t *testing.T) {
	hash, err := ceremony.HashSecret("opaque-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id-secret$v=19$") {
		t.Fatalf("secret must use the purpose-bound profile, got %q", hash)
	}
	if !ceremony.VerifySecret(hash, "opaque-secret-value") {
		t.Fatal("fresh secret hash must verify")
	}
	if ceremony.VerifySecret(hash, "wrong") {
		t.Fatal("wrong secret must not verify")
	}
	if ceremony.VerifySecret(legacyVector, "opaque-secret-value") {
		t.Fatal("password hashes must never validate as client secrets")
	}
	if ceremony.VerifySecret("", "opaque-secret-value") || ceremony.VerifySecret(hash, "") {
		t.Fatal("empty inputs must fail closed")
	}
}

func seedIdentifier(t *testing.T, ctx context.Context, pool *pgxpool.Pool, accountID, email, status string, deleted bool) {
	t.Helper()
	hash := ceremony.HashAccountIdentifier(wvSecret, email)
	var deletedAt any
	if deleted {
		deletedAt = time.Now().UTC().Truncate(time.Second)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.account_identifiers
		(id, account_id, display_value_encrypted, identifier_type, normalized_hash,
		 realm_id, status, created_by, updated_by, deleted_at)
		VALUES (gen_random_uuid(), $1::uuid, 'sealed', 'email', $2, $3::uuid, $4, $1::uuid, $1::uuid, $5)`,
		accountID, hash, cRealm, status, deletedAt); err != nil {
		t.Fatalf("seed identifier: %v", err)
	}
}

func TestResolveAccountPredicates(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	seedIdentifier(t, ctx, pool, cAcct, wvEmail, "verified", false)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	acct, err := ceremony.ResolveAccount(ctx, st, tx, wave2Cfg(), cRealm, "email", "  ADMIN@example.com ", []string{"verified"})
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("resolve: %v", err)
	}
	tx.Rollback(ctx)
	if acct != cAcct {
		t.Fatalf("resolved account = %s, want %s", acct, cAcct)
	}

	// Unknown identifier fails closed.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveAccount(ctx, st, tx2, wave2Cfg(), cRealm, "email", "nobody@example.com", nil)
	tx2.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("unknown identifier must fail unknown, got %v", err)
	}
}

func TestResolveAccountStatusPredicates(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	// Retired identifier: login (nil statuses) still resolves the
	// row — account is active — but a verified-only consumer rejects.
	seedIdentifier(t, ctx, pool, cAcct, "retired@example.com", "retired", false)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveAccount(ctx, st, tx, wave2Cfg(), cRealm, "email", "retired@example.com", []string{"verified", "pending"})
	tx.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("retired identifier must not resolve for verified-only, got %v", err)
	}

	// Soft-deleted identifier never resolves.
	seedIdentifier(t, ctx, pool, cAcct, "gone@example.com", "verified", true)
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveAccount(ctx, st, tx2, wave2Cfg(), cRealm, "email", "gone@example.com", nil)
	tx2.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("deleted identifier must not resolve, got %v", err)
	}
}

func TestResolveAccountInactive(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	seedIdentifier(t, ctx, pool, cAcct, wvEmail, "verified", false)
	if _, err := pool.Exec(ctx, `UPDATE auth.accounts SET status = 'suspended' WHERE id = $1::uuid`, cAcct); err != nil {
		t.Fatal(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ResolveAccount(ctx, st, tx, wave2Cfg(), cRealm, "email", wvEmail, nil)
	tx.Rollback(ctx)
	if err != ceremony.ErrAccountInactive {
		t.Fatalf("suspended account must fail inactive, got %v", err)
	}
}

func TestBlockedIdentifierDenies(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	now := time.Now().UTC().Truncate(time.Second)
	hash := ceremony.HashAccountIdentifier(wvSecret, wvEmail)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.blocked_identifiers
		(id, tenant_id, identifier_type, identifier_hash, reason, source, blocked_until)
		VALUES (gen_random_uuid(), $1::uuid, 'email', $2, 'abuse', 'risk', $3)`,
		wvTenant, hash, now.Add(time.Hour)); err != nil {
		t.Fatalf("seed block: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.CheckIdentifierBlocked(ctx, st, tx, wave2Cfg(), wvTenant, "email", wvEmail, now)
	tx.Rollback(ctx)
	if err != ceremony.ErrIdentifierBlocked {
		t.Fatalf("live block must deny, got %v", err)
	}

	// Lapsed window no longer denies.
	if _, err := pool.Exec(ctx, `UPDATE auth.blocked_identifiers SET blocked_until = $1 WHERE identifier_hash = $2`,
		now.Add(-time.Hour), hash); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.CheckIdentifierBlocked(ctx, st, tx2, wave2Cfg(), wvTenant, "email", wvEmail, now)
	tx2.Rollback(ctx)
	if err != nil {
		t.Fatalf("lapsed block must allow, got %v", err)
	}
}

func TestFederatedResolution(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	conn := "0198f1a4-7c0e-7f1f-8f1f-8f1f8f1f8f1f"
	if _, err := pool.Exec(ctx, `INSERT INTO auth.federated_identities
		(id, account_id, connection_id, provider_subject_hash, realm_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'sub-123', $3::uuid, 'active', $1::uuid, $1::uuid)`,
		cAcct, conn, cRealm); err != nil {
		t.Fatalf("seed federated: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	acct, err := ceremony.LookupFederatedAccount(ctx, st, tx, cRealm, conn, "sub-123")
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("federated resolve: %v", err)
	}
	tx.Rollback(ctx)
	if acct != cAcct {
		t.Fatalf("federated account = %s, want %s", acct, cAcct)
	}

	if _, err := pool.Exec(ctx, `UPDATE auth.federated_identities SET status = 'suspended'`); err != nil {
		t.Fatal(err)
	}
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.LookupFederatedAccount(ctx, st, tx2, cRealm, conn, "sub-123")
	tx2.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("suspended link must not resolve, got %v", err)
	}
}

func TestIPRiskBlocks(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	now := time.Now().UTC().Truncate(time.Second)
	prefix := ceremony.HashIPPrefix("203.0.113.7")
	if _, err := pool.Exec(ctx, `INSERT INTO auth.ip_risk_states
		(id, tenant_id, ip_prefix_hash, failure_count, risk_score, status, window_started_at, blocked_until)
		VALUES (gen_random_uuid(), $1::uuid, $2, 9, 95, 'blocked', $3, $4)`,
		wvTenant, prefix, now.Add(-time.Hour), now.Add(time.Hour)); err != nil {
		t.Fatalf("seed ip risk: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.CheckIPBlocked(ctx, st, tx, wvTenant, "203.0.113.7", now)
	tx.Rollback(ctx)
	if err != ceremony.ErrIPBlocked {
		t.Fatalf("blocked prefix must deny, got %v", err)
	}
	// Same /24, different host: still blocked (prefix semantics).
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.CheckIPBlocked(ctx, st, tx2, wvTenant, "203.0.113.200", now)
	tx2.Rollback(ctx)
	if err != ceremony.ErrIPBlocked {
		t.Fatalf("same /24 must deny, got %v", err)
	}
}

func TestBreachSignalsAndSecurityEvents(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	now := time.Now().UTC().Truncate(time.Second)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.breached_credential_events
		(id, tenant_id, user_id, resolution_status) VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'open')`,
		wvTenant, cAcct); err != nil {
		t.Fatalf("seed breach: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	open, err := ceremony.OpenBreachSignals(ctx, st, tx, wvTenant, cAcct)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if !open {
		tx.Rollback(ctx)
		t.Fatal("open breach must signal")
	}
	if err := ceremony.RecordSecurityEvent(ctx, st, tx, ceremony.SecurityEventParams{
		TenantID: wvTenant, EventType: "credential.breach_open",
		UserID: cAcct, Decision: "challenge", ReasonCodes: []string{"breach_open"},
	}, now); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("record event: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events WHERE tenant_id = $1::uuid`, wvTenant).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("security event must persist, got %d", n)
	}
}

func issueWave2Pair(t *testing.T, ctx context.Context, pool *pgxpool.Pool, st *store.Store, now time.Time) ceremony.IssuedPair {
	t.Helper()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := ceremony.IssueSession(ctx, st, tx, wave2Cfg(), ceremony.SessionParams{
		AccountID: cAcct, ApplicationID: cApp, RealmID: cRealm,
		TenantID: wvTenant, UserID: wvUser, ClientID: cApp,
		ContextType: "app", AssuranceLevel: "aal1", AuthMethods: []string{"password"},
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	return pair
}

func TestAPIKeyLifecycle(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	now := time.Now().UTC().Truncate(time.Second)
	future := now.Add(24 * time.Hour)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, rec, err := ceremony.IssueAPIKey(ctx, st, tx, wave2Cfg(), ceremony.APIKeyParams{
		TenantID: wvTenant, Name: "ci-key", OwnerType: "user", OwnerID: wvUser,
		AllowedScopes: []string{"read", "write"}, AllowedPermissions: []string{"docs.read"},
		ExpiresAt: &future,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(raw, "pk_test_") {
		t.Fatalf("default env must mint test prefixes, got %q", raw[:8])
	}
	if rec.KeyPrefix == "" || rec.KeyHash == "" || len(rec.KeyHash) != 64 {
		t.Fatalf("stored key must carry prefix + HMAC hash, got %+v", rec)
	}

	// Validate: ok + last-used stamp.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ceremony.ValidateAPIKey(ctx, st, tx2, wave2Cfg(), raw, "iph", now.Add(time.Minute))
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("validate: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got.ID != rec.ID || got.TenantID != wvTenant {
		t.Fatalf("validated record mismatch: %+v", got)
	}
	if got.LastUsedAt == nil {
		t.Fatal("validate must stamp last use")
	}
	if got.AllowedScopes != "read write" {
		t.Fatalf("scopes must round-trip space-joined, got %q", got.AllowedScopes)
	}

	// Unknown key fails closed.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ValidateAPIKey(ctx, st, tx3, wave2Cfg(), "pk_test_nope", "", now)
	tx3.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("unknown key must fail unknown, got %v", err)
	}

	// Wildcard grants are rejected at issuance (exact-only).
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = ceremony.IssueAPIKey(ctx, st, tx4, wave2Cfg(), ceremony.APIKeyParams{
		TenantID: wvTenant, Name: "wild", AllowedPermissions: []string{"docs.*"},
	}, now)
	tx4.Rollback(ctx)
	if err == nil {
		t.Fatal("wildcard grant must be rejected")
	}

	// Revoke: tenant-scoped, then denied.
	tx5, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.RevokeAPIKey(ctx, st, tx5, wvTenant, rec.ID, wvUser, "leak", now); err != nil {
		tx5.Rollback(ctx)
		t.Fatalf("revoke: %v", err)
	}
	if err := tx5.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx6, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ValidateAPIKey(ctx, st, tx6, wave2Cfg(), raw, "", now)
	tx6.Rollback(ctx)
	// Carried order: status is checked before revocation, so a
	// revoked key reports inactive — exactly like the reference.
	if err != ceremony.ErrAPIKeyInactive {
		t.Fatalf("revoked key must fail inactive, got %v", err)
	}

	// Cross-tenant revoke reports unknown (no existence oracle).
	tx7, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.RevokeAPIKey(ctx, st, tx7, cApp, rec.ID, wvUser, "x", now)
	tx7.Rollback(ctx)
	if err != ceremony.ErrTokenUnknown {
		t.Fatalf("cross-tenant revoke must fail unknown, got %v", err)
	}
}

func TestAPIKeyLegacyHashAndExpiry(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	now := time.Now().UTC().Truncate(time.Second)

	// Pre-HMAC row (plain SHA-256 lookup hash) keeps validating.
	legacyRaw := "pk_test_legacy-row-1234567890abcdefgh"
	legacySum := sha256.Sum256([]byte(legacyRaw))
	legacyHash := hex.EncodeToString(legacySum[:])
	if _, err := pool.Exec(ctx, `INSERT INTO auth.api_keys
		(id, tenant_id, owner_type, owner_id, key_prefix, key_hash, name, status)
		VALUES (gen_random_uuid(), $1::uuid, 'user', $2, 'pk_test_', $3, 'legacy', 'active')`,
		wvTenant, wvUser, legacyHash); err != nil {
		t.Fatalf("seed legacy key: %v", err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ceremony.ValidateAPIKey(ctx, st, tx, wave2Cfg(), legacyRaw, "", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("legacy key must validate, got %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got.Name != "legacy" {
		t.Fatalf("legacy record mismatch: %+v", got)
	}

	// Expired key fails expired (nil expiry = no expiry, covered above).
	past := now.Add(-time.Hour)
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, _, err := ceremony.IssueAPIKey(ctx, st, tx2, wave2Cfg(), ceremony.APIKeyParams{
		TenantID: wvTenant, Name: "short", ExpiresAt: &past,
	}, now)
	if err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("issue: %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ValidateAPIKey(ctx, st, tx3, wave2Cfg(), raw, "", now)
	tx3.Rollback(ctx)
	if err != ceremony.ErrAPIKeyExpired {
		t.Fatalf("expired key must fail expired, got %v", err)
	}
}

func TestClientSecretRotate(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	now := time.Now().UTC().Truncate(time.Second)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw, first, err := ceremony.IssueClientSecret(ctx, st, tx, wave2Cfg(), cApp, cApp, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue secret: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(raw, "cs_test_") {
		t.Fatalf("default env must mint test secret prefixes, got %q", raw)
	}

	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.ValidateClientSecret(ctx, st, tx2, cApp, cApp, raw, now); err != nil {
		tx2.Rollback(ctx)
		t.Fatalf("validate secret: %v", err)
	}
	tx2.Rollback(ctx)

	// Rotate with overlap: old stays valid, both rows present.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	raw2, _, err := ceremony.RotateClientSecret(ctx, st, tx3, wave2Cfg(), cApp, cApp, wvUser, time.Hour, false, now)
	if err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("rotate: %v", err)
	}
	if err := tx3.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := ceremony.ValidateClientSecret(ctx, st, tx4, cApp, cApp, raw, now.Add(time.Minute)); err != nil {
		tx4.Rollback(ctx)
		t.Fatalf("overlapped old secret must validate: %v", err)
	}
	if err := ceremony.ValidateClientSecret(ctx, st, tx4, cApp, cApp, raw2, now.Add(time.Minute)); err != nil {
		tx4.Rollback(ctx)
		t.Fatalf("new secret must validate: %v", err)
	}
	if err := ceremony.ValidateClientSecret(ctx, st, tx4, cApp, cApp, "cs_test_wrong", now); err != ceremony.ErrTokenMismatch {
		tx4.Rollback(ctx)
		t.Fatalf("wrong secret must mismatch, got %v", err)
	}
	tx4.Rollback(ctx)
	var retiring string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.client_secrets WHERE id = $1::uuid`, first.ID).Scan(&retiring); err != nil {
		t.Fatal(err)
	}
	if retiring != "retiring" {
		t.Fatalf("rotated secret must retire, got %q", retiring)
	}

	// Overlap above 7d is rejected.
	tx5, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = ceremony.RotateClientSecret(ctx, st, tx5, wave2Cfg(), cApp, cApp, wvUser, 8*24*time.Hour, false, now)
	tx5.Rollback(ctx)
	if err == nil {
		t.Fatal("overlap above 7d must be rejected")
	}

	// Rotate with revoke-now: old secret dies immediately.
	tx6, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := ceremony.RotateClientSecret(ctx, st, tx6, wave2Cfg(), cApp, cApp, wvUser, 0, true, now.Add(2*time.Hour)); err != nil {
		tx6.Rollback(ctx)
		t.Fatalf("rotate revoke-now: %v", err)
	}
	if err := tx6.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx7, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	err = ceremony.ValidateClientSecret(ctx, st, tx7, cApp, cApp, raw, now.Add(3*time.Hour))
	tx7.Rollback(ctx)
	if err == nil {
		t.Fatal("revoked old secret must not validate")
	}
}

func seedMembership(t *testing.T, ctx context.Context, pool *pgxpool.Pool, tenantID, accountID string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.tenant_memberships
		(id, tenant_id, account_id, status, created_by, updated_by)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, 'active', $2::uuid, $2::uuid)`,
		tenantID, accountID); err != nil {
		t.Fatalf("seed membership: %v", err)
	}
}

func TestSessionAdminListRevoke(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	seedMembership(t, ctx, pool, wvTenant, wvUser)
	now := time.Now().UTC().Truncate(time.Second)
	pair := issueWave2Pair(t, ctx, pool, st, now)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	items, err := ceremony.ListTenantSessions(ctx, st, tx, wvTenant, wvUser, "", "", 100, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("list: %v", err)
	}
	tx.Rollback(ctx)
	if len(items) != 1 {
		t.Fatalf("admin list must return the tenant session, got %d", len(items))
	}
	if items[0].UserID != wvUser || items[0].TenantID != wvTenant || items[0].Status != "active" {
		t.Fatalf("admin projection mismatch: %+v", items[0])
	}

	// Non-member actor is denied.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ListTenantSessions(ctx, st, tx2, wvTenant, cApp, "", "", 100, now)
	tx2.Rollback(ctx)
	if err == nil {
		t.Fatal("non-member list must be denied")
	}

	// Revoke then validate fails revoked.
	tx3, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	revoked, err := ceremony.RevokeTenantSession(ctx, st, tx3, wvTenant, wvUser, pair.SessionID, "operator", now)
	if err != nil {
		tx3.Rollback(ctx)
		t.Fatalf("revoke: %v", err)
	}
	if err := tx3.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if revoked.Status != "revoked" {
		t.Fatalf("revoked projection must show revoked, got %+v", revoked)
	}
	tx4, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.ValidateSessionToken(ctx, st, tx4, wave2Cfg(), pair.SessionToken, now.Add(time.Minute))
	tx4.Rollback(ctx)
	if err != ceremony.ErrSessionRevoked {
		t.Fatalf("revoked session must fail revoked, got %v", err)
	}
}

func TestRefreshReuseRevokesFamilyAndSessions(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	seedAccount(t, ctx, pool, legacyVector)
	now := time.Now().UTC().Truncate(time.Second)
	pair := issueWave2Pair(t, ctx, pool, st, now)

	// Rotate once: successor + consumed predecessor.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	pair2, err := ceremony.RefreshSessionToken(ctx, st, tx, wave2Cfg(), pair.RefreshToken, now.Add(time.Minute))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("rotate: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Rotation must preserve bindings and version, not widen scope.
	txc, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	nextTok, err := st.LookupRefreshTokenByHash(ctx, txc, mustRefreshDigest(t, wave2Cfg(), pair2.RefreshToken))
	if err != nil {
		txc.Rollback(ctx)
		t.Fatal(err)
	}
	txc.Rollback(ctx)
	if nextTok == nil {
		t.Fatal("rotated refresh token must persist")
	}
	if nextTok.AuthorizationVersion != 1 {
		t.Fatalf("rotation must carry authorization version, got %d", nextTok.AuthorizationVersion)
	}
	nextSess, err := func() (*struct{ UserID, ClientID string }, error) {
		txs, err := pool.Begin(ctx)
		if err != nil {
			return nil, err
		}
		defer txs.Rollback(ctx)
		sess, err := st.LookupSessionByID(ctx, txs, pair2.SessionID)
		if err != nil || sess == nil {
			return nil, err
		}
		return &struct{ UserID, ClientID string }{sess.UserID, sess.ClientID}, nil
	}()
	if err != nil {
		t.Fatal(err)
	}
	if nextSess.UserID != wvUser || nextSess.ClientID != cApp {
		t.Fatalf("rotation must carry user/client bindings, got %+v", nextSess)
	}

	// Replay the consumed predecessor: reuse detected.
	tx2, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = ceremony.RefreshSessionToken(ctx, st, tx2, wave2Cfg(), pair.RefreshToken, now.Add(2*time.Minute))
	if err != ceremony.ErrReuseDetected {
		tx2.Rollback(ctx)
		t.Fatalf("reuse must be detected, got %v", err)
	}
	if err := tx2.Commit(ctx); err != nil {
		t.Fatal(err)
	}

	// Whole family revoked (consumed predecessor included), all
	// account sessions down, forensic marker + security event set.
	var active int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.refresh_tokens
		WHERE refresh_family_id = (SELECT refresh_family_id FROM auth.refresh_tokens WHERE id = $1::uuid)
		AND status <> 'revoked'`, pair.RefreshID).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if active != 0 {
		t.Fatalf("family must be fully revoked, %d tokens live", active)
	}
	var live int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.sessions
		WHERE account_id = $1::uuid AND status = 'active'`, cAcct).Scan(&live); err != nil {
		t.Fatal(err)
	}
	if live != 0 {
		t.Fatalf("all account sessions must be revoked, %d live", live)
	}
	var flagged int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.refresh_tokens WHERE id = $1::uuid AND reuse_detected_at IS NOT NULL`,
		pair.RefreshID).Scan(&flagged); err != nil {
		t.Fatal(err)
	}
	if flagged != 1 {
		t.Fatal("presented token must carry reuse_detected_at")
	}
	var events int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.security_events
		WHERE tenant_id = $1::uuid AND event_type = 'refresh_token.reuse_detected' AND decision = 'deny'`,
		wvTenant).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events != 1 {
		t.Fatalf("reuse must record one deny security event, got %d", events)
	}
}

func mustRefreshDigest(t *testing.T, cfg ceremony.Config, raw string) string {
	t.Helper()
	// Mirror of tokenDigest(secret,"refresh",raw) — HMAC-SHA256 hex.
	mac := hmac.New(sha256.New, []byte(wvSecret))
	mac.Write([]byte("refresh"))
	mac.Write([]byte("|"))
	mac.Write([]byte(raw))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestJWKSForRealm(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	priv, err := rsa.GenerateKey(cryptorand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
	if _, err := pool.Exec(ctx, `INSERT INTO auth.jwt_signing_keys
		(id, realm_id, algorithm, kid, status, encrypted_private_key, public_key_pem, fingerprint)
		VALUES (gen_random_uuid(), $1::uuid, 'RS256', 'test-kid-1', 'active', 'sealed', $2, 'fp')`,
		cRealm, pubPEM); err != nil {
		t.Fatalf("seed key: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.jwt_signing_keys
		(id, realm_id, algorithm, kid, status, encrypted_private_key, public_key_pem, fingerprint)
		VALUES (gen_random_uuid(), $1::uuid, 'RS256', 'test-kid-2', 'retiring', 'sealed', $2, 'fp2')`,
		cRealm, pubPEM); err != nil {
		t.Fatalf("seed retiring key: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.jwt_signing_keys
		(id, realm_id, algorithm, kid, status, encrypted_private_key, public_key_pem, fingerprint)
		VALUES (gen_random_uuid(), $1::uuid, 'ES256', 'test-kid-3', 'active', 'sealed', $2, 'fp3')`,
		cRealm, pubPEM); err != nil {
		t.Fatalf("seed non-rsa key: %v", err)
	}

	doc, err := ceremony.JWKSForRealm(ctx, st, pool, cRealm)
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	keys, ok := doc["keys"].([]any)
	if !ok {
		t.Fatalf("jwks document must carry keys, got %#v", doc)
	}
	if len(keys) != 2 {
		t.Fatalf("jwks must serve active + retiring RSA keys only, got %d", len(keys))
	}
	first, ok := keys[0].(map[string]any)
	if !ok {
		t.Fatalf("jwks entry shape: %#v", keys[0])
	}
	if first["kty"] != "RSA" || first["use"] != "sig" || first["alg"] != "RS256" || first["kid"] == "" {
		t.Fatalf("jwks entry must be a sig RSA key, got %#v", first)
	}
	n, _ := first["n"].(string)
	e, _ := first["e"].(string)
	if n == "" || e == "" {
		t.Fatalf("jwks entry must carry n/e, got %#v", first)
	}
	// e must encode the public exponent.
	if got := big.NewInt(0); true {
		raw, err := base64.RawURLEncoding.DecodeString(e)
		if err != nil {
			t.Fatalf("decode e: %v", err)
		}
		got.SetBytes(raw)
		if got.Int64() != int64(priv.PublicKey.E) {
			t.Fatalf("jwks exponent mismatch: %d", got.Int64())
		}
	}

	// Unknown realm: empty list, not an error.
	other := "0198f1a4-7c0e-7f2f-8f2f-8f2f8f2f8f2f"
	doc2, err := ceremony.JWKSForRealm(ctx, st, pool, other)
	if err != nil {
		t.Fatalf("jwks unknown realm: %v", err)
	}
	if keys2, _ := doc2["keys"].([]any); len(keys2) != 0 {
		t.Fatalf("unknown realm must yield empty keys, got %#v", doc2)
	}
}
