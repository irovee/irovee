package ceremony

// Mobile phone-OTP auth ceremony ported into the pilot:
//   - send: resolve account strictly through a verified phone
//     identifier; derive tenant/application context only from an
//     authenticated token context or an unambiguous active membership;
//     store only HMAC(secret, "mobile|phone|code") digest with
//     epoch-second MobileTTL expiry and supersede prior live codes;
//   - verify: lock latest code, enforce expiry/single-use/attempt budget
//     (metadata attempt_count; exhaustion consumes the code), re-check
//     account active/blocked state, consume, and issue the session pair
//     via the existing IssueSession helpers (no duplicate crypto).

import (
	"context"
	"crypto/subtle"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	mobilecodedef "github.com/irovee/irovee/modules/auth/domain/mobilecode"
	"github.com/irovee/irovee/modules/auth/store"
)

var (
	// ErrMobileAuthAmbiguous means phone/membership resolution matched
	// more than one context; callers must fail closed.
	ErrMobileAuthAmbiguous = errors.New("ceremony: mobile auth context ambiguous")
	// ErrMobileAuthClientInvalid means no valid active client could be
	// resolved (or the supplied public client did not match).
	ErrMobileAuthClientInvalid = errors.New("ceremony: mobile auth client invalid")
	// ErrMobileAuthPhoneInvalid marks malformed/empty phone input.
	ErrMobileAuthPhoneInvalid = errors.New("ceremony: mobile phone is required")
)

// MobileAuthContext is the resolved session context for one verified
// phone account. TenantID is empty only for app-context sessions.
type MobileAuthContext struct {
	AccountID               string
	RealmID                 string
	TenantID                string
	ApplicationID           string
	MembershipID            string
	ApplicationMembershipID string
	ClientID                string
	ContextType             string
	Phone                   string
}

// MobileAuthSendParams carries optional signed-token context hints
// (empty for public login) and the phone to send a code to.
type MobileAuthSendParams struct {
	Phone         string
	TenantID      string
	ApplicationID string
	RealmID       string
	AccountID     string
	ClientID      string
	SendLimit     int
	SendWindow    time.Duration
}

// MobileAuthSendResult returns the internal raw OTP for SMS delivery.
type MobileAuthSendResult struct {
	Code          string
	Phone         string
	ExpiresAt     time.Time
	ExpiresIn     int64
	AccountID     string
	RealmID       string
	TenantID      string
	ApplicationID string
	ClientID      string
	ContextType   string
}

// MobileAuthVerifyParams carries the phone/code plus optional signed
// token context hints and request IP/user-agent for the session row.
type MobileAuthVerifyParams struct {
	Phone         string
	Code          string
	TenantID      string
	ApplicationID string
	RealmID       string
	AccountID     string
	ClientID      string
	IpAddress     string
	UserAgent     string
}

// MobileAuthVerifyResult carries the resolved context and issued pair.
type MobileAuthVerifyResult struct {
	Context   MobileAuthContext
	Session   IssuedPair
	ExpiresIn int64
}

type mobileAuthHints struct {
	phone         string
	tenantID      string
	applicationID string
	realmID       string
	accountID     string
	clientID      string
}

func normalizeMobilePhone(phone string) string {
	return strings.TrimSpace(phone)
}

func mobileAuthMetadataAttempts(meta map[string]any) int {
	if meta == nil {
		return 0
	}
	raw, ok := meta["attempt_count"]
	if !ok {
		return 0
	}
	switch v := raw.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err == nil {
			return n
		}
	}
	return 0
}

