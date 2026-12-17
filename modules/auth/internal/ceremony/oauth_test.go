package ceremony_test

// Wave-3a OAuth2/OIDC behavior proofs on isolated scratch Postgres:
// authorize with PKCE S256 and exact redirect matching, authorization
// code consume-once exchange with client auth + hash compatibility,
// refresh grant delegating to wave-2 rotation with scope narrowing,
// consent lifecycle incl. covered refresh revocation, device flow
// interval/slow_down, CSRF issue/validate, and resource-server scope /
// origin enforcement. Skips when IROVEE_TEST_PG_DSN is unset.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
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
	oAuthRealm  = "0198f1a4-7c0e-7c01-8c01-8c018c018c01"
	oAuthApp    = "0198f1a4-7c0e-7b01-8b01-8b018b018b01"
	oAuthApp2   = "0198f1a4-7c0e-7b02-8b02-8b028b028b02"
	oAuthTenant = "0198f1a4-7c0e-7a01-8a01-8a018a018a01"
	oAuthTen2   = "0198f1a4-7c0e-7a02-8a02-8a028a028a02"
	oAuthAcct   = "0198f1a4-7c0e-7d01-8d01-8d018d018d01"
)

func oauthTestPool(t *testing.T) (*pgxpool.Pool, *store.Store) {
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
	return pool, store.New(pool)
}

func oauthTestCfg() ceremony.Config {
	return ceremony.Config{PasswordPepper: cPep, TokenSecret: "oauth-test-token-secret"}
}

func newTestV7(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	ms := time.Now().UnixMilli()
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func seedOAuthBase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	now := time.Now().UTC()
	stmts := []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO auth.identity_realms (id, configuration_region, issuer, name, passkey_relying_party_id, passkey_relying_party_name, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'us', 'https://auth.example.com', 'Test Realm', 'auth.example.com', 'Test', 'test-realm', 'active', $1::uuid, $1::uuid, $2, $2)`, []any{oAuthRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'Test App', $2::uuid, 'test-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{oAuthApp, oAuthRealm, now}},
		{`INSERT INTO auth.applications (id, name, realm_id, slug, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'Other App', $2::uuid, 'other-app', 'active', $1::uuid, $1::uuid, $3, $3)`, []any{oAuthApp2, oAuthRealm, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'Test Tenant', 'test-tenant', true, $2::uuid, $3, $3)`, []any{oAuthTenant, oAuthApp, now}},
		{`INSERT INTO auth.tenants (id, name, slug, active, app_id, created_at, updated_at)
			VALUES ($1::uuid, 'Other Tenant', 'other-tenant', true, $2::uuid, $3, $3)`, []any{oAuthTen2, oAuthApp2, now}},
		{`INSERT INTO auth.accounts (id, principal_type, realm_id, status, created_by, updated_by, created_at, updated_at)
			VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid, $3, $3)`, []any{oAuthAcct, oAuthRealm, now}},
		{`INSERT INTO auth.application_memberships (id, application_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`, []any{"0198f1a4-7c0e-7d11-8d11-8d118d118d11", oAuthApp, oAuthAcct, now}},
		{`INSERT INTO auth.tenant_memberships (id, tenant_id, account_id, status, created_by, updated_by, accepted_at, created_at, updated_at)
			VALUES ($1::uuid, $2::uuid, $3::uuid, 'active', $3::uuid, $3::uuid, $4, $4, $4)`, []any{"0198f1a4-7c0e-7d12-8d12-8d128d128d12", oAuthTenant, oAuthAcct, now}},
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s.sql, s.args...); err != nil {
			t.Fatalf("seed oauth base: %v", err)
		}
	}
}

type oauthClientOpts struct {
	Secret       string
	Redirects    string
	GrantTypes   string
	DefaultScope string
	RequirePKCE  bool
	Confidential bool
	FirstParty   bool
	AllowRefresh bool
}

func seedOAuthClient(t *testing.T, ctx context.Context, pool *pgxpool.Pool, appID string, opts oauthClientOpts) string {
	t.Helper()
	id := newTestV7(t)
	now := time.Now().UTC()
	secretHash := ""
	if opts.Secret != "" {
		h, err := ceremony.HashSecret(opts.Secret)
		if err != nil {
			t.Fatal(err)
		}
		secretHash = h
	}
	if opts.GrantTypes == "" {
		opts.GrantTypes = "authorization_code refresh_token"
	}
	if opts.DefaultScope == "" {
		opts.DefaultScope = "openid profile email"
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.clients
		(id, application_id, name, secret_hash, redirect_uris, grant_types, default_scopes,
		 confidential, disabled, require_pkce, allow_refresh, first_party, status,
		 authorization_code_lifetime_seconds, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, 'OAuth Test Client', $3, $4, $5, $6, $7, false, $8, $9, $10, 'active', 300, $11, $11)`,
		id, appID, secretHash, opts.Redirects, opts.GrantTypes, opts.DefaultScope,
		opts.Confidential, opts.RequirePKCE, opts.AllowRefresh, opts.FirstParty, now); err != nil {
		t.Fatalf("seed client: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_settings
		(id, application_id, client_id, settings, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, '{"allowed_audiences":["api"],"default_audience":"api"}'::jsonb, $4, $4)`,
		newTestV7(t), appID, id, now); err != nil {
		t.Fatalf("seed client settings: %v", err)
	}
	return id
}

func seedOAuthScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, appID, name string) string {
	t.Helper()
	id := newTestV7(t)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.scopes (id, application_id, name, description, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, now(), now())`, id, appID, name, name); err != nil {
		t.Fatalf("seed scope: %v", err)
	}
	return id
}

func seedOAuthClientScope(t *testing.T, ctx context.Context, pool *pgxpool.Pool, appID, clientID, scopeID string) {
	t.Helper()
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_scopes (id, application_id, client_id, scope_id, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, now(), now())`, newTestV7(t), appID, clientID, scopeID); err != nil {
		t.Fatalf("seed client scope: %v", err)
	}
}

func pkceChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func needOAuthErr(t *testing.T, err error, code string) {
	t.Helper()
	if !ceremony.IsOAuthError(err, code) {
		t.Fatalf("want oauth error %q, got %v", code, err)
	}
}

