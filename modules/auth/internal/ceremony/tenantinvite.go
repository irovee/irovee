package ceremony

// Tenant invitation ceremonies: create (hashed single-use token, clamped
// expiry, role, idempotent replay, duplicate/active guards), list, accept
// (verified email identifier match, membership create/reactivate), revoke.
//
// Tenant authority for create/list/revoke comes only from authenticated token
// claims. Acceptance is authenticated by subject only: the invite token itself
// carries the tenant, and the actor's active human account must hold the exact
// verified email identifier for the invited address.

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/irovee/irovee/modules/auth/internal/evidence/txctx"
	"net/url"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"
	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

var (
	ErrTenantInviteNotFound            = errors.New("ceremony: tenant invite not found")
	ErrTenantInviteExpired             = errors.New("ceremony: tenant invite expired")
	ErrTenantInviteNotPending          = errors.New("ceremony: tenant invite is not pending")
	ErrTenantInviteDuplicate           = errors.New("ceremony: a pending invitation already exists for this email")
	ErrTenantInviteAlreadyMember       = errors.New("ceremony: email already belongs to an active tenant member")
	ErrTenantInviteEmailMismatch       = errors.New("ceremony: invitation does not belong to the authenticated account")
	ErrTenantInviteIdempotencyConflict = errors.New("ceremony: Idempotency-Key was already used for a different tenant invite request")
	ErrTenantInviteRoleNotConfigured   = errors.New("ceremony: tenant invitation role is not configured")
)

const (
	tenantInviteDefaultHours = 72
	tenantInviteMaxHours     = 168
)

type TenantInvite struct {
	ID            string
	TenantID      string
	Email         string
	Name          string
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

type TenantInviteCreateRequest struct {
	Email          string
	Name           string
	Role           string
	Reason         string
	ExpiresInHours int
	IdempotencyKey string
}

type TenantInviteAcceptResult struct {
	Status     string
	NextAction string
	TenantID   string
	AccountID  string
	Membership TenantMember
}

type TenantInviteAuditEvent struct {
	Action     string
	TenantID   string
	ActorID    string
	TargetType string
	TargetID   string
	Outcome    string
	Metadata   map[string]any
	OccurredAt time.Time
}

type TenantInviteAuditHook interface {
	RecordTenantInviteMutation(context.Context, TenantInviteAuditEvent) error
}

type TenantInviteService struct {
	store         *store.Store
	cfg           Config
	now           func() time.Time
	inviteBaseURL string
	audit         TenantInviteAuditHook
}

type TenantInviteOption func(*TenantInviteService)

func WithTenantInviteClock(now func() time.Time) TenantInviteOption {
	return func(s *TenantInviteService) {
		if now != nil {
			s.now = func() time.Time { return now().UTC() }
		}
	}
}

func WithTenantInviteBaseURL(base string) TenantInviteOption {
	return func(s *TenantInviteService) {
		s.inviteBaseURL = strings.TrimRight(strings.TrimSpace(base), "/")
	}
}

func WithTenantInviteAuditHook(hook TenantInviteAuditHook) TenantInviteOption {
	return func(s *TenantInviteService) { s.audit = hook }
}

func NewTenantInviteService(st *store.Store, cfg Config, opts ...TenantInviteOption) (*TenantInviteService, error) {
	if st == nil {
		return nil, errors.New("ceremony: store is required")
	}
	cfg = cfg.withDefaults()
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return nil, ErrMisconfigured
	}
	svc := &TenantInviteService{
		store: st, cfg: cfg,
		now:           func() time.Time { return time.Now().UTC() },
		inviteBaseURL: "http://localhost:3000",
	}
	for _, opt := range opts {
		opt(svc)
	}
	return svc, nil
}

func (s *TenantInviteService) hashToken(token string) string {
	return partnerHMACDigest(s.cfg.TokenSecret, "tenant_invite", strings.TrimSpace(token))
}

func (s *TenantInviteService) idempotencyKeyHash(tenantID, key string) string {
	return partnerHMACDigest(s.cfg.TokenSecret, "tenant_invite_idem_key", strings.TrimSpace(tenantID), strings.TrimSpace(key))
}

