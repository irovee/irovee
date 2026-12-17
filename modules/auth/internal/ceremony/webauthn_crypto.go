package ceremony

// Stdlib-only WebAuthn credential key parsing (COSE) and signature
// verification: ES256 (ECDSA P-256 / SHA-256), RS256 (RSA PKCS#1 v1.5 /
// SHA-256), and EdDSA (Ed25519). Unsigned/unsupported algorithms fail
// closed.

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strings"
)

const (
	webauthnCOSEAlgES256 int64 = -7
	webauthnCOSEAlgEdDSA int64 = -8
	webauthnCOSEAlgRS256 int64 = -257
)

type webauthnCredentialKey struct {
	alg     int64
	ecdsa   *ecdsa.PublicKey
	rsa     *rsa.PublicKey
	ed25519 ed25519.PublicKey
}

func webauthnParseCOSECredentialKey(raw []byte) (*webauthnCredentialKey, error) {
	decoded, consumed, err := webauthnCBORDecode(raw)
	if err != nil {
		return nil, fmt.Errorf("webauthn: parse cose key: %w", err)
	}
	if consumed != len(raw) {
		return nil, errors.New("webauthn: trailing bytes after cose key")
	}
	m, ok := decoded.(map[any]any)
	if !ok {
		return nil, errors.New("webauthn: cose key is not a map")
	}
	kty, ok := webauthnCBORIntKey(m, 1)
	if !ok {
		return nil, errors.New("webauthn: cose key missing kty")
	}
	alg, ok := webauthnCBORIntKey(m, 3)
	if !ok {
		return nil, errors.New("webauthn: cose key missing alg")
	}
	key := &webauthnCredentialKey{alg: alg}
	switch kty {
	case 2: // EC2
		if alg != webauthnCOSEAlgES256 {
			return nil, fmt.Errorf("webauthn: unsupported ec2 algorithm %d", alg)
		}
		crv, ok := webauthnCBORIntKey(m, -1)
		if !ok || crv != 1 {
			return nil, errors.New("webauthn: unsupported ec2 curve")
		}
		xb, ok := webauthnCBORBytesKey(m, -2)
		if !ok {
			return nil, errors.New("webauthn: cose missing x")
		}
		yb, ok := webauthnCBORBytesKey(m, -3)
		if !ok {
			return nil, errors.New("webauthn: cose missing y")
		}
		if len(xb) != 32 || len(yb) != 32 {
			return nil, errors.New("webauthn: invalid p-256 coordinate length")
		}
		x := new(big.Int).SetBytes(xb)
		y := new(big.Int).SetBytes(yb)
		curve := elliptic.P256()
		if !curve.IsOnCurve(x, y) {
			return nil, errors.New("webauthn: p-256 point not on curve")
		}
		key.ecdsa = &ecdsa.PublicKey{Curve: curve, X: x, Y: y}
		return key, nil
	case 3: // RSA
		if alg != webauthnCOSEAlgRS256 {
			return nil, fmt.Errorf("webauthn: unsupported rsa algorithm %d", alg)
		}
		nb, ok := webauthnCBORBytesKey(m, -1)
		if !ok {
			return nil, errors.New("webauthn: cose rsa missing n")
		}
		eb, ok := webauthnCBORBytesKey(m, -2)
		if !ok {
			return nil, errors.New("webauthn: cose rsa missing e")
		}
		n := new(big.Int).SetBytes(nb)
		eBig := new(big.Int).SetBytes(eb)
		if n.BitLen() < 2048 || n.BitLen() > 8192 {
			return nil, errors.New("webauthn: rsa modulus size out of range")
		}
		if !eBig.IsInt64() || eBig.Int64() < 3 || eBig.Int64() > math.MaxInt32 || eBig.Int64()%2 == 0 {
			return nil, errors.New("webauthn: invalid rsa exponent")
		}
		key.rsa = &rsa.PublicKey{N: n, E: int(eBig.Int64())}
		return key, nil
	case 1: // OKP
		if alg != webauthnCOSEAlgEdDSA {
			return nil, fmt.Errorf("webauthn: unsupported okp algorithm %d", alg)
		}
		crv, ok := webauthnCBORIntKey(m, -1)
		if !ok || crv != 6 {
			return nil, errors.New("webauthn: unsupported okp curve")
		}
		xb, ok := webauthnCBORBytesKey(m, -2)
		if !ok || len(xb) != ed25519.PublicKeySize {
			return nil, errors.New("webauthn: invalid ed25519 public key")
		}
		key.ed25519 = ed25519.PublicKey(append([]byte(nil), xb...))
		return key, nil
	default:
		return nil, fmt.Errorf("webauthn: unsupported cose key type %d", kty)
	}
}

func (k *webauthnCredentialKey) verify(signed, signature []byte) error {
	if k == nil {
		return errors.New("webauthn: nil credential key")
	}
	if len(signature) == 0 || len(signature) > 8192 {
		return errors.New("webauthn: invalid signature length")
	}
	switch k.alg {
	case webauthnCOSEAlgES256:
		if k.ecdsa == nil {
			return errors.New("webauthn: ec2 key missing")
		}
		digest := sha256.Sum256(signed)
		if !ecdsa.VerifyASN1(k.ecdsa, digest[:], signature) {
			return errors.New("webauthn: es256 signature invalid")
		}
		return nil
	case webauthnCOSEAlgRS256:
		if k.rsa == nil {
			return errors.New("webauthn: rsa key missing")
		}
		digest := sha256.Sum256(signed)
		if err := rsa.VerifyPKCS1v15(k.rsa, crypto.SHA256, digest[:], signature); err != nil {
			return fmt.Errorf("webauthn: rs256 signature invalid: %w", err)
		}
		return nil
	case webauthnCOSEAlgEdDSA:
		if len(k.ed25519) == 0 {
			return errors.New("webauthn: ed25519 key missing")
		}
		if !ed25519.Verify(k.ed25519, signed, signature) {
			return errors.New("webauthn: eddsa signature invalid")
		}
		return nil
	default:
		return fmt.Errorf("webauthn: unsupported signature algorithm %d", k.alg)
	}
}

func webauthnDecodeBase64URL(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("webauthn: empty base64url value")
	}
	if strings.ContainsAny(raw, "+/") {
		return nil, errors.New("webauthn: non-url base64 alphabet")
	}
	decoded, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		decoded, err = base64.URLEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("webauthn: decode base64url: %w", err)
		}
	}
	return decoded, nil
}
