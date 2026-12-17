package ceremony

// Platform administration invite/membership ceremonies.
//
// Security invariants:
//   - Every privileged operation requires an authenticated principal carrying
//     platform_admin authority AND a live platform_memberships row with the
//     schema-valid 'user' principal type. Claims alone are insufficient.
//   - Invite tokens are crypto-random (or HMAC-derived for Idempotency-Key
//     replay) and persist only as HMAC-SHA256 hex digests scoped by
//     "platform_admin|token".
//   - Acceptance requires an active human account carrying the exact verified
//     email identifier matching the invited address.
//   - Mutations emit evidence through an optional AuditHook interface; the
//     hook does not write to another schema.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"github.com/irovee/irovee/modules/auth/internal/evidence/txctx"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrPlatformAdminForbidden           = errors.New("ceremony: platform administrator is required")
	ErrPlatformAdminInvalidRequest      = errors.New("ceremony: required platform admin fields are missing or invalid")
	ErrPlatformAdminInviteNotFound      = errors.New("ceremony: platform admin invite not found")
	ErrPlatformAdminInviteEmailMismatch = errors.New("ceremony: invite email does not match authenticated user")
	ErrPlatformAdminIdempotencyConflict = errors.New("ceremony: Idempotency-Key was already used for a different platform admin invite request")
	ErrPlatformAdminMembershipNotFound  = errors.New("ceremony: platform admin membership not found")
)

const (
	platformAdminInviteDefaultHours = 72
	platformAdminInviteMaxHours     = 168
)

// PlatformAdminPrincipal is the trusted authenticated caller projection
// constructed by the HTTP layer from signed claims.
type PlatformAdminPrincipal struct {
	UserID        string
	PlatformAdmin bool
}