func TestOAuthAuthorizePKCEAndCodeExchange(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "client-secret-1", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	cfg := oauthTestCfg()
	now := time.Now().UTC().Truncate(time.Second)
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	challenge := pkceChallenge(verifier)

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	res, err := ceremony.Authorize(ctx, st, tx, cfg, ceremony.AuthorizeParams{
		ResponseType: "code", ClientID: clientID,
		RedirectURI: "https://app.example.com/callback",
		Scope:       "openid email", Audience: "api", State: "state-1", Nonce: "nonce-1",
		CodeChallenge: challenge, CodeChallengeMethod: "S256",
		AccountID: oAuthAcct,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("authorize: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(res.RedirectURI)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "https" || parsed.Host != "app.example.com" || parsed.Path != "/callback" {
		t.Fatalf("unexpected redirect = %q", res.RedirectURI)
	}
	code := parsed.Query().Get("code")
	if code == "" || code != res.Code || parsed.Query().Get("state") != "state-1" {
		t.Fatalf("redirect params = %q", res.RedirectURI)
	}
	var codeHash string
	var expires time.Time
	if err := pool.QueryRow(ctx, `SELECT code_hash, expires_at FROM auth.authorization_codes WHERE code_hash = $1`,
		ceremony.HashOAuthToken(code)).Scan(&codeHash, &expires); err != nil {
		t.Fatalf("stored code lookup: %v", err)
	}
	if codeHash == code {
		t.Fatal("raw authorization code must never be stored")
	}
	if expires.Sub(now) != 5*time.Minute {
		t.Fatalf("authorization code TTL = %s, want 5m (client lifetime)", expires.Sub(now))
	}

	// Validation failures: exact redirect, response_type, scope subset,
	// required PKCE, S256-only, openid nonce.
	badCases := []struct {
		name   string
		params ceremony.AuthorizeParams
		code   string
	}{
		{"redirect prefix", ceremony.AuthorizeParams{ResponseType: "code", ClientID: clientID, RedirectURI: "https://app.example.com/callback/extra", Scope: "openid", Nonce: "n", CodeChallenge: challenge, CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "invalid_request"},
		{"response type", ceremony.AuthorizeParams{ResponseType: "token", ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid", Nonce: "n", CodeChallenge: challenge, CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "unsupported_response_type"},
		{"scope widening", ceremony.AuthorizeParams{ResponseType: "code", ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid admin", Nonce: "n", CodeChallenge: challenge, CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "invalid_scope"},
		{"pkce required", ceremony.AuthorizeParams{ResponseType: "code", ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid", Nonce: "n", CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "invalid_request"},
		{"pkce plain", ceremony.AuthorizeParams{ResponseType: "code", ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid", Nonce: "n", CodeChallenge: "plain", CodeChallengeMethod: "plain", AccountID: oAuthAcct}, "invalid_request"},
		{"nonce required", ceremony.AuthorizeParams{ResponseType: "code", ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid", CodeChallenge: challenge, CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "invalid_request"},
		{"unknown client", ceremony.AuthorizeParams{ResponseType: "code", ClientID: newTestV7(t), RedirectURI: "https://app.example.com/callback", Scope: "openid", Nonce: "n", CodeChallenge: challenge, CodeChallengeMethod: "S256", AccountID: oAuthAcct}, "invalid_client"},
	}
	for _, tc := range badCases {
		tx, _ := pool.Begin(ctx)
		_, err := ceremony.Authorize(ctx, st, tx, cfg, tc.params, now)
		tx.Rollback(ctx)
		needOAuthErr(t, err, tc.code)
	}

	// Exchange: wrong PKCE verifier fails without consuming the code.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "client-secret-1",
		Code: code, RedirectURI: "https://app.example.com/callback", CodeVerifier: "wrong-verifier",
	}, now)
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")

	// Wrong redirect_uri fails invalid_grant.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "client-secret-1",
		Code: code, RedirectURI: "https://app.example.com/other", CodeVerifier: verifier,
	}, now)
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")

	// Wrong client secret fails invalid_client.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "wrong-secret",
		Code: code, RedirectURI: "https://app.example.com/callback", CodeVerifier: verifier,
	}, now)
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_client")

	// Correct exchange succeeds and consumes the code once.
	tx, _ = pool.Begin(ctx)
	tok, err := ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "client-secret-1",
		Code: code, RedirectURI: "https://app.example.com/callback", CodeVerifier: verifier,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("exchange: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if tok.AccessToken == "" || tok.RefreshToken == "" || tok.TokenType != "Bearer" || tok.Scope != "openid email" {
		t.Fatalf("token response = %+v", tok)
	}
	var consumed *time.Time
	if err := pool.QueryRow(ctx, `SELECT consumed_at FROM auth.authorization_codes WHERE code_hash = $1`,
		ceremony.HashOAuthToken(code)).Scan(&consumed); err != nil {
		t.Fatal(err)
	}
	if consumed == nil {
		t.Fatal("exchange must mark authorization code consumed")
	}
	// Scope/audience persisted onto the wave-2 refresh token.
	refreshHash := hmacHex(cfg.TokenSecret, "refresh", tok.RefreshToken)
	var storedScope, storedAudience string
	if err := pool.QueryRow(ctx, `SELECT COALESCE(scope,''), COALESCE(audience,'') FROM auth.refresh_tokens WHERE token_hash = $1`, refreshHash).
		Scan(&storedScope, &storedAudience); err != nil {
		t.Fatal(err)
	}
	if storedScope != "openid email" || storedAudience != "api" {
		t.Fatalf("refresh scope/audience = %q/%q", storedScope, storedAudience)
	}

	// Consume-once: replay fails invalid_grant.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "client-secret-1",
		Code: code, RedirectURI: "https://app.example.com/callback", CodeVerifier: verifier,
	}, now)
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")
}

func hmacHex(secret, scope, value string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(scope))
	mac.Write([]byte("|"))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil))
}

func TestOAuthClientSecretAuthenticationAndHashes(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "legacy-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: false, Confidential: true, AllowRefresh: true,
	})
	cfg := oauthTestCfg()
	now := time.Now().UTC().Truncate(time.Second)
	tx, _ := pool.Begin(ctx)
	clientRec, err := ceremony.LookupOAuthClient(ctx, st, tx, clientID)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	var storedHash string
	if err := tx.QueryRow(ctx, `SELECT secret_hash FROM auth.clients WHERE id = $1::uuid`, clientID).Scan(&storedHash); err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if !strings.HasPrefix(storedHash, "$argon2id-secret$v=19$") || !ceremony.VerifySecret(storedHash, "legacy-client-secret") {
		t.Fatalf("client secret hash profile incompatible: %q", storedHash)
	}
	if err := ceremony.AuthenticateOAuthClient(ctx, st, tx, clientRec, "legacy-client-secret", now); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("legacy hash auth: %v", err)
	}
	needOAuthErr(t, ceremony.AuthenticateOAuthClient(ctx, st, tx, clientRec, "wrong", now), "invalid_client")
	needOAuthErr(t, ceremony.AuthenticateOAuthClient(ctx, st, tx, clientRec, "", now), "invalid_client")

	// Once client_secrets rows exist, only those verifiers are accepted;
	// the legacy client.secret_hash must not remain a backdoor.
	rawNew, _, err := ceremony.IssueClientSecret(ctx, st, tx, cfg, oAuthApp, clientID, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue client secret: %v", err)
	}
	tx.Commit(ctx)
	// Note: IssueClientSecret creates row but doesn't change client.secret_hash;
	// authenticate through fresh tx.
	tx, _ = pool.Begin(ctx)
	if err := ceremony.AuthenticateOAuthClient(ctx, st, tx, clientRec, rawNew, now.Add(time.Minute)); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("client_secrets auth: %v", err)
	}
	needOAuthErr(t, ceremony.AuthenticateOAuthClient(ctx, st, tx, clientRec, "legacy-client-secret", now.Add(time.Minute)), "invalid_client")
	tx.Rollback(ctx)

	// Disabled client fails unauthorized_client.
	if _, err := pool.Exec(ctx, `UPDATE auth.clients SET disabled = true WHERE id = $1::uuid`, clientID); err != nil {
		t.Fatal(err)
	}
	tx, _ = pool.Begin(ctx)
	disabled := *clientRec
	disabled.Disabled = true
	needOAuthErr(t, ceremony.AuthenticateOAuthClient(ctx, st, tx, &disabled, rawNew, now), "unauthorized_client")
	tx.Rollback(ctx)
}

