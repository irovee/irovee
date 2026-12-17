package ceremony_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	cryptorand "crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	jwksECRealm = "0198f1a4-7c0e-7c3c-8c3c-8c3c8c3c8c31"
)

func jwksPKIXPublicPEM(t *testing.T, pub any) string {
	t.Helper()
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func jwksPKCS1PublicPEM(t *testing.T, pub *rsa.PublicKey) string {
	t.Helper()
	return string(pem.EncodeToMemory(&pem.Block{Type: "RSA PUBLIC KEY", Bytes: x509.MarshalPKCS1PublicKey(pub)}))
}

func jwksPKCS8PrivatePEM(t *testing.T, priv any) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal private key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
}

type seededJWKSKey struct {
	Algorithm string
	KID       string
	Status    string
	PublicPEM string
	Private   string
	CreatedAt time.Time
}

func seedJWKSKeyRow(t *testing.T, pool *pgxpool.Pool, realm string, key seededJWKSKey) {
	t.Helper()
	if _, err := pool.Exec(context.Background(), `INSERT INTO auth.jwt_signing_keys
		(id, realm_id, algorithm, kid, status, encrypted_private_key, public_key_pem, fingerprint, created_at, updated_at)
		VALUES (gen_random_uuid(), $1::uuid, $2, $3, $4, $5, $6, 'fp', $7, $7)`,
		realm, key.Algorithm, key.KID, key.Status, key.Private, key.PublicPEM, key.CreatedAt); err != nil {
		t.Fatalf("seed jwks key %s: %v", key.KID, err)
	}
}

func decodeTargetField(t *testing.T, value any, name string) []byte {
	t.Helper()
	raw, ok := value.(string)
	if !ok || raw == "" {
		t.Fatalf("JWK %s field missing or not string: %#v", name, value)
	}
	if strings.ContainsAny(raw, "+/=") {
		t.Fatalf("JWK %s must be unpadded base64url, got %q", name, raw)
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		t.Fatalf("decode JWK %s: %v", name, err)
	}
	return decoded
}

func assertOnlyPublicJWKFields(t *testing.T, key map[string]any, allowed ...string) {
	t.Helper()
	set := make(map[string]struct{}, len(allowed))
	for _, field := range allowed {
		set[field] = struct{}{}
	}
	for field := range key {
		if _, ok := set[field]; !ok {
			t.Fatalf("unexpected JWK field %q in %#v", field, key)
		}
	}
}

