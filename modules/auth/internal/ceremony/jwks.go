package ceremony

// JWKS serving: read-only projection of the stored signing keys.
// Only public halves of active + retiring keys are exposed (the
// statuses that may still verify tokens); private material never
// leaves the store layer. The document is public and cacheable, and
// needs no tenant context — key selection is by realm, which is a
// routing parameter, not an authority source.

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"math/big"
	"strings"

	"github.com/irovee/irovee/modules/auth/store"
)

// JWKSForRealm builds the {"keys": [...]} document for a realm.
// Realms without keys yield an empty key list, not an error.
// Malformed, mismatched, or unsupported keys are skipped per key
// (fail closed per key, never fail the whole document).
func JWKSForRealm(ctx context.Context, st *store.Store, q store.Querier, realmID string) (map[string]any, error) {
	if strings.TrimSpace(realmID) == "" {
		return nil, ErrTokenUnknown
	}
	materials, err := st.ListActiveJWKSKeys(ctx, q, realmID)
	if err != nil {
		return nil, err
	}
	keys := make([]any, 0, len(materials))
	for _, material := range materials {
		key, ok := publicJWK(material.KID, material.Algorithm, material.PublicKeyPEM)
		if !ok {
			continue
		}
		keys = append(keys, key)
	}
	return map[string]any{"keys": keys}, nil
}

// normalizeJWKSAlgorithm maps stored algorithm labels to the canonical JWA
// algorithm name served in JWK "alg". Stored labels are trimmed and matched
// case-insensitively; unsupported algorithms fail closed.
func normalizeJWKSAlgorithm(raw string) (string, bool) {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "RS256":
		return "RS256", true
	case "ES256":
		return "ES256", true
	case "ES384":
		return "ES384", true
	case "EDDSA":
		return "EdDSA", true
	default:
		return "", false
	}
}

// publicJWK renders one stored public key in JWK form. The stored algorithm
// must match the parsed public key type/curve exactly; only public key
// material is projected.
func publicJWK(kid, alg, publicPEM string) (map[string]any, bool) {
	if strings.TrimSpace(kid) == "" {
		return nil, false
	}
	alg, ok := normalizeJWKSAlgorithm(alg)
	if !ok {
		return nil, false
	}
	pub, ok := parsePublicKeyPEM(publicPEM)
	if !ok {
		return nil, false
	}
	switch alg {
	case "RS256":
		rsaPub, ok := pub.(*rsa.PublicKey)
		if !ok {
			return nil, false
		}
		key := rsaJWK(kid, alg, rsaPub)
		if key == nil {
			return nil, false
		}
		return key, true
	case "ES256":
		ecPub, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return nil, false
		}
		return ecJWK(kid, alg, ecPub, elliptic.P256(), "P-256", 32)
	case "ES384":
		ecPub, ok := pub.(*ecdsa.PublicKey)
		if !ok {
			return nil, false
		}
		return ecJWK(kid, alg, ecPub, elliptic.P384(), "P-384", 48)
	case "EdDSA":
		switch edPub := pub.(type) {
		case ed25519.PublicKey:
			if len(edPub) != ed25519.PublicKeySize {
				return nil, false
			}
			return okpEd25519JWK(kid, alg, edPub), true
		case *ed25519.PublicKey:
			if edPub == nil || len(*edPub) != ed25519.PublicKeySize {
				return nil, false
			}
			return okpEd25519JWK(kid, alg, *edPub), true
		default:
			return nil, false
		}
	default:
		return nil, false
	}
}

// parsePublicKeyPEM accepts only public-key PEM forms: PKIX PUBLIC KEY
// (RSA, ECDSA P-256/P-384, Ed25519) and PKCS#1 RSA PUBLIC KEY. Private-key
// blocks, certificates, unknown block types, and trailing data fail closed.
func parsePublicKeyPEM(raw string) (any, bool) {
	block, rest := pem.Decode([]byte(raw))
	if block == nil || strings.TrimSpace(string(rest)) != "" || len(block.Headers) != 0 {
		return nil, false
	}
	switch block.Type {
	case "PUBLIC KEY":
		pub, err := x509.ParsePKIXPublicKey(block.Bytes)
		if err != nil || pub == nil {
			return nil, false
		}
		return pub, true
	case "RSA PUBLIC KEY":
		pub, err := x509.ParsePKCS1PublicKey(block.Bytes)
		if err != nil || pub == nil {
			return nil, false
		}
		return pub, true
	default:
		return nil, false
	}
}

// rsaJWK renders one RSA public key in JWK form.
func rsaJWK(kid, alg string, pub *rsa.PublicKey) map[string]any {
	if pub == nil || pub.N == nil || pub.N.Sign() <= 0 || pub.N.BitLen() < 2048 {
		return nil
	}
	if pub.E < 3 || pub.E%2 == 0 {
		return nil
	}
	return map[string]any{
		"kty": "RSA",
		"use": "sig",
		"alg": alg,
		"kid": kid,
		"n":   base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e":   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}
}

// ecJWK renders one ECDSA public key in JWK form. Coordinates are fixed
// width for the curve (32 bytes for P-256, 48 bytes for P-384) per RFC 7518.
func ecJWK(kid, alg string, pub *ecdsa.PublicKey, curve elliptic.Curve, crv string, coordinateSize int) (map[string]any, bool) {
	if pub == nil || pub.X == nil || pub.Y == nil || !sameCurve(pub.Curve, curve) {
		return nil, false
	}
	if pub.X.Sign() <= 0 || pub.Y.Sign() <= 0 || pub.X.BitLen() > coordinateSize*8 || pub.Y.BitLen() > coordinateSize*8 {
		return nil, false
	}
	if !curve.IsOnCurve(pub.X, pub.Y) {
		return nil, false
	}
	x := make([]byte, coordinateSize)
	y := make([]byte, coordinateSize)
	pub.X.FillBytes(x)
	pub.Y.FillBytes(y)
	return map[string]any{
		"kty": "EC",
		"use": "sig",
		"alg": alg,
		"kid": kid,
		"crv": crv,
		"x":   base64.RawURLEncoding.EncodeToString(x),
		"y":   base64.RawURLEncoding.EncodeToString(y),
	}, true
}

// okpEd25519JWK renders one Ed25519 public key in JWK form.
func okpEd25519JWK(kid, alg string, pub ed25519.PublicKey) map[string]any {
	return map[string]any{
		"kty": "OKP",
		"use": "sig",
		"alg": alg,
		"kid": kid,
		"crv": "Ed25519",
		"x":   base64.RawURLEncoding.EncodeToString(pub),
	}
}

func sameCurve(a, b elliptic.Curve) bool {
	if a == nil || b == nil {
		return false
	}
	ap, bp := a.Params(), b.Params()
	return ap != nil && bp != nil && ap.Name == bp.Name && ap.BitSize == bp.BitSize
}
