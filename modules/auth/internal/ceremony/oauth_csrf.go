package ceremony

// CSRF token issue/validate for the authorize UI. Hash format matches
// the carried hosted-login implementation byte-for-byte:
//
//   context_hash = HMAC-SHA256(TokenSecret, "csrf-context|"+contextRaw)
//   token_hash   = HMAC-SHA256(TokenSecret, "csrf-token|"+contextRaw+"|"+tokenRaw)
//
// Tokens are one-time (consume-once), TTL defaults to 30 minutes and
// is capped at one hour; tenant_id comes from authenticated context.

import (
	"context"
	"crypto/subtle"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

// ErrCSRFInvalid is the sentinel for any CSRF validation failure.
var ErrCSRFInvalid = errors.New("ceremony: csrf validation failed")

const (
	defaultCSRFTTL     = 30 * time.Minute
	maxCSRFTTL         = time.Hour
	csrfStatusActive   = "active"
	csrfStatusConsumed = "consumed"
)

// CSRFParams carries issue parameters. TenantID is the authenticated
// context identifier (never client-supplied app/tenant selectors).
type CSRFParams struct {
	TenantID string
	TTL      time.Duration
}

// CSRFResult is returned once at issuance.
type CSRFResult struct {
	Token      string
	ContextRaw string
	ExpiresAt  time.Time
}

// IssueCSRFToken mints a one-time CSRF token/context pair.
func IssueCSRFToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params CSRFParams, now time.Time) (CSRFResult, error) {
	cfg = cfg.withDefaults()
	if err := GuardOAuthTx(tx); err != nil {
		return CSRFResult{}, oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return CSRFResult{}, ErrMisconfigured
	}
	tenantID := strings.TrimSpace(params.TenantID)
	if tenantID == "" {
		return CSRFResult{}, oauthErr("access_denied", "authenticated context is required")
	}
	contextRaw, err := randomHexToken(32)
	if err != nil {
		return CSRFResult{}, oauthErr("server_error", "generate csrf context")
	}
	tokenRaw, err := randomHexToken(32)
	if err != nil {
		return CSRFResult{}, oauthErr("server_error", "generate csrf token")
	}
	contextHash, err := tokenDigest(cfg.TokenSecret, "csrf-context", contextRaw)
	if err != nil {
		return CSRFResult{}, ErrMisconfigured
	}
	tokenHash, err := tokenDigest(cfg.TokenSecret, "csrf-token", contextRaw+"|"+tokenRaw)
	if err != nil {
		return CSRFResult{}, ErrMisconfigured
	}
	ttl := params.TTL
	if ttl <= 0 {
		ttl = cfg.CSRFTTL
	}
	if ttl <= 0 || ttl > maxCSRFTTL {
		ttl = defaultCSRFTTL
	}
	expiresAt := now.Add(ttl)
	id, err := newV7(now)
	if err != nil {
		return CSRFResult{}, oauthErr("server_error", "generate csrf token id")
	}
	if err := st.InsertOAuthCSRFToken(ctx, tx, id, tenantID, contextHash, tokenHash, expiresAt, now); err != nil {
		return CSRFResult{}, oauthErr("server_error", "store csrf token")
	}
	return CSRFResult{Token: tokenRaw, ContextRaw: contextRaw, ExpiresAt: expiresAt}, nil
}

// ValidateCSRFToken validates and consumes a CSRF token pair inside tx:
// unknown/active-status/expired/mismatched tokens all fail closed.
func ValidateCSRFToken(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, contextRaw, tokenRaw string, now time.Time) error {
	if err := GuardOAuthTx(tx); err != nil {
		return oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(cfg.TokenSecret) == "" {
		return ErrMisconfigured
	}
	if strings.TrimSpace(contextRaw) == "" || strings.TrimSpace(tokenRaw) == "" {
		return oauthErrCause("invalid_request", "csrf validation failed", ErrCSRFInvalid)
	}
	contextHash, err := tokenDigest(cfg.TokenSecret, "csrf-context", contextRaw)
	if err != nil {
		return ErrMisconfigured
	}
	row, err := st.LookupOAuthCSRFTokenForUpdate(ctx, tx, contextHash)
	if err != nil {
		return oauthErr("server_error", "csrf token lookup failed")
	}
	if row == nil || row.Status != csrfStatusActive {
		return oauthErrCause("invalid_request", "csrf validation failed", ErrCSRFInvalid)
	}
	if now.After(row.ExpiresAt) {
		_ = st.ExpireOAuthCSRFToken(ctx, tx, row.ID, now)
		return oauthErrCause("invalid_request", "csrf validation failed", ErrCSRFInvalid)
	}
	expected, err := tokenDigest(cfg.TokenSecret, "csrf-token", contextRaw+"|"+tokenRaw)
	if err != nil {
		return ErrMisconfigured
	}
	if subtle.ConstantTimeCompare([]byte(expected), []byte(row.TokenHash)) != 1 {
		return oauthErrCause("invalid_request", "csrf validation failed", ErrCSRFInvalid)
	}
	if err := st.ConsumeOAuthCSRFToken(ctx, tx, row.ID, now); err != nil {
		return oauthErr("server_error", "consume csrf token")
	}
	return nil
}