func TestJWKSForRealmServesRSAECAndEd25519PublicKeys(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	rsaKey, err := rsa.GenerateKey(cryptorand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p256Key, err := ecdsa.GenerateKey(elliptic.P256(), cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edPub, edPriv, err := ed25519.GenerateKey(cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	base := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	rsaPrivate := jwksPKCS8PrivatePEM(t, rsaKey)
	p256Private := jwksPKCS8PrivatePEM(t, p256Key)
	p384Private := jwksPKCS8PrivatePEM(t, p384Key)
	edPrivate := jwksPKCS8PrivatePEM(t, edPriv)

	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "RS256", KID: "rsa-active", Status: "active",
		PublicPEM: jwksPKIXPublicPEM(t, &rsaKey.PublicKey), Private: rsaPrivate, CreatedAt: base,
	})
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "ES256", KID: "p256-active", Status: "active",
		PublicPEM: jwksPKIXPublicPEM(t, &p256Key.PublicKey), Private: p256Private, CreatedAt: base.Add(time.Minute),
	})
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "ES384", KID: "p384-active", Status: "active",
		PublicPEM: jwksPKIXPublicPEM(t, &p384Key.PublicKey), Private: p384Private, CreatedAt: base.Add(2 * time.Minute),
	})
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "EdDSA", KID: "ed25519-active", Status: "active",
		PublicPEM: jwksPKIXPublicPEM(t, edPub), Private: edPrivate, CreatedAt: base.Add(3 * time.Minute),
	})
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "RS256", KID: "rsa-retiring", Status: "retiring",
		PublicPEM: jwksPKCS1PublicPEM(t, &rsaKey.PublicKey), Private: rsaPrivate, CreatedAt: base.Add(4 * time.Minute),
	})

	doc, err := ceremony.JWKSForRealm(ctx, st, pool, jwksECRealm)
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	rawKeys, ok := doc["keys"].([]any)
	if !ok {
		t.Fatalf("jwks document must carry keys: %#v", doc)
	}
	if len(rawKeys) != 5 {
		t.Fatalf("jwks must serve 5 active+retiring keys, got %d", len(rawKeys))
	}
	wantOrder := []string{"rsa-retiring", "ed25519-active", "p384-active", "p256-active", "rsa-active"}
	for index, raw := range rawKeys {
		key, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("jwks key %d shape: %#v", index, raw)
		}
		if key["kid"] != wantOrder[index] {
			t.Fatalf("jwks key order[%d] kid = %v, want %q", index, key["kid"], wantOrder[index])
		}
		if key["use"] != "sig" {
			t.Fatalf("jwks key %v must use sig", key["kid"])
		}
		switch key["kid"] {
		case "rsa-active", "rsa-retiring":
			assertOnlyPublicJWKFields(t, key, "kty", "use", "alg", "kid", "n", "e")
			if key["kty"] != "RSA" || key["alg"] != "RS256" {
				t.Fatalf("RSA JWK shape: %#v", key)
			}
			n := new(big.Int).SetBytes(decodeTargetField(t, key["n"], "n"))
			if n.Cmp(rsaKey.PublicKey.N) != 0 {
				t.Fatal("RSA modulus mismatch")
			}
			e := new(big.Int).SetBytes(decodeTargetField(t, key["e"], "e"))
			if e.Int64() != int64(rsaKey.PublicKey.E) {
				t.Fatalf("RSA exponent mismatch: %d", e.Int64())
			}
		case "p256-active":
			assertOnlyPublicJWKFields(t, key, "kty", "use", "alg", "kid", "crv", "x", "y")
			if key["kty"] != "EC" || key["alg"] != "ES256" || key["crv"] != "P-256" {
				t.Fatalf("P-256 JWK shape: %#v", key)
			}
			assertECCoordinates(t, key, p256Key.PublicKey.X, p256Key.PublicKey.Y, 32)
		case "p384-active":
			assertOnlyPublicJWKFields(t, key, "kty", "use", "alg", "kid", "crv", "x", "y")
			if key["kty"] != "EC" || key["alg"] != "ES384" || key["crv"] != "P-384" {
				t.Fatalf("P-384 JWK shape: %#v", key)
			}
			assertECCoordinates(t, key, p384Key.PublicKey.X, p384Key.PublicKey.Y, 48)
		case "ed25519-active":
			assertOnlyPublicJWKFields(t, key, "kty", "use", "alg", "kid", "crv", "x")
			if key["kty"] != "OKP" || key["alg"] != "EdDSA" || key["crv"] != "Ed25519" {
				t.Fatalf("Ed25519 JWK shape: %#v", key)
			}
			x := decodeTargetField(t, key["x"], "x")
			if len(x) != ed25519.PublicKeySize || string(x) != string(edPub) {
				t.Fatalf("Ed25519 public key mismatch: %x", x)
			}
		default:
			t.Fatalf("unexpected kid %v", key["kid"])
		}
	}

	encoded, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{rsaPrivate, p256Private, p384Private, edPrivate, "PRIVATE KEY"} {
		if strings.Contains(string(encoded), secret) || strings.Contains(string(encoded), strings.ReplaceAll(secret, "\n", `\n`)) {
			t.Fatal("JWKS document leaked private key material")
		}
	}
	if strings.Contains(string(encoded), `"d"`) || strings.Contains(string(encoded), `"p"`) || strings.Contains(string(encoded), `"k"`) {
		t.Fatalf("JWKS document must not carry private JWK parameters: %s", encoded)
	}
}

func assertECCoordinates(t *testing.T, key map[string]any, wantX, wantY *big.Int, size int) {
	t.Helper()
	x := decodeTargetField(t, key["x"], "x")
	y := decodeTargetField(t, key["y"], "y")
	if len(x) != size || len(y) != size {
		t.Fatalf("EC %v coordinates must be %d bytes, got x=%d y=%d", key["crv"], size, len(x), len(y))
	}
	wantXBytes := make([]byte, size)
	wantYBytes := make([]byte, size)
	wantX.FillBytes(wantXBytes)
	wantY.FillBytes(wantYBytes)
	if string(x) != string(wantXBytes) || string(y) != string(wantYBytes) {
		t.Fatalf("EC %v coordinates mismatch", key["crv"])
	}
}

