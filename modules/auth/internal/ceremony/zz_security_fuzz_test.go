package ceremony

// Security fuzz/regression coverage for the auth ceremony parsers.
//
// The fuzz targets below are written in the internal test package so they can
// exercise the strict unexported decoders in addition to the exported
// verifier/helper surface. Every target bounds its input before parsing and
// includes a deterministic seed corpus that also runs during normal `go test`.

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"strings"
	"testing"
	"time"
)

const (
	zzFuzzIDTokenIssuer   = "https://idp.security-fuzz.test"
	zzFuzzIDTokenClientID = "security-fuzz-client"
	zzFuzzIDTokenJWKSURI  = "https://idp.security-fuzz.test/jwks"
	zzFuzzIDTokenNonce    = "security-fuzz-nonce"
)

func zzFuzzRSAKey(tb testing.TB) *rsa.PrivateKey {
	tb.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		tb.Fatalf("generate rsa key: %v", err)
	}
	return key
}

func zzFuzzECKey(tb testing.TB) *ecdsa.PrivateKey {
	tb.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		tb.Fatalf("generate ec key: %v", err)
	}
	return key
}

func zzFuzzRSAJWK(kid string, pub *rsa.PublicKey) map[string]any {
	return map[string]any{
		"kty": "RSA", "use": "sig", "alg": "RS256", "kid": kid,
		"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}

func zzFuzzECJWK(kid string, pub *ecdsa.PublicKey) map[string]any {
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

func zzFuzzJWKSJSON(tb testing.TB, keys ...map[string]any) []byte {
	tb.Helper()
	raw, err := json.Marshal(map[string]any{"keys": keys})
	if err != nil {
		tb.Fatalf("marshal jwks: %v", err)
	}
	return raw
}

func zzFuzzSignRS256(tb testing.TB, headerJSON, payloadJSON []byte, key *rsa.PrivateKey) string {
	tb.Helper()
	header := base64.RawURLEncoding.EncodeToString(headerJSON)
	payload := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := header + "." + payload
	digest := sha256.Sum256([]byte(signingInput))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		tb.Fatalf("sign rs256: %v", err)
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func zzFuzzClaimsJSON(tb testing.TB, now time.Time) []byte {
	tb.Helper()
	raw, err := json.Marshal(map[string]any{
		"iss": zzFuzzIDTokenIssuer, "sub": "subject-1", "aud": zzFuzzIDTokenClientID,
		"exp": now.Add(5 * time.Minute).Unix(), "iat": now.Add(-10 * time.Second).Unix(),
		"nonce": zzFuzzIDTokenNonce, "email": "user@security-fuzz.test", "email_verified": true,
	})
	if err != nil {
		tb.Fatalf("marshal claims: %v", err)
	}
	return raw
}

func zzFuzzIDTokenVerifier(tb testing.TB, key *rsa.PrivateKey, now time.Time) *FederationIDTokenVerifier {
	tb.Helper()
	jwks := zzFuzzJWKSJSON(tb, zzFuzzRSAJWK("rsa-1", &key.PublicKey))
	verifier, err := NewFederationIDTokenVerifier(FederationIDTokenVerifierConfig{
		Issuer: zzFuzzIDTokenIssuer, ClientID: zzFuzzIDTokenClientID, JWKSURI: zzFuzzIDTokenJWKSURI,
		ClockSkew: 30 * time.Second, JWKSCacheTTL: time.Minute, Timeout: time.Second,
		Now: func() time.Time { return now },
		FetchJWKS: func(context.Context, string) ([]byte, error) {
			return append([]byte(nil), jwks...), nil
		},
	})
	if err != nil {
		tb.Fatalf("new verifier: %v", err)
	}
	return verifier
}

func zzFuzzIDTokenValidHeader() []byte {
	return []byte(`{"alg":"RS256","kid":"rsa-1","typ":"JWT"}`)
}

// TestZZFederationIDTokenStrictRejectionsAndValidAcceptance keeps the strict
// parse/verifier invariants visible under normal `go test` (the same input
// classes are part of the FuzzFederationIDToken seed corpus).
func TestZZFederationIDTokenStrictRejectionsAndValidAcceptance(t *testing.T) {
	key := zzFuzzRSAKey(t)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier := zzFuzzIDTokenVerifier(t, key, now)
	validHeader := zzFuzzIDTokenValidHeader()
	validClaims := zzFuzzClaimsJSON(t, now)
	validToken := zzFuzzSignRS256(t, validHeader, validClaims, key)
	opts := FederationIDTokenVerifyOptions{
		Nonce: zzFuzzIDTokenNonce, RequireNonce: true, RequireVerifiedEmail: true,
	}

	got, err := verifier.Verify(context.Background(), validToken, opts)
	if err != nil {
		t.Fatalf("valid token rejected: %v", err)
	}
	if got.Issuer != zzFuzzIDTokenIssuer || got.Subject != "subject-1" ||
		got.Nonce != zzFuzzIDTokenNonce || got.EmailVerified == nil || !*got.EmailVerified {
		t.Fatalf("valid claims unexpected: %+v", got)
	}

	encode := func(raw []byte) string { return base64.RawURLEncoding.EncodeToString(raw) }
	cases := []struct {
		name   string
		header []byte
		claims []byte
		raw    string
	}{
		{name: "empty", raw: ""},
		{name: "two parts", raw: "a.b"},
		{name: "four parts", raw: "a.b.c.d"},
		{name: "non canonical segment", raw: validToken + "="},
		{name: "whitespace in token", raw: " " + validToken},
		{name: "alg none", header: []byte(`{"alg":"none","kid":"rsa-1"}`), claims: validClaims},
		{name: "alg HS256", header: []byte(`{"alg":"HS256","kid":"rsa-1"}`), claims: validClaims},
		{name: "alg ES256 with RSA key", header: []byte(`{"alg":"ES256","kid":"rsa-1"}`), claims: validClaims},
		{name: "duplicate header key", header: []byte(`{"alg":"RS256","alg":"RS256","kid":"rsa-1"}`), claims: validClaims},
		{name: "trailing header json", header: []byte(`{"alg":"RS256","kid":"rsa-1"} {}`), claims: validClaims},
		{name: "unknown header field", header: []byte(`{"alg":"RS256","kid":"rsa-1","x5u":"https://evil.test"}`), claims: validClaims},
		{name: "crit header", header: []byte(`{"alg":"RS256","kid":"rsa-1","crit":["exp"]}`), claims: validClaims},
		{name: "cty header", header: []byte(`{"alg":"RS256","kid":"rsa-1","cty":"JWT"}`), claims: validClaims},
		{name: "missing kid", header: []byte(`{"alg":"RS256"}`), claims: validClaims},
		{name: "wrong kid", header: []byte(`{"alg":"RS256","kid":"other"}`), claims: validClaims},
		{name: "duplicate claims key", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":4102444800,"nonce":"` + zzFuzzIDTokenNonce + `","email":"u@example.test","email_verified":true}`)},
		{name: "trailing claims json", header: validHeader, claims: append(append([]byte(nil), validClaims...), []byte(` {}`)...)},
		{name: "unknown claims field", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":4102444800,"nonce":"` + zzFuzzIDTokenNonce + `","email":"u@example.test","email_verified":true,"unexpected":true}`)},
		{name: "missing nonce", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":4102444800,"email":"u@example.test","email_verified":true}`)},
		{name: "nonce mismatch", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":4102444800,"nonce":"other","email":"u@example.test","email_verified":true}`)},
		{name: "expired", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":1,"nonce":"` + zzFuzzIDTokenNonce + `","email":"u@example.test","email_verified":true}`)},
		{name: "email unverified", header: validHeader, claims: []byte(`{"iss":"` + zzFuzzIDTokenIssuer + `","sub":"s","aud":"` + zzFuzzIDTokenClientID + `","exp":4102444800,"nonce":"` + zzFuzzIDTokenNonce + `","email":"u@example.test","email_verified":false}`)},
		{name: "duplicate payload from raw", raw: encode(validHeader) + "." + encode(validClaims) + "." + encode([]byte{1})},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			token := tc.raw
			if tc.header != nil || tc.claims != nil {
				token = zzFuzzSignRS256(t, tc.header, tc.claims, key)
			}
			_, err := verifier.Verify(context.Background(), token, opts)
			if err == nil {
				t.Fatalf("%s: token unexpectedly accepted", tc.name)
			}
			if strings.Contains(err.Error(), token) && len(token) > 8 {
				t.Fatalf("%s: error leaked raw token", tc.name)
			}
		})
	}
}

// FuzzFederationIDToken exercises raw compact tokens plus strictly signed
// arbitrary header/claim bytes. It asserts that accepted tokens always came
// from a strict single JSON object with an allowlisted algorithm and that
// duplicate/trailing/unknown-shaped JSON is never accepted.
func FuzzFederationIDToken(f *testing.F) {
	key := zzFuzzRSAKey(f)
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	verifier := zzFuzzIDTokenVerifier(f, key, now)
	opts := FederationIDTokenVerifyOptions{
		Nonce: zzFuzzIDTokenNonce, RequireNonce: true, RequireVerifiedEmail: true,
	}
	validHeader := zzFuzzIDTokenValidHeader()
	validClaims := zzFuzzClaimsJSON(f, now)
	validToken := zzFuzzSignRS256(f, validHeader, validClaims, key)

	f.Add(validToken, validHeader, validClaims)
	f.Add("", []byte{}, []byte{})
	f.Add("a.b.c", []byte("a"), []byte("b"))
	f.Add("a b.c.d", []byte(nil), []byte(nil))
	f.Add(zzFuzzSignRS256(f, []byte(`{"alg":"none","kid":"rsa-1"}`), validClaims, key), []byte(`{"alg":"none","kid":"rsa-1"}`), validClaims)
	f.Add(zzFuzzSignRS256(f, []byte(`{"alg":"HS256","kid":"rsa-1"}`), validClaims, key), []byte(`{"alg":"HS256","kid":"rsa-1"}`), validClaims)
	f.Add(zzFuzzSignRS256(f, []byte(`{"alg":"RS256","alg":"RS256","kid":"rsa-1"}`), validClaims, key), []byte(`{"alg":"RS256","alg":"RS256","kid":"rsa-1"}`), validClaims)
	f.Add(zzFuzzSignRS256(f, []byte(`{"alg":"RS256","kid":"rsa-1"} {}`), validClaims, key), []byte(`{"alg":"RS256","kid":"rsa-1"} {}`), validClaims)
	f.Add(zzFuzzSignRS256(f, []byte(`{"alg":"RS256","kid":"rsa-1","unexpected":true}`), validClaims, key), []byte(`{"alg":"RS256","kid":"rsa-1","unexpected":true}`), validClaims)
	f.Add(zzFuzzSignRS256(f, validHeader, append(append([]byte(nil), validClaims...), []byte(` {}`)...), key), validHeader, append(append([]byte(nil), validClaims...), []byte(` {}`)...))
	f.Add(zzFuzzSignRS256(f, validHeader, []byte(`{"iss":"`+zzFuzzIDTokenIssuer+`","iss":"`+zzFuzzIDTokenIssuer+`","sub":"s"}`), key), validHeader, []byte(`{"iss":"`+zzFuzzIDTokenIssuer+`","iss":"`+zzFuzzIDTokenIssuer+`","sub":"s"}`))
	f.Add(validToken+"=", validHeader, validClaims)
	f.Add(strings.Repeat("a", 512), []byte("not-json"), []byte("{\"iss\":"))

	f.Fuzz(func(t *testing.T, rawToken string, header, claims []byte) {
		if len(rawToken) > 16<<10 || len(header) > 8<<10 || len(claims) > 8<<10 {
			return
		}
		ctx := context.Background()

		// Raw token verification must never panic. If a token is accepted it
		// must still satisfy strict compact-JWS header invariants.
		if got, err := verifier.Verify(ctx, rawToken, opts); err == nil {
			if strings.ContainsAny(rawToken, " \t\r\n") {
				t.Fatalf("accepted token containing whitespace")
			}
			parts := strings.Split(rawToken, ".")
			if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
				t.Fatalf("accepted malformed compact token shape")
			}
			headerRaw, err := decodeFederationBase64URLStrict(parts[0])
			if err != nil {
				t.Fatalf("accepted token with non-strict header encoding: %v", err)
			}
			var hdr federationIDTokenHeader
			if err := decodeFederationStrictJSONObject(headerRaw, &hdr); err != nil {
				t.Fatalf("accepted token with non-strict header json: %v", err)
			}
			if hdr.Alg != "RS256" && hdr.Alg != "ES256" {
				t.Fatalf("accepted token with disallowed alg %q", hdr.Alg)
			}
			if strings.TrimSpace(hdr.Kid) == "" {
				t.Fatalf("accepted token without kid")
			}
			if got.Issuer != zzFuzzIDTokenIssuer || strings.TrimSpace(got.Subject) == "" {
				t.Fatalf("accepted token with invalid issuer/subject: %+v", got)
			}
			if got.Nonce != zzFuzzIDTokenNonce {
				t.Fatalf("accepted token with wrong nonce")
			}
			if got.Email == "" || got.EmailVerified == nil || !*got.EmailVerified {
				t.Fatalf("accepted token without verified email")
			}
		}

		// Validly sign arbitrary header/claim bytes so malformed JSON reaches
		// the deep parser instead of stopping at signature verification.
		signed := zzFuzzSignRS256(t, header, claims, key)
		if _, err := verifier.Verify(ctx, signed, opts); err == nil {
			trimmedHeader := bytes.TrimSpace(header)
			var hdr federationIDTokenHeader
			if err := decodeFederationStrictJSONObject(trimmedHeader, &hdr); err != nil {
				t.Fatalf("accepted token whose header fails strict decode: %v", err)
			}
			if hdr.Alg != "RS256" {
				t.Fatalf("accepted arbitrary header with alg %q", hdr.Alg)
			}
			if strings.TrimSpace(hdr.Kid) != "rsa-1" {
				t.Fatalf("accepted arbitrary header with kid %q", hdr.Kid)
			}
			if hdr.Cty != "" || len(hdr.Crit) > 0 {
				t.Fatalf("accepted arbitrary header with cty/crit")
			}
			trimmedClaims := bytes.TrimSpace(claims)
			var doc federationIDTokenClaimsDocument
			if err := decodeFederationStrictJSONObject(trimmedClaims, &doc); err != nil {
				t.Fatalf("accepted token whose payload fails strict decode: %v", err)
			}
		}
	})
}

// FuzzFederationProviderStrictDecode drives all strict provider/ID-token JSON
// decoders with arbitrary bytes. Inputs are bounded to keep memory bounded.
func FuzzFederationProviderStrictDecode(f *testing.F) {
	seeds := [][]byte{
		[]byte(`{}`),
		[]byte(`null`),
		[]byte(`[]`),
		[]byte(``),
		[]byte(`{"issuer":`),
		[]byte(`{"issuer":"https://idp.example.test","authorization_endpoint":"https://idp.example.test/authorize","token_endpoint":"https://idp.example.test/token","userinfo_endpoint":"https://idp.example.test/userinfo","jwks_uri":"https://idp.example.test/jwks"}`),
		[]byte(`{"access_token":"a","token_type":"Bearer","expires_in":300,"scope":"openid","id_token":"x.y.z","refresh_token":"r"}`),
		[]byte(`{"sub":"s","email":"u@example.test","email_verified":true,"name":"User"}`),
		[]byte(`{"issuer":"https://idp.example.test"} {}`),
		[]byte(`{"issuer":"https://idp.example.test","issuer":"https://evil.example.test"}`),
		[]byte(`{"alg":"RS256","kid":"rsa-1","alg":"HS256"}`),
		[]byte(`{"iss":"https://idp.example.test","sub":"s","aud":"client","exp":4102444800,"nonce":"n","email":"u@example.test","email_verified":true}`),
		[]byte(`{"exp":1e309}`),
		[]byte(`[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[[`),
		[]byte("{\"issuer\":\"\xff\xfe\"}"),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 64<<10 {
			return
		}
		_ = decodeFederationStrictJSON(raw, &oidcDiscoveryDocument{})
		_ = decodeFederationStrictJSON(raw, &federationTokenResponseDocument{})
		_ = decodeFederationStrictJSON(raw, &federationUserinfoDocument{})
		_ = decodeFederationStrictJSONObject(raw, &federationIDTokenHeader{})
		_ = decodeFederationStrictJSONObject(raw, &federationIDTokenClaimsDocument{})
		_ = validateFederationProviderURL(string(raw))
		_, _, _ = parseFederationStringClaim(json.RawMessage(raw), false, "claim")
		_, _ = parseFederationAudienceClaim(json.RawMessage(raw))
		_, _, _ = parseFederationIntegralClaim(json.RawMessage(raw), "exp")
		_, _, _ = parseFederationBoolClaim(json.RawMessage(raw))
		token := "eyJhbGciOiJSUzI1NiJ9." + base64.RawURLEncoding.EncodeToString(raw) + ".c2ln"
		_, _, _ = parseFederationIDTokenClaims(token)
	})
}

// FuzzFederationJWKSParser fuzzes the strict JWKS document/key parser with
// malformed JSON, duplicate kids, weak/mismatched keys, and arbitrary bytes.
func FuzzFederationJWKSParser(f *testing.F) {
	rsaKey := zzFuzzRSAKey(f)
	ecKey := zzFuzzECKey(f)
	rsaJWK := zzFuzzRSAJWK("rsa-1", &rsaKey.PublicKey)
	ecJWK := zzFuzzECJWK("ec-1", &ecKey.PublicKey)
	weakRSA := map[string]any{
		"kty": "RSA", "kid": "weak", "alg": "RS256",
		"n": base64.RawURLEncoding.EncodeToString([]byte{1, 2, 3, 4}),
		"e": base64.RawURLEncoding.EncodeToString([]byte{1, 0, 1}),
	}
	offCurveEC := map[string]any{
		"kty": "EC", "kid": "bad-ec", "alg": "ES256", "crv": "P-256",
		"x": base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
		"y": base64.RawURLEncoding.EncodeToString(make([]byte, 32)),
	}
	badBase64 := map[string]any{"kty": "RSA", "kid": "bad-b64", "alg": "RS256", "n": "!!!", "e": "AQAB"}
	dupA := map[string]any{"kty": "RSA", "kid": "dup", "alg": "RS256", "n": rsaJWK["n"], "e": rsaJWK["e"]}
	dupB := map[string]any{"kty": "RSA", "kid": "dup", "alg": "RS256", "n": rsaJWK["n"], "e": rsaJWK["e"]}
	unknownField := map[string]any{
		"kty": "RSA", "kid": "rsa-1", "alg": "RS256",
		"n": rsaJWK["n"], "e": rsaJWK["e"], "x5c": []string{"cert"},
	}
	seeds := [][]byte{
		zzFuzzJWKSJSON(f, rsaJWK),
		zzFuzzJWKSJSON(f, ecJWK),
		zzFuzzJWKSJSON(f, rsaJWK, ecJWK),
		zzFuzzJWKSJSON(f, weakRSA),
		zzFuzzJWKSJSON(f, offCurveEC),
		zzFuzzJWKSJSON(f, badBase64),
		zzFuzzJWKSJSON(f, dupA, dupB),
		zzFuzzJWKSJSON(f, unknownField),
		zzFuzzJWKSJSON(f),
		zzFuzzJWKSJSON(f, map[string]any{"kty": "OKP", "kid": "k", "alg": "EdDSA"}),
		zzFuzzJWKSJSON(f, map[string]any{"kid": "missing-kty", "alg": "RS256"}),
		zzFuzzJWKSJSON(f, map[string]any{"kty": "RSA", "kid": "", "alg": "RS256", "n": rsaJWK["n"], "e": rsaJWK["e"]}),
		zzFuzzJWKSJSON(f, map[string]any{"kty": "RSA", "kid": "rsa-1", "alg": "ES256", "n": rsaJWK["n"], "e": rsaJWK["e"]}),
		append(append([]byte(nil), zzFuzzJWKSJSON(f, rsaJWK)...), []byte(` {}`)...),
		[]byte(`{"keys":`),
		[]byte(`[]`),
		[]byte(`null`),
		[]byte(``),
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 64<<10 {
			return
		}
		keys, err := parseFederationJWKS(raw)
		if err != nil {
			return
		}
		if len(keys) == 0 {
			t.Fatalf("parseFederationJWKS accepted empty key set")
		}
		for kid, key := range keys {
			if strings.TrimSpace(kid) == "" || key.kid != kid {
				t.Fatalf("accepted key with mismatched/empty kid: map=%q key=%q", kid, key.kid)
			}
			if key.kty != "RSA" && key.kty != "EC" {
				t.Fatalf("accepted unsupported key type %q", key.kty)
			}
			if key.alg != "" && key.alg != "RS256" && key.alg != "ES256" {
				t.Fatalf("accepted unsupported key alg %q", key.alg)
			}
		}
	})
}

// FuzzFederationJWKSKeyMaterial fuzzes the strict RSA/EC JWK field parsers
// directly so arbitrary exponent/modulus/coordinate encodings are covered.
func FuzzFederationJWKSKeyMaterial(f *testing.F) {
	rsaKey := zzFuzzRSAKey(f)
	ecKey := zzFuzzECKey(f)
	rsaN := base64.RawURLEncoding.EncodeToString(rsaKey.PublicKey.N.Bytes())
	rsaE := base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaKey.PublicKey.E)).Bytes())
	ecX := make([]byte, 32)
	ecY := make([]byte, 32)
	ecKey.PublicKey.X.FillBytes(ecX)
	ecKey.PublicKey.Y.FillBytes(ecY)
	ecXStr := base64.RawURLEncoding.EncodeToString(ecX)
	ecYStr := base64.RawURLEncoding.EncodeToString(ecY)

	f.Add(rsaN, rsaE, ecXStr, ecYStr, "P-256")
	f.Add("AQAB", "AQAB", "AQAB", "AQAB", "P-256")
	f.Add("!!!", "AQAB", "!!!", "!!!", "P-256")
	f.Add("", "", "", "", "")
	f.Add(rsaN+"=", "AQE=", ecXStr+"=", ecYStr+"=", "P-384")
	f.Add(base64.RawURLEncoding.EncodeToString([]byte{1, 2, 3}), "Ag", base64.RawURLEncoding.EncodeToString(make([]byte, 32)), base64.RawURLEncoding.EncodeToString(make([]byte, 32)), "P-256")

	f.Fuzz(func(t *testing.T, n, e, x, y, crv string) {
		if len(n) > 8<<10 || len(e) > 64 || len(x) > 4<<10 || len(y) > 4<<10 || len(crv) > 64 {
			return
		}
		_, _ = decodeFederationBase64URLStrict(n)
		_, _ = decodeFederationBase64URLStrict(e)
		_, _ = decodeFederationBase64URLStrict(x)
		_, _ = decodeFederationBase64URLStrict(y)
		if pub, err := parseFederationRSAJWK(federationJWKEntry{
			Kty: "RSA", Kid: "k", Alg: "RS256", N: n, E: e,
		}); err == nil {
			if pub == nil || pub.N == nil || pub.N.BitLen() < 2048 || pub.E < 3 || pub.E%2 == 0 {
				t.Fatalf("accepted weak/invalid RSA key: %+v", pub)
			}
		}
		if pub, err := parseFederationECJWK(federationJWKEntry{
			Kty: "EC", Kid: "k", Alg: "ES256", Crv: crv, X: x, Y: y,
		}); err == nil {
			if pub == nil || pub.Curve != elliptic.P256() || pub.X == nil || pub.Y == nil ||
				pub.X.Sign() <= 0 || pub.Y.Sign() <= 0 || !pub.Curve.IsOnCurve(pub.X, pub.Y) {
				t.Fatalf("accepted invalid EC key: %+v", pub)
			}
		}
	})
}

// FuzzOAuthPKCE fuzzes the PKCE challenge/method verifier helpers.
func FuzzOAuthPKCE(f *testing.F) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	f.Add(challenge, "S256", verifier)
	f.Add("", "", "")
	f.Add("plain", "plain", "verifier")
	f.Add("abc", "s256", "verifier")
	f.Add("abc", " S256 ", "verifier")
	f.Add(strings.Repeat("a", 1024), "S256", strings.Repeat("b", 1024))
	f.Add("\x00\xff", "S256", "v")
	f.Fuzz(func(t *testing.T, challenge, method, verifier string) {
		if len(challenge) > 4<<10 || len(method) > 4<<10 || len(verifier) > 4<<10 {
			return
		}
		err := VerifyPKCE(challenge, method, verifier)
		if err == nil {
			if normalizeCodeChallengeMethod(method) != "S256" {
				t.Fatalf("VerifyPKCE accepted non-S256 method %q", method)
			}
			if strings.TrimSpace(verifier) == "" {
				t.Fatalf("VerifyPKCE accepted empty verifier")
			}
			sum := sha256.Sum256([]byte(verifier))
			if base64.RawURLEncoding.EncodeToString(sum[:]) != challenge {
				t.Fatalf("VerifyPKCE accepted mismatched challenge")
			}
		}
		if methodErr := ValidateCodeChallengeMethod(method); methodErr == nil &&
			normalizeCodeChallengeMethod(method) != "S256" {
			t.Fatalf("ValidateCodeChallengeMethod accepted %q", method)
		}
		_ = normalizeCodeChallengeMethod(method)
	})
}

