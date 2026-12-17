package ceremony

// Identifier resolution: account_identifiers, federated_identities,
// blocked/breached checks, IP risk, and security events.
//
// This is a lookup helper, not an authority source: resolution maps
// an identifier to an explicit account ID (honoring deleted_at and
// the caller's status predicate with normalized-hash matching), and
// the account row plus wave-1 policy grants still decide authority.
// Tenant IDs here always come from token context (caller-resolved);
// they are never accepted from client-supplied request payloads.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	securityeventdef "github.com/irovee/irovee/modules/auth/domain/securityevent"
	"github.com/irovee/irovee/modules/auth/store"
)

var (
	// ErrIdentifierBlocked denies a login bound to a live block.
	ErrIdentifierBlocked = errors.New("ceremony: identifier blocked")
	// ErrIPBlocked denies a login from a blocked IP prefix.
	ErrIPBlocked = errors.New("ceremony: source IP blocked")
)

// ResolveAccount maps (realm, type, value) to its account ID using
// the carried normalized-hash construction. deleted_at on both
// tables always applies; allowed lists the acceptable identifier
// statuses (nil = any live row, i.e. login semantics — the carried
// reference joins without a status predicate). The account itself
// must be live: deleted or non-active accounts resolve to
// ErrAccountInactive so locked/suspended/deleted accounts cannot
// authenticate through a stale identifier.
func ResolveAccount(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, realmID, identifierType, value string, allowed []string) (string, error) {
	if cfg.TokenSecret == "" {
		return "", ErrMisconfigured
	}
	hash := HashAccountIdentifier(cfg.TokenSecret, value)
	resolved, err := st.ResolveAccountByIdentifier(ctx, tx, realmID, identifierType, hash, allowed)
	if err != nil {
		return "", err
	}
	if resolved == nil {
		return "", ErrTokenUnknown
	}
	if resolved.AccountStatus != "active" {
		return "", ErrAccountInactive
	}
	return resolved.AccountID, nil
}

// CheckIdentifierBlocked denies when a live block covers the
// (tenant, type, value) triple. Blocks are matched on the same
// normalized-hash construction as account identifiers.
func CheckIdentifierBlocked(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, tenantID, identifierType, value string, now time.Time) error {
	if cfg.TokenSecret == "" {
		return ErrMisconfigured
	}
	if strings.TrimSpace(tenantID) == "" {
		return errors.New("ceremony: tenant is required (from token context)")
	}
	hash := HashAccountIdentifier(cfg.TokenSecret, value)
	blocked, err := st.LookupBlockedIdentifier(ctx, tx, tenantID, identifierType, hash, now)
	if err != nil {
		return err
	}
	if blocked != nil {
		return ErrIdentifierBlocked
	}
	return nil
}

// LookupFederatedAccount maps (realm, connection, provider subject)
// to its account ID. Only active, non-deleted links resolve.
func LookupFederatedAccount(ctx context.Context, st *store.Store, tx pgx.Tx, realmID, connectionID, subject string) (string, error) {
	rec, err := st.LookupFederatedIdentity(ctx, tx, realmID, connectionID, subject)
	if err != nil {
		return "", err
	}
	if rec == nil {
		return "", ErrTokenUnknown
	}
	return rec.AccountID, nil
}

// CheckIPBlocked denies when the caller's IP prefix is under a live
// block. Prefixing is /24 for IPv4 and /64 for IPv6; unparseable
// input hashes verbatim so checks stay deterministic.
func CheckIPBlocked(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, ip string, now time.Time) error {
	if strings.TrimSpace(tenantID) == "" {
		return errors.New("ceremony: tenant is required (from token context)")
	}
	rec, err := st.LookupIPRiskState(ctx, tx, tenantID, HashIPPrefix(ip))
	if err != nil {
		return err
	}
	if rec != nil && rec.BlockedUntil != nil && now.Before(*rec.BlockedUntil) {
		return ErrIPBlocked
	}
	return nil
}

// HashIPPrefix renders the lookup key for IP risk state: the masked
// prefix (/24 IPv4, /64 IPv6), lowercased and trimmed, hex SHA-256.
func HashIPPrefix(ip string) string {
	trimmed := strings.ToLower(strings.TrimSpace(ip))
	if addr, err := netip.ParseAddr(trimmed); err == nil {
		bits := 24
		if addr.Is6() && !addr.Is4In6() {
			bits = 64
		}
		if prefix, err := addr.Prefix(bits); err == nil {
			trimmed = prefix.Masked().Addr().String()
		}
	}
	sum := sha256.Sum256([]byte(trimmed))
	return hex.EncodeToString(sum[:])
}

// OpenBreachSignals reports whether unresolved breach events exist
// for an account. The caller decides the response (rotation, step-up,
// deny) — this helper only surfaces the signal.
func OpenBreachSignals(ctx context.Context, st *store.Store, tx pgx.Tx, tenantID, userID string) (bool, error) {
	events, err := st.OpenBreachedEvents(ctx, tx, tenantID, userID)
	if err != nil {
		return false, err
	}
	return len(events) > 0, nil
}

// SecurityEventParams carries a security_events row. TenantID must be
// the token-context tenant; empty tenants are rejected because the
// table requires one.
type SecurityEventParams struct {
	TenantID       string
	EventType      string
	UserID         string
	IdentifierHash string
	ClientID       string
	ConnectionID   string
	SessionID      string
	IPHash         string
	UserAgentHash  string
	RiskScore      string
	RiskLevel      string
	Decision       string
	ReasonCodes    []string
	Metadata       map[string]any
}

// RecordSecurityEvent appends an audit row for risk-relevant
// transitions (reuse detection, blocks, denials). Decision must be
// one of allow/challenge/deny/monitor.
func RecordSecurityEvent(ctx context.Context, st *store.Store, tx pgx.Tx, params SecurityEventParams, now time.Time) error {
	if strings.TrimSpace(params.TenantID) == "" {
		return errors.New("ceremony: tenant is required (from token context)")
	}
	if strings.TrimSpace(params.EventType) == "" || strings.TrimSpace(params.Decision) == "" {
		return errors.New("ceremony: event_type and decision are required")
	}
	reasons := map[string]any{}
	if len(params.ReasonCodes) > 0 {
		codes := make([]any, 0, len(params.ReasonCodes))
		for _, code := range params.ReasonCodes {
			codes = append(codes, code)
		}
		reasons = map[string]any{"codes": codes}
	} else {
		reasons = map[string]any{"codes": []any{}}
	}
	metadata := params.Metadata
	if metadata == nil {
		metadata = map[string]any{}
	}
	return st.CreateSecurityEvents(ctx, tx, &securityeventdef.SecurityEvent{
		TenantID: params.TenantID, EventType: params.EventType,
		UserID: params.UserID, IdentifierHash: params.IdentifierHash,
		ClientID: params.ClientID, ConnectionID: params.ConnectionID,
		SessionID: params.SessionID, IpHash: params.IPHash,
		UserAgentHash: params.UserAgentHash, RiskScore: params.RiskScore,
		RiskLevel: params.RiskLevel, Decision: params.Decision,
		ReasonCodes: reasons, Metadata: metadata, OccurredAt: now,
	})
}
