package ceremony_test

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	fedIDTokenTestIssuer   = "https://idp.example.test"
	fedIDTokenTestClientID = "client-1"
	fedIDTokenTestNonce    = "nonce-1"
)

func fedIDTokenTestRSAKey(t *testing.T, bits int) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	return key
}

func fedIDTokenTestECKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate ec key: %v", err)
	}
	return key
}

func fedIDTokenTestRSAJWK(kid string, pub *rsa.PublicKey) map[string]any {
	return map[string]any{
		"kty": "RSA", "use": "sig", "alg": "RS256", "kid": kid,
		"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}

func fedIDTokenTestECJWK(kid string, pub *ecdsa.PublicKey) map[string]any {
	x := make([]byte, 32)
	y := make([]byte, 32)
	pub.X.FillBytes(x)
	pub.Y.FillBytes(y)
	return map[string]any{
		"kty": "EC", "use": "sig", "alg": "ES256", "kid": kid, "crv": "P-256",
		"x": base64.RawURLEncoding.EncodeToString(x),
		"y": base64.RawURLEncoding.EncodeToString(y),
	}
}

func fedIDTokenTestEncode(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

func fedIDTokenTestCompactJWS(headerJSON, payloadJSON []byte, sign func([]byte) []byte) string {
	header := fedIDTokenTestEncode(headerJSON)
	payload := fedIDTokenTestEncode(payloadJSON)
	input := header + "." + payload
	return input + "." + fedIDTokenTestEncode(sign([]byte(input)))
}

func fedIDTokenTestSignRS256(t *testing.T, key *rsa.PrivateKey) func([]byte) []byte {
	t.Helper()
	return func(input []byte) []byte {
		digest := sha256.Sum256(input)
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
		if err != nil {
			t.Fatalf("sign rs256: %v", err)
		}
		return sig
	}
}

func fedIDTokenTestSignES256(t *testing.T, key *ecdsa.PrivateKey) func([]byte) []byte {
	t.Helper()
	return func(input []byte) []byte {
		digest := sha256.Sum256(input)
		r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
		if err != nil {
			t.Fatalf("sign es256: %v", err)
		}
		out := make([]byte, 64)
		r.FillBytes(out[:32])
		s.FillBytes(out[32:])
		return out
	}
}

func fedIDTokenTestSignRSA(t *testing.T, kid string, claims map[string]any, key *rsa.PrivateKey) string {
	t.Helper()
	header, _ := json.Marshal(map[string]any{"alg": "RS256", "kid": kid, "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return fedIDTokenTestCompactJWS(header, payload, fedIDTokenTestSignRS256(t, key))
}

func fedIDTokenTestSignEC(t *testing.T, kid string, claims map[string]any, key *ecdsa.PrivateKey) string {
	t.Helper()
	header, _ := json.Marshal(map[string]any{"alg": "ES256", "kid": kid, "typ": "JWT"})
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return fedIDTokenTestCompactJWS(header, payload, fedIDTokenTestSignES256(t, key))
}

func fedIDTokenTestClaims(now time.Time) map[string]any {
	return map[string]any{
		"iss": fedIDTokenTestIssuer, "sub": "subject-1", "aud": fedIDTokenTestClientID,
		"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Add(-10 * time.Second).Unix(),
		"nonce": fedIDTokenTestNonce, "email": "user@example.test", "email_verified": true,
	}
}

func fedIDTokenTestCloneClaims(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

type fedIDTokenTestJWKSServer struct {
	mu     sync.Mutex
	keys   []map[string]any
	hits   int
	server *httptest.Server
}

func newFedIDTokenTestJWKSServer(t *testing.T, keys ...map[string]any) *fedIDTokenTestJWKSServer {
	t.Helper()
	s := &fedIDTokenTestJWKSServer{keys: append([]map[string]any(nil), keys...)}
	s.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/jwks" {
			http.NotFound(w, r)
			return
		}
		s.mu.Lock()
		body, err := json.Marshal(map[string]any{"keys": append([]map[string]any(nil), s.keys...)})
		s.hits++
		s.mu.Unlock()
		if err != nil {
			http.Error(w, "encode", http.StatusInternalServerError)
			return
		}
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write(body)
	}))
	t.Cleanup(s.server.Close)
	return s
}

func (s *fedIDTokenTestJWKSServer) setKeys(keys ...map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.keys = append([]map[string]any(nil), keys...)
}

func (s *fedIDTokenTestJWKSServer) hitCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.hits
}

func (s *fedIDTokenTestJWKSServer) url() string { return s.server.URL + "/jwks" }

func newFedIDTokenTestVerifier(t *testing.T, jwksURI string, now func() time.Time) *ceremony.FederationIDTokenVerifier {
	t.Helper()
	v, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: jwksURI,
		ClockSkew: 30 * time.Second, JWKSCacheTTL: time.Minute,
		Timeout: time.Second, Now: now,
	})
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	return v
}

