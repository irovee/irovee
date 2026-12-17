package ceremony

// Tenant member ceremonies: list, add/reactivate, role change, suspend, and
// remove. Tenant authority is derived exclusively from authenticated token
// claims in request context; no payload tenant identifier is accepted.
//
// Authorization: mutations require a live tenant membership whose active
// tenant-scope role is owner/admin, or an authenticated platform admin with a
// live platform membership. Reads require any active tenant member (or the
// explicit platform admin context).

import (
	"context"
	"errors"
	"github.com/irovee/irovee/modules/auth/internal/evidence/txctx"
	"regexp"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"
	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrTenantUnauthorized            = errors.New("ceremony: authenticated user is required")
	ErrTenantScopeForbidden          = errors.New("ceremony: tenant scope forbidden")
	ErrTenantAdminRequired           = errors.New("ceremony: tenant administrator is required")
	ErrTenantInvalidRequest          = errors.New("ceremony: required tenant fields are missing or invalid")
	ErrTenantMemberNotFound          = errors.New("ceremony: tenant member not found")
	ErrTenantMemberNotActive         = errors.New("ceremony: tenant member is not active")
	ErrTenantMemberRoleNotConfigured = errors.New("ceremony: tenant membership role is not configured")
	ErrTenantMemberAccountNotFound   = errors.New("ceremony: account not found in the tenant realm")
)

var tenantRoleNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,119}$`)

type tenantActorContext struct {
	TenantID      string
	ActorID       string
	Role          string
	PlatformAdmin bool
}

func tenantRoleIsAdmin(role string) bool {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "owner", "admin", "administrator", "super_admin":
		return true
	default:
		return false
	}
}

// resolveTenantContext validates authenticated claims and tenant membership.
// The tenant id always comes from claims; payload values are never consulted.
func resolveTenantContext(ctx context.Context, st *store.Store, now time.Time, requireAdmin bool) (tenantActorContext, error) {
	claims, ok := httpx.ClaimsFromContext(ctx)
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		return tenantActorContext{}, ErrTenantUnauthorized
	}
	actorID := strings.TrimSpace(claims.Subject)
	tenantID := strings.TrimSpace(claims.TenantID)
	if !platformAdminUUIDLike(actorID) || !platformAdminUUIDLike(tenantID) {
		return tenantActorContext{}, ErrTenantScopeForbidden
	}
	switch strings.ToLower(strings.TrimSpace(claims.ScopeType)) {
	case "app", "partner", "service":
		return tenantActorContext{}, ErrTenantScopeForbidden
	}
	active, role, err := st.TenantMemberActorRole(ctx, st.Pool(), tenantID, actorID, now)
	if err != nil {
		return tenantActorContext{}, err
	}
	if active {
		if requireAdmin && !tenantRoleIsAdmin(role) {
			return tenantActorContext{}, ErrTenantAdminRequired
		}
		return tenantActorContext{TenantID: tenantID, ActorID: actorID, Role: role}, nil
	}
	if claims.PlatformAdmin {
		ok, err := st.PlatformAdminHasActiveUserMembership(ctx, st.Pool(), actorID)
		if err != nil {
			return tenantActorContext{}, err
		}
		if ok {
			return tenantActorContext{
				TenantID: tenantID, ActorID: actorID,
				Role: "platform_admin", PlatformAdmin: true,
			}, nil
		}
	}
	return tenantActorContext{}, ErrTenantScopeForbidden
}

func normalizeTenantRoleName(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

func validateTenantRoleName(role string) bool {
	return tenantRoleNamePattern.MatchString(strings.TrimSpace(role))
}

func mapTenantMemberStoreError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrTenantMemberNotFound):
		return ErrTenantMemberNotFound
	case errors.Is(err, store.ErrTenantMemberNotActive):
		return ErrTenantMemberNotActive
	case errors.Is(err, store.ErrTenantMemberRoleUnavailable):
		return ErrTenantMemberRoleNotConfigured
	case errors.Is(err, pgx.ErrNoRows):
		return ErrTenantMemberAccountNotFound
	default:
		return err
	}
}

type TenantMember struct {
	ID                string
	TenantID          string
	AccountID         string
	Role              string
	Status            string
	MembershipVersion int
	AcceptedAt        *time.Time
	SuspendedAt       *time.Time
	RevokedAt         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type TenantMemberAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type TenantMemberAuditHook interface {
	RecordTenantMemberMutation(context.Context, TenantMemberAuditEvent) error
}

type TenantMemberService struct {
	store *store.Store
	cfg   Config
	now   func() time.Time
	audit TenantMemberAuditHook
}

type TenantMemberOption func(*TenantMemberService)

func WithTenantMemberClock(now func() time.Time) TenantMemberOption {
	return func(s *TenantMemberService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithTenantMemberAuditHook(hook TenantMemberAuditHook) TenantMemberOption {
	return func(s *TenantMemberService) { s.audit = hook }
}

func NewTenantMemberService(st *store.Store, cfg Config, opts ...TenantMemberOption) (*TenantMemberService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	svc := &TenantMemberService{
		store: st, cfg: cfg.withDefaults(),
		now: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func tenantMemberFromStore(row store.TenantMember) TenantMember {
	return TenantMember{
		ID: row.ID, TenantID: row.TenantID, AccountID: row.AccountID,
		Role: row.Role, Status: row.Status,
		MembershipVersion: row.MembershipVersion,
		AcceptedAt:        row.AcceptedAt, SuspendedAt: row.SuspendedAt,
		RevokedAt: row.RevokedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func (s *TenantMemberService) emit(ctx context.Context, event TenantMemberAuditEvent) error {
	if s.audit == nil {
		return nil
	}
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = s.now()
	}
	return s.audit.RecordTenantMemberMutation(ctx, event)
}

func (s *TenantMemberService) List(ctx context.Context) ([]TenantMember, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), false)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.TenantMemberList(ctx, s.store.Pool(), actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]TenantMember, 0, len(rows))
	for _, row := range rows {
		out = append(out, tenantMemberFromStore(row))
	}
	return out, nil
}

// Add creates or reactivates a tenant membership directly by account id and
// assigns the requested tenant-scope role.
func (s *TenantMemberService) Add(ctx context.Context, accountID, role, reason string) (TenantMember, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantMember{}, err
	}
	accountID = strings.TrimSpace(accountID)
	role = normalizeTenantRoleName(role)
	reason = strings.TrimSpace(reason)
	if !platformAdminUUIDLike(accountID) || role == "" || !validateTenantRoleName(role) {
		return TenantMember{}, ErrTenantInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantMember{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	member, err := s.store.TenantMemberUpsertActive(ctx, tx, actor.TenantID, accountID, role, actor.ActorID, reason, now)
	if err != nil {
		return TenantMember{}, mapTenantMemberStoreError(err)
	}
	if err := s.emit(ctx, TenantMemberAuditEvent{
		Action: "auth.tenant_member.added", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_member", TargetID: member.ID,
		Metadata: map[string]any{"account_id": accountID, "role": role, "reason": reason},
	}); err != nil {
		return TenantMember{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantMember{}, err
	}
	committed = true
	return tenantMemberFromStore(*member), nil
}

// ChangeRole replaces the member's active tenant-scope role assignment.
func (s *TenantMemberService) ChangeRole(ctx context.Context, memberID, role, reason string) (TenantMember, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantMember{}, err
	}
	memberID = strings.TrimSpace(memberID)
	role = normalizeTenantRoleName(role)
	reason = strings.TrimSpace(reason)
	if !platformAdminUUIDLike(memberID) || role == "" || !validateTenantRoleName(role) {
		return TenantMember{}, ErrTenantInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantMember{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	member, err := s.store.TenantMemberChangeRole(ctx, tx, actor.TenantID, memberID, role, actor.ActorID, reason, now)
	if err != nil {
		return TenantMember{}, mapTenantMemberStoreError(err)
	}
	if err := s.emit(ctx, TenantMemberAuditEvent{
		Action: "auth.tenant_member.role_changed", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_member", TargetID: member.ID,
		Metadata: map[string]any{"account_id": member.AccountID, "role": role, "reason": reason},
	}); err != nil {
		return TenantMember{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantMember{}, err
	}
	committed = true
	return tenantMemberFromStore(*member), nil
}

// Suspend suspends an active tenant member and revokes tenant-scoped access.
func (s *TenantMemberService) Suspend(ctx context.Context, memberID, reason string) (TenantMember, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantMember{}, err
	}
	memberID = strings.TrimSpace(memberID)
	reason = strings.TrimSpace(reason)
	if !platformAdminUUIDLike(memberID) {
		return TenantMember{}, ErrTenantInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantMember{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	member, err := s.store.TenantMemberSuspend(ctx, tx, actor.TenantID, memberID, actor.ActorID, reason, now)
	if err != nil {
		return TenantMember{}, mapTenantMemberStoreError(err)
	}
	if err := s.emit(ctx, TenantMemberAuditEvent{
		Action: "auth.tenant_member.suspended", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_member", TargetID: member.ID,
		Metadata: map[string]any{"account_id": member.AccountID, "reason": reason},
	}); err != nil {
		return TenantMember{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantMember{}, err
	}
	committed = true
	return tenantMemberFromStore(*member), nil
}

// Remove revokes a tenant membership and invalidates tenant-scoped access.
func (s *TenantMemberService) Remove(ctx context.Context, memberID, reason string) (TenantMember, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantMember{}, err
	}
	memberID = strings.TrimSpace(memberID)
	reason = strings.TrimSpace(reason)
	if !platformAdminUUIDLike(memberID) {
		return TenantMember{}, ErrTenantInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantMember{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	member, err := s.store.TenantMemberRemove(ctx, tx, actor.TenantID, memberID, actor.ActorID, reason, now)
	if err != nil {
		return TenantMember{}, mapTenantMemberStoreError(err)
	}
	if err := s.emit(ctx, TenantMemberAuditEvent{
		Action: "auth.tenant_member.removed", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_member", TargetID: member.ID,
		Metadata: map[string]any{"account_id": member.AccountID, "reason": reason},
	}); err != nil {
		return TenantMember{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantMember{}, err
	}
	committed = true
	return tenantMemberFromStore(*member), nil
}
