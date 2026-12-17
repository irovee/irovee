// Package ceremony implements the minimal-OSS login ceremonies over the
// hand-free auth stores: password verification, session issuance and
// validation, refresh rotation with reuse detection, email verification
// codes, password resets, and phone OTPs.
//
// Identifier-to-account resolution is NOT here: the minimal OSS schema
// carries no identifier table, so ceremonies take explicit account IDs.
// Resolution lives in full auth (account_identifiers) and is an
// integration concern, never a login-ceremony one.
//
// Token model (matches legacy hosted-login construction): raw tokens
// are crypto-random, systems store only HMAC-SHA256 hex digests scoped
// by purpose ("session", "refresh", ...). Raw values cross the wire
// once, at issuance. Secrets come from Config — never embedded.
//
// Concurrency: every multi-write ceremony runs inside the caller's
// pgx.Tx (single auth-schema transaction). Reads that need no snapshot
// use the store pool directly.
package ceremony

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// Config carries ceremony secrets and lifetimes. Secrets must arrive
// from the environment/secret store; empty secrets fail closed.
type Config struct {
	// PasswordPepper feeds the Argon2id password hash (legacy profile).
	PasswordPepper string
	// TokenSecret keys the HMAC token digests.
	TokenSecret string
	// SessionTTL bounds a login session. Default 24h.
	SessionTTL time.Duration
	// RefreshTTL bounds a refresh token. Default 30 days.
	RefreshTTL time.Duration
	// CodeTTL bounds email verification codes. Default 15 minutes.
	CodeTTL time.Duration
	// ResetTTL bounds password-reset tokens. Default 1 hour.
	ResetTTL time.Duration
	// MobileTTL bounds phone OTPs, in seconds. Default 300.
	MobileTTL int64
	// MaxAttempts caps password failures before lock. Default 5.
	MaxAttempts int
	// LockWindow is the failure counting window. Default 15 minutes.
	LockWindow time.Duration
	// LockDuration is the lockout length. Default 15 minutes.
	LockDuration time.Duration
	// CodeAttempts caps verification-code guesses. Default 5.
	CodeAttempts int
	// AuthCodeTTL bounds OAuth authorization codes when a client has no
	// explicit AuthorizationCodeLifetimeSeconds override. Default 5 minutes.
	AuthCodeTTL time.Duration
	// DeviceTTL bounds OAuth device authorization codes. Default 10 minutes.
	DeviceTTL time.Duration
	// DeviceInterval is the OAuth device polling interval. Default 5 seconds.
	DeviceInterval time.Duration
	// CSRFTTL bounds authorize-UI CSRF tokens (capped at 1 hour). Default 30 minutes.
	CSRFTTL time.Duration
	// Env selects issuance prefixes: only live/prod/production mint
	// pk_live_/cs_live_ values; everything else (including empty)
	// mints test prefixes. Fail-safe default, never live by default.
	Env string
}

func (c Config) withDefaults() Config {
	if c.SessionTTL <= 0 {
		c.SessionTTL = 24 * time.Hour
	}
	if c.RefreshTTL <= 0 {
		c.RefreshTTL = 30 * 24 * time.Hour
	}
	if c.CodeTTL <= 0 {
		c.CodeTTL = 15 * time.Minute
	}
	if c.ResetTTL <= 0 {
		c.ResetTTL = time.Hour
	}
	if c.MobileTTL <= 0 {
		c.MobileTTL = 300
	}
	if c.MaxAttempts <= 0 {
		c.MaxAttempts = 5
	}
	if c.LockWindow <= 0 {
		c.LockWindow = 15 * time.Minute
	}
	if c.LockDuration <= 0 {
		c.LockDuration = 15 * time.Minute
	}
	if c.CodeAttempts <= 0 {
		c.CodeAttempts = 5
	}
	if c.AuthCodeTTL <= 0 {
		c.AuthCodeTTL = defaultAuthorizationCodeTTL
	}
	if c.DeviceTTL <= 0 {
		c.DeviceTTL = defaultDeviceTTL
	}
	if c.DeviceInterval <= 0 {
		c.DeviceInterval = defaultDeviceInterval
	}
	if c.CSRFTTL <= 0 {
		c.CSRFTTL = defaultCSRFTTL
	}
	return c
}

var (
	ErrInvalidCredentials = errors.New("ceremony: invalid credentials")
	ErrAccountLocked      = errors.New("ceremony: account locked")
	ErrAccountInactive    = errors.New("ceremony: account not active")
	ErrNoPassword         = errors.New("ceremony: no usable password credential")
	ErrTokenUnknown       = errors.New("ceremony: unknown token")
	ErrTokenExpired       = errors.New("ceremony: token expired")
	ErrTokenConsumed      = errors.New("ceremony: token already consumed")
	ErrTokenMismatch      = errors.New("ceremony: token mismatch")
	ErrTooManyAttempts    = errors.New("ceremony: too many attempts")
	ErrSessionRevoked     = errors.New("ceremony: session revoked")
	ErrReuseDetected      = errors.New("ceremony: refresh token reuse detected")
	ErrMisconfigured      = errors.New("ceremony: missing secret configuration")
)

// tokenDigest renders the stored digest for a raw bearer value under a
// purpose scope. Identical construction to legacy hosted-login hashes:
// HMAC-SHA256(secret, scope|value), lowercase hex.
func tokenDigest(secret, scope, value string) (string, error) {
	if secret == "" {
		return "", ErrMisconfigured
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(scope))
	mac.Write([]byte("|"))
	mac.Write([]byte(value))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

// rawToken mints 32 crypto-random bytes, base64url-encoded (no padding).
func rawToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("ceremony: random token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// newV7 returns an RFC 9562 UUIDv7 string (48-bit millis, version and
// variant bits set, remainder crypto-random). The pilot mints ids
// client-side so ceremony rows can link before insert.
func newV7(now time.Time) (string, error) {
	var b [16]byte
	ms := uint64(now.UnixMilli())
	b[0], b[1], b[2], b[3], b[4], b[5] = byte(ms>>40), byte(ms>>32), byte(ms>>24), byte(ms>>16), byte(ms>>8), byte(ms)
	if _, err := rand.Read(b[6:]); err != nil {
		return "", fmt.Errorf("ceremony: random uuid: %w", err)
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// numericOTP mints an n-digit numeric code for phone channels.
func numericOTP(n int) (string, error) {
	if n <= 0 || n > 10 {
		return "", fmt.Errorf("ceremony: bad otp length %d", n)
	}
	var digits string
	for len(digits) < n {
		var b [1]byte
		if _, err := rand.Read(b[:]); err != nil {
			return "", fmt.Errorf("ceremony: random otp: %w", err)
		}
		d := int(b[0]) % 10
		if len(digits) == 0 && d == 0 {
			continue // no leading zero
		}
		digits += string(rune('0' + d))
	}
	return digits, nil
}