func TestOAuthRefreshGrantDelegatesRotationAndNarrowsScope(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "refresh-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	otherClientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "other-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	cfg := oauthTestCfg()
	now := time.Now().UTC().Truncate(time.Second)
	verifier := "refresh-verifier-1234567890abcdefghijklmnopqrstuvwxyz"
	tx, _ := pool.Begin(ctx)
	res, err := ceremony.Authorize(ctx, st, tx, cfg, ceremony.AuthorizeParams{
		ResponseType: "code", ClientID: clientID,
		RedirectURI: "https://app.example.com/callback",
		Scope:       "openid profile email", Audience: "api", Nonce: "n1",
		CodeChallenge: pkceChallenge(verifier), CodeChallengeMethod: "S256",
		AccountID: oAuthAcct,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	tx, _ = pool.Begin(ctx)
	first, err := ceremony.ExchangeAuthorizationCode(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "authorization_code", ClientID: clientID, ClientSecret: "refresh-client-secret",
		Code: res.Code, RedirectURI: "https://app.example.com/callback", CodeVerifier: verifier,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("exchange: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if first.RefreshToken == "" {
		t.Fatal("code exchange must mint refresh token for allow_refresh client")
	}

	// Client mismatch fails invalid_grant.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.RefreshOAuthToken(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "refresh_token", ClientID: otherClientID, ClientSecret: "other-client-secret",
		RefreshToken: first.RefreshToken,
	}, now.Add(time.Minute))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")

	// Narrow scope to openid.
	tx, _ = pool.Begin(ctx)
	second, err := ceremony.RefreshOAuthToken(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "refresh_token", ClientID: clientID, ClientSecret: "refresh-client-secret",
		RefreshToken: first.RefreshToken, Scope: "openid",
	}, now.Add(time.Minute))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("refresh: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if second.AccessToken == "" || second.RefreshToken == "" || second.RefreshToken == first.RefreshToken {
		t.Fatalf("refresh response = %+v", second)
	}
	if second.Scope != "openid" {
		t.Fatalf("narrowed scope = %q, want openid", second.Scope)
	}
	// Wave-2 rotation carried bindings + version and marked predecessor consumed.
	oldHash := hmacHex(cfg.TokenSecret, "refresh", first.RefreshToken)
	newHash := hmacHex(cfg.TokenSecret, "refresh", second.RefreshToken)
	var oldStatus, newStatus, newScope string
	var newGen, newVersion int
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.refresh_tokens WHERE token_hash = $1`, oldHash).Scan(&oldStatus); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT status, COALESCE(scope,''), generation, authorization_version FROM auth.refresh_tokens WHERE token_hash = $1`, newHash).
		Scan(&newStatus, &newScope, &newGen, &newVersion); err != nil {
		t.Fatal(err)
	}
	if oldStatus != "consumed" || newStatus != "active" || newGen != 1 || newVersion != 1 {
		t.Fatalf("rotation state old=%q new=%q gen=%d ver=%d", oldStatus, newStatus, newGen, newVersion)
	}
	if newScope != "openid" {
		t.Fatalf("persisted narrowed scope = %q, want openid", newScope)
	}

	// Scope expansion from the narrowed token fails invalid_grant without consuming it.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.RefreshOAuthToken(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "refresh_token", ClientID: clientID, ClientSecret: "refresh-client-secret",
		RefreshToken: second.RefreshToken, Scope: "openid email",
	}, now.Add(2*time.Minute))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")

	// Replaying the consumed predecessor is detected by wave-2 rotation and
	// the sentinel is preserved for the caller to commit revocations.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.RefreshOAuthToken(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "refresh_token", ClientID: clientID, ClientSecret: "refresh-client-secret",
		RefreshToken: first.RefreshToken,
	}, now.Add(3*time.Minute))
	if !errors.Is(err, ceremony.ErrReuseDetected) {
		tx.Rollback(ctx)
		t.Fatalf("replay must surface reuse sentinel, got %v", err)
	}
	needOAuthErr(t, err, "invalid_grant")
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	// Family + sessions revoked by wave-2.
	var familyActive, sessionsActive int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.refresh_tokens
		WHERE refresh_family_id = (SELECT refresh_family_id FROM auth.refresh_tokens WHERE token_hash = $1)
		AND status <> 'revoked'`, oldHash).Scan(&familyActive); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM auth.sessions WHERE account_id = $1::uuid AND status = 'active'`, oAuthAcct).Scan(&sessionsActive); err != nil {
		t.Fatal(err)
	}
	if familyActive != 0 || sessionsActive != 0 {
		t.Fatalf("reuse must revoke family and sessions: family=%d sessions=%d", familyActive, sessionsActive)
	}
}