// FuzzOAuthStrictParsers fuzzes the pure OAuth redirect/scope/basic-auth/
// audience/consent-scope parsing helpers.
func FuzzOAuthStrictParsers(f *testing.F) {
	f.Add("Basic Y2xpZW50OnNlY3JldA==", "https://app.example.test/callback")
	f.Add("Basic !!!", "https://app.example.test/callback,*")
	f.Add("Bearer abc", "openid profile email")
	f.Add("a b c", "openid")
	f.Add("https://app.example.test/cb?x=1", "https://app.example.test/cb?x=1")
	f.Add("*,openid,openid, email ", "*")
	f.Add("%ZZ", "bad%zz")
	f.Add("\x00\xff", "")
	f.Fuzz(func(t *testing.T, input, extra string) {
		if len(input) > 8<<10 || len(extra) > 8<<10 {
			return
		}
		if RedirectAllowed(extra, input) {
			if input == "" || strings.Contains(input, "*") {
				t.Fatalf("RedirectAllowed accepted wildcard/empty")
			}
		}
		if RedirectAllowedExact(extra, []string{extra}, input) {
			if input == "" || strings.Contains(input, "*") {
				t.Fatalf("RedirectAllowedExact accepted wildcard/empty")
			}
		}
		if WebOriginAllowed([]string{extra}, input) {
			trimmed := strings.TrimSpace(input)
			if trimmed == "" || trimmed == "*" || strings.Contains(trimmed, "*") {
				t.Fatalf("WebOriginAllowed accepted wildcard/empty")
			}
		}
		_ = ValidateScopesAllowed(input, extra)
		clientID, _, present, err := ParseOAuthBasicAuth(input)
		if err == nil && present && strings.TrimSpace(clientID) == "" {
			t.Fatalf("ParseOAuthBasicAuth accepted empty client id")
		}
		_, _ = NormalizeAudienceSet(input)
		scopes, normalized, hash := NormalizeConsentScopes(input)
		_ = scopes
		_ = normalized
		if len(hash) != 64 {
			t.Fatalf("NormalizeConsentScopes hash length = %d", len(hash))
		}
		_, _ = AppendAuthCodeRedirect(extra, input, input)
		_ = AppendOAuthErrorRedirect(extra, input, input, input)
		if got := ParseDeviceUserCodeHash(input); len(got) != 64 {
			t.Fatalf("ParseDeviceUserCodeHash length = %d", len(got))
		}
		if got := HashOAuthToken(input); len(got) != 64 {
			t.Fatalf("HashOAuthToken length = %d", len(got))
		}
	})
}