func TestFederationIDTokenVerifierValidRS256AndES256(t *testing.T) {
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	ecKey := fedIDTokenTestECKey(t)
	jwks := newFedIDTokenTestJWKSServer(t,
		fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey),
		fedIDTokenTestECJWK("ec-1", &ecKey.PublicKey),
	)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: jwks.url(),
		ClockSkew: 30 * time.Second, JWKSCacheTTL: time.Minute, Timeout: time.Second,
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("new verifier: %v", err)
	}
	if jwks.hitCount() != 0 {
		t.Fatalf("constructor performed network I/O: hits=%d", jwks.hitCount())
	}
	ctx := context.Background()
	claims := fedIDTokenTestClaims(now)
	rsaToken := fedIDTokenTestSignRSA(t, "rsa-1", claims, rsaKey)
	verified, err := verifier.Verify(ctx, rsaToken, ceremony.FederationIDTokenVerifyOptions{
		Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("verify rs256: %v", err)
	}
	if verified.Issuer != fedIDTokenTestIssuer || verified.Subject != "subject-1" ||
		len(verified.Audience) != 1 || verified.Audience[0] != fedIDTokenTestClientID ||
		!verified.ExpiresAt.Equal(time.Unix(claims["exp"].(int64), 0).UTC()) ||
		verified.Nonce != fedIDTokenTestNonce || verified.Email != "user@example.test" ||
		verified.EmailVerified == nil || !*verified.EmailVerified ||
		verified.IssuedAt == nil || !verified.IssuedAt.Equal(time.Unix(claims["iat"].(int64), 0).UTC()) {
		t.Fatalf("verified claims = %+v", verified)
	}
	if jwks.hitCount() != 1 {
		t.Fatalf("jwks fetch hits = %d, want 1", jwks.hitCount())
	}

	ecClaims := fedIDTokenTestClaims(now)
	ecClaims["aud"] = []string{"other-audience", fedIDTokenTestClientID}
	ecClaims["nonce"] = "nonce-2"
	ecToken := fedIDTokenTestSignEC(t, "ec-1", ecClaims, ecKey)
	verifiedEC, err := verifier.Verify(ctx, ecToken, ceremony.FederationIDTokenVerifyOptions{
		Nonce: "nonce-2", RequireNonce: true, RequireVerifiedEmail: true,
	})
	if err != nil {
		t.Fatalf("verify es256: %v", err)
	}
	if len(verifiedEC.Audience) != 2 || verifiedEC.Audience[1] != fedIDTokenTestClientID {
		t.Fatalf("es256 audience = %+v", verifiedEC.Audience)
	}
	if jwks.hitCount() != 1 {
		t.Fatalf("cached jwks fetch hits = %d, want 1", jwks.hitCount())
	}

	// Second RSA verification uses cached keys too.
	if _, err := verifier.Verify(ctx, rsaToken, ceremony.FederationIDTokenVerifyOptions{
		Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true,
	}); err != nil {
		t.Fatalf("verify cached rs256: %v", err)
	}
	if jwks.hitCount() != 1 {
		t.Fatalf("cached jwks fetch hits = %d, want 1", jwks.hitCount())
	}
}