func TestOAuthClientScopesResourcesOriginsAndRedirects(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "scope-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	now := time.Now().UTC().Truncate(time.Second)
	openidID := seedOAuthScope(t, ctx, pool, oAuthApp, "openid")
	emailID := seedOAuthScope(t, ctx, pool, oAuthApp, "email")
	seedOAuthClientScope(t, ctx, pool, oAuthApp, clientID, openidID)
	seedOAuthClientScope(t, ctx, pool, oAuthApp, clientID, emailID)

	tx, _ := pool.Begin(ctx)
	clientRec, err := ceremony.LookupOAuthClient(ctx, st, tx, clientID)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	scope, err := ceremony.ClientScopeForRequest(ctx, st, tx, clientRec, "")
	tx.Rollback(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if scope != "email openid" {
		t.Fatalf("explicit client_scopes default = %q, want email openid", scope)
	}
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ClientScopeForRequest(ctx, st, tx, clientRec, "profile")
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_scope")
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ClientScopeForRequest(ctx, st, tx, clientRec, "openid *")
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_scope")

	// Exact redirect matching incl. client_redirect_uris row.
	if !ceremony.RedirectAllowed("https://app.example.com/callback, https://other.example.com/cb", "https://app.example.com/callback") {
		t.Fatal("exact redirect should match")
	}
	if ceremony.RedirectAllowed("https://app.example.com/callback", "https://app.example.com/callback/extra") {
		t.Fatal("prefix redirect must not match")
	}
	if ceremony.RedirectAllowed("https://app.example.com/callback", "https://*.example.com/callback") {
		t.Fatal("wildcard redirect URI must not be accepted")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_redirect_uris
		(id, application_id, client_id, redirect_uri, uri_type, status, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'https://second.example.com/cb', 'callback', 'active', now(), now())`,
		newTestV7(t), oAuthApp, clientID); err != nil {
		t.Fatalf("seed redirect row: %v", err)
	}
	tx, _ = pool.Begin(ctx)
	redirectRows, err := st.ListClientRedirectURIs(ctx, tx, oAuthApp, clientID)
	tx.Rollback(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ceremony.RedirectAllowedExact(clientRec.RedirectUris, redirectRows, "https://second.example.com/cb") {
		t.Fatal("stored redirect row must be allowed exactly")
	}
	if ceremony.RedirectAllowedExact(clientRec.RedirectUris, redirectRows, "https://second.example.com/cb2") {
		t.Fatal("stored redirect row must not prefix-match")
	}

	// Web origins exact match only.
	if _, err := pool.Exec(ctx, `INSERT INTO auth.client_web_origins
		(id, application_id, client_id, origin, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, 'https://app.example.com', now(), now())`,
		newTestV7(t), oAuthApp, clientID); err != nil {
		t.Fatalf("seed web origin: %v", err)
	}
	tx, _ = pool.Begin(ctx)
	origins, err := st.ListOAuthClientWebOrigins(ctx, tx, oAuthApp, clientID)
	tx.Rollback(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !ceremony.WebOriginAllowed(origins, "https://app.example.com") {
		t.Fatal("exact origin must match")
	}
	if ceremony.WebOriginAllowed(origins, "https://app.example.com/") || ceremony.WebOriginAllowed(origins, "https://evil.example.com") {
		t.Fatal("origin match must be exact")
	}
	if ceremony.WebOriginAllowed([]string{"*"}, "https://app.example.com") {
		t.Fatal("wildcard origin must never widen")
	}

	// Resource-server grant scopes exact intersection.
	rsID := newTestV7(t)
	openidScopeID := newTestV7(t)
	emailScopeID := newTestV7(t)
	grantID := newTestV7(t)
	for _, sql := range []string{
		`INSERT INTO auth.resource_servers (id, application_id, name, identifier, status, created_at, updated_at)
			VALUES ('` + rsID + `'::uuid, '` + oAuthApp + `'::uuid, 'API', 'api', 'active', now(), now())`,
		`INSERT INTO auth.resource_server_scopes (id, application_id, resource_server_id, scope_key, status, created_at, updated_at)
			VALUES ('` + openidScopeID + `'::uuid, '` + oAuthApp + `'::uuid, '` + rsID + `'::uuid, 'openid', 'active', now(), now())`,
		`INSERT INTO auth.resource_server_scopes (id, application_id, resource_server_id, scope_key, status, created_at, updated_at)
			VALUES ('` + emailScopeID + `'::uuid, '` + oAuthApp + `'::uuid, '` + rsID + `'::uuid, 'email', 'active', now(), now())`,
		`INSERT INTO auth.client_grants (id, application_id, client_id, resource_server_id, status, created_at, updated_at)
			VALUES ('` + grantID + `'::uuid, '` + oAuthApp + `'::uuid, '` + clientID + `'::uuid, '` + rsID + `'::uuid, 'active', now(), now())`,
		`INSERT INTO auth.client_grant_scopes (id, application_id, client_grant_id, resource_server_scope_id, created_at, updated_at)
			VALUES ('` + newTestV7(t) + `'::uuid, '` + oAuthApp + `'::uuid, '` + grantID + `'::uuid, '` + openidScopeID + `'::uuid, now(), now())`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatalf("seed resource grant: %v", err)
		}
	}
	tx, _ = pool.Begin(ctx)
	grant, err := st.ResolveResourceServerGrant(ctx, tx, oAuthApp, clientID, "api")
	tx.Rollback(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if grant == nil || len(grant.AllowedScopes) != 1 || grant.AllowedScopes[0] != "openid" {
		t.Fatalf("resource grant = %+v", grant)
	}
	granted, err := ceremony.ResolveGrantedClientScope([]string{"openid", "email"}, grant.AllowedScopes, "")
	if err != nil || granted != "openid" {
		t.Fatalf("granted default scope = %q, %v", granted, err)
	}
	if _, err := ceremony.ResolveGrantedClientScope([]string{"openid", "email"}, grant.AllowedScopes, "email"); !ceremony.IsOAuthError(err, "invalid_scope") {
		t.Fatalf("scope outside grant err = %v", err)
	}
	if _, err := ceremony.ResolveGrantedClientScope([]string{"openid", "*"}, []string{"openid"}, "*"); !ceremony.IsOAuthError(err, "invalid_scope") {
		t.Fatalf("wildcard scope err = %v", err)
	}
	_ = now
}

func TestOAuthConsentLifecycle(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Redirects: "https://app.example.com/callback", RequirePKCE: true,
		Confidential: false, AllowRefresh: true,
	})
	firstPartyClientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Redirects: "https://app.example.com/callback", RequirePKCE: true,
		Confidential: false, AllowRefresh: true, FirstParty: true,
	})
	principal := ceremony.ConsentPrincipal{TenantID: oAuthTenant, UserID: oAuthAcct}

	prompt, err := ceremony.ConsentPrompt(ctx, st, pool, principal, ceremony.ConsentPromptParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "email openid", State: "s1",
	})
	if err != nil {
		t.Fatalf("prompt: %v", err)
	}
	if !prompt.RequiresPrompt || prompt.AlreadyGranted || prompt.FirstParty ||
		strings.Join(prompt.RequestedScopes, " ") != "email openid" || prompt.State != "s1" {
		t.Fatalf("prompt = %+v", prompt)
	}
	// First-party clients skip consent.
	fpPrompt, err := ceremony.ConsentPrompt(ctx, st, pool, principal, ceremony.ConsentPromptParams{
		ClientID: firstPartyClientID, RedirectURI: "https://app.example.com/callback", Scope: "openid",
	})
	if err != nil {
		t.Fatalf("first-party prompt: %v", err)
	}
	if !fpPrompt.FirstParty || fpPrompt.RequiresPrompt {
		t.Fatalf("first-party prompt = %+v", fpPrompt)
	}
	// Cross-tenant boundary: tenant from another application fails closed.
	if _, err := ceremony.ConsentPrompt(ctx, st, pool, ceremony.ConsentPrincipal{TenantID: oAuthTen2, UserID: oAuthAcct}, ceremony.ConsentPromptParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid",
	}); !ceremony.IsOAuthError(err, "access_denied") {
		t.Fatalf("cross-tenant consent err = %v", err)
	}
	if _, err := ceremony.ConsentPrompt(ctx, st, pool, ceremony.ConsentPrincipal{TenantID: oAuthTenant}, ceremony.ConsentPromptParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid",
	}); !ceremony.IsOAuthError(err, "access_denied") {
		t.Fatalf("missing user consent err = %v", err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	tx, _ := pool.Begin(ctx)
	decision, err := ceremony.ConsentDecide(ctx, st, tx, principal, ceremony.ConsentDecisionParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback",
		Scope: "email openid", State: "s1", Decision: "accept",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("accept: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if decision.Decision != "accept" || decision.GrantID == "" {
		t.Fatalf("decision = %+v", decision)
	}
	wantScopes, _, wantHash := ceremony.NormalizeConsentScopes("openid email")
	var scopeHash, scopesJSON, status string
	if err := pool.QueryRow(ctx, `SELECT scope_hash, scopes_json::text, status FROM auth.consent_grants WHERE id = $1::uuid`, decision.GrantID).
		Scan(&scopeHash, &scopesJSON, &status); err != nil {
		t.Fatal(err)
	}
	if scopeHash != wantHash || status != "active" || !strings.Contains(scopesJSON, "email") || !strings.Contains(scopesJSON, "openid") {
		t.Fatalf("stored grant hash=%q scopes=%s status=%q (want scopes %v)", scopeHash, scopesJSON, status, wantScopes)
	}
	// Order-independent active grant lookup; idempotent re-accept.
	prompt, err = ceremony.ConsentPrompt(ctx, st, pool, principal, ceremony.ConsentPromptParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid email",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !prompt.AlreadyGranted || prompt.RequiresPrompt {
		t.Fatalf("prompt after accept = %+v", prompt)
	}
	tx, _ = pool.Begin(ctx)
	again, err := ceremony.ConsentDecide(ctx, st, tx, principal, ceremony.ConsentDecisionParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback",
		Scope: "openid email", Decision: "accept",
	}, now.Add(time.Second))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	tx.Commit(ctx)
	if again.GrantID != decision.GrantID {
		t.Fatalf("idempotent accept grant = %q, want %q", again.GrantID, decision.GrantID)
	}
	// Deny redirects with access_denied + state.
	tx, _ = pool.Begin(ctx)
	deny, err := ceremony.ConsentDecide(ctx, st, tx, principal, ceremony.ConsentDecisionParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback",
		Scope: "profile", State: "s-deny", Decision: "deny",
	}, now.Add(2*time.Second))
	tx.Rollback(ctx)
	if err != nil {
		t.Fatalf("deny: %v", err)
	}
	if deny.Decision != "deny" || !strings.Contains(deny.RedirectTo, "error=access_denied") || !strings.Contains(deny.RedirectTo, "state=s-deny") {
		t.Fatalf("deny = %+v", deny)
	}

	// Seed a covered refresh token (scope order reversed to prove set match).
	now = now.Add(time.Minute)
	refreshRaw := "covered-refresh-" + newTestV7(t)
	refreshHash := hmacHex(oauthTestCfg().TokenSecret, "refresh", refreshRaw)
	if _, err := pool.Exec(ctx, `INSERT INTO auth.refresh_tokens
		(id, tenant_id, client_id, token_hash, scope, expires_at, audience, refresh_family_id,
		 status, account_id, application_id, assurance_level, authorization_version, context_type, realm_id, issued_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'openid email', $5, '', $1::uuid,
		 'active', $6::uuid, $7::uuid, 'aal1', 1, 'tenant', $8::uuid, $9, $9, $9)`,
		newTestV7(t), oAuthTenant, clientID, refreshHash, now.Add(time.Hour), oAuthAcct, oAuthApp, oAuthRealm, now); err != nil {
		t.Fatalf("seed refresh token: %v", err)
	}
	// Cross-user revoke fails (tenant/user scoped).
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.RevokeConsentGrant(ctx, st, tx, ceremony.ConsentPrincipal{TenantID: oAuthTenant, UserID: newTestV7(t)}, decision.GrantID, "x", now)
	tx.Rollback(ctx)
	if !ceremony.IsOAuthError(err, "invalid_request") {
		t.Fatalf("cross-user revoke err = %v", err)
	}
	tx, _ = pool.Begin(ctx)
	revoked, err := ceremony.RevokeConsentGrant(ctx, st, tx, principal, decision.GrantID, "user_requested", now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("revoke: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if revoked.Status != "revoked" || revoked.RevokedAt == "" {
		t.Fatalf("revoked = %+v", revoked)
	}
	var refreshStatus string
	var refreshRevoked *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, revoked_at FROM auth.refresh_tokens WHERE token_hash = $1`, refreshHash).Scan(&refreshStatus, &refreshRevoked); err != nil {
		t.Fatal(err)
	}
	if refreshStatus != "revoked" || refreshRevoked == nil {
		t.Fatalf("covered refresh token must be revoked: status=%q revoked=%v", refreshStatus, refreshRevoked)
	}
	prompt, err = ceremony.ConsentPrompt(ctx, st, pool, principal, ceremony.ConsentPromptParams{
		ClientID: clientID, RedirectURI: "https://app.example.com/callback", Scope: "openid email",
	})
	if err != nil {
		t.Fatal(err)
	}
	if prompt.AlreadyGranted || !prompt.RequiresPrompt {
		t.Fatalf("prompt after revoke = %+v", prompt)
	}
	items, err := ceremony.ListConsentGrants(ctx, st, pool, principal, clientID, "", "revoked")
	if err != nil || len(items) != 1 || items[0].ID != decision.GrantID {
		t.Fatalf("list revoked grants = %+v, err=%v", items, err)
	}
}

func TestOAuthDeviceFlowPollingSlowDownAndActivation(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "device-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	otherClientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "other-device-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	cfg := oauthTestCfg()
	now := time.Now().UTC().Truncate(time.Second)
	tx, _ := pool.Begin(ctx)
	started, err := ceremony.StartDeviceAuthorization(ctx, st, tx, cfg, ceremony.DeviceCodeParams{
		ClientID: clientID, ClientSecret: "device-client-secret",
		Scope: "openid email", Audience: "api", Issuer: "https://auth.example.com",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("device start: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if started.DeviceCode == "" || started.UserCode == "" || started.ExpiresIn != 600 || started.Interval != 5 ||
		started.VerificationURI != "https://auth.example.com/oauth/device/activate" ||
		!strings.Contains(started.VerificationURIComplete, "user_code="+started.UserCode) {
		t.Fatalf("device start response = %+v", started)
	}
	// Stored hashes are legacy SHA-256 hex; raw values never persist.
	var deviceHash, userCodeHash, status, tenantID string
	if err := pool.QueryRow(ctx, `SELECT device_hash, user_code, status, tenant_id::text FROM auth.device_codes WHERE device_hash = $1`,
		ceremony.HashOAuthToken(started.DeviceCode)).Scan(&deviceHash, &userCodeHash, &status, &tenantID); err != nil {
		t.Fatalf("stored device code lookup: %v", err)
	}
	if userCodeHash != ceremony.HashOAuthToken(strings.ToUpper(started.UserCode)) || userCodeHash == started.UserCode || status != "pending" {
		t.Fatalf("stored device code hash/status = %q/%q/%q", userCodeHash, status, tenantID)
	}
	if tenantID != oAuthTenant {
		t.Fatalf("device tenant resolved = %q, want %q", tenantID, oAuthTenant)
	}

	// Pending poll -> authorization_pending; immediate second poll -> slow_down
	// and interval increments; interval state survives the error commit.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  clientID, ClientSecret: "device-client-secret", DeviceCode: started.DeviceCode,
	}, now.Add(10*time.Second))
	if !ceremony.IsOAuthError(err, "authorization_pending") {
		tx.Rollback(ctx)
		t.Fatalf("first poll err = %v", err)
	}
	tx.Commit(ctx)
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  clientID, ClientSecret: "device-client-secret", DeviceCode: started.DeviceCode,
	}, now.Add(11*time.Second))
	if !ceremony.IsOAuthError(err, "slow_down") {
		tx.Rollback(ctx)
		t.Fatalf("fast poll err = %v", err)
	}
	tx.Commit(ctx)
	var intervalSec int
	if err := pool.QueryRow(ctx, `SELECT interval_sec FROM auth.device_codes WHERE device_hash = $1`, deviceHash).Scan(&intervalSec); err != nil {
		t.Fatal(err)
	}
	if intervalSec != 6 {
		t.Fatalf("slow_down interval = %d, want 6", intervalSec)
	}

	// Wrong client cannot poll.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  otherClientID, ClientSecret: "other-device-secret", DeviceCode: started.DeviceCode,
	}, now.Add(20*time.Second))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "invalid_grant")

	// Approval requires tenant membership + matching account realm (fail closed).
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ActivateDeviceCode(ctx, st, tx, cfg, ceremony.DeviceActivateParams{
		UserCode: started.UserCode, Action: "approve", AccountID: newTestV7(t), RealmID: oAuthRealm,
	}, now.Add(20*time.Second))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "access_denied")
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.ActivateDeviceCode(ctx, st, tx, cfg, ceremony.DeviceActivateParams{
		UserCode: started.UserCode, Action: "approve", AccountID: oAuthAcct, RealmID: "0198f1a4-7c0e-7c99-8c99-8c998c998c99",
	}, now.Add(20*time.Second))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "access_denied")

	tx, _ = pool.Begin(ctx)
	approved, err := ceremony.ActivateDeviceCode(ctx, st, tx, cfg, ceremony.DeviceActivateParams{
		UserCode: strings.ToLower(started.UserCode), Action: "approve",
		AccountID: oAuthAcct, RealmID: oAuthRealm, TenantID: oAuthTenant,
	}, now.Add(20*time.Second))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("approve: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if approved.Status != "approved" {
		t.Fatalf("approve status = %+v", approved)
	}
	// Idempotent re-approve.
	tx, _ = pool.Begin(ctx)
	again, err := ceremony.ActivateDeviceCode(ctx, st, tx, cfg, ceremony.DeviceActivateParams{
		UserCode: started.UserCode, Action: "approve", AccountID: oAuthAcct, RealmID: oAuthRealm,
	}, now.Add(21*time.Second))
	tx.Rollback(ctx)
	if err != nil || again.Status != "approved" {
		t.Fatalf("re-approve = %+v, %v", again, err)
	}

	// Approved poll mints tokens; scope is re-validated against the client.
	tx, _ = pool.Begin(ctx)
	issued, err := ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  clientID, ClientSecret: "device-client-secret", DeviceCode: started.DeviceCode,
	}, now.Add(40*time.Second))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("device token: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if issued.AccessToken == "" || issued.RefreshToken == "" || issued.Scope != "openid email" {
		t.Fatalf("device token response = %+v", issued)
	}

	// Deny flow and expiry flow.
	tx, _ = pool.Begin(ctx)
	deniedStart, err := ceremony.StartDeviceAuthorization(ctx, st, tx, cfg, ceremony.DeviceCodeParams{
		ClientID: clientID, ClientSecret: "device-client-secret", Scope: "openid", Audience: "api",
		TenantID: oAuthTenant,
	}, now.Add(time.Minute))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	tx.Commit(ctx)
	tx, _ = pool.Begin(ctx)
	denied, err := ceremony.ActivateDeviceCode(ctx, st, tx, cfg, ceremony.DeviceActivateParams{
		UserCode: deniedStart.UserCode, Action: "deny", AccountID: oAuthAcct, RealmID: oAuthRealm,
	}, now.Add(2*time.Minute))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	tx.Commit(ctx)
	if denied.Status != "denied" {
		t.Fatalf("deny status = %+v", denied)
	}
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  clientID, ClientSecret: "device-client-secret", DeviceCode: deniedStart.DeviceCode,
	}, now.Add(3*time.Minute))
	tx.Rollback(ctx)
	needOAuthErr(t, err, "access_denied")

	tx, _ = pool.Begin(ctx)
	expStart, err := ceremony.StartDeviceAuthorization(ctx, st, tx, cfg, ceremony.DeviceCodeParams{
		ClientID: clientID, ClientSecret: "device-client-secret", Scope: "openid", Audience: "api",
		TenantID: oAuthTenant, TTL: 50 * time.Millisecond, Interval: time.Second,
	}, now.Add(4*time.Minute))
	if err != nil {
		tx.Rollback(ctx)
		t.Fatal(err)
	}
	tx.Commit(ctx)
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.DeviceCodeGrant(ctx, st, tx, cfg, ceremony.OAuthTokenRequest{
		GrantType: "urn:ietf:params:oauth:grant-type:device_code",
		ClientID:  clientID, ClientSecret: "device-client-secret", DeviceCode: expStart.DeviceCode,
	}, now.Add(5*time.Minute))
	if !ceremony.IsOAuthError(err, "expired_token") {
		tx.Rollback(ctx)
		t.Fatalf("expired device poll err = %v", err)
	}
	tx.Commit(ctx)
}