// FuzzWebAuthnStrictDecoders fuzzes the CBOR/COSE/authData/base64 parser
// helpers used by WebAuthn registration and authentication.
func FuzzWebAuthnStrictDecoders(f *testing.F) {
	f.Add([]byte{0xa1, 0x01, 0x02}, "AQAB", "AQAB")
	f.Add([]byte{0x40}, "", "")
	f.Add([]byte{0x9f, 0xff}, "!!!", "AQAB=")
	f.Add([]byte{0x1b, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, "abc", "def")
	// A modest tag chain seed exercises the tag decoder path.
	tags := bytes.Repeat([]byte{0xc0}, 100)
	tags = append(tags, 0x00)
	f.Add(tags, strings.Repeat("A", 64), strings.Repeat("B", 64))
	f.Add([]byte(strings.Repeat("\x82", 64)), "x", "y")
	f.Fuzz(func(t *testing.T, raw []byte, input, extra string) {
		if len(raw) > 8<<10 || len(input) > 4<<10 || len(extra) > 4<<10 {
			return
		}
		if _, off, err := webauthnCBORDecode(raw); err == nil && (off < 0 || off > len(raw)) {
			t.Fatalf("webauthnCBORDecode returned out-of-range offset %d", off)
		}
		_, _ = webauthnParseCOSECredentialKey(raw)
		_, _ = webauthnParseAuthData(raw, false)
		_, _ = webauthnParseAuthData(raw, true)
		_, _ = webauthnDecodeBase64URL(input)
		_, _ = webauthnDecodeResponseID(input, extra)
		_ = webauthnValidateBinding(input)
		session := &webauthnChallengeSession{
			Challenge: "AQAB", Origins: []string{"https://auth.irovee.test"},
		}
		_ = webauthnVerifyClientData(raw, "webauthn.create", session, WebAuthnConfig{
			RPOrigins: []string{"https://auth.irovee.test"},
		})
	})
}
