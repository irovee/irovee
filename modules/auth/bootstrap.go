// Genesis platform-admin bootstrap entry for pilot binaries.
// Both serve entrypoints (irovee/app/cmd/serve and
// irovee-ee/app/cmd/ee) call MaybeBootstrapAdmin after migrations
// and before serving. It lives here (not in app code) because only
// the auth module tree may import its internal ceremony package.
//
// Contract (fail-closed):
//   - IROVEE_BOOTSTRAP_ADMIN_EMAIL, IROVEE_BOOTSTRAP_ADMIN_PASSWORD,
//     and IROVEE_BOOTSTRAP_PEPPER must be set together or not at all;
//     any subset is a startup error, never a default.
//   - On an auth schema with zero accounts, creates the genesis admin
//     through the login ceremonies (same tables/hash profile as the
//     login path) and logs the account + realm IDs (never the password).
//   - On a schema that already has accounts, does nothing (logs skip).
package auth

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	iconfig "github.com/irovee/irovee/app/config"
	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// MaybeBootstrapAdmin provisions the genesis admin iff the bootstrap
// trio is fully set. Values resolve environment-over-file (see
// irovee/app/config): explicit env vars win; irovee.conf fills the
// rest. See package note.
func MaybeBootstrapAdmin(ctx context.Context, pool *pgxpool.Pool) error {
	file, err := iconfig.Load(iconfig.Path())
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	email := iconfig.Str(file, "IROVEE_BOOTSTRAP_ADMIN_EMAIL", "admin_email", "")
	password := iconfig.Str(file, "IROVEE_BOOTSTRAP_ADMIN_PASSWORD", "admin_password", "")
	pepper := iconfig.Str(file, "IROVEE_BOOTSTRAP_PEPPER", "auth_pepper", "")
	set := email != "" || password != "" || pepper != ""
	if !set {
		return nil
	}
	if email == "" || password == "" || pepper == "" {
		return fmt.Errorf("bootstrap: IROVEE_BOOTSTRAP_ADMIN_EMAIL, IROVEE_BOOTSTRAP_ADMIN_PASSWORD, and IROVEE_BOOTSTRAP_PEPPER must be set together")
	}
	acct, realm, created, err := ceremony.BootstrapAdmin(ctx, pool,
		ceremony.Config{PasswordPepper: pepper}, email, password, time.Now().UTC())
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	if !created {
		log.Print("bootstrap: accounts exist, skipping genesis admin")
		return nil
	}
	log.Printf("bootstrap: genesis platform admin created account=%s realm=%s email=%s", acct, realm, email)
	return nil
}
