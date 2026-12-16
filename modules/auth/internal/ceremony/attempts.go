package ceremony

// Attempt recording: the rate-limit input. The caller owns request
// context (email hash, IP, tenant); this writes the row. Tenant is
// explicit — login_attempts.tenant_id is NOT NULL in DDL, and for
// unknown-tenant attempts the caller passes its resolution (single-org
// deployments pass their own org id).

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	loginattemptdef "github.com/irovee/irovee/modules/auth/domain/loginattempt"
	"github.com/irovee/irovee/modules/auth/store"
)

// RecordLoginAttempt stores one login outcome for rate limiting and
// audit. Result is "success" or "failed"; errorCode carries the machine
// reason on failure (auth.invalid_login, auth.account_locked...).
func RecordLoginAttempt(ctx context.Context, st *store.Store, tx pgx.Tx, params AttemptParams, now time.Time) error {
	failed := 0
	if params.Result != "success" {
		failed = 1
	}
	attempt := &loginattemptdef.LoginAttempt{
		ID: hashIDMust(now), TenantID: params.TenantID, EmailHash: params.EmailHash,
		IpAddress: params.IpAddress, Result: params.Result, ErrorCode: params.ErrorCode,
		WindowStartedAt: &now, FailedCount: failed,
	}
	return st.CreateLoginAttempts(ctx, tx, attempt)
}

// AttemptParams carries the request-context fields for one attempt row.
type AttemptParams struct {
	TenantID, EmailHash, IpAddress, Result, ErrorCode string
}
