package ceremony

// Session ceremony: issuance, bearer validation, refresh rotation with
// reuse detection, and revocation. Raw tokens are returned once at
// issuance; only HMAC digests persist. Refresh rotation consumes the
// presented token and issues a same-family successor; presenting a
// consumed token flags reuse and revokes the family plus the session.

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	refreshtokendef "github.com/irovee/irovee/modules/auth/domain/refreshtoken"
	sessiondef "github.com/irovee/irovee/modules/auth/domain/session"
	"github.com/irovee/irovee/modules/auth/store"
)

// IssuedPair is what the caller hands to the client after login/refresh.
type IssuedPair struct {
	SessionToken string
	SessionID    string
	RefreshToken string
	RefreshID    string
	ExpiresAt    time.Time
}

// IssueSession creates a session + refresh-token pair for an account.
// Caller supplies resolved scope IDs (application/realm/tenant).
func IssueSession(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params SessionParams, now time.Time) (IssuedPair, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return IssuedPair{}, ErrMisconfigured
	}
	if params.ClientID == "" {
		return IssuedPair{}, errors.New("ceremony: client_id is required")
	}
	sessionRaw, err := rawToken()
	if err != nil {
		return IssuedPair{}, err
	}
	refreshRaw, err := rawToken()
	if err != nil {
		return IssuedPair{}, err
	}
	sessionHash, err := tokenDigest(cfg.TokenSecret, "session", sessionRaw)
	if err != nil {
		return IssuedPair{}, err
	}
	refreshHash, err := tokenDigest(cfg.TokenSecret, "refresh", refreshRaw)
	if err != nil {
		return IssuedPair{}, err
	}
	familyID, err := newV7(now)
	if err != nil {
		return IssuedPair{}, err
	}
	sessionID, err := newV7(now)
	if err != nil {
		return IssuedPair{}, err
	}
	refreshID, err := newV7(now)
	if err != nil {
		return IssuedPair{}, err
	}
	expiresAt := now.Add(cfg.SessionTTL)
	refreshExpires := now.Add(cfg.RefreshTTL)
	sess := &sessiondef.Session{
		ID: sessionID, TenantID: params.TenantID, UserID: params.UserID,
		ClientID: params.ClientID, IpAddress: params.IpAddress, UserAgent: params.UserAgent,
		ExpiresAt: expiresAt, SessionHash: sessionHash, Status: "active",
		Amr: map[string]any{}, CredentialsVersion: 1, AccountID: params.AccountID,
		ApplicationID:  params.ApplicationID,
		AssuranceLevel: params.AssuranceLevel, AuthMethods: map[string]any{"methods": params.AuthMethods},
		AuthTime: now, ContextType: params.ContextType, LastSeenAt: now,
		RealmID: params.RealmID,
	}
	if sess.AssuranceLevel == "" {
		sess.AssuranceLevel = "aal1"
	}
	if sess.ContextType == "" {
		sess.ContextType = "app"
	}
	if err := st.CreateSessions(ctx, tx, sess); err != nil {
		return IssuedPair{}, err
	}
	// Generated creates take server-side ids; resolve the durable ids
	// by the unique hashes for linking and the caller pair.
	created, err := st.LookupSessionByHash(ctx, tx, sessionHash)
	if err != nil {
		return IssuedPair{}, err
	}
	if created == nil {
		return IssuedPair{}, ErrTokenUnknown
	}
	refresh := newRefreshToken(refreshID, familyID, "", params, refreshHash, refreshExpires, now)
	refresh.SessionID = created.ID
	if err := st.CreateRefreshTokens(ctx, tx, refresh); err != nil {
		return IssuedPair{}, err
	}
	createdRefresh, err := st.LookupRefreshTokenByHash(ctx, tx, refreshHash)
	if err != nil {
		return IssuedPair{}, err
	}
	if createdRefresh == nil {
		return IssuedPair{}, ErrTokenUnknown
	}
	return IssuedPair{SessionToken: sessionRaw, SessionID: created.ID,
		RefreshToken: refreshRaw, RefreshID: createdRefresh.ID, ExpiresAt: expiresAt}, nil
}

// SessionParams carries resolved scope for issuance.
type SessionParams struct {
	AccountID, ApplicationID, RealmID    string
	TenantID, UserID, ClientID           string
	IpAddress, UserAgent, AssuranceLevel string
	ContextType                          string
	AuthMethods                          []string
}

