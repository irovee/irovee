package ceremony

// Genesis platform-admin bootstrap: creates the first human account
// plus its password credential on an empty auth schema. This is the
// only path that mints an identity without a pre-existing one, so it
// is fail-closed by construction:
//
//   - non-empty auth.accounts aborts as a no-op (created=false);
//     bootstrap can never mint a second genesis admin;
//   - email/password/pepper are all required; half-set input is an
//     error, never a default;
//   - bootstrap passwords must be >= 12 chars (stronger than the
//     ceremony's non-empty rule, which stays untouched);
//   - writes use the same tables and hash profile as the login path
//     (accounts + password authenticator, Argon2id-HMAC), so the
//     seeded admin authenticates through AuthenticateWithPassword
//     with no special case.
//
// Email is validated and returned for the operator's records; login
// itself resolves by account ID (email→account mapping lives in the
// bulk account_identifiers table, out of scope for core bootstrap).
// Callers log the returned IDs, never the password.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	authenticatordef "github.com/irovee/irovee/modules/auth/domain/authenticator"
	"github.com/irovee/irovee/modules/auth/store"
)

const minBootstrapPasswordLen = 12

// BootstrapAdmin creates the genesis admin. See package note.
func BootstrapAdmin(ctx context.Context, pool *pgxpool.Pool, cfg Config, email, password string, now time.Time) (accountID, realmID string, created bool, err error) {
	if !strings.Contains(strings.TrimSpace(email), "@") {
		return "", "", false, errors.New("ceremony: bootstrap email must be a non-empty addr")
	}
	if len(password) < minBootstrapPasswordLen {
		return "", "", false, errors.New("ceremony: bootstrap password must be at least 12 chars")
	}
	if cfg.PasswordPepper == "" {
		return "", "", false, errors.New("ceremony: bootstrap pepper is required (no default secrets)")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", "", false, err
	}
	commit := false
	defer func() {
		if !commit {
			_ = tx.Rollback(ctx)
		}
	}()
	var n int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM auth.accounts`).Scan(&n); err != nil {
		return "", "", false, err
	}
	if n > 0 {
		return "", "", false, nil
	}
	if realmID, err = newV7(now); err != nil {
		return "", "", false, err
	}
	if accountID, err = newV7(now); err != nil {
		return "", "", false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO auth.accounts
		(id, principal_type, realm_id, status, created_by, updated_by)
		VALUES ($1::uuid, 'human', $2::uuid, 'active', $1::uuid, $1::uuid)`, accountID, realmID); err != nil {
		return "", "", false, err
	}
	hash, err := HashPassword(password, cfg.PasswordPepper)
	if err != nil {
		return "", "", false, err
	}
	st := store.New(pool)
	if err := st.CreateAuthenticators(ctx, tx, &authenticatordef.Authenticator{
		ID: accountID, AccountID: accountID, AuthenticatorType: "password",
		CreatedBy: accountID, UpdatedBy: accountID,
		ProfileVersion: "v1", RealmID: realmID, SecretHash: hash,
		Status: "active", ForceChangeRequired: false,
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		return "", "", false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", "", false, err
	}
	commit = true
	return accountID, realmID, true, nil
}