// PlatformAdminAuditEvent is one mutation evidence record emitted to an
// injected hook. Hooks own any persistence outside the auth schema.
type PlatformAdminAuditEvent struct {
	Action     string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

// PlatformAdminAuditHook records mutation evidence. Implementations must not
// write into the auth schema directly.
type PlatformAdminAuditHook interface {
	RecordPlatformAdminMutation(context.Context, PlatformAdminAuditEvent) error
}

type PlatformAdminInvite struct {
	ID            string
	Email         string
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

type PlatformAdminMembership struct {
	ID            string
	PrincipalType string
	PrincipalID   string
	Email         string
	Status        string
	CreatedAt     time.Time
	ActivatedAt   *time.Time
	RevokedAt     *time.Time
	RevokedReason string
	UpdatedAt     time.Time
}

type PlatformAdminInviteCreateRequest struct {
	Email          string
	ExpiresInHours int
	IdempotencyKey string
}

type PlatformAdminService struct {
	store         *store.Store
	cfg           Config
	now           func() time.Time
	inviteBaseURL string
	audit         PlatformAdminAuditHook
}

type PlatformAdminOption func(*PlatformAdminService)

func WithPlatformAdminClock(now func() time.Time) PlatformAdminOption {
	return func(s *PlatformAdminService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithPlatformAdminInviteBaseURL(base string) PlatformAdminOption {
	return func(s *PlatformAdminService) {
		s.inviteBaseURL = strings.TrimRight(strings.TrimSpace(base), "/")
	}
}

func WithPlatformAdminAuditHook(hook PlatformAdminAuditHook) PlatformAdminOption {
	return func(s *PlatformAdminService) { s.audit = hook }
}

func NewPlatformAdminService(st *store.Store, cfg Config, opts ...PlatformAdminOption) (*PlatformAdminService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	cfg = cfg.withDefaults()
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return nil, ErrMisconfigured
	}
	svc := &PlatformAdminService{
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

func platformAdminUUIDLike(value string) bool {
	value = strings.TrimSpace(value)
	if len(value) != 36 {
		return false
	}
	for i, c := range value {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
				return false
			}
		}
	}
	return true
}

func (s *PlatformAdminService) hashToken(token string) string {
	return partnerHMACDigest(s.cfg.TokenSecret, "platform_admin", strings.TrimSpace(token))
}

func (s *PlatformAdminService) idempotentToken(actorID, key string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.TokenSecret))
	mac.Write([]byte("platform_admin_idem|"))
	mac.Write([]byte(strings.TrimSpace(actorID)))
	mac.Write([]byte("|"))
	mac.Write([]byte(strings.TrimSpace(key)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *PlatformAdminService) exposesDevToken() bool {
	env := strings.ToLower(strings.TrimSpace(s.cfg.Env))
	switch env {
	case "", "dev", "local", "test", "development":
		return true
	default:
		return false
	}
}

func (s *PlatformAdminService) inviteURL(token string) string {
	base := s.inviteBaseURL
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + "/platform-admin-invites/accept?token=" + url.QueryEscape(strings.TrimSpace(token))
}

func (s *PlatformAdminService) authorizeAdmin(ctx context.Context, principal PlatformAdminPrincipal) (string, error) {
	userID := strings.TrimSpace(principal.UserID)
	if !principal.PlatformAdmin || !platformAdminUUIDLike(userID) {
		return "", ErrPlatformAdminForbidden
	}
	ok, err := s.store.PlatformAdminHasActiveUserMembership(ctx, s.store.Pool(), userID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", ErrPlatformAdminForbidden
	}
	return userID, nil
}

func (s *PlatformAdminService) emit(ctx context.Context, event PlatformAdminAuditEvent) error {
	if s.audit == nil {
		return nil
	}
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = s.now()
	}
	return s.audit.RecordPlatformAdminMutation(ctx, event)
}

func platformAdminInviteFromStore(row store.PlatformAdminInvite) PlatformAdminInvite {
	return PlatformAdminInvite{
		ID: row.ID, Email: row.Email, Status: row.Status,
		InvitedBy: row.InvitedBy, AcceptedBy: row.AcceptedBy,
		ExpiresAt: row.ExpiresAt, AcceptedAt: row.AcceptedAt,
		RevokedAt: row.RevokedAt, RevokedReason: row.RevokedReason,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

func platformAdminMembershipFromStore(row store.PlatformAdminMembership) PlatformAdminMembership {
	return PlatformAdminMembership{
		ID: row.ID, PrincipalType: row.PrincipalType, PrincipalID: row.PrincipalID,
		Email: row.Email, Status: row.Status, CreatedAt: row.CreatedAt,
		ActivatedAt: row.ActivatedAt, RevokedAt: row.RevokedAt,
		RevokedReason: row.RevokedReason, UpdatedAt: row.UpdatedAt,
	}
}

// List returns platform administrator memberships.
func (s *PlatformAdminService) List(ctx context.Context, principal PlatformAdminPrincipal) ([]PlatformAdminMembership, error) {
	if _, err := s.authorizeAdmin(ctx, principal); err != nil {
		return nil, err
	}
	rows, err := s.store.PlatformAdminListMemberships(ctx, s.store.Pool())
	if err != nil {
		return nil, err
	}
	out := make([]PlatformAdminMembership, 0, len(rows))
	for _, row := range rows {
		out = append(out, platformAdminMembershipFromStore(row))
	}
	return out, nil
}

// ListInvites returns platform administrator invites.
func (s *PlatformAdminService) ListInvites(ctx context.Context, principal PlatformAdminPrincipal) ([]PlatformAdminInvite, error) {
	if _, err := s.authorizeAdmin(ctx, principal); err != nil {
		return nil, err
	}
	rows, err := s.store.PlatformAdminListInvites(ctx, s.store.Pool())
	if err != nil {
		return nil, err
	}
	out := make([]PlatformAdminInvite, 0, len(rows))
	for _, row := range rows {
		out = append(out, platformAdminInviteFromStore(row))
	}
	return out, nil
}

// CreateInvite creates a pending platform administrator invite. When an
// Idempotency-Key is supplied the token and invite are derived deterministically
// so a replay with the same actor key returns the same invite; a different
// email under the same key conflicts.
func (s *PlatformAdminService) CreateInvite(ctx context.Context, principal PlatformAdminPrincipal, req PlatformAdminInviteCreateRequest) (PlatformAdminInvite, error) {
	actorID, err := s.authorizeAdmin(ctx, principal)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" || !strings.Contains(email, "@") {
		return PlatformAdminInvite{}, ErrPlatformAdminInvalidRequest
	}
	idemKey := strings.TrimSpace(req.IdempotencyKey)
	expiresIn := req.ExpiresInHours
	if expiresIn <= 0 {
		expiresIn = platformAdminInviteDefaultHours
	}
	if expiresIn > platformAdminInviteMaxHours {
		expiresIn = platformAdminInviteMaxHours
	}
	var token string
	if idemKey != "" {
		token = s.idempotentToken(actorID, idemKey)
	} else {
		token, err = rawToken()
		if err != nil {
			return PlatformAdminInvite{}, err
		}
	}
	now := s.now()
	id, err := newV7(now)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	tokenHash := s.hashToken(token)
	existing, err := s.store.PlatformAdminLoadInviteByTokenHashForUpdate(ctx, tx, tokenHash)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	if existing != nil {
		if strings.ToLower(strings.TrimSpace(existing.Email)) != email {
			return PlatformAdminInvite{}, ErrPlatformAdminIdempotencyConflict
		}
		if err := tx.Commit(ctx); err != nil {
			return PlatformAdminInvite{}, err
		}
		committed = true
		out := platformAdminInviteFromStore(*existing)
		if s.exposesDevToken() {
			out.Token = token
			out.InviteURL = s.inviteURL(token)
		}
		return out, nil
	}
	invite := store.PlatformAdminInvite{
		ID: id, Email: email, TokenHash: tokenHash, Status: "pending",
		InvitedBy: actorID, ExpiresAt: now.Add(time.Duration(expiresIn) * time.Hour),
		CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.PlatformAdminCreateInvite(ctx, tx, invite, now); err != nil {
		return PlatformAdminInvite{}, err
	}
	if err := s.emit(ctx, PlatformAdminAuditEvent{
		Action: "auth.platform_admin.invite.created", ActorID: actorID,
		TargetType: "platform_admin_invite", TargetID: invite.ID,
		Metadata: map[string]any{
			"role": "platform_admin", "email_domain": platformAdminEmailDomain(email),
		},
	}); err != nil {
		return PlatformAdminInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PlatformAdminInvite{}, err
	}
	committed = true
	out := platformAdminInviteFromStore(invite)
	if s.exposesDevToken() {
		out.Token = token
		out.InviteURL = s.inviteURL(token)
	}
	return out, nil
}

func platformAdminEmailDomain(email string) string {
	email = strings.ToLower(strings.TrimSpace(email))
	if i := strings.LastIndexByte(email, '@'); i >= 0 && i+1 < len(email) {
		return email[i+1:]
	}
	return ""
}

// AcceptInvite accepts a pending unexpired invite as the authenticated actor.
// The actor's active human account must carry the exact verified email
// identifier matching the invited address.
func (s *PlatformAdminService) AcceptInvite(ctx context.Context, actorID, token string) (PlatformAdminMembership, error) {
	actorID = strings.TrimSpace(actorID)
	token = strings.TrimSpace(token)
	if !platformAdminUUIDLike(actorID) || token == "" {
		return PlatformAdminMembership{}, ErrPlatformAdminInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.PlatformAdminLoadInviteByTokenHashForUpdate(ctx, tx, s.hashToken(token))
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	if invite == nil || invite.Status != "pending" {
		return PlatformAdminMembership{}, ErrPlatformAdminInviteNotFound
	}
	if now.After(invite.ExpiresAt) {
		if err := s.store.PlatformAdminExpireInvite(ctx, tx, invite.ID, now); err != nil {
			return PlatformAdminMembership{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return PlatformAdminMembership{}, err
		}
		committed = true
		return PlatformAdminMembership{}, ErrPlatformAdminInviteNotFound
	}
	matches, err := s.store.PlatformAdminAccountHasVerifiedEmail(
		ctx, tx, actorID, HashAccountIdentifier(s.cfg.TokenSecret, invite.Email))
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	if !matches {
		return PlatformAdminMembership{}, ErrPlatformAdminInviteEmailMismatch
	}
	membership, err := s.store.PlatformAdminUpsertActiveMembership(
		ctx, tx, "user", actorID, invite.Email, actorID, now)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	if err := s.store.PlatformAdminAcceptInvite(ctx, tx, invite.ID, actorID, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PlatformAdminMembership{}, ErrPlatformAdminInviteNotFound
		}
		return PlatformAdminMembership{}, err
	}
	if err := s.emit(ctx, PlatformAdminAuditEvent{
		Action: "auth.platform_admin.invite.accepted", ActorID: actorID,
		TargetType: "platform_admin_membership", TargetID: membership.ID,
		Metadata: map[string]any{"invite_id": invite.ID},
	}); err != nil {
		return PlatformAdminMembership{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PlatformAdminMembership{}, err
	}
	committed = true
	return platformAdminMembershipFromStore(*membership), nil
}

// RevokeInvite revokes a pending platform administrator invite.
func (s *PlatformAdminService) RevokeInvite(ctx context.Context, principal PlatformAdminPrincipal, inviteID, reason string) (PlatformAdminInvite, error) {
	actorID, err := s.authorizeAdmin(ctx, principal)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	inviteID = strings.TrimSpace(inviteID)
	if !platformAdminUUIDLike(inviteID) {
		return PlatformAdminInvite{}, ErrPlatformAdminInviteNotFound
	}
	reason = strings.TrimSpace(reason)
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.PlatformAdminLoadInviteByIDForUpdate(ctx, tx, inviteID)
	if err != nil {
		return PlatformAdminInvite{}, err
	}
	if invite == nil || invite.Status != "pending" {
		return PlatformAdminInvite{}, ErrPlatformAdminInviteNotFound
	}
	if err := s.store.PlatformAdminRevokeInvite(ctx, tx, invite.ID, actorID, reason, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PlatformAdminInvite{}, ErrPlatformAdminInviteNotFound
		}
		return PlatformAdminInvite{}, err
	}
	if err := s.emit(ctx, PlatformAdminAuditEvent{
		Action: "auth.platform_admin.invite.revoked", ActorID: actorID,
		TargetType: "platform_admin_invite", TargetID: invite.ID,
		Metadata: map[string]any{"reason": reason},
	}); err != nil {
		return PlatformAdminInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PlatformAdminInvite{}, err
	}
	committed = true
	invite.Status = "revoked"
	invite.RevokedAt = &now
	invite.RevokedReason = reason
	invite.UpdatedAt = now
	return platformAdminInviteFromStore(*invite), nil
}

// RevokeMembership revokes a platform administrator membership idempotently.
func (s *PlatformAdminService) RevokeMembership(ctx context.Context, principal PlatformAdminPrincipal, membershipID, reason string) (PlatformAdminMembership, error) {
	actorID, err := s.authorizeAdmin(ctx, principal)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	membershipID = strings.TrimSpace(membershipID)
	if !platformAdminUUIDLike(membershipID) {
		return PlatformAdminMembership{}, ErrPlatformAdminMembershipNotFound
	}
	reason = strings.TrimSpace(reason)
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	record, err := s.store.PlatformAdminLoadMembershipForUpdate(ctx, tx, membershipID)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	if record == nil {
		return PlatformAdminMembership{}, ErrPlatformAdminMembershipNotFound
	}
	if strings.TrimSpace(record.PrincipalType) != "user" {
		return PlatformAdminMembership{}, ErrPlatformAdminForbidden
	}
	if err := s.store.PlatformAdminRevokeMembership(ctx, tx, membershipID, actorID, reason, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PlatformAdminMembership{}, ErrPlatformAdminMembershipNotFound
		}
		return PlatformAdminMembership{}, err
	}
	updated, err := s.store.PlatformAdminLoadMembershipForUpdate(ctx, tx, membershipID)
	if err != nil {
		return PlatformAdminMembership{}, err
	}
	if updated == nil {
		return PlatformAdminMembership{}, ErrPlatformAdminMembershipNotFound
	}
	if err := s.emit(ctx, PlatformAdminAuditEvent{
		Action: "auth.platform_admin.membership.revoked", ActorID: actorID,
		TargetType: "platform_admin_membership", TargetID: membershipID,
		Metadata: map[string]any{"reason": reason},
	}); err != nil {
		return PlatformAdminMembership{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return PlatformAdminMembership{}, err
	}
	committed = true
	return platformAdminMembershipFromStore(*updated), nil
}