func TestFederationIDTokenVerifierRejectsBadAlgorithmsAndFormat(t *testing.T) {
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	otherRSAKey := fedIDTokenTestRSAKey(t, 2048)
	jwks := newFedIDTokenTestJWKSServer(t, fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey))
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier := newFedIDTokenTestVerifier(t, jwks.url(), func() time.Time { return now })
	ctx := context.Background()
	validClaims := fedIDTokenTestClaims(now)
	secretClaims := fedIDTokenTestCloneClaims(validClaims)
	secretClaims["email"] = "top-secret-claim-value@example.test"
	validPayload, _ := json.Marshal(secretClaims)
	mustJSON := func(v any) []byte {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	tamperedInput := func(header, payload []byte) (string, []byte) {
		h := fedIDTokenTestEncode(header)
		p := fedIDTokenTestEncode(payload)
		return h + "." + p, []byte(h + "." + p)
	}

	algHeader := func(alg, kid string) []byte {
		return mustJSON(map[string]any{"alg": alg, "kid": kid, "typ": "JWT"})
	}
	validHeader := algHeader("RS256", "rsa-1")
	validToken := fedIDTokenTestSignRSA(t, "rsa-1", secretClaims, rsaKey)
	parts := strings.Split(validToken, ".")
	sigBytes, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatal(err)
	}
	sigBytes[len(sigBytes)-1] ^= 1
	flippedSig := base64.RawURLEncoding.EncodeToString(sigBytes)

	cases := []struct {
		name  string
		token string
	}{
		{"alg none", fedIDTokenTestCompactJWS(algHeader("none", "rsa-1"), validPayload, func([]byte) []byte { return []byte("sig") })},
		{"alg HS256", fedIDTokenTestCompactJWS(algHeader("HS256", "rsa-1"), validPayload, func([]byte) []byte { return []byte("sig") })},
		{"alg unknown", fedIDTokenTestCompactJWS(algHeader("RS512", "rsa-1"), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"alg case mismatch", fedIDTokenTestCompactJWS(algHeader("rs256", "rsa-1"), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"missing kid", fedIDTokenTestCompactJWS(mustJSON(map[string]any{"alg": "RS256", "typ": "JWT"}), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"empty kid", fedIDTokenTestCompactJWS(algHeader("RS256", "  "), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"wrong typ", fedIDTokenTestCompactJWS(mustJSON(map[string]any{"alg": "RS256", "kid": "rsa-1", "typ": "at+jwt"}), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"nested cty", fedIDTokenTestCompactJWS(mustJSON(map[string]any{"alg": "RS256", "kid": "rsa-1", "cty": "JWT"}), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"critical header", fedIDTokenTestCompactJWS(mustJSON(map[string]any{"alg": "RS256", "kid": "rsa-1", "crit": []string{"exp"}}), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"unknown header field", fedIDTokenTestCompactJWS(mustJSON(map[string]any{"alg": "RS256", "kid": "rsa-1", "jku": "https://evil.example.test/jwks"}), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"duplicate header key", fedIDTokenTestCompactJWS([]byte(`{"alg":"RS256","alg":"RS256","kid":"rsa-1"}`), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"trailing header json", fedIDTokenTestCompactJWS([]byte(`{"alg":"RS256","kid":"rsa-1"} {}`), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"malformed header json", fedIDTokenTestCompactJWS([]byte(`{"alg":"RS256","kid":`), validPayload, fedIDTokenTestSignRS256(t, rsaKey))},
		{"two segments", "eyJhbGciOiJSUzI1NiJ9.eyJzdWIiOiJ4In0"},
		{"four segments", validToken + ".extra"},
		{"empty signature", parts[0] + "." + parts[1] + "."},
		{"padding in segment", parts[0] + "=." + parts[1] + "." + parts[2]},
		{"invalid base64url char", "***." + parts[1] + "." + parts[2]},
		{"whitespace token", " " + validToken},
		{"malformed payload json", func() string {
			input, _ := tamperedInput(validHeader, []byte(`{"iss":`))
			return input + "." + fedIDTokenTestEncode(fedIDTokenTestSignRS256(t, rsaKey)([]byte(input)))
		}()},
		{"duplicate payload key", func() string {
			dup := []byte(`{"iss":"` + fedIDTokenTestIssuer + `","iss":"` + fedIDTokenTestIssuer + `","sub":"subject-1","aud":"` + fedIDTokenTestClientID + `","exp":1,"nonce":"` + fedIDTokenTestNonce + `"}`)
			input, _ := tamperedInput(validHeader, dup)
			return input + "." + fedIDTokenTestEncode(fedIDTokenTestSignRS256(t, rsaKey)([]byte(input)))
		}()},
		{"trailing payload json", func() string {
			input, _ := tamperedInput(validHeader, append(append([]byte(nil), validPayload...), []byte(" {}")...))
			return input + "." + fedIDTokenTestEncode(fedIDTokenTestSignRS256(t, rsaKey)([]byte(input)))
		}()},
		{"unknown claim", func() string {
			claims := fedIDTokenTestCloneClaims(secretClaims)
			claims["provider_specific_payload_secret"] = "unknown-claim-secret-value"
			return fedIDTokenTestSignRSA(t, "rsa-1", claims, rsaKey)
		}()},
		{"tampered signature", parts[0] + "." + parts[1] + "." + flippedSig},
		{"wrong signing key", fedIDTokenTestSignRSA(t, "rsa-1", secretClaims, otherRSAKey)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := verifier.Verify(ctx, tc.token, ceremony.FederationIDTokenVerifyOptions{
				Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true,
			})
			if err == nil {
				t.Fatal("expected verification failure")
			}
			if ceremony.FederationErrorCode(err) != "federation.provider_contract" {
				t.Fatalf("code = %q err=%v", ceremony.FederationErrorCode(err), err)
			}
			text := err.Error()
			for _, leaked := range []string{tc.token, "top-secret-claim-value", "unknown-claim-secret-value", parts[1]} {
				if leaked != "" && strings.Contains(text, leaked) {
					t.Fatalf("error leaked sensitive content: %v", err)
				}
			}
		})
	}
}

func TestFederationIDTokenVerifierClaimValidationAndSkew(t *testing.T) {
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	jwks := newFedIDTokenTestJWKSServer(t, fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey))
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier := newFedIDTokenTestVerifier(t, jwks.url(), func() time.Time { return now })
	ctx := context.Background()
	verify := func(claims map[string]any, opts ceremony.FederationIDTokenVerifyOptions) (ceremony.FederationIDTokenClaims, error) {
		if opts.Nonce == "" && opts.RequireNonce {
			opts.Nonce = fedIDTokenTestNonce
		}
		token := fedIDTokenTestSignRSA(t, "rsa-1", claims, rsaKey)
		return verifier.Verify(ctx, token, opts)
	}
	requiredOpts := ceremony.FederationIDTokenVerifyOptions{
		Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true,
	}
	base := func() map[string]any { return fedIDTokenTestClaims(now) }

	// Boundary accepts at exact skew and rejects beyond it.
	boundaryCases := []struct {
		name    string
		mutate  func(map[string]any)
		wantErr bool
	}{
		{"expired beyond skew", func(c map[string]any) { c["exp"] = now.Add(-31 * time.Second).Unix() }, true},
		{"expired at skew boundary", func(c map[string]any) { c["exp"] = now.Add(-30 * time.Second).Unix() }, false},
		{"nbf future beyond skew", func(c map[string]any) { c["nbf"] = now.Add(31 * time.Second).Unix() }, true},
		{"nbf future at skew boundary", func(c map[string]any) { c["nbf"] = now.Add(30 * time.Second).Unix() }, false},
		{"nbf past accepted", func(c map[string]any) { c["nbf"] = now.Add(-time.Minute).Unix() }, false},
		{"iat future beyond skew", func(c map[string]any) { c["iat"] = now.Add(31 * time.Second).Unix() }, true},
		{"iat future at skew boundary", func(c map[string]any) { c["iat"] = now.Add(30 * time.Second).Unix() }, false},
		{"iat missing allowed", func(c map[string]any) { delete(c, "iat") }, false},
		{"nbf missing allowed", func(c map[string]any) { delete(c, "nbf") }, false},
	}
	for _, tc := range boundaryCases {
		t.Run(tc.name, func(t *testing.T) {
			claims := base()
			tc.mutate(claims)
			_, err := verify(claims, requiredOpts)
			if tc.wantErr && err == nil {
				t.Fatal("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tc.wantErr && ceremony.FederationErrorCode(err) != "federation.provider_contract" {
				t.Fatalf("code = %q err=%v", ceremony.FederationErrorCode(err), err)
			}
		})
	}

	rejectCases := []struct {
		name string
		opts ceremony.FederationIDTokenVerifyOptions
		edit func(map[string]any)
		code string
	}{
		{"missing exp", requiredOpts, func(c map[string]any) { delete(c, "exp") }, "federation.provider_contract"},
		{"exp string", requiredOpts, func(c map[string]any) { c["exp"] = fmt.Sprint(now.Add(time.Minute).Unix()) }, "federation.provider_contract"},
		{"exp float", requiredOpts, func(c map[string]any) { c["exp"] = float64(now.Unix()) + 0.5 }, "federation.provider_contract"},
		{"exp null", requiredOpts, func(c map[string]any) { c["exp"] = nil }, "federation.provider_contract"},
		{"nbf string", requiredOpts, func(c map[string]any) { c["nbf"] = "123" }, "federation.provider_contract"},
		{"iat null", requiredOpts, func(c map[string]any) { c["iat"] = nil }, "federation.provider_contract"},
		{"wrong issuer", requiredOpts, func(c map[string]any) { c["iss"] = "https://other-idp.example.test" }, "federation.provider_contract"},
		{"missing issuer", requiredOpts, func(c map[string]any) { delete(c, "iss") }, "federation.provider_contract"},
		{"issuer null", requiredOpts, func(c map[string]any) { c["iss"] = nil }, "federation.provider_contract"},
		{"wrong audience", requiredOpts, func(c map[string]any) { c["aud"] = "other-client" }, "federation.provider_contract"},
		{"audience array missing client", requiredOpts, func(c map[string]any) { c["aud"] = []string{"a", "b"} }, "federation.provider_contract"},
		{"audience empty array", requiredOpts, func(c map[string]any) { c["aud"] = []string{} }, "federation.provider_contract"},
		{"audience wrong type", requiredOpts, func(c map[string]any) { c["aud"] = 42 }, "federation.provider_contract"},
		{"audience null", requiredOpts, func(c map[string]any) { c["aud"] = nil }, "federation.provider_contract"},
		{"missing sub", requiredOpts, func(c map[string]any) { delete(c, "sub") }, "federation.provider_contract"},
		{"empty sub", requiredOpts, func(c map[string]any) { c["sub"] = "" }, "federation.provider_contract"},
		{"blank sub", requiredOpts, func(c map[string]any) { c["sub"] = "   " }, "federation.provider_contract"},
		{"sub wrong type", requiredOpts, func(c map[string]any) { c["sub"] = 12 }, "federation.provider_contract"},
		{"wrong nonce", requiredOpts, func(c map[string]any) { c["nonce"] = "wrong-nonce" }, "federation.nonce_mismatch"},
		{"missing nonce required", requiredOpts, func(c map[string]any) { delete(c, "nonce") }, "federation.provider_contract"},
		{"empty nonce required", requiredOpts, func(c map[string]any) { c["nonce"] = "" }, "federation.provider_contract"},
		{"nonce wrong type", requiredOpts, func(c map[string]any) { c["nonce"] = 7 }, "federation.provider_contract"},
		{"missing email_verified", requiredOpts, func(c map[string]any) { delete(c, "email_verified") }, "federation.provider_contract"},
		{"false email_verified", requiredOpts, func(c map[string]any) { c["email_verified"] = false }, "federation.email_unverified"},
		{"string email_verified", requiredOpts, func(c map[string]any) { c["email_verified"] = "true" }, "federation.provider_contract"},
		{"null email_verified", requiredOpts, func(c map[string]any) { c["email_verified"] = nil }, "federation.provider_contract"},
		{"missing email", requiredOpts, func(c map[string]any) { delete(c, "email") }, "federation.provider_contract"},
		{"null email", requiredOpts, func(c map[string]any) { c["email"] = nil }, "federation.provider_contract"},
		{"blank email", requiredOpts, func(c map[string]any) { c["email"] = " " }, "federation.provider_contract"},
		{"email wrong type", requiredOpts, func(c map[string]any) { c["email"] = 5 }, "federation.provider_contract"},
	}
	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			claims := base()
			tc.edit(claims)
			_, err := verify(claims, tc.opts)
			if err == nil {
				t.Fatal("expected error")
			}
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if strings.Contains(err.Error(), "https://other-idp.example.test") {
				t.Fatalf("error leaked claim value: %v", err)
			}
		})
	}

	// RequireNonce=false accepts missing nonce and RequireVerifiedEmail=false
	// accepts a strict boolean false while preserving the parsed value.
	claims := base()
	delete(claims, "nonce")
	claims["email_verified"] = false
	claims["aud"] = []string{"other", fedIDTokenTestClientID}
	parsed, err := verify(claims, ceremony.FederationIDTokenVerifyOptions{})
	if err != nil {
		t.Fatalf("optional nonce/email verification: %v", err)
	}
	if parsed.EmailVerified == nil || *parsed.EmailVerified {
		t.Fatalf("email_verified = %+v", parsed.EmailVerified)
	}
	if _, err := verifier.Verify(ctx, fedIDTokenTestSignRSA(t, "rsa-1", base(), rsaKey), ceremony.FederationIDTokenVerifyOptions{RequireNonce: true}); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
		t.Fatalf("missing expected nonce err = %v", err)
	}
}

func TestFederationIDTokenVerifierConstructorValidation(t *testing.T) {
	valid := ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID,
		JWKSURI: "https://idp.example.test/jwks",
	}
	cases := []struct {
		name string
		edit func(*ceremony.FederationIDTokenVerifierConfig)
	}{
		{"missing issuer", func(c *ceremony.FederationIDTokenVerifierConfig) { c.Issuer = "" }},
		{"missing client id", func(c *ceremony.FederationIDTokenVerifierConfig) { c.ClientID = "" }},
		{"missing jwks uri", func(c *ceremony.FederationIDTokenVerifierConfig) { c.JWKSURI = "" }},
		{"non-loopback http jwks", func(c *ceremony.FederationIDTokenVerifierConfig) { c.JWKSURI = "http://idp.example.test/jwks" }},
		{"negative skew", func(c *ceremony.FederationIDTokenVerifierConfig) { c.ClockSkew = -time.Second }},
		{"skew over bound", func(c *ceremony.FederationIDTokenVerifierConfig) { c.ClockSkew = 10 * time.Minute }},
		{"negative cache ttl", func(c *ceremony.FederationIDTokenVerifierConfig) { c.JWKSCacheTTL = -time.Second }},
		{"negative timeout", func(c *ceremony.FederationIDTokenVerifierConfig) { c.Timeout = -time.Second }},
		{"negative max bytes", func(c *ceremony.FederationIDTokenVerifierConfig) { c.MaxResponseBytes = -1 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := valid
			tc.edit(&cfg)
			if _, err := ceremony.NewFederationIDTokenVerifier(cfg); ceremony.FederationErrorCode(err) != "federation.misconfigured" {
				t.Fatalf("err = %v", err)
			}
		})
	}
	start := time.Now()
	if _, err := ceremony.NewFederationIDTokenVerifier(valid); err != nil {
		t.Fatalf("valid config: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 300*time.Millisecond {
		t.Fatalf("constructor appears to have performed network I/O: %v", elapsed)
	}
}

func TestFederationIDTokenVerifierJWKSKeyChecks(t *testing.T) {
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	ecKey := fedIDTokenTestECKey(t)
	weakKey := fedIDTokenTestRSAKey(t, 1024)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ctx := context.Background()
	claims := fedIDTokenTestClaims(now)
	opts := ceremony.FederationIDTokenVerifyOptions{Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true}

	unknownServer := newFedIDTokenTestJWKSServer(t, fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey))
	unknownVerifier := newFedIDTokenTestVerifier(t, unknownServer.url(), func() time.Time { return now })
	if _, err := unknownVerifier.Verify(ctx, fedIDTokenTestSignRSA(t, "missing-kid", claims, rsaKey), opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("unknown kid err = %v", err)
	}
	if hits := unknownServer.hitCount(); hits < 2 {
		t.Fatalf("unknown kid did not force refresh: hits=%d", hits)
	}

	// Duplicate kid.
	dupJWKS, _ := json.Marshal(map[string]any{"keys": []map[string]any{
		fedIDTokenTestRSAJWK("dup", &rsaKey.PublicKey),
		fedIDTokenTestRSAJWK("dup", &rsaKey.PublicKey),
	}})
	dupVerifier, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: "https://idp.example.test/jwks",
		Now:       func() time.Time { return now },
		FetchJWKS: func(context.Context, string) ([]byte, error) { return dupJWKS, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dupVerifier.Verify(ctx, fedIDTokenTestSignRSA(t, "dup", claims, rsaKey), opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("duplicate kid err = %v", err)
	}

	// Weak RSA key.
	weakServer := newFedIDTokenTestJWKSServer(t, fedIDTokenTestRSAJWK("weak", &weakKey.PublicKey))
	weakVerifier := newFedIDTokenTestVerifier(t, weakServer.url(), func() time.Time { return now })
	if _, err := weakVerifier.Verify(ctx, fedIDTokenTestSignRSA(t, "weak", claims, weakKey), opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("weak key err = %v", err)
	}

	// Mismatched alg/kty in JWKS document.
	mismatchedJWK := fedIDTokenTestRSAJWK("mismatch", &rsaKey.PublicKey)
	mismatchedJWK["alg"] = "ES256"
	mismatchedJWKS, _ := json.Marshal(map[string]any{"keys": []map[string]any{mismatchedJWK}})
	mismatchedVerifier, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: "https://idp.example.test/jwks",
		Now:       func() time.Time { return now },
		FetchJWKS: func(context.Context, string) ([]byte, error) { return mismatchedJWKS, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mismatchedVerifier.Verify(ctx, fedIDTokenTestSignRSA(t, "mismatch", claims, rsaKey), opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("mismatched alg/kty err = %v", err)
	}

	// Token header alg does not match selected JWK key type.
	bothServer := newFedIDTokenTestJWKSServer(t,
		fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey),
		fedIDTokenTestECJWK("ec-1", &ecKey.PublicKey),
	)
	bothVerifier := newFedIDTokenTestVerifier(t, bothServer.url(), func() time.Time { return now })
	rsaHeaderOnEC := fedIDTokenTestCompactJWS(
		[]byte(`{"alg":"RS256","kid":"ec-1","typ":"JWT"}`),
		mustJSONBytes(t, claims),
		fedIDTokenTestSignRS256(t, rsaKey),
	)
	if _, err := bothVerifier.Verify(ctx, rsaHeaderOnEC, opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("RSA alg on EC key err = %v", err)
	}
	ecHeaderOnRSA := fedIDTokenTestCompactJWS(
		[]byte(`{"alg":"ES256","kid":"rsa-1","typ":"JWT"}`),
		mustJSONBytes(t, claims),
		fedIDTokenTestSignES256(t, ecKey),
	)
	if _, err := bothVerifier.Verify(ctx, ecHeaderOnRSA, opts); ceremony.FederationErrorCode(err) != "federation.provider_contract" {
		t.Fatalf("EC alg on RSA key err = %v", err)
	}

	// Malformed JWKS documents fail closed with redacted errors.
	malformed := []struct {
		name string
		raw  string
	}{
		{"malformed json", `{"keys":[`},
		{"unknown field", `{"keys":[],"unexpected":true}`},
		{"empty keys", `{"keys":[]}`},
		{"duplicate kid json key", `{"keys":[{"kty":"RSA","kid":"k","kid":"k","n":"AQ","e":"Aw"}]}`},
		{"missing kid", `{"keys":[{"kty":"RSA","n":"AQ","e":"Aw"}]}`},
		{"zero modulus", `{"keys":[{"kty":"RSA","kid":"k","n":"","e":"Aw"}]}`},
		{"even exponent", `{"keys":[{"kty":"RSA","kid":"k","n":"` + base64.RawURLEncoding.EncodeToString(rsaKey.PublicKey.N.Bytes()) + `","e":"Ag"}]}`},
		{"bad ec curve", `{"keys":[{"kty":"EC","kid":"k","crv":"P-384","x":"` + strings.Repeat("A", 43) + `","y":"` + strings.Repeat("A", 43) + `"}]}`},
	}
	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			raw := []byte(tc.raw)
			v, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
				Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: "https://idp.example.test/jwks",
				Now:       func() time.Time { return now },
				FetchJWKS: func(context.Context, string) ([]byte, error) { return raw, nil },
			})
			if err != nil {
				t.Fatal(err)
			}
			_, err = v.Verify(ctx, fedIDTokenTestSignRSA(t, "k", claims, rsaKey), opts)
			if ceremony.FederationErrorCode(err) != "federation.provider_contract" {
				t.Fatalf("code = %q err=%v", ceremony.FederationErrorCode(err), err)
			}
			if strings.Contains(err.Error(), string(raw)) && len(raw) > 8 {
				t.Fatalf("error leaked jwks payload: %v", err)
			}
		})
	}
}