func newRefreshToken(id, familyID, parentID string, params SessionParams, hash string, expires, now time.Time) *refreshtokendef.RefreshToken {
	return &refreshtokendef.RefreshToken{
		ID: id, TenantID: params.TenantID, ClientID: params.ClientID,
		TokenHash: hash, ExpiresAt: expires, SubjectType: "user",
		RefreshFamilyID: familyID, ParentTokenID: parentID, Status: "active",
		IssuedAt: now, Generation: 0, AccountID: params.AccountID,
		ApplicationID: params.ApplicationID, AssuranceLevel: orDefault(params.AssuranceLevel, "aal1"),
		AuthorizationVersion: 1, ContextType: orDefault(params.ContextType, "app"),
		RealmID: params.RealmID,
	}
}

func orDefault(v, d string) string {
	if v == "" {
		return d
	}
	return v
}

// ValidateSessionToken resolves a bearer session token: unknown,
// revoked, or expired tokens fail closed with typed errors.
func ValidateSessionToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, sessionRaw string, now time.Time) (*sessiondef.Session, error) {
	if cfg.TokenSecret == "" {
		return nil, ErrMisconfigured
	}
	hash, err := tokenDigest(cfg.TokenSecret, "session", sessionRaw)
	if err != nil {
		return nil, err
	}
	sess, err := st.LookupSessionByHash(ctx, tx, hash)
	if err != nil {
		return nil, err
	}
	if sess == nil {
		return nil, ErrTokenUnknown
	}
	if sess.Status == "revoked" || sess.RevokedAt != nil {
		return nil, ErrSessionRevoked
	}
	if sess.Status != "active" {
		return nil, ErrTokenExpired
	}
	if now.After(sess.ExpiresAt) {
		return nil, ErrTokenExpired
	}
	if err := st.TouchSession(ctx, tx, sess.ID, now); err != nil {
		return nil, err
	}
	sess.LastSeenAt = now
	return sess, nil
}