func resolveMobileAuthContext(ctx context.Context, st *store.Store, q store.Querier, cfg Config, hints mobileAuthHints, now time.Time) (MobileAuthContext, error) {
	if cfg.TokenSecret == "" {
		return MobileAuthContext{}, ErrMisconfigured
	}
	phone := normalizeMobilePhone(hints.phone)
	if phone == "" {
		return MobileAuthContext{}, ErrMobileAuthPhoneInvalid
	}
	phoneHash := HashAccountIdentifier(cfg.TokenSecret, phone)
	rows, err := st.MobileAuthListPhoneAccounts(ctx, q, phoneHash)
	if err != nil {
		return MobileAuthContext{}, err
	}
	if len(rows) == 0 {
		return MobileAuthContext{}, ErrTokenUnknown
	}
	var active []store.MobileAuthPhoneAccount
	sawInactive := false
	for _, row := range rows {
		if row.AccountStatus != "active" || row.PrincipalType != "human" {
			sawInactive = true
			continue
		}
		if row.IdentifierStatus != "verified" || row.VerifiedAt == nil {
			continue
		}
		active = append(active, row)
	}
	if len(active) == 0 {
		if sawInactive {
			return MobileAuthContext{}, ErrAccountInactive
		}
		return MobileAuthContext{}, ErrTokenUnknown
	}
	if hints.accountID != "" {
		filtered := active[:0]
		for _, row := range active {
			if row.AccountID == hints.accountID {
				filtered = append(filtered, row)
			}
		}
		if len(filtered) == 0 {
			return MobileAuthContext{}, ErrTokenMismatch
		}
		active = filtered
	}
	if hints.realmID != "" {
		filtered := active[:0]
		for _, row := range active {
			if row.RealmID == hints.realmID {
				filtered = append(filtered, row)
			}
		}
		if len(filtered) == 0 {
			return MobileAuthContext{}, ErrTokenUnknown
		}
		active = filtered
	}
	var contexts []MobileAuthContext
	ambiguous := false
	for _, row := range active {
		cands, err := mobileAuthContextsForAccount(ctx, st, q, row, hints, now)
		if err != nil {
			return MobileAuthContext{}, err
		}
		if len(cands) > 1 {
			ambiguous = true
			continue
		}
		if len(cands) == 1 {
			contexts = append(contexts, cands[0])
		}
	}
	if ambiguous || len(contexts) > 1 {
		return MobileAuthContext{}, ErrMobileAuthAmbiguous
	}
	if len(contexts) == 0 {
		return MobileAuthContext{}, ErrTokenUnknown
	}
	resolved := contexts[0]
	resolved.Phone = phone
	clientID, err := st.MobileAuthResolveClient(ctx, q, resolved.ApplicationID, hints.clientID)
	if err != nil {
		return MobileAuthContext{}, err
	}
	if strings.TrimSpace(hints.clientID) != "" {
		if clientID == "" || clientID != strings.TrimSpace(hints.clientID) {
			return MobileAuthContext{}, ErrMobileAuthClientInvalid
		}
	}
	if clientID == "" {
		return MobileAuthContext{}, ErrMobileAuthClientInvalid
	}
	resolved.ClientID = clientID
	if resolved.TenantID != "" {
		blocked, err := st.LookupBlockedIdentifier(ctx, q, resolved.TenantID, "phone", phoneHash, now)
		if err != nil {
			return MobileAuthContext{}, err
		}
		if blocked != nil {
			return MobileAuthContext{}, ErrIdentifierBlocked
		}
	} else {
		blocked, err := st.AnyActiveBlockedIdentifier(ctx, q, "phone", phoneHash, now)
		if err != nil {
			return MobileAuthContext{}, err
		}
		if blocked {
			return MobileAuthContext{}, ErrIdentifierBlocked
		}
	}
	return resolved, nil
}

func mobileAuthContextsForAccount(ctx context.Context, st *store.Store, q store.Querier, row store.MobileAuthPhoneAccount, hints mobileAuthHints, now time.Time) ([]MobileAuthContext, error) {
	tenantHint := strings.TrimSpace(hints.tenantID)
	appHint := strings.TrimSpace(hints.applicationID)
	if tenantHint != "" {
		memberships, err := st.MobileAuthListActiveTenantMemberships(ctx, q, row.AccountID, tenantHint, now)
		if err != nil {
			return nil, err
		}
		var out []MobileAuthContext
		for _, m := range memberships {
			if m.RealmID != row.RealmID {
				continue
			}
			if appHint != "" && m.ApplicationID != appHint {
				continue
			}
			out = append(out, MobileAuthContext{
				AccountID: row.AccountID, RealmID: m.RealmID, TenantID: m.TenantID,
				ApplicationID: m.ApplicationID, MembershipID: m.MembershipID,
				ContextType: "tenant",
			})
		}
		return out, nil
	}
	if appHint != "" {
		// Token-context application login: require an active application
		// membership for this application (tenant memberships only apply
		// when a tenant context was supplied).
		memberships, err := st.MobileAuthListActiveApplicationMemberships(ctx, q, row.AccountID, appHint, row.RealmID, now)
		if err != nil {
			return nil, err
		}
		var out []MobileAuthContext
		for _, m := range memberships {
			if m.RealmID != row.RealmID {
				continue
			}
			out = append(out, MobileAuthContext{
				AccountID: row.AccountID, RealmID: m.RealmID,
				ApplicationID: m.ApplicationID, ApplicationMembershipID: m.MembershipID,
				ContextType: "app",
			})
		}
		return out, nil
	}
	// Public login: resolve the single active tenant membership (tenant
	// context), otherwise a single active application membership (app
	// context). Multiple active contexts fail closed as ambiguous.
	tenantMemberships, err := st.MobileAuthListActiveTenantMemberships(ctx, q, row.AccountID, "", now)
	if err != nil {
		return nil, err
	}
	var out []MobileAuthContext
	for _, m := range tenantMemberships {
		if m.RealmID != row.RealmID {
			continue
		}
		out = append(out, MobileAuthContext{
			AccountID: row.AccountID, RealmID: m.RealmID, TenantID: m.TenantID,
			ApplicationID: m.ApplicationID, MembershipID: m.MembershipID,
			ContextType: "tenant",
		})
	}
	if len(out) > 0 {
		return out, nil
	}
	appMemberships, err := st.MobileAuthListActiveApplicationMemberships(ctx, q, row.AccountID, "", row.RealmID, now)
	if err != nil {
		return nil, err
	}
	for _, m := range appMemberships {
		if m.RealmID != row.RealmID {
			continue
		}
		out = append(out, MobileAuthContext{
			AccountID: row.AccountID, RealmID: m.RealmID,
			ApplicationID: m.ApplicationID, ApplicationMembershipID: m.MembershipID,
			ContextType: "app",
		})
	}
	return out, nil
}