func mustJSONBytes(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestFederationIDTokenVerifierJWKSCacheRotationTTLAndConcurrency(t *testing.T) {
	oldKey := fedIDTokenTestRSAKey(t, 2048)
	newKey := fedIDTokenTestRSAKey(t, 2048)
	server := newFedIDTokenTestJWKSServer(t, fedIDTokenTestRSAJWK("rsa-old", &oldKey.PublicKey))
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier, err := ceremony.NewFederationIDTokenVerifier(ceremony.FederationIDTokenVerifierConfig{
		Issuer: fedIDTokenTestIssuer, ClientID: fedIDTokenTestClientID, JWKSURI: server.url(),
		ClockSkew: 30 * time.Second, JWKSCacheTTL: time.Minute, Timeout: time.Second,
		Now: func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	opts := ceremony.FederationIDTokenVerifyOptions{Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true}
	claims := fedIDTokenTestClaims(now)
	oldToken := fedIDTokenTestSignRSA(t, "rsa-old", claims, oldKey)
	if _, err := verifier.Verify(ctx, oldToken, opts); err != nil {
		t.Fatalf("verify old key: %v", err)
	}
	if _, err := verifier.Verify(ctx, oldToken, opts); err != nil {
		t.Fatalf("verify cached old key: %v", err)
	}
	if hits := server.hitCount(); hits != 1 {
		t.Fatalf("cache hits = %d, want 1", hits)
	}

	server.setKeys(fedIDTokenTestRSAJWK("rsa-new", &newKey.PublicKey))
	newToken := fedIDTokenTestSignRSA(t, "rsa-new", claims, newKey)
	if _, err := verifier.Verify(ctx, newToken, opts); err != nil {
		t.Fatalf("verify rotated key: %v", err)
	}
	if hits := server.hitCount(); hits != 2 {
		t.Fatalf("rotation refresh hits = %d, want 2", hits)
	}
	if _, err := verifier.Verify(ctx, newToken, opts); err != nil {
		t.Fatalf("verify cached rotated key: %v", err)
	}
	if hits := server.hitCount(); hits != 2 {
		t.Fatalf("cached rotation hits = %d, want 2", hits)
	}

	now = now.Add(2 * time.Minute)
	if _, err := verifier.Verify(ctx, newToken, opts); err != nil {
		t.Fatalf("verify after ttl: %v", err)
	}
	if hits := server.hitCount(); hits != 3 {
		t.Fatalf("ttl refresh hits = %d, want 3", hits)
	}

	// Concurrent verification must be race-free over the shared cache.
	server.setKeys(fedIDTokenTestRSAJWK("rsa-old", &oldKey.PublicKey))
	now = now.Add(2 * time.Minute)
	var wg sync.WaitGroup
	errCh := make(chan error, 24)
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := verifier.Verify(ctx, oldToken, opts); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent verify: %v", err)
	}
}

func TestFederationIDTokenVerifierJWKSHTTPFailClosed(t *testing.T) {
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	ctx := context.Background()
	opts := ceremony.FederationIDTokenVerifyOptions{Nonce: fedIDTokenTestNonce, RequireNonce: true, RequireVerifiedEmail: true}
	claims := fedIDTokenTestClaims(now)
	token := fedIDTokenTestSignRSA(t, "rsa-1", claims, rsaKey)
	validJWKS, _ := json.Marshal(map[string]any{"keys": []map[string]any{fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey)}})

	newVerifier := func(t *testing.T, cfg ceremony.FederationIDTokenVerifierConfig) *ceremony.FederationIDTokenVerifier {
		t.Helper()
		cfg.Issuer = fedIDTokenTestIssuer
		cfg.ClientID = fedIDTokenTestClientID
		cfg.Now = func() time.Time { return now }
		v, err := ceremony.NewFederationIDTokenVerifier(cfg)
		if err != nil {
			t.Fatalf("new verifier: %v", err)
		}
		return v
	}

	t.Run("redirect rejected and target not contacted", func(t *testing.T) {
		var targetHits int
		var mu sync.Mutex
		target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mu.Lock()
			targetHits++
			mu.Unlock()
			_, _ = w.Write(validJWKS)
		}))
		defer target.Close()
		redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target.URL+"/jwks", http.StatusFound)
		}))
		defer redirect.Close()
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{JWKSURI: redirect.URL + "/jwks", Timeout: time.Second})
		_, err := v.Verify(ctx, token, opts)
		if ceremony.FederationErrorCode(err) != "federation.provider_contract" || !strings.Contains(err.Error(), "redirect") {
			t.Fatalf("redirect err = %v", err)
		}
		mu.Lock()
		hits := targetHits
		mu.Unlock()
		if hits != 0 {
			t.Fatalf("redirect target was contacted: hits=%d", hits)
		}
	})

	t.Run("oversized response rejected", func(t *testing.T) {
		big := append(append([]byte(nil), validJWKS...), []byte(strings.Repeat(" ", 4096))...)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(big)
		}))
		defer srv.Close()
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{JWKSURI: srv.URL + "/jwks", MaxResponseBytes: 128, Timeout: time.Second})
		_, err := v.Verify(ctx, token, opts)
		if ceremony.FederationErrorCode(err) != "federation.provider_contract" || !strings.Contains(err.Error(), "size") {
			t.Fatalf("oversized err = %v", err)
		}
	})

	t.Run("timeout bounded", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(150 * time.Millisecond)
			_, _ = w.Write(validJWKS)
		}))
		defer srv.Close()
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{JWKSURI: srv.URL + "/jwks", Timeout: 25 * time.Millisecond})
		start := time.Now()
		_, err := v.Verify(ctx, token, opts)
		if ceremony.FederationErrorCode(err) != "federation.provider_timeout" {
			t.Fatalf("timeout err = %v", err)
		}
		if elapsed := time.Since(start); elapsed > 500*time.Millisecond {
			t.Fatalf("timeout not bounded: %v", elapsed)
		}
	})

	t.Run("redacted non-200", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"provider-body-secret":"jwks-secret-body-value"}`))
		}))
		defer srv.Close()
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{JWKSURI: srv.URL + "/jwks", Timeout: time.Second})
		_, err := v.Verify(ctx, token, opts)
		if ceremony.FederationErrorCode(err) != "federation.provider_contract" {
			t.Fatalf("non-200 err = %v", err)
		}
		if strings.Contains(err.Error(), "jwks-secret-body-value") || strings.Contains(err.Error(), "provider-body-secret") {
			t.Fatalf("error leaked response body: %v", err)
		}
	})

	t.Run("injected jwks fetch", func(t *testing.T) {
		called := false
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{
			JWKSURI: "https://idp.example.test/jwks",
			FetchJWKS: func(ctx context.Context, uri string) ([]byte, error) {
				called = true
				if uri != "https://idp.example.test/jwks" {
					return nil, errors.New("unexpected uri")
				}
				return validJWKS, nil
			},
		})
		if _, err := v.Verify(ctx, token, opts); err != nil {
			t.Fatalf("injected fetch verify: %v", err)
		}
		if !called {
			t.Fatal("injected jwks fetch was not called")
		}
	})

	t.Run("injected http client", func(t *testing.T) {
		called := false
		client := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
			called = true
			rec := httptest.NewRecorder()
			rec.WriteHeader(http.StatusOK)
			_, _ = rec.Write(validJWKS)
			return rec.Result(), nil
		})}
		v := newVerifier(t, ceremony.FederationIDTokenVerifierConfig{
			JWKSURI: "https://idp.example.test/jwks", Timeout: time.Second, HTTPClient: client,
		})
		if _, err := v.Verify(ctx, token, opts); err != nil {
			t.Fatalf("injected http client verify: %v", err)
		}
		if !called {
			t.Fatal("injected http client was not called")
		}
	})
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestHTTPFederationProviderClientExchangeCodeRejectsInvalidIDTokens(t *testing.T) {
	ctx := context.Background()
	rsaKey := fedIDTokenTestRSAKey(t, 2048)
	otherKey := fedIDTokenTestRSAKey(t, 2048)
	now := time.Now().UTC()
	baseClaims := func() map[string]any {
		return map[string]any{
			"iss": fedIDTokenTestIssuer, "sub": "subject-1", "aud": fedIDTokenTestClientID,
			"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Add(-time.Second).Unix(),
			"nonce": fedIDTokenTestNonce, "email": "user@example.test", "email_verified": true,
		}
	}
	validToken := fedIDTokenTestSignRSA(t, "rsa-1", baseClaims(), rsaKey)
	algNone := func() string {
		payload, _ := json.Marshal(baseClaims())
		return fedIDTokenTestEncode([]byte(`{"alg":"none","kid":"rsa-1"}`)) + "." +
			fedIDTokenTestEncode(payload) + "." + fedIDTokenTestEncode([]byte("sig"))
	}
	cases := []struct {
		name      string
		idToken   string
		omitToken bool
		code      string
	}{
		{"alg none", algNone(), false, "federation.provider_contract"},
		{"wrong nonce", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			c["nonce"] = "wrong-nonce"
			return c
		}(), rsaKey), false, "federation.nonce_mismatch"},
		{"wrong audience", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			c["aud"] = "other-client"
			return c
		}(), rsaKey), false, "federation.provider_contract"},
		{"wrong issuer", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			c["iss"] = "https://other.example.test"
			return c
		}(), rsaKey), false, "federation.provider_contract"},
		{"expired", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			c["exp"] = now.Add(-time.Hour).Unix()
			return c
		}(), rsaKey), false, "federation.provider_contract"},
		{"missing email_verified", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			delete(c, "email_verified")
			return c
		}(), rsaKey), false, "federation.provider_contract"},
		{"false email_verified", fedIDTokenTestSignRSA(t, "rsa-1", func() map[string]any {
			c := baseClaims()
			c["email_verified"] = false
			return c
		}(), rsaKey), false, "federation.email_unverified"},
		{"missing id_token", "", true, "federation.provider_contract"},
		{"wrong signing key", fedIDTokenTestSignRSA(t, "rsa-1", baseClaims(), otherKey), false, "federation.provider_contract"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var srv *httptest.Server
			srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method == http.MethodGet && r.URL.Path == "/jwks":
					w.Header().Set("content-type", "application/json")
					_ = json.NewEncoder(w).Encode(map[string]any{
						"keys": []map[string]any{fedIDTokenTestRSAJWK("rsa-1", &rsaKey.PublicKey)},
					})
				case r.Method == http.MethodPost && r.URL.Path == "/token":
					body := map[string]any{
						"access_token": "provider-access-secret", "token_type": "Bearer",
						"expires_in": 300, "scope": "openid",
					}
					if !tc.omitToken {
						body["id_token"] = tc.idToken
					}
					w.Header().Set("content-type", "application/json")
					_ = json.NewEncoder(w).Encode(body)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			client, err := ceremony.NewHTTPFederationProviderClient(ceremony.HTTPFederationProviderConfig{
				Timeout: 2 * time.Second,
			})
			if err != nil {
				t.Fatal(err)
			}
			_, err = client.ExchangeCode(ctx, ceremony.FederationProviderTokenRequest{
				TokenURL: srv.URL + "/token", Code: "code", RedirectURI: "https://app.example.test/callback",
				ClientID: fedIDTokenTestClientID, ClientSecret: "client-secret",
				Issuer: fedIDTokenTestIssuer, JWKSURI: srv.URL + "/jwks", Nonce: fedIDTokenTestNonce,
				RequireVerifiedEmail: true,
			})
			if ceremony.FederationErrorCode(err) != tc.code {
				t.Fatalf("code = %q err=%v want %s", ceremony.FederationErrorCode(err), err, tc.code)
			}
			if tc.idToken != "" && strings.Contains(err.Error(), tc.idToken) {
				t.Fatalf("error leaked id_token: %v", err)
			}
			if strings.Contains(err.Error(), "provider-access-secret") {
				t.Fatalf("error leaked access token: %v", err)
			}
		})
	}
	_ = validToken
}
