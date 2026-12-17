package ceremony

// Session admin ceremonies: tenant-scoped session listing and
// revocation, carried over from the reference SessionAdminService.
//
// Tenant discipline: tenantID and actor account come from token
// context (the caller resolves them from validated claims +
// membership); they are never read from request bodies. Admin
// rights additionally require a live tenant membership for the
// actor — possession of a token alone is not enough.

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// ListTenantSessions returns the admin-safe session projection for a
// tenant (no token material). limit <= 0 defaults to 100.
func ListTenantSessions(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, actorAccountID, status, userID string, limit int, now time.Time) ([]store.TenantSession, error) {
	tenantID = strings.TrimSpace(tenantID)
	actorAccountID = strings.TrimSpace(actorAccountID)
	if tenantID == "" || actorAccountID == "" {
		return nil, errors.New("ceremony: tenant and actor are required (from token context)")
	}
	ok, err := st.IsTenantMember(ctx, tx, tenantID, actorAccountID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("ceremony: tenant membership required")
	}
	return st.ListTenantSessions(ctx, tx, tenantID, strings.TrimSpace(status), strings.TrimSpace(userID), limit)
}

// RevokeTenantSession revokes one session inside its tenant. The
// actor must hold a live membership; cross-tenant ids report
// unknown rather than forbidden (no existence oracle).
func RevokeTenantSession(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, actorAccountID, sessionID, reason string, now time.Time) (*store.TenantSession, error) {
	tenantID = strings.TrimSpace(tenantID)
	actorAccountID = strings.TrimSpace(actorAccountID)
	sessionID = strings.TrimSpace(sessionID)
	if tenantID == "" || actorAccountID == "" || sessionID == "" {
		return nil, errors.New("ceremony: tenant, actor and session are required (from token context)")
	}
	ok, err := st.IsTenantMember(ctx, tx, tenantID, actorAccountID, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New("ceremony: tenant membership required")
	}
	rec, err := st.RevokeTenantSession(ctx, tx, tenantID, sessionID, strings.TrimSpace(reason), now)
	if err != nil {
		return nil, err
	}
	if rec == nil {
		return nil, ErrTokenUnknown
	}
	return rec, nil
}