// SendMobileAuthCode issues a phone OTP for the resolved verified-phone
// account context.
func SendMobileAuthCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MobileAuthSendParams, now time.Time) (MobileAuthSendResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MobileAuthSendResult{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return MobileAuthSendResult{}, errors.New("ceremony: store and transaction are required")
	}
	now = now.UTC()
	hints := mobileAuthHints{
		phone: params.Phone, tenantID: strings.TrimSpace(params.TenantID),
		applicationID: strings.TrimSpace(params.ApplicationID), realmID: strings.TrimSpace(params.RealmID),
		accountID: strings.TrimSpace(params.AccountID), clientID: strings.TrimSpace(params.ClientID),
	}
	resolved, err := resolveMobileAuthContext(ctx, st, tx, cfg, hints, now)
	if err != nil {
		return MobileAuthSendResult{}, err
	}
	codeScope := resolved.TenantID
	if codeScope == "" {
		// App-context logins have no tenant; mobile_codes.tenant_id is
		// NOT NULL in the legacy schema, so the application id scopes the
		// code row while the issued session keeps tenant_id NULL.
		codeScope = resolved.ApplicationID
	}
	limit := params.SendLimit
	if limit <= 0 {
		limit = 8
	}
	window := params.SendWindow
	if window <= 0 {
		window = 15 * time.Minute
	}
	recent, err := st.MobileAuthCountRecentCodes(ctx, tx, codeScope, resolved.ClientID, resolved.Phone, now.Add(-window))
	if err != nil {
		return MobileAuthSendResult{}, err
	}
	if recent >= limit {
		return MobileAuthSendResult{}, ErrRateLimited
	}
	raw, err := numericOTP(6)
	if err != nil {
		return MobileAuthSendResult{}, err
	}
	hash, err := tokenDigest(cfg.TokenSecret, "mobile", resolved.Phone+"|"+raw)
	if err != nil {
		return MobileAuthSendResult{}, err
	}
	id, err := newV7(now)
	if err != nil {
		return MobileAuthSendResult{}, err
	}
	nowEpoch := now.Unix()
	expiresEpoch := nowEpoch + cfg.MobileTTL
	if err := st.MobileAuthInvalidateActiveCodes(ctx, tx, codeScope, resolved.ClientID, resolved.Phone, nowEpoch); err != nil {
		return MobileAuthSendResult{}, err
	}
	rec := &mobilecodedef.MobileCode{
		ID: id, TenantID: codeScope, ClientID: resolved.ClientID,
		UserID: resolved.AccountID, Phone: resolved.Phone, CodeHash: hash,
		ExpiresAt: expiresEpoch, ConsumedAt: 0,
		Metadata:  map[string]any{"attempt_count": 0},
		CreatedBy: resolved.AccountID, UpdatedBy: resolved.AccountID,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := st.MobileAuthInsertCode(ctx, tx, rec); err != nil {
		return MobileAuthSendResult{}, err
	}
	return MobileAuthSendResult{
		Code: raw, Phone: resolved.Phone, ExpiresAt: time.Unix(expiresEpoch, 0).UTC(),
		ExpiresIn: cfg.MobileTTL, AccountID: resolved.AccountID, RealmID: resolved.RealmID,
		TenantID: resolved.TenantID, ApplicationID: resolved.ApplicationID,
		ClientID: resolved.ClientID, ContextType: resolved.ContextType,
	}, nil
}

// VerifyMobileAuthCode validates a phone OTP, consumes it, and issues a
// session/refresh pair using the existing IssueSession ceremony.
func VerifyMobileAuthCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params MobileAuthVerifyParams, now time.Time) (MobileAuthVerifyResult, error) {
	cfg = cfg.withDefaults()
	if cfg.TokenSecret == "" {
		return MobileAuthVerifyResult{}, ErrMisconfigured
	}
	if st == nil || tx == nil {
		return MobileAuthVerifyResult{}, errors.New("ceremony: store and transaction are required")
	}
	now = now.UTC()
	code := strings.TrimSpace(params.Code)
	if code == "" {
		return MobileAuthVerifyResult{}, ErrTokenMismatch
	}
	hints := mobileAuthHints{
		phone: params.Phone, tenantID: strings.TrimSpace(params.TenantID),
		applicationID: strings.TrimSpace(params.ApplicationID), realmID: strings.TrimSpace(params.RealmID),
		accountID: strings.TrimSpace(params.AccountID), clientID: strings.TrimSpace(params.ClientID),
	}
	resolved, err := resolveMobileAuthContext(ctx, st, tx, cfg, hints, now)
	if err != nil {
		return MobileAuthVerifyResult{}, err
	}
	codeScope := resolved.TenantID
	if codeScope == "" {
		codeScope = resolved.ApplicationID
	}
	rec, err := st.MobileAuthLockLatestCodeForUpdate(ctx, tx, codeScope, resolved.ClientID, resolved.Phone)
	if err != nil {
		return MobileAuthVerifyResult{}, err
	}
	if rec == nil {
		return MobileAuthVerifyResult{}, ErrTokenUnknown
	}
	attempts := mobileAuthMetadataAttempts(rec.Metadata)
	maxAttempts := cfg.CodeAttempts
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	nowEpoch := now.Unix()
	if rec.ConsumedAt != 0 {
		if attempts >= maxAttempts {
			return MobileAuthVerifyResult{}, ErrTooManyAttempts
		}
		return MobileAuthVerifyResult{}, ErrTokenConsumed
	}
	if rec.ExpiresAt != 0 && nowEpoch >= rec.ExpiresAt {
		return MobileAuthVerifyResult{}, ErrTokenExpired
	}
	if attempts >= maxAttempts {
		if err := st.MobileAuthConsumeCode(ctx, tx, rec.ID, nowEpoch); err != nil {
			return MobileAuthVerifyResult{}, err
		}
		return MobileAuthVerifyResult{}, ErrTooManyAttempts
	}
	expected, err := tokenDigest(cfg.TokenSecret, "mobile", resolved.Phone+"|"+code)
	if err != nil {
		return MobileAuthVerifyResult{}, err
	}
	if !hmacEqualHex(expected, rec.CodeHash) {
		_, locked, err := st.MobileAuthBumpAttempt(ctx, tx, rec.ID, maxAttempts, nowEpoch)
		if err != nil {
			return MobileAuthVerifyResult{}, err
		}
		if locked {
			return MobileAuthVerifyResult{}, ErrTooManyAttempts
		}
		return MobileAuthVerifyResult{}, ErrTokenMismatch
	}
	if err := st.MobileAuthConsumeCode(ctx, tx, rec.ID, nowEpoch); err != nil {
		return MobileAuthVerifyResult{}, err
	}
	pair, err := IssueSession(ctx, st, tx, cfg, SessionParams{
		AccountID: resolved.AccountID, ApplicationID: resolved.ApplicationID,
		RealmID: resolved.RealmID, TenantID: resolved.TenantID, UserID: resolved.AccountID,
		ClientID: resolved.ClientID, IpAddress: params.IpAddress, UserAgent: params.UserAgent,
		AssuranceLevel: "aal1", ContextType: resolved.ContextType, AuthMethods: []string{"sms_otp"},
	}, now)
	if err != nil {
		return MobileAuthVerifyResult{}, err
	}
	expiresIn := int64(pair.ExpiresAt.Sub(now).Seconds())
	if expiresIn < 0 {
		expiresIn = 0
	}
	return MobileAuthVerifyResult{Context: resolved, Session: pair, ExpiresIn: expiresIn}, nil
}

func hmacEqualHex(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
