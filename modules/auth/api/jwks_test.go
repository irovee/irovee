package api_test

// JWKS route proofs: read-only serving of stored keys, cacheable,
// no tenant context, unknown realms yield empty lists. Skips when
// IROVEE_TEST_PG_DSN is unset, like every pilot DB test.
import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/app/harness/harnesstest"
	"github.com/irovee/irovee/modules/auth/api"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	jwksRealm = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c3c"
)

func jwksPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := harnesstest.IsolatedDSN(t)
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	ctx := context.Background()
	for _, mig := range []string{
		"../db/migrations/0001_auth_core.up.sql",
		"../db/migrations/0002_auth_bulk.up.sql",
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
	return pool
}

func seedJWKSKey(t *testing.T, pool *pgxpool.Pool, realm, kid, status string) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	pubPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
	if _, err := pool.Exec(context.Background(), `INSERT INTO auth.jwt_signing_keys
		(id, realm_id, algorithm, kid, status, encrypted_private_key, public_key_pem, fingerprint)
		VALUES (gen_random_uuid(), $1::uuid, 'RS256', $2, $3, 'sealed', $4, 'fp')`,
		realm, kid, status, pubPEM); err != nil {
		t.Fatalf("seed jwks key: %v", err)
	}
}

func TestJWKSRouteServesStoredKeys(t *testing.T) {
	pool := jwksPool(t)
	seedJWKSKey(t, pool, jwksRealm, "route-kid-1", "active")

	h := api.New(store.New(pool))
	mux := http.NewServeMux()
	h.MountWave2(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/jwks?realm_id="+jwksRealm, nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("jwks status = %d, want 200", rec.Code)
	}
	if cc := rec.Header().Get("cache-control"); cc == "" {
		t.Fatal("jwks must be cacheable")
	}
	var body struct {
		Keys []map[string]any `json:"keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode jwks: %v", err)
	}
	if len(body.Keys) != 1 {
		t.Fatalf("jwks must serve one key, got %#v", body.Keys)
	}
	key := body.Keys[0]
	if key["kty"] != "RSA" || key["use"] != "sig" || key["alg"] != "RS256" || key["kid"] != "route-kid-1" {
		t.Fatalf("jwks key shape wrong: %#v", key)
	}
	if key["n"] == "" || key["e"] == "" {
		t.Fatalf("jwks key must carry n/e: %#v", key)
	}
}

func TestJWKSRouteUnknownRealmEmpty(t *testing.T) {
	pool := jwksPool(t)
	h := api.New(store.New(pool))
	mux := http.NewServeMux()
	h.MountWave2(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/jwks?realm_id=0198f1a4-7c0e-7f2f-8f2f-8f2f8f2f8f2f", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("jwks status = %d, want 200", rec.Code)
	}
	var body struct {
		Keys []map[string]any `json:"keys"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode jwks: %v", err)
	}
	if len(body.Keys) != 0 {
		t.Fatalf("unknown realm must yield empty keys, got %#v", body.Keys)
	}
}

func TestJWKSRouteRequiresRealm(t *testing.T) {
	pool := jwksPool(t)
	h := api.New(store.New(pool))
	mux := http.NewServeMux()
	h.MountWave2(mux)

	req := httptest.NewRequest(http.MethodGet, "/v1/jwks", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("jwks without realm = %d, want 400", rec.Code)
	}
}
