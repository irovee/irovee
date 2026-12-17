package ceremony

// Wave-2 credential verifiers carried over from the reference auth
// module (modules/auth/internal/credential), byte-identical:
//
//   - HashSecret/VerifySecret: the purpose-bound $argon2id-secret$
//     profile for high-entropy client secrets. Deliberately distinct
//     from the password PHC format so the two can never substitute.
//   - HashAccountIdentifier: the HMAC-SHA256 realm-account lookup key
//     (purpose-bound "account-identifier", lower(trim(value))).
//     Every authentication and invitation flow uses this one
//     construction; nothing else hashes identifiers for lookup.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

const secretPrefix = "$argon2id-secret$v=19$"

// HashSecret creates a versioned one-way verifier for high-entropy
// OAuth client secrets. Same profile as the password hasher
// (m=65536, t=3, p=2, 16-byte salt, 32-byte key) under its own
// prefix.
func HashSecret(secret string) (string, error) {
	if secret == "" {
		return "", errors.New("ceremony: secret is empty")
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("ceremony: secret salt: %w", err)
	}
	digest := argon2.IDKey([]byte(secret), salt, argonRounds, argonMemory, argonLanes, argonKeyLen)
	return fmt.Sprintf("%sm=%d,t=%d,p=%d$%s$%s", secretPrefix, argonMemory, argonRounds, argonLanes,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(digest)), nil
}

// VerifySecret accepts only the purpose-specific versioned secret
// format. Anything else — including password hashes — fails closed.
func VerifySecret(encoded, secret string) bool {
	if !strings.HasPrefix(encoded, secretPrefix) || secret == "" {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[1] != "argon2id-secret" || parts[2] != "v=19" {
		return false
	}
	params, ok := parseSecretParameters(parts[3])
	if !ok {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) != argonSaltLen {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(want) != argonKeyLen {
		return false
	}
	got := argon2.IDKey([]byte(secret), salt, params.iterations, params.memory, params.lanes, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

type secretParameters struct {
	memory     uint32
	iterations uint32
	lanes      uint8
}

func parseSecretParameters(raw string) (secretParameters, bool) {
	var p secretParameters
	seen := map[string]bool{}
	for _, item := range strings.Split(raw, ",") {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			return p, false
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return p, false
		}
		seen[key] = true
		switch key {
		case "m":
			p.memory = uint32(parsed)
		case "t":
			p.iterations = uint32(parsed)
		case "p":
			p.lanes = uint8(parsed)
		default:
			return p, false
		}
	}
	if !seen["m"] || !seen["t"] || !seen["p"] {
		return p, false
	}
	if p.memory != argonMemory || p.iterations != argonRounds || p.lanes != argonLanes {
		return p, false
	}
	return p, true
}

// HashAccountIdentifier produces the realm-account lookup key used by
// every authentication and invitation flow. The result is
// purpose-bound and does not disclose the normalized identifier.
func HashAccountIdentifier(secret, value string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte("account-identifier"))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(strings.ToLower(strings.TrimSpace(value))))
	return fmt.Sprintf("%x", mac.Sum(nil))
}