func TestJWKSForRealmRejectsMalformedAndUnsupportedKeys(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	rsaKey, err := rsa.GenerateKey(cryptorand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	p256Key, err := ecdsa.GenerateKey(elliptic.P256(), cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p384Key, err := ecdsa.GenerateKey(elliptic.P384(), cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	edPub, edPriv, err := ed25519.GenerateKey(cryptorand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p256PEM := jwksPKIXPublicPEM(t, &p256Key.PublicKey)
	p384PEM := jwksPKIXPublicPEM(t, &p384Key.PublicKey)
	edPEM := jwksPKIXPublicPEM(t, edPub)
	rsaPEM := jwksPKIXPublicPEM(t, &rsaKey.PublicKey)
	rsaPrivate := jwksPKCS8PrivatePEM(t, rsaKey)
	p256Private := jwksPKCS8PrivatePEM(t, p256Key)

	// Valid active/retiring keys are served; other statuses are excluded.
	base := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "ES256", KID: "valid-ec", Status: "active", PublicPEM: p256PEM, Private: p256Private, CreatedAt: base,
	})
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: "EdDSA", KID: "valid-ed", Status: "retiring", PublicPEM: edPEM, Private: jwksPKCS8PrivatePEM(t, edPriv), CreatedAt: base.Add(time.Minute),
	})
	for _, status := range []string{"retired", "revoked", "draft"} {
		seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
			Algorithm: "RS256", KID: "excluded-" + status, Status: status, PublicPEM: rsaPEM, Private: rsaPrivate, CreatedAt: base.Add(2 * time.Minute),
		})
	}

	invalid := []seededJWKSKey{
		{Algorithm: "RS256", KID: "malformed", Status: "retiring", PublicPEM: "not a pem", Private: "sealed"},
		{Algorithm: "RS256", KID: "empty-pem", Status: "retiring", PublicPEM: "", Private: "sealed"},
		{Algorithm: "RS256", KID: "private-pkcs8", Status: "retiring", PublicPEM: rsaPrivate, Private: rsaPrivate},
		{Algorithm: "ES256", KID: "private-ec", Status: "retiring", PublicPEM: p256Private, Private: p256Private},
		{Algorithm: "HS256", KID: "unsupported-alg", Status: "retiring", PublicPEM: rsaPEM, Private: "sealed"},
		{Algorithm: "ES256", KID: "es256-p384-mismatch", Status: "retiring", PublicPEM: p384PEM, Private: "sealed"},
		{Algorithm: "ES384", KID: "es384-p256-mismatch", Status: "retiring", PublicPEM: p256PEM, Private: "sealed"},
		{Algorithm: "EdDSA", KID: "eddsa-rsa-mismatch", Status: "retiring", PublicPEM: rsaPEM, Private: "sealed"},
		{Algorithm: "RS256", KID: "rs256-ec-mismatch", Status: "retiring", PublicPEM: p256PEM, Private: "sealed"},
		{Algorithm: "ES512", KID: "unsupported-curve-alg", Status: "retiring", PublicPEM: p256PEM, Private: "sealed"},
		{Algorithm: "RS256", KID: "trailing-data", Status: "retiring", PublicPEM: rsaPEM + "\nEXTRA", Private: "sealed"},
		{Algorithm: "RS256", KID: "wrong-block-type", Status: "retiring", PublicPEM: string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: []byte{1, 2, 3}})), Private: "sealed"},
		{Algorithm: "ES256", KID: "empty-kid-candidate", Status: "retiring", PublicPEM: p256PEM, Private: "sealed"},
	}
	for _, key := range invalid {
		if key.KID == "empty-kid-candidate" {
			key.KID = "   "
		}
		key.CreatedAt = base.Add(3 * time.Minute)
		seedJWKSKeyRow(t, pool, jwksECRealm, key)
	}

	doc, err := ceremony.JWKSForRealm(ctx, st, pool, jwksECRealm)
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	keys, _ := doc["keys"].([]any)
	if len(keys) != 2 {
		t.Fatalf("invalid/unsupported/filtered keys must be skipped, got %#v", keys)
	}
	first, _ := keys[0].(map[string]any)
	second, _ := keys[1].(map[string]any)
	if first["kid"] != "valid-ed" || second["kid"] != "valid-ec" {
		t.Fatalf("unexpected keys served: %#v", keys)
	}
}

func TestJWKSForRealmNormalizesAlgAndRejectsBlankRealm(t *testing.T) {
	ctx, pool, st := wave2Setup(t)
	rsaKey, err := rsa.GenerateKey(cryptorand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	seedJWKSKeyRow(t, pool, jwksECRealm, seededJWKSKey{
		Algorithm: " rs256 ", KID: "normalized-rsa", Status: "active",
		PublicPEM: jwksPKCS1PublicPEM(t, &rsaKey.PublicKey), Private: "sealed", CreatedAt: time.Now().UTC(),
	})
	doc, err := ceremony.JWKSForRealm(ctx, st, pool, jwksECRealm)
	if err != nil {
		t.Fatalf("jwks: %v", err)
	}
	keys, _ := doc["keys"].([]any)
	if len(keys) != 1 {
		t.Fatalf("normalized RSA key must be served, got %#v", keys)
	}
	key, _ := keys[0].(map[string]any)
	if key["alg"] != "RS256" || key["kid"] != "normalized-rsa" {
		t.Fatalf("normalized key shape: %#v", key)
	}
	if _, err := ceremony.JWKSForRealm(ctx, st, pool, "   "); err == nil {
		t.Fatal("blank realm must be rejected")
	}
}
