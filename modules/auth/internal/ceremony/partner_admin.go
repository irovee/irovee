package ceremony

// Wave-5 partner administration: partner-scoped administrator invites and
// membership lifecycle. Hashed invite tokens use the legacy
// HMAC-SHA256(secret, "partner_admin|"+token) construction; raw tokens are
// returned once (only in dev/local/test environments). Partner scope is
// resolved from the authenticated principal's claims and verified against
// active partner_memberships rows; payload partner/tenant selectors are not
// an authority source.

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPartnerScopeForbidden           = errors.New("ceremony: partner scope forbidden")
	ErrPartnerNotFound                 = errors.New("ceremony: partner not found")
	ErrPartnerSuspended                = errors.New("ceremony: partner is suspended")
	ErrPartnerApplicationUnavailable   = errors.New("ceremony: partner application is unavailable")
	ErrPartnerAdminInvalidRequest      = errors.New("ceremony: actor_id, partner_id, and email are required")
	ErrPartnerAdminInviteNotFound      = errors.New("ceremony: partner admin invite not found")
	ErrPartnerAdminInviteEmailMismatch = errors.New("ceremony: invite email does not match authenticated user")
	ErrPartnerAdminMembershipNotFound  = errors.New("ceremony: partner admin membership not found")
)

const (
	partnerAdminInviteDefaultHours = 72
	partnerAdminInviteMaxHours     = 168
)

// PartnerAdminPrincipal is the trusted authenticated caller projection.
// TenantID/PartnerID come from signed token claims and partner membership
// verification, never from request payload fields.
type PartnerAdminPrincipal struct {
	UserID        string
	TenantID      string
	ApplicationID string
	PlatformAdmin bool
	PartnerAdmin  bool
	PartnerID     string
}

// PartnerAdminInvite is one persisted partner admin invitation. Token and
// InviteURL are populated only for dev/local/test responses.
type PartnerAdminInvite struct {
	ID            string
	PartnerID     string
	Email         string
	Role          string
	Status        string
	InvitedBy     string
	AcceptedBy    string
	ExpiresAt     time.Time
	AcceptedAt    *time.Time
	RevokedAt     *time.Time
	RevokedReason string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	Token         string
	InviteURL     string
}

// PartnerAdminMembership is one active partner membership projection.
type PartnerAdminMembership struct {
	ID            string
	PartnerID     string
	PrincipalType string
	PrincipalID   string
	Email         string
	Role          string
	Status        string
	CreatedAt     time.Time
	ActivatedAt   *time.Time
	RevokedAt     *time.Time
	RevokedReason string
}