// RefreshSessionToken rotates a refresh token: the presented token must
// be active and unexpired; it is consumed and a same-family successor
// issued. Presenting a consumed token flags reuse and revokes the
// family plus the session (fail closed, no new tokens).
func RefreshSessionToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, refreshRaw string, now time.Time) (IssuedPair, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return IssuedPair{}, ErrMisconfigured
	}
	hash, err := tokenDigest(cfg.TokenSecret, "refresh", refreshRaw)
	if err != nil {
		return IssuedPair{}, err
	}
	tok, err := st.LookupRefreshTokenByHash(ctx, tx, hash)
	if err != nil {
		return IssuedPair{}, err
	}
	if tok == nil {
		return IssuedPair{}, ErrTokenUnknown
	}
	if tok.Status == "consumed" || tok.ConsumedAt != nil {
		if err := st.FlagRefreshReuse(ctx, tx, tok.ID, now); err != nil {
			return IssuedPair{}, err
		}
		// Audit the replay: security_events requires a tenant, so
		// tenantless deployments skip the row (same limitation as
		// the carried reference audit writer).
		if tok.TenantID != "" {
			if err := RecordSecurityEvent(ctx, st, tx, SecurityEventParams{
				TenantID:  tok.TenantID,
				EventType: "refresh_token.reuse_detected",
				UserID:    tok.AccountID,
				ClientID:  tok.ClientID,
				SessionID: tok.SessionID,
				RiskLevel: "high",
				Decision:  "deny",
				ReasonCodes: []string{
					"refresh_reuse",
				},
				Metadata: map[string]any{
					"refresh_family_id": tok.RefreshFamilyID,
					"token_id":          tok.ID,
				},
			}, now); err != nil {
				return IssuedPair{}, err
			}
		}
		return IssuedPair{}, ErrReuseDetected
	}
	if tok.Status != "active" {
		return IssuedPair{}, ErrTokenExpired
	}
	if now.After(tok.ExpiresAt) {
		return IssuedPair{}, ErrTokenExpired
	}
	sessionRaw, err := rawToken()
	if err != nil {
		return IssuedPair{}, err
	}
	nextRaw, err := rawToken()
	if err != nil {
		return IssuedPair{}, err
	}
	sessionHash, err := tokenDigest(cfg.TokenSecret, "session", sessionRaw)
	if err != nil {
		return IssuedPair{}, err
	}
	nextHash, err := tokenDigest(cfg.TokenSecret, "refresh", nextRaw)
	if err != nil {
		return IssuedPair{}, err
	}
	sessionID, err := newV7(now)
	if err != nil {
		return IssuedPair{}, err
	}
	refreshID, err := newV7(now)
	if err != nil {
		return IssuedPair{}, err
	}
	sess := &sessiondef.Session{
		ID: sessionID, TenantID: tok.TenantID, AccountID: tok.AccountID,
		ApplicationID: tok.ApplicationID, SessionHash: sessionHash, Status: "active",
		Amr: map[string]any{}, CredentialsVersion: 1, AssuranceLevel: tok.AssuranceLevel,
		AuthMethods: map[string]any{"methods": []string{"refresh"}},
		AuthTime:    now, ContextType: tok.ContextType, LastSeenAt: now,
		RealmID: tok.RealmID, ExpiresAt: now.Add(cfg.SessionTTL),
	}
	// Carry the user/client bindings forward so the rotated session
	// keeps its admin/audit identity (rotation must not anonymize).
	if prev, err := st.LookupSessionByID(ctx, tx, tok.SessionID); err == nil && prev != nil {
		sess.UserID = prev.UserID
		sess.ClientID = prev.ClientID
		sess.IpAddress = prev.IpAddress
		sess.UserAgent = prev.UserAgent
		sess.MembershipID = prev.MembershipID
		sess.ApplicationMembershipID = prev.ApplicationMembershipID
	}
	if err := st.CreateSessions(ctx, tx, sess); err != nil {
		return IssuedPair{}, err
	}
	createdSess, err := st.LookupSessionByHash(ctx, tx, sessionHash)
	if err != nil {
		return IssuedPair{}, err
	}
	if createdSess == nil {
		return IssuedPair{}, ErrTokenUnknown
	}
	next := newRefreshToken(refreshID, tok.RefreshFamilyID, tok.ID, SessionParams{
		AccountID: tok.AccountID, ApplicationID: tok.ApplicationID, RealmID: tok.RealmID,
		TenantID: tok.TenantID, ClientID: tok.ClientID,
		AssuranceLevel: tok.AssuranceLevel, ContextType: tok.ContextType,
	}, nextHash, now.Add(cfg.RefreshTTL), now)
	next.Generation = tok.Generation + 1
	// Wave-2 carryover (cutover compat): the successor inherits the
	// presented token's scope, subject, version, and outer bounds so
	// rotation never widens access or resets policy version skew.
	next.Scope = tok.Scope
	next.Audience = tok.Audience
	next.SubjectType = tok.SubjectType
	next.SubjectID = tok.SubjectID
	next.MembershipID = tok.MembershipID
	next.ApplicationMembershipID = tok.ApplicationMembershipID
	next.AuthorizationVersion = tok.AuthorizationVersion
	next.SenderConstraintType = tok.SenderConstraintType
	next.SenderConstraintValueHash = tok.SenderConstraintValueHash
	next.AbsoluteExpiresAt = tok.AbsoluteExpiresAt
	next.IdleExpiresAt = tok.IdleExpiresAt
	next.SessionID = createdSess.ID
	if err := st.CreateRefreshTokens(ctx, tx, next); err != nil {
		return IssuedPair{}, err
	}
	createdNext, err := st.LookupRefreshTokenByHash(ctx, tx, nextHash)
	if err != nil {
		return IssuedPair{}, err
	}
	if createdNext == nil {
		return IssuedPair{}, ErrTokenUnknown
	}
	if err := st.ConsumeRefreshToken(ctx, tx, tok.ID, createdNext.ID, now); err != nil {
		return IssuedPair{}, err
	}
	return IssuedPair{SessionToken: sessionRaw, SessionID: createdSess.ID,
		RefreshToken: nextRaw, RefreshID: createdNext.ID, ExpiresAt: createdSess.ExpiresAt}, nil
}

// RevokeSessionToken revokes one session by bearer token (logout).
func RevokeSessionToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, sessionRaw, reason string, now time.Time) error {
	if cfg.TokenSecret == "" {
		return ErrMisconfigured
	}
	if reason == "" {
		reason = "logout"
	}
	hash, err := tokenDigest(cfg.TokenSecret, "session", sessionRaw)
	if err != nil {
		return err
	}
	sess, err := st.LookupSessionByHash(ctx, tx, hash)
	if err != nil {
		return err
	}
	if sess == nil {
		return ErrTokenUnknown
	}
	return st.RevokeSession(ctx, tx, sess.ID, reason, now)
}
