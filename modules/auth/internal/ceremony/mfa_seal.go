package ceremony

// Wave-3b sealed-value helper for MFA secrets and passkey credential
// material. Byte-compatible with the legacy credential.SealString
// construction ("sv1." prefix, AES-256-GCM key derived from
// sha256("auth-sealed-value|"+secret)) so carried rows remain readable.
// Secret comes from ceremony.Config (never embedded).

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
)

const mfaSealedValueVersion = "sv1."

func mfaSealValue(value, secret string) (string, error) {
	if value == "" || secret == "" {
		return "", fmt.Errorf("mfa: value or sealing secret is empty")
	}
	key := sha256.Sum256([]byte("auth-sealed-value|" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("mfa: generate sealing nonce: %w", err)
	}
	sealed := aead.Seal(nil, nonce, []byte(value), []byte(mfaSealedValueVersion))
	payload := append(nonce, sealed...)
	return mfaSealedValueVersion + base64.RawURLEncoding.EncodeToString(payload), nil
}

func mfaOpenValue(encoded, secret string) (string, error) {
	if len(encoded) <= len(mfaSealedValueVersion) || encoded[:len(mfaSealedValueVersion)] != mfaSealedValueVersion || secret == "" {
		return "", fmt.Errorf("mfa: unsupported sealed value")
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded[len(mfaSealedValueVersion):])
	if err != nil {
		return "", fmt.Errorf("mfa: decode sealed value: %w", err)
	}
	key := sha256.Sum256([]byte("auth-sealed-value|" + secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(payload) < aead.NonceSize() {
		return "", fmt.Errorf("mfa: sealed value is truncated")
	}
	plain, err := aead.Open(nil, payload[:aead.NonceSize()], payload[aead.NonceSize():], []byte(mfaSealedValueVersion))
	if err != nil {
		return "", fmt.Errorf("mfa: open sealed value: %w", err)
	}
	return string(plain), nil
}

func mfaHashHex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum[:])
}
