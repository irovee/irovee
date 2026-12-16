package ceremony

// Password ceremony: Argon2id verification carried over from legacy
// with byte-identical parameters (m=65536, t=3, p=2, 16-byte salt,
// 32-byte key, $argon2id$v=19$ PHC). Strict profile: anything else
// fails closed — legacy hashes are rejected by the clean-cutover
// contract, exactly as upstream.

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/argon2"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	argonVersion = 19
	argonMemory  = 64 * 1024
	argonRounds  = 3
	argonLanes   = 2
	argonSaltLen = 16
	argonKeyLen  = 32
)

// peppered binds the password to the server pepper identically to
// legacy: HMAC-SHA256(pepper, password). This construction is load
// bearing — any other mixing breaks verification against carried hashes.
func peppered(password, pepper string) []byte {
	mac := hmac.New(sha256.New, []byte(pepper))
	_, _ = mac.Write([]byte(password))
	return mac.Sum(nil)
}

// HashPassword creates a canonical versioned password credential.
// Pepper is required; empty inputs fail closed.
func HashPassword(password, pepper string) (string, error) {
	if password == "" || pepper == "" {
		return "", errors.New("ceremony: password or pepper is empty")
	}
	salt := make([]byte, argonSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("ceremony: salt: %w", err)
	}
	digest := argon2.IDKey(peppered(password, pepper), salt, argonRounds, argonMemory, argonLanes, argonKeyLen)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argonVersion, argonMemory, argonRounds, argonLanes,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(digest)), nil
}

// VerifyPassword accepts exactly the canonical Argon2id PHC profile.
func VerifyPassword(encoded, password, pepper string) bool {
	if pepper == "" || password == "" {
		return false
	}
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" || parts[2] != "v=19" {
		return false
	}
	var memory, rounds, lanes uint64
	for _, item := range strings.Split(parts[3], ",") {
		key, value, ok := strings.Cut(item, "=")
		if !ok {
			return false
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return false
		}
		switch key {
		case "m":
			memory = parsed
		case "t":
			rounds = parsed
		case "p":
			lanes = parsed
		default:
			return false
		}
	}
	if memory != argonMemory || rounds != argonRounds || lanes != argonLanes {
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
	got := argon2.IDKey(peppered(password, pepper), salt, argonRounds, argonMemory, argonLanes, argonKeyLen)
	return subtle.ConstantTimeCompare(got, want) == 1
}

// AuthenticateWithPassword verifies a password for an account: status,
// lock, credential lookup, hash verify, failure accounting with lockout,
// success reset. All writes land in tx; reads use the store pool.
// Login-attempt rows are the caller's job (they need request context:
// email hash, IP, tenant) — see RecordLoginAttempt.
func AuthenticateWithPassword(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, accountID, password string, now time.Time) error {
	cfg = cfg.withDefaults()
	if cfg.PasswordPepper == "" {
		return ErrMisconfigured
	}
	acc, err := st.LookupAccount(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if acc == nil {
		return ErrInvalidCredentials
	}
	switch acc.Status {
	case "active":
	case "locked":
		return ErrAccountLocked
	default:
		return ErrAccountInactive
	}
	if acc.LockedUntil != nil && now.Before(*acc.LockedUntil) {
		return ErrAccountLocked
	}
	authn, err := st.LookupActivePasswordAuthenticator(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if authn == nil {
		return ErrNoPassword
	}
	if !VerifyPassword(authn.SecretHash, password, cfg.PasswordPepper) {
		locked, err := st.RecordAccountFailure(ctx, tx, accountID, now, cfg.MaxAttempts, cfg.LockDuration)
		if err != nil {
			return err
		}
		if locked {
			return ErrAccountLocked
		}
		return ErrInvalidCredentials
	}
	if err := st.MarkAuthenticatorUsed(ctx, tx, authn.ID, now); err != nil {
		return err
	}
	return st.ResetAccountFailures(ctx, tx, accountID, now)
}

// SetPassword rotates an account's password credential: writes history
// (tenant carried explicitly — password_history.tenant_id is NOT NULL
// and accounts carry no tenant; the caller resolves it from request
// scope) and updates the authenticator secret.
func SetPassword(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, accountID, tenantID, newPassword string, now time.Time) error {
	if cfg.PasswordPepper == "" {
		return ErrMisconfigured
	}
	authn, err := st.LookupActivePasswordAuthenticator(ctx, tx, accountID)
	if err != nil {
		return err
	}
	if authn == nil {
		return ErrNoPassword
	}
	hash, err := HashPassword(newPassword, cfg.PasswordPepper)
	if err != nil {
		return err
	}
	if err := st.UpdateAuthenticatorSecret(ctx, tx, authn.ID, hash, now); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO auth.password_history
		(id, tenant_id, user_id, password_hash, algorithm, created_at)
		VALUES (gen_random_uuid(), $1::uuid, $2::uuid, $3, 'argon2id-v19', $4)`,
		tenantID, accountID, hash, now)
	return err
}