// PartnerAdminPartner is one partner registry projection.
type PartnerAdminPartner struct {
	ID          string
	Name        string
	Slug        string
	Status      string
	BrandConfig map[string]any
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// PartnerAdminInviteCreateRequest carries the normalized invite input.
// PartnerID is resolved from the trusted principal scope (or a platform
// admin path target) by the caller; it is never read from an untrusted body.
type PartnerAdminInviteCreateRequest struct {
	PartnerID      string
	Email          string
	Role           string
	ExpiresInHours int
}

// PartnerAdminService owns partner admin invites and memberships.
type PartnerAdminService struct {
	store         *store.Store
	cfg           Config
	now           func() time.Time
	inviteBaseURL string
	audit         PartnerLifecycleAuditHook
}

// PartnerAdminOption customizes the partner admin service.
type PartnerAdminOption func(*PartnerAdminService)

func WithPartnerAdminClock(now func() time.Time) PartnerAdminOption {
	return func(s *PartnerAdminService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithPartnerAdminInviteBaseURL(base string) PartnerAdminOption {
	return func(s *PartnerAdminService) {
		s.inviteBaseURL = strings.TrimRight(strings.TrimSpace(base), "/")
	}
}

func WithPartnerAdminAuditHook(hook PartnerLifecycleAuditHook) PartnerAdminOption {
	return func(s *PartnerAdminService) { s.audit = hook }
}

// NewPartnerAdminService builds the partner admin service. An empty
// TokenSecret fails closed (no embedded dev secret).
func NewPartnerAdminService(st *store.Store, cfg Config, opts ...PartnerAdminOption) (*PartnerAdminService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	cfg = cfg.withDefaults()
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return nil, ErrMisconfigured
	}
	svc := &PartnerAdminService{
		store:         st,
		cfg:           cfg,
		now:           func() time.Time { return time.Now().UTC() },
		inviteBaseURL: "http://localhost:3000",
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func normalizePartnerRole(value string) string {
	switch strings.TrimSpace(value) {
	case "partner_super_admin", "partner_admin", "partner_support_admin":
		return strings.TrimSpace(value)
	default:
		return "partner_super_admin"
	}
}

func (s *PartnerAdminService) hashToken(token string) string {
	return partnerHMACDigest(s.cfg.TokenSecret, "partner_admin", strings.TrimSpace(token))
}

func (s *PartnerAdminService) exposesDevToken() bool {
	env := strings.ToLower(strings.TrimSpace(s.cfg.Env))
	switch env {
	case "", "dev", "local", "test", "development":
		return true
	default:
		return false
	}
}

func (s *PartnerAdminService) inviteURL(token string) string {
	base := s.inviteBaseURL
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + "/partner-admin-invites/accept#token=" + url.QueryEscape(strings.TrimSpace(token))
}

// scopePartnerIDs resolves the partner scope list for a principal. Platform
// administrators are unscoped unless they request a specific partner.
// Partner administrators are scoped to exactly their live active membership
// (claim PartnerID verified in the DB, or a single unambiguous active
// membership when the claim is absent). Missing or ambiguous scope fails
// closed.
func (s *PartnerAdminService) scopePartnerIDs(ctx context.Context, q store.Querier, principal PartnerAdminPrincipal, requestedPartnerID string) ([]string, error) {
	requestedPartnerID = strings.TrimSpace(requestedPartnerID)
	if principal.PlatformAdmin {
		if requestedPartnerID == "" {
			return nil, nil
		}
		return []string{requestedPartnerID}, nil
	}
	if !principal.PartnerAdmin {
		return nil, ErrPartnerScopeForbidden
	}
	userID := strings.TrimSpace(principal.UserID)
	if userID == "" {
		return nil, ErrPartnerScopeForbidden
	}
	own := strings.TrimSpace(principal.PartnerID)
	if own != "" {
		ok, err := s.store.PartnerAdminHasActiveMembership(ctx, q, own, userID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, ErrPartnerScopeForbidden
		}
	} else {
		ids, err := s.store.ListActivePartnerMembershipIDs(ctx, q, userID)
		if err != nil {
			return nil, err
		}
		if len(ids) != 1 {
			return nil, ErrPartnerScopeForbidden
		}
		own = ids[0]
	}
	if requestedPartnerID != "" && requestedPartnerID != own {
		return nil, ErrPartnerScopeForbidden
	}
	return []string{own}, nil
}

func (s *PartnerAdminService) resolvePartnerID(ctx context.Context, q store.Querier, principal PartnerAdminPrincipal, requestedPartnerID string) (string, error) {
	ids, err := s.scopePartnerIDs(ctx, q, principal, requestedPartnerID)
	if err != nil {
		return "", err
	}
	if len(ids) == 0 {
		requested := strings.TrimSpace(requestedPartnerID)
		if requested == "" {
			return "", ErrPartnerAdminInvalidRequest
		}
		return requested, nil
	}
	return ids[0], nil
}

// CreateInvite creates a pending partner administrator invitation with a
// hashed single-use token and clamped expiry (default 72h, max 168h).
func (s *PartnerAdminService) CreateInvite(ctx context.Context, principal PartnerAdminPrincipal, actorID string, req PartnerAdminInviteCreateRequest) (PartnerAdminInvite, error) {
	actorID = strings.TrimSpace(actorID)
	email := strings.ToLower(strings.TrimSpace(req.Email))
	role := normalizePartnerRole(req.Role)
	partnerID := strings.TrimSpace(req.PartnerID)
	if actorID == "" || email == "" || !strings.Contains(email, "@") {
		return PartnerAdminInvite{}, ErrPartnerAdminInvalidRequest
	}
	resolvedPartnerID, err := s.resolvePartnerID(ctx, s.store.Pool(), principal, partnerID)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	expiresIn := req.ExpiresInHours
	if expiresIn <= 0 {
		expiresIn = partnerAdminInviteDefaultHours
	}
	if expiresIn > partnerAdminInviteMaxHours {
		expiresIn = partnerAdminInviteMaxHours
	}
	token, err := rawToken()
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	now := s.now()
	id, err := newV7(now)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	invite := store.PartnerAdminInvite{
		ID: id, PartnerID: resolvedPartnerID, Email: email, Role: role,
		TokenHash: s.hashToken(token), Status: "pending", InvitedBy: actorID,
		ExpiresAt: now.Add(time.Duration(expiresIn) * time.Hour),
		CreatedAt: now, UpdatedAt: now,
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	partner, err := s.store.LoadPartnerAdminPartner(ctx, tx, resolvedPartnerID)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	if partner == nil {
		return PartnerAdminInvite{}, ErrPartnerNotFound
	}
	if partner.Status == "suspended" {
		return PartnerAdminInvite{}, ErrPartnerSuspended
	}
	if err := s.store.CreatePartnerAdminInvite(ctx, tx, invite, now); err != nil {
		if store.PartnerUniqueViolationConstraint(err) != "" {
			return PartnerAdminInvite{}, ErrPartnerAdminInvalidRequest
		}
		return PartnerAdminInvite{}, err
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_admin.invite.created", ActorID: actorID,
		TargetType: "partner_admin_invite", TargetID: invite.ID, PartnerID: resolvedPartnerID,
		OccurredAt: now,
		Metadata: map[string]any{
			"partner_id": resolvedPartnerID, "email": maskPartnerEmail(email),
			"role": role,
		},
	}); err != nil {
		return PartnerAdminInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PartnerAdminInvite{}, err
	}
	committed = true
	out := partnerAdminInviteFromStore(invite)
	if s.exposesDevToken() {
		out.Token = token
		out.InviteURL = s.inviteURL(token)
	}
	return out, nil
}

// AcceptInvite accepts a pending, unexpired invite as the authenticated
// actor. The actor's account must carry a verified email identifier matching
// the invited address; acceptance creates/reactivates an active partner
// membership with the schema-valid 'user' principal type.
func (s *PartnerAdminService) AcceptInvite(ctx context.Context, actorID string, token string) (PartnerAdminMembership, error) {
	actorID = strings.TrimSpace(actorID)
	token = strings.TrimSpace(token)
	if actorID == "" || token == "" {
		return PartnerAdminMembership{}, ErrPartnerAdminInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.LoadPartnerAdminInviteByTokenHashForUpdate(ctx, tx, s.hashToken(token))
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	if invite == nil || invite.Status != "pending" || now.After(invite.ExpiresAt) {
		return PartnerAdminMembership{}, ErrPartnerAdminInviteNotFound
	}
	identifierHash := HashAccountIdentifier(s.cfg.TokenSecret, invite.Email)
	matches, err := s.store.PartnerAdminAccountHasVerifiedEmail(ctx, tx, actorID, identifierHash)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	if !matches {
		return PartnerAdminMembership{}, ErrPartnerAdminInviteEmailMismatch
	}
	membership, err := s.store.UpsertPartnerAdminMembership(ctx, tx, invite.PartnerID, "user", actorID, invite.Email, invite.Role, actorID, now)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	// Provision or reuse a login-capable human identity in the partner
	// application's realm for the invited address, copying the verified
	// identifier and password credential from the accepting actor's account.
	realmAccountID, realmCreated, err := s.store.EnsurePartnerRealmAccount(ctx, tx, invite.PartnerID, invite.Email, identifierHash, actorID, now)
	if err != nil {
		if errors.Is(err, store.ErrPartnerRealmActorIdentityMissing) {
			return PartnerAdminMembership{}, ErrPartnerAdminInviteEmailMismatch
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return PartnerAdminMembership{}, ErrPartnerApplicationUnavailable
		}
		return PartnerAdminMembership{}, err
	}
	if strings.TrimSpace(realmAccountID) != "" && realmAccountID != actorID {
		if _, err := s.store.UpsertPartnerAdminMembership(ctx, tx, invite.PartnerID, "user", realmAccountID, invite.Email, invite.Role, actorID, now); err != nil {
			return PartnerAdminMembership{}, err
		}
	}
	activated, err := s.store.EnsurePartnerAppAdministratorAccess(ctx, tx, invite.PartnerID, actorID, actorID, now)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PartnerAdminMembership{}, ErrPartnerApplicationUnavailable
		}
		return PartnerAdminMembership{}, err
	}
	if strings.TrimSpace(realmAccountID) != "" && realmAccountID != actorID {
		moreActivated, err := s.store.EnsurePartnerAppAdministratorAccess(ctx, tx, invite.PartnerID, realmAccountID, actorID, now)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return PartnerAdminMembership{}, ErrPartnerApplicationUnavailable
			}
			return PartnerAdminMembership{}, err
		}
		activated = append(activated, moreActivated...)
	}
	if err := s.store.AcceptPartnerAdminInvite(ctx, tx, invite.ID, actorID, now); err != nil {
		return PartnerAdminMembership{}, err
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_admin.invite.accepted", ActorID: actorID,
		TargetType: "partner_admin_membership", TargetID: membership.ID,
		PartnerID: invite.PartnerID, OccurredAt: now,
		Metadata: map[string]any{
			"partner_id": invite.PartnerID, "email": maskPartnerEmail(invite.Email),
			"role": invite.Role, "realm_account_created": realmCreated,
			"realm_account_id": realmAccountID, "activated_application_ids": activated,
		},
	}); err != nil {
		return PartnerAdminMembership{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PartnerAdminMembership{}, err
	}
	committed = true
	return partnerAdminMembershipFromStore(*membership), nil
}

// RevokeInvite revokes a pending invite inside the caller's trusted partner
// scope.
func (s *PartnerAdminService) RevokeInvite(ctx context.Context, principal PartnerAdminPrincipal, actorID, inviteID, reason string) (PartnerAdminInvite, error) {
	actorID, inviteID, reason = strings.TrimSpace(actorID), strings.TrimSpace(inviteID), strings.TrimSpace(reason)
	if actorID == "" || inviteID == "" || reason == "" {
		return PartnerAdminInvite{}, ErrPartnerAdminInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.LoadPartnerAdminInviteByIDForUpdate(ctx, tx, inviteID)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	if invite == nil || invite.Status != "pending" {
		return PartnerAdminInvite{}, ErrPartnerAdminInviteNotFound
	}
	resolved, err := s.resolvePartnerID(ctx, tx, principal, invite.PartnerID)
	if err != nil {
		return PartnerAdminInvite{}, err
	}
	if resolved != invite.PartnerID {
		return PartnerAdminInvite{}, ErrPartnerScopeForbidden
	}
	if err := s.store.RevokePartnerAdminInvite(ctx, tx, invite.ID, actorID, reason, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PartnerAdminInvite{}, ErrPartnerAdminInviteNotFound
		}
		return PartnerAdminInvite{}, err
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_admin.invite.revoked", ActorID: actorID,
		TargetType: "partner_admin_invite", TargetID: invite.ID,
		PartnerID: invite.PartnerID, OccurredAt: now,
		Metadata: map[string]any{"partner_id": invite.PartnerID, "reason": reason},
	}); err != nil {
		return PartnerAdminInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PartnerAdminInvite{}, err
	}
	committed = true
	invite.Status = "revoked"
	invite.RevokedAt = &now
	invite.RevokedReason = reason
	invite.UpdatedAt = now
	return partnerAdminInviteFromStore(*invite), nil
}