func TestOAuthCSRFLifecycle(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	cfg := oauthTestCfg()
	now := time.Now().UTC().Truncate(time.Second)
	tx, _ := pool.Begin(ctx)
	issued, err := ceremony.IssueCSRFToken(ctx, st, tx, cfg, ceremony.CSRFParams{TenantID: oAuthApp}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("issue csrf: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if issued.Token == "" || issued.ContextRaw == "" || issued.ExpiresAt.Sub(now) != 30*time.Minute {
		t.Fatalf("csrf result = %+v", issued)
	}
	wantContextHash := hmacHex(cfg.TokenSecret, "csrf-context", issued.ContextRaw)
	wantTokenHash := hmacHex(cfg.TokenSecret, "csrf-token", issued.ContextRaw+"|"+issued.Token)
	var contextHash, tokenHash, status string
	if err := pool.QueryRow(ctx, `SELECT context_hash, token_hash, status FROM auth.csrf_tokens WHERE context_hash = $1`, wantContextHash).
		Scan(&contextHash, &tokenHash, &status); err != nil {
		t.Fatalf("stored csrf lookup: %v", err)
	}
	if tokenHash != wantTokenHash || tokenHash == issued.Token || status != "active" {
		t.Fatalf("csrf hash format mismatch: got %q want %q status=%q", tokenHash, wantTokenHash, status)
	}
	// Wrong token fails without consuming; correct token consumes exactly once.
	tx, _ = pool.Begin(ctx)
	err = ceremony.ValidateCSRFToken(ctx, st, tx, cfg, issued.ContextRaw, "wrong-token", now.Add(time.Minute))
	if !errors.Is(err, ceremony.ErrCSRFInvalid) {
		tx.Rollback(ctx)
		t.Fatalf("wrong csrf err = %v", err)
	}
	tx.Commit(ctx)
	var usedAt *time.Time
	if err := pool.QueryRow(ctx, `SELECT status, used_at FROM auth.csrf_tokens WHERE context_hash = $1`, wantContextHash).Scan(&status, &usedAt); err != nil {
		t.Fatal(err)
	}
	if status != "active" || usedAt != nil {
		t.Fatalf("mismatch must not consume: status=%q used=%v", status, usedAt)
	}
	tx, _ = pool.Begin(ctx)
	if err := ceremony.ValidateCSRFToken(ctx, st, tx, cfg, issued.ContextRaw, issued.Token, now.Add(time.Minute)); err != nil {
		tx.Rollback(ctx)
		t.Fatalf("validate csrf: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT status, used_at FROM auth.csrf_tokens WHERE context_hash = $1`, wantContextHash).Scan(&status, &usedAt); err != nil {
		t.Fatal(err)
	}
	if status != "consumed" || usedAt == nil {
		t.Fatalf("valid csrf must be consumed: status=%q used=%v", status, usedAt)
	}
	tx, _ = pool.Begin(ctx)
	err = ceremony.ValidateCSRFToken(ctx, st, tx, cfg, issued.ContextRaw, issued.Token, now.Add(2*time.Minute))
	if !errors.Is(err, ceremony.ErrCSRFInvalid) {
		tx.Rollback(ctx)
		t.Fatalf("replayed csrf err = %v", err)
	}
	tx.Commit(ctx)

	// Expired token fails and is marked expired.
	tx, _ = pool.Begin(ctx)
	short, err := ceremony.IssueCSRFToken(ctx, st, tx, cfg, ceremony.CSRFParams{TenantID: oAuthApp, TTL: 10 * time.Millisecond}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("short csrf: %v", err)
	}
	tx.Commit(ctx)
	tx, _ = pool.Begin(ctx)
	err = ceremony.ValidateCSRFToken(ctx, st, tx, cfg, short.ContextRaw, short.Token, now.Add(time.Second))
	if !errors.Is(err, ceremony.ErrCSRFInvalid) {
		tx.Rollback(ctx)
		t.Fatalf("expired csrf err = %v", err)
	}
	tx.Commit(ctx)
	shortContextHash := hmacHex(cfg.TokenSecret, "csrf-context", short.ContextRaw)
	var shortStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM auth.csrf_tokens WHERE context_hash = $1`, shortContextHash).Scan(&shortStatus); err != nil {
		t.Fatal(err)
	}
	if shortStatus != "expired" {
		t.Fatalf("expired csrf status = %q", shortStatus)
	}

	// Missing secret/tenant fail closed.
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.IssueCSRFToken(ctx, st, tx, ceremony.Config{}, ceremony.CSRFParams{TenantID: oAuthApp}, now)
	tx.Rollback(ctx)
	if !errors.Is(err, ceremony.ErrMisconfigured) {
		t.Fatalf("missing secret err = %v", err)
	}
	tx, _ = pool.Begin(ctx)
	_, err = ceremony.IssueCSRFToken(ctx, st, tx, cfg, ceremony.CSRFParams{}, now)
	tx.Rollback(ctx)
	if !ceremony.IsOAuthError(err, "access_denied") {
		t.Fatalf("missing tenant err = %v", err)
	}
}

func TestOAuthConfiguredTTLs(t *testing.T) {
	pool, st := oauthTestPool(t)
	ctx := context.Background()
	seedOAuthBase(t, ctx, pool)
	clientID := seedOAuthClient(t, ctx, pool, oAuthApp, oauthClientOpts{
		Secret: "ttl-client-secret", Redirects: "https://app.example.com/callback",
		RequirePKCE: true, Confidential: true, AllowRefresh: true,
	})
	// Clear the client override (and its >0 check on this isolated DB) so
	// the ceremony AuthCodeTTL fallback applies.
	if _, err := pool.Exec(ctx, `DO $$ DECLARE c record; BEGIN
		FOR c IN SELECT conname FROM pg_constraint
			WHERE conrelid = 'auth.clients'::regclass
			AND pg_get_constraintdef(oid) LIKE '%authorization_code_lifetime_seconds > 0%' LOOP
			EXECUTE format('ALTER TABLE auth.clients DROP CONSTRAINT %I', c.conname);
		END LOOP;
	END $$;`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE auth.clients SET authorization_code_lifetime_seconds = 0 WHERE id = $1::uuid`, clientID); err != nil {
		t.Fatal(err)
	}
	cfg := oauthTestCfg()
	cfg.AuthCodeTTL = 9 * time.Minute
	cfg.DeviceTTL = 12 * time.Minute
	cfg.DeviceInterval = 7 * time.Second
	cfg.CSRFTTL = 20 * time.Minute
	now := time.Now().UTC().Truncate(time.Second)

	tx, _ := pool.Begin(ctx)
	authRes, err := ceremony.Authorize(ctx, st, tx, cfg, ceremony.AuthorizeParams{
		ResponseType: "code", ClientID: clientID,
		RedirectURI: "https://app.example.com/callback",
		Scope:       "openid email", Audience: "api", State: "ttl-state", Nonce: "ttl-nonce",
		CodeChallenge:       pkceChallenge("ttl-verifier-1234567890abcdefghijklmnopqrstuvwxyz"),
		CodeChallengeMethod: "S256", AccountID: oAuthAcct,
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("authorize with configured ttl: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	var codeExpires time.Time
	if err := pool.QueryRow(ctx, `SELECT expires_at FROM auth.authorization_codes WHERE code_hash = $1`,
		ceremony.HashOAuthToken(authRes.Code)).Scan(&codeExpires); err != nil {
		t.Fatal(err)
	}
	if !codeExpires.Equal(now.Add(9 * time.Minute)) {
		t.Fatalf("auth code expires_at = %s, want %s", codeExpires, now.Add(9*time.Minute))
	}

	tx, _ = pool.Begin(ctx)
	devRes, err := ceremony.StartDeviceAuthorization(ctx, st, tx, cfg, ceremony.DeviceCodeParams{
		ClientID: clientID, ClientSecret: "ttl-client-secret",
		Scope: "openid", Audience: "api", Issuer: "https://auth.example.com",
	}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("device start with configured ttl: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if devRes.ExpiresIn != 720 || devRes.Interval != 7 {
		t.Fatalf("device ttl/interval = %d/%d, want 720/7", devRes.ExpiresIn, devRes.Interval)
	}

	tx, _ = pool.Begin(ctx)
	csrfRes, err := ceremony.IssueCSRFToken(ctx, st, tx, cfg, ceremony.CSRFParams{TenantID: oAuthApp}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("csrf with configured ttl: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if !csrfRes.ExpiresAt.Equal(now.Add(20 * time.Minute)) {
		t.Fatalf("csrf expires_at = %s, want %s", csrfRes.ExpiresAt, now.Add(20*time.Minute))
	}

	// Explicit per-call params still win over config defaults.
	tx, _ = pool.Begin(ctx)
	overrideCSRF, err := ceremony.IssueCSRFToken(ctx, st, tx, cfg, ceremony.CSRFParams{TenantID: oAuthApp, TTL: 3 * time.Minute}, now)
	if err != nil {
		tx.Rollback(ctx)
		t.Fatalf("csrf param ttl: %v", err)
	}
	tx.Rollback(ctx)
	if !overrideCSRF.ExpiresAt.Equal(now.Add(3 * time.Minute)) {
		t.Fatalf("csrf param ttl expires_at = %s, want %s", overrideCSRF.ExpiresAt, now.Add(3*time.Minute))
	}
}