func (s *TenantInviteService) idempotentToken(tenantID, key string) string {
	mac := hmac.New(sha256.New, []byte(s.cfg.TokenSecret))
	mac.Write([]byte("tenant_invite_idem|"))
	mac.Write([]byte(strings.TrimSpace(tenantID)))
	mac.Write([]byte("|"))
	mac.Write([]byte(strings.TrimSpace(key)))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *TenantInviteService) exposesDevToken() bool {
	env := strings.ToLower(strings.TrimSpace(s.cfg.Env))
	switch env {
	case "", "dev", "local", "test", "development":
		return true
	default:
		return false
	}
}

func (s *TenantInviteService) inviteURL(token string) string {
	base := s.inviteBaseURL
	if base == "" {
		base = "http://localhost:3000"
	}
	return base + "/tenant-invites/accept?token=" + url.QueryEscape(strings.TrimSpace(token))
}

func (s *TenantInviteService) emit(ctx context.Context, event TenantInviteAuditEvent) error {
	if s.audit == nil {
		return nil
	}
	if event.Outcome == "" {
		event.Outcome = "success"
	}
	if event.OccurredAt.IsZero() {
		event.OccurredAt = s.now()
	}
	return s.audit.RecordTenantInviteMutation(ctx, event)
}

func tenantInviteFromStore(row store.TenantInvite) TenantInvite {
	name := ""
	if row.Metadata != nil {
		if raw, ok := row.Metadata["name"].(string); ok {
			name = raw
		}
	}
	return TenantInvite{
		ID: row.ID, TenantID: row.TenantID, Email: row.Email, Name: name,
		Role: row.Role, Status: row.Status, InvitedBy: row.InvitedBy,
		AcceptedBy: row.AcceptedBy, ExpiresAt: row.ExpiresAt,
		AcceptedAt: row.AcceptedAt, RevokedAt: row.RevokedAt,
		RevokedReason: row.RevokedReason, CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

func tenantInviteRequestDigest(email, role, name, reason string, expiresIn int) string {
	raw, _ := json.Marshal(struct {
		Email          string `json:"email"`
		Role           string `json:"role"`
		Name           string `json:"name"`
		Reason         string `json:"reason"`
		ExpiresInHours int    `json:"expires_in_hours"`
	}{email, role, name, reason, expiresIn})
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// Create creates a pending tenant invitation.
func (s *TenantInviteService) Create(ctx context.Context, req TenantInviteCreateRequest) (TenantInvite, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantInvite{}, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)
	role := normalizeTenantRoleName(req.Role)
	if role == "" {
		role = "member"
	}
	reason := strings.TrimSpace(req.Reason)
	if email == "" || !strings.Contains(email, "@") || !validateTenantRoleName(role) {
		return TenantInvite{}, ErrTenantInvalidRequest
	}
	exists, err := s.store.TenantInviteTenantExists(ctx, s.store.Pool(), actor.TenantID)
	if err != nil {
		return TenantInvite{}, err
	}
	if !exists {
		return TenantInvite{}, ErrTenantScopeForbidden
	}
	if _, ok, err := s.store.TenantMemberResolveRoleID(ctx, s.store.Pool(), actor.TenantID, role); err != nil {
		return TenantInvite{}, err
	} else if !ok {
		return TenantInvite{}, ErrTenantInviteRoleNotConfigured
	}
	expiresIn := req.ExpiresInHours
	if expiresIn <= 0 {
		expiresIn = tenantInviteDefaultHours
	}
	if expiresIn > tenantInviteMaxHours {
		expiresIn = tenantInviteMaxHours
	}
	now := s.now()
	idemKey := strings.TrimSpace(req.IdempotencyKey)
	keyHash := ""
	digest := ""
	if idemKey != "" {
		keyHash = s.idempotencyKeyHash(actor.TenantID, idemKey)
		digest = tenantInviteRequestDigest(email, role, name, reason, expiresIn)
	}
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantInvite{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	if keyHash != "" {
		existing, err := s.store.TenantInviteFindByIdempotencyHash(ctx, tx, actor.TenantID, keyHash)
		if err != nil {
			return TenantInvite{}, err
		}
		if existing != nil {
			storedDigest, _ := existing.Metadata["request_digest"].(string)
			if storedDigest != digest {
				return TenantInvite{}, ErrTenantInviteIdempotencyConflict
			}
			out := tenantInviteFromStore(*existing)
			if s.exposesDevToken() {
				token := s.idempotentToken(actor.TenantID, idemKey)
				out.Token = token
				out.InviteURL = s.inviteURL(token)
			}
			return out, nil
		}
	}
	identifierHash := HashAccountIdentifier(s.cfg.TokenSecret, email)
	alreadyMember, err := s.store.TenantInviteActiveMemberForEmail(ctx, tx, actor.TenantID, identifierHash, now)
	if err != nil {
		return TenantInvite{}, err
	}
	if alreadyMember {
		return TenantInvite{}, ErrTenantInviteAlreadyMember
	}
	pending, err := s.store.TenantInviteFindPendingForEmail(ctx, tx, actor.TenantID, email, now)
	if err != nil {
		return TenantInvite{}, err
	}
	if pending != nil {
		return TenantInvite{}, ErrTenantInviteDuplicate
	}
	var token string
	if idemKey != "" {
		token = s.idempotentToken(actor.TenantID, idemKey)
	} else {
		token, err = rawToken()
		if err != nil {
			return TenantInvite{}, err
		}
	}
	id, err := newV7(now)
	if err != nil {
		return TenantInvite{}, err
	}
	metadata := map[string]any{"name": name, "reason": reason}
	if keyHash != "" {
		metadata["idempotency_key_hash"] = keyHash
		metadata["request_digest"] = digest
	}
	invite := store.TenantInvite{
		ID: id, TenantID: actor.TenantID, Email: email, Role: role,
		TokenHash: s.hashToken(token), Status: "pending",
		InvitedBy: actor.ActorID, ExpiresAt: now.Add(time.Duration(expiresIn) * time.Hour),
		Metadata: metadata, CreatedAt: now, UpdatedAt: now,
	}
	if err := s.store.TenantInviteCreate(ctx, tx, invite, now); err != nil {
		return TenantInvite{}, err
	}
	if err := s.emit(ctx, TenantInviteAuditEvent{
		Action: "auth.tenant_invite.created", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_user_invite", TargetID: invite.ID,
		Metadata: map[string]any{
			"role": role, "email_domain": platformAdminEmailDomain(email), "reason": reason,
		},
	}); err != nil {
		return TenantInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantInvite{}, err
	}
	committed = true
	invite.Status = "pending"
	out := tenantInviteFromStore(invite)
	if s.exposesDevToken() {
		out.Token = token
		out.InviteURL = s.inviteURL(token)
	}
	return out, nil
}

// List returns tenant invitations for the caller's token tenant.
func (s *TenantInviteService) List(ctx context.Context) ([]TenantInvite, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return nil, err
	}
	rows, err := s.store.TenantInviteList(ctx, s.store.Pool(), actor.TenantID)
	if err != nil {
		return nil, err
	}
	out := make([]TenantInvite, 0, len(rows))
	for _, row := range rows {
		out = append(out, tenantInviteFromStore(row))
	}
	return out, nil
}

func tenantInviteSubject(ctx context.Context) (string, error) {
	claims, ok := httpx.ClaimsFromContext(ctx)
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		return "", ErrTenantUnauthorized
	}
	subject := strings.TrimSpace(claims.Subject)
	if !platformAdminUUIDLike(subject) {
		return "", ErrTenantUnauthorized
	}
	return subject, nil
}

// Accept accepts a pending unexpired tenant invitation for the authenticated
// account, creating or reactivating the tenant membership and role assignment.
func (s *TenantInviteService) Accept(ctx context.Context, token string) (TenantInviteAcceptResult, error) {
	actorID, err := tenantInviteSubject(ctx)
	if err != nil {
		return TenantInviteAcceptResult{}, err
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return TenantInviteAcceptResult{}, ErrTenantInvalidRequest
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantInviteAcceptResult{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.TenantInviteLoadByTokenHashForUpdate(ctx, tx, s.hashToken(token))
	if err != nil {
		return TenantInviteAcceptResult{}, err
	}
	if invite == nil {
		return TenantInviteAcceptResult{}, ErrTenantInviteNotFound
	}
	if invite.Status == "expired" {
		return TenantInviteAcceptResult{}, ErrTenantInviteExpired
	}
	if invite.Status != "pending" {
		return TenantInviteAcceptResult{}, ErrTenantInviteNotPending
	}
	if now.After(invite.ExpiresAt) {
		if err := s.store.TenantInviteExpire(ctx, tx, invite.ID, now); err != nil {
			return TenantInviteAcceptResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return TenantInviteAcceptResult{}, err
		}
		committed = true
		return TenantInviteAcceptResult{}, ErrTenantInviteExpired
	}
	matches, err := s.store.TenantInviteAccountMatches(
		ctx, tx, invite.TenantID, actorID, HashAccountIdentifier(s.cfg.TokenSecret, invite.Email))
	if err != nil {
		return TenantInviteAcceptResult{}, err
	}
	if !matches {
		return TenantInviteAcceptResult{}, ErrTenantInviteEmailMismatch
	}
	membership, err := s.store.TenantMemberUpsertActive(
		ctx, tx, invite.TenantID, actorID, invite.Role, actorID, "", now)
	if err != nil {
		if errors.Is(err, store.ErrTenantMemberRoleUnavailable) {
			return TenantInviteAcceptResult{}, ErrTenantInviteRoleNotConfigured
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantInviteAcceptResult{}, ErrTenantMemberAccountNotFound
		}
		return TenantInviteAcceptResult{}, err
	}
	if err := s.store.TenantInviteAccept(ctx, tx, invite.ID, actorID, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantInviteAcceptResult{}, ErrTenantInviteNotPending
		}
		return TenantInviteAcceptResult{}, err
	}
	if err := s.emit(ctx, TenantInviteAuditEvent{
		Action: "auth.tenant_invite.accepted", TenantID: invite.TenantID, ActorID: actorID,
		TargetType: "account", TargetID: actorID,
		Metadata: map[string]any{"invite_id": invite.ID, "role": invite.Role},
	}); err != nil {
		return TenantInviteAcceptResult{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantInviteAcceptResult{}, err
	}
	committed = true
	return TenantInviteAcceptResult{
		Status: "accepted", NextAction: "login",
		TenantID: invite.TenantID, AccountID: actorID,
		Membership: tenantMemberFromStore(*membership),
	}, nil
}

// Revoke revokes a pending invitation scoped to the caller's token tenant.
func (s *TenantInviteService) Revoke(ctx context.Context, inviteID, reason string) (TenantInvite, error) {
	actor, err := resolveTenantContext(ctx, s.store, s.now(), true)
	if err != nil {
		return TenantInvite{}, err
	}
	inviteID = strings.TrimSpace(inviteID)
	reason = strings.TrimSpace(reason)
	if !platformAdminUUIDLike(inviteID) {
		return TenantInvite{}, ErrTenantInviteNotFound
	}
	now := s.now()
	tx, err := s.store.Pool().Begin(ctx)
	if err != nil {
		return TenantInvite{}, err
	}
	ctx = txctx.WithTx(ctx, tx)
	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()
	invite, err := s.store.TenantInviteLoadByIDForUpdate(ctx, tx, inviteID)
	if err != nil {
		return TenantInvite{}, err
	}
	if invite == nil || invite.TenantID != actor.TenantID {
		return TenantInvite{}, ErrTenantInviteNotFound
	}
	if invite.Status != "pending" {
		return TenantInvite{}, ErrTenantInviteNotPending
	}
	if err := s.store.TenantInviteRevoke(ctx, tx, invite.ID, actor.ActorID, reason, now); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TenantInvite{}, ErrTenantInviteNotPending
		}
		return TenantInvite{}, err
	}
	if err := s.emit(ctx, TenantInviteAuditEvent{
		Action: "auth.tenant_invite.revoked", TenantID: actor.TenantID, ActorID: actor.ActorID,
		TargetType: "tenant_user_invite", TargetID: invite.ID,
		Metadata: map[string]any{"reason": reason},
	}); err != nil {
		return TenantInvite{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return TenantInvite{}, err
	}
	committed = true
	invite.Status = "revoked"
	invite.RevokedAt = &now
	invite.RevokedReason = reason
	invite.UpdatedAt = now
	return tenantInviteFromStore(*invite), nil
}