// RevokeMembership revokes one partner membership inside the caller's
// trusted partner scope.
func (s *PartnerAdminService) RevokeMembership(ctx context.Context, principal PartnerAdminPrincipal, actorID, membershipID, reason string) (PartnerAdminMembership, error) {
	actorID, membershipID, reason = strings.TrimSpace(actorID), strings.TrimSpace(membershipID), strings.TrimSpace(reason)
	if actorID == "" || membershipID == "" {
		return PartnerAdminMembership{}, ErrPartnerAdminInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	record, err := s.store.LoadPartnerAdminMembershipForUpdate(ctx, tx, membershipID)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	if record == nil {
		return PartnerAdminMembership{}, ErrPartnerAdminMembershipNotFound
	}
	resolved, err := s.resolvePartnerID(ctx, tx, principal, record.PartnerID)
	if err != nil {
		return PartnerAdminMembership{}, err
	}
	if resolved != record.PartnerID {
		return PartnerAdminMembership{}, ErrPartnerScopeForbidden
	}
	if err := s.store.RevokePartnerAdminMembership(ctx, tx, membershipID, actorID, reason, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PartnerAdminMembership{}, ErrPartnerAdminMembershipNotFound
		}
		return PartnerAdminMembership{}, err
	}
	if err := emitPartnerLifecycleEvent(ctx, s.audit, tx, PartnerLifecycleEvent{
		Action: "auth.partner_admin.membership.revoked", ActorID: actorID,
		TargetType: "partner_admin_membership", TargetID: membershipID,
		PartnerID: record.PartnerID, OccurredAt: now,
		Metadata: map[string]any{"partner_id": record.PartnerID, "reason": reason},
	}); err != nil {
		return PartnerAdminMembership{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PartnerAdminMembership{}, err
	}
	committed = true
	record.Status = "revoked"
	record.RevokedAt = &now
	record.RevokedReason = reason
	return partnerAdminMembershipFromStore(*record), nil
}

// ListInvites lists invites visible to the principal's partner scope.
func (s *PartnerAdminService) ListInvites(ctx context.Context, principal PartnerAdminPrincipal, requestedPartnerID string) ([]PartnerAdminInvite, error) {
	ids, err := s.scopePartnerIDs(ctx, s.store.Pool(), principal, requestedPartnerID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListPartnerAdminInvitesScoped(ctx, s.store.Pool(), ids)
	if err != nil {
		return nil, err
	}
	out := make([]PartnerAdminInvite, 0, len(rows))
	for _, row := range rows {
		out = append(out, partnerAdminInviteFromStore(row))
	}
	return out, nil
}

// ListPartners lists partner registry rows visible to the principal's scope.
func (s *PartnerAdminService) ListPartners(ctx context.Context, principal PartnerAdminPrincipal, requestedPartnerID string) ([]PartnerAdminPartner, error) {
	ids, err := s.scopePartnerIDs(ctx, s.store.Pool(), principal, requestedPartnerID)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.ListPartnerAdminPartners(ctx, s.store.Pool(), ids)
	if err != nil {
		return nil, err
	}
	out := make([]PartnerAdminPartner, 0, len(rows))
	for _, row := range rows {
		out = append(out, PartnerAdminPartner{
			ID: row.ID, Name: row.Name, Slug: row.Slug, Status: row.Status,
			BrandConfig: row.BrandConfig, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		})
	}
	return out, nil
}

func partnerAdminInviteFromStore(row store.PartnerAdminInvite) PartnerAdminInvite {
	return PartnerAdminInvite{
		ID: row.ID, PartnerID: row.PartnerID, Email: row.Email, Role: row.Role,
		Status: row.Status, InvitedBy: row.InvitedBy, AcceptedBy: row.AcceptedBy,
		ExpiresAt: row.ExpiresAt, AcceptedAt: row.AcceptedAt, RevokedAt: row.RevokedAt,
		RevokedReason: row.RevokedReason, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func maskPartnerEmail(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return "***"
	}
	local := email[:at]
	if len(local) <= 1 {
		return "*" + email[at:]
	}
	return local[:1] + "***" + email[at:]
}

func partnerAdminMembershipFromStore(row store.PartnerAdminMembership) PartnerAdminMembership {
	return PartnerAdminMembership{
		ID: row.ID, PartnerID: row.PartnerID, PrincipalType: row.PrincipalType,
		PrincipalID: row.PrincipalID, Email: row.Email, Role: row.Role,
		Status: row.Status, CreatedAt: row.CreatedAt, ActivatedAt: row.ActivatedAt,
		RevokedAt: row.RevokedAt, RevokedReason: row.RevokedReason,
	}
}
