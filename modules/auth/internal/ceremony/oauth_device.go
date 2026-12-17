package ceremony

// OAuth2 device authorization grant (RFC 8628) on the pilot stores:
// device/user codes are stored as legacy-compatible SHA-256 hashes,
// polling enforces the per-record interval with slow_down incrementing
// it, approval/denial is tenant- and realm-bound to token context, and
// an approved device code issues wave-2 session+refresh tokens exactly
// like the authorization-code exchange.

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/store"
)

const (
	defaultDeviceTTL      = 10 * time.Minute
	defaultDeviceInterval = 5 * time.Second
)

// DeviceCodeParams carries the device authorization request plus
// optional trusted token-context tenant and lifetime overrides.
type DeviceCodeParams struct {
	ClientID     string
	ClientSecret string
	Scope        string
	Audience     string
	TenantID     string // token-context tenant if present
	Issuer       string
	TTL          time.Duration
	Interval     time.Duration
}

// DeviceCodeResult is the device authorization response.
type DeviceCodeResult struct {
	DeviceCode              string
	UserCode                string
	VerificationURI         string
	VerificationURIComplete string
	ExpiresIn               int
	Interval                int
}

// StartDeviceAuthorization creates a pending device code for a client.
func StartDeviceAuthorization(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params DeviceCodeParams, now time.Time) (DeviceCodeResult, error) {
	cfg = cfg.withDefaults()
	if err := GuardOAuthTx(tx); err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(params.ClientID) == "" {
		return DeviceCodeResult{}, oauthErr("invalid_request", "client_id is required")
	}
	clientRec, err := LookupOAuthClient(ctx, st, tx, params.ClientID)
	if err != nil {
		return DeviceCodeResult{}, err
	}
	if err := AuthenticateOAuthClient(ctx, st, tx, clientRec, params.ClientSecret, now); err != nil {
		return DeviceCodeResult{}, err
	}
	scope, err := ClientScopeForRequest(ctx, st, tx, clientRec, params.Scope)
	if err != nil {
		return DeviceCodeResult{}, err
	}
	audience, err := ResolveAudience(ctx, st, tx, clientRec, params.Audience, true)
	if err != nil {
		return DeviceCodeResult{}, err
	}
	app, err := st.LookupOAuthApplication(ctx, tx, clientRec.ApplicationID)
	if err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", "application lookup failed")
	}
	if app == nil || !strings.EqualFold(app.Status, "active") ||
		(app.RealmStatus != "" && !strings.EqualFold(app.RealmStatus, "active")) {
		return DeviceCodeResult{}, oauthErr("unauthorized_client", "client application is not active")
	}
	tenantID := strings.TrimSpace(params.TenantID)
	if tenantID != "" {
		tenantRec, err := st.LookupOAuthTenant(ctx, tx, tenantID)
		if err != nil {
			return DeviceCodeResult{}, oauthErr("server_error", "tenant lookup failed")
		}
		if tenantRec == nil || !tenantRec.Active || tenantRec.Deleted || tenantRec.AppID != app.ID {
			return DeviceCodeResult{}, oauthErr("access_denied", "tenant context is unavailable")
		}
	} else {
		resolved, err := st.ResolveDeviceTenant(ctx, tx, clientRec.ID, app.ID, now)
		if err != nil {
			if errors.Is(err, pgx.ErrTooManyRows) {
				return DeviceCodeResult{}, oauthErr("access_denied", "device authorization tenant is ambiguous")
			}
			if errors.Is(err, pgx.ErrNoRows) {
				return DeviceCodeResult{}, oauthErr("access_denied", "device authorization tenant is missing")
			}
			return DeviceCodeResult{}, oauthErr("server_error", "device tenant lookup failed")
		}
		tenantID = resolved
	}
	ttl := params.TTL
	if ttl <= 0 {
		ttl = cfg.DeviceTTL
	}
	if ttl <= 0 {
		ttl = defaultDeviceTTL
	}
	interval := params.Interval
	if interval <= 0 {
		interval = cfg.DeviceInterval
	}
	if interval <= 0 {
		interval = defaultDeviceInterval
	}
	intervalSec := int(interval.Seconds())
	if intervalSec <= 0 {
		intervalSec = 1
	}
	deviceRaw, err := randomHexToken(32)
	if err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", "generate device code")
	}
	userCode, err := randomUserCode()
	if err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", "generate user code")
	}
	id, err := newV7(now)
	if err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", "generate device code id")
	}
	expiresAt := now.Add(ttl)
	if err := st.InsertOAuthDeviceCode(ctx, tx, store.OAuthDeviceCode{
		ID: id, TenantID: tenantID, ClientID: clientRec.ID,
		DeviceHash: HashOAuthToken(deviceRaw),
		UserCode:   ParseDeviceUserCodeHash(userCode),
		Scope:      scope, Audience: audience, IntervalSec: intervalSec,
		ExpiresAt: expiresAt, Status: "pending", Now: now,
	}); err != nil {
		return DeviceCodeResult{}, oauthErr("server_error", "store device code")
	}
	verificationURI := strings.TrimRight(strings.TrimSpace(params.Issuer), "/") + "/oauth/device/activate"
	return DeviceCodeResult{
		DeviceCode:              deviceRaw,
		UserCode:                userCode,
		VerificationURI:         verificationURI,
		VerificationURIComplete: verificationURI + "?user_code=" + url.QueryEscape(userCode),
		ExpiresIn:               int(ttl.Seconds()),
		Interval:                intervalSec,
	}, nil
}

// DeviceActivateParams carries a device approval/denial request plus
// trusted token-context identity (never client-supplied selectors).
type DeviceActivateParams struct {
	UserCode  string
	Action    string
	AccountID string
	RealmID   string
	TenantID  string
}

// DeviceActivateResult reports the resulting device code status.
type DeviceActivateResult struct {
	Status string
}

// ActivateDeviceCode approves or denies a pending device code for the
// authenticated token-context user. Tenant membership and realm must
// match the device code's client application (fail closed).
func ActivateDeviceCode(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, params DeviceActivateParams, now time.Time) (DeviceActivateResult, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", err.Error())
	}
	userCode := strings.ToUpper(strings.TrimSpace(params.UserCode))
	action := strings.ToLower(strings.TrimSpace(params.Action))
	if action == "" {
		action = "approve"
	}
	if userCode == "" {
		return DeviceActivateResult{}, oauthErr("invalid_request", "user_code is required")
	}
	if action != "approve" && action != "deny" {
		return DeviceActivateResult{}, oauthErr("invalid_request", "action must be approve or deny")
	}
	accountID := strings.TrimSpace(params.AccountID)
	if accountID == "" {
		return DeviceActivateResult{}, oauthErr("invalid_token", "authenticated user is required")
	}
	record, err := st.LookupOAuthDeviceCodeByUserCodeHash(ctx, tx, HashOAuthToken(userCode), true)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "device code lookup failed")
	}
	if record == nil {
		return DeviceActivateResult{}, oauthErr("invalid_request", "invalid user_code")
	}
	if strings.TrimSpace(params.TenantID) != "" && strings.TrimSpace(params.TenantID) != record.TenantID {
		return DeviceActivateResult{}, oauthErr("access_denied", "device code tenant context mismatch")
	}
	tenantRec, err := st.LookupOAuthTenant(ctx, tx, record.TenantID)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "tenant lookup failed")
	}
	if tenantRec == nil || !tenantRec.Active || tenantRec.Deleted {
		return DeviceActivateResult{}, oauthErr("access_denied", "device code tenant is unavailable")
	}
	membership, err := st.LookupActiveTenantMembershipID(ctx, tx, record.TenantID, accountID, now)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "tenant membership lookup failed")
	}
	if membership == "" {
		return DeviceActivateResult{}, oauthErr("access_denied", "active tenant membership is required")
	}
	clientRec, err := st.LookupOAuthClientByID(ctx, tx, record.ClientID)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "device client lookup failed")
	}
	if clientRec == nil {
		return DeviceActivateResult{}, oauthErr("access_denied", "device client is unavailable")
	}
	app, err := st.LookupOAuthApplication(ctx, tx, clientRec.ApplicationID)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "application lookup failed")
	}
	if app == nil || !strings.EqualFold(app.Status, "active") {
		return DeviceActivateResult{}, oauthErr("access_denied", "device application is unavailable")
	}
	if app.RealmStatus != "" && !strings.EqualFold(app.RealmStatus, "active") {
		return DeviceActivateResult{}, oauthErr("access_denied", "device realm is unavailable")
	}
	if params.RealmID != "" && params.RealmID != app.RealmID {
		return DeviceActivateResult{}, oauthErr("access_denied", "device approval belongs to a different identity realm")
	}
	accountRealm, err := st.LookupAccountRealmID(ctx, tx, accountID)
	if err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "account realm lookup failed")
	}
	if accountRealm == "" || accountRealm != app.RealmID {
		return DeviceActivateResult{}, oauthErr("access_denied", "device approval belongs to a different identity realm")
	}
	if record.ExpiresAt.Before(now) {
		if record.Status != "expired" {
			if err := st.UpdateOAuthDeviceCodeStatus(ctx, tx, record.ID, "expired", nil, nil, "", now); err != nil {
				return DeviceActivateResult{}, oauthErr("server_error", "expire device code")
			}
		}
		return DeviceActivateResult{}, oauthErr("expired_token", "device code expired")
	}
	if record.Status == "approved" || record.Status == "denied" {
		return DeviceActivateResult{Status: record.Status}, nil
	}
	if action == "deny" {
		deniedAt := now
		if err := st.UpdateOAuthDeviceCodeStatus(ctx, tx, record.ID, "denied", nil, &deniedAt, "", now); err != nil {
			return DeviceActivateResult{}, oauthErr("server_error", "deny device code")
		}
		return DeviceActivateResult{Status: "denied"}, nil
	}
	approvedAt := now
	if err := st.UpdateOAuthDeviceCodeStatus(ctx, tx, record.ID, "approved", &approvedAt, nil, accountID, now); err != nil {
		return DeviceActivateResult{}, oauthErr("server_error", "approve device code")
	}
	return DeviceActivateResult{Status: "approved"}, nil
}

// DeviceCodeGrant is the token endpoint grant for an approved device
// code. Pending codes enforce the record polling interval with
// slow_down incrementing it by one second per violation; expiry,
// denial, client mismatch, and current client scope narrowing all fail
// closed.
func DeviceCodeGrant(ctx context.Context, st *store.Store, tx pgx.Tx, cfg Config, req OAuthTokenRequest, now time.Time) (OAuthTokenResponse, error) {
	if err := GuardOAuthTx(tx); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", err.Error())
	}
	if strings.TrimSpace(req.DeviceCode) == "" || strings.TrimSpace(req.ClientID) == "" {
		return OAuthTokenResponse{}, oauthErr("invalid_request", "device_code and client_id are required")
	}
	clientRec, err := LookupOAuthClient(ctx, st, tx, req.ClientID)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	if err := AuthenticateOAuthClient(ctx, st, tx, clientRec, req.ClientSecret, now); err != nil {
		return OAuthTokenResponse{}, err
	}
	record, err := st.LookupOAuthDeviceCodeByHash(ctx, tx, HashOAuthToken(req.DeviceCode), true)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "device code lookup failed")
	}
	if record == nil {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "invalid device_code")
	}
	if record.ClientID != clientRec.ID {
		return OAuthTokenResponse{}, oauthErr("invalid_grant", "device_code mismatch")
	}
	if record.ExpiresAt.Before(now) {
		if record.Status != "expired" {
			if err := st.UpdateOAuthDeviceCodeStatus(ctx, tx, record.ID, "expired", nil, nil, "", now); err != nil {
				return OAuthTokenResponse{}, oauthErr("server_error", "expire device code")
			}
		}
		return OAuthTokenResponse{}, oauthErr("expired_token", "device_code expired")
	}
	if record.Status == "denied" || record.DeniedAt != nil {
		return OAuthTokenResponse{}, oauthErr("access_denied", "device_code denied")
	}
	interval := record.IntervalSec
	if interval <= 0 {
		interval = 5
	}
	if record.ApprovedAt == nil || record.UserID == "" {
		if record.LastPolledAt != nil && now.Sub(*record.LastPolledAt) < time.Duration(interval)*time.Second {
			newInterval := interval + 1
			if err := st.UpdateOAuthDeviceCodePoll(ctx, tx, record.ID, newInterval, now, now); err != nil {
				return OAuthTokenResponse{}, oauthErr("server_error", "persist device poll")
			}
			return OAuthTokenResponse{}, oauthErr("slow_down", "slow down")
		}
		if err := st.UpdateOAuthDeviceCodePoll(ctx, tx, record.ID, interval, now, now); err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "persist device poll")
		}
		return OAuthTokenResponse{}, oauthErr("authorization_pending", "authorization pending")
	}
	if err := st.UpdateOAuthDeviceCodePoll(ctx, tx, record.ID, interval, now, now); err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "persist device poll")
	}
	scope, err := ClientScopeForRequest(ctx, st, tx, clientRec, record.Scope)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	app, err := st.LookupOAuthApplication(ctx, tx, clientRec.ApplicationID)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "application lookup failed")
	}
	if app == nil || !strings.EqualFold(app.Status, "active") ||
		(app.RealmStatus != "" && !strings.EqualFold(app.RealmStatus, "active")) {
		return OAuthTokenResponse{}, oauthErr("unauthorized_client", "client application is not active")
	}
	tenantID := record.TenantID
	contextType := "tenant"
	membershipID, err := st.LookupActiveTenantMembershipID(ctx, tx, tenantID, record.UserID, now)
	if err != nil {
		return OAuthTokenResponse{}, oauthErr("server_error", "tenant membership lookup failed")
	}
	if membershipID == "" {
		contextType = "app"
		tenantID = ""
	}
	if contextType == "app" {
		appMembership, err := st.LookupActiveApplicationMembershipID(ctx, tx, app.ID, record.UserID, now)
		if err != nil {
			return OAuthTokenResponse{}, oauthErr("server_error", "application membership lookup failed")
		}
		if appMembership == "" {
			return OAuthTokenResponse{}, oauthErr("invalid_grant", "device authorization subject context is invalid")
		}
	}
	resp, err := issueOAuthSession(ctx, st, tx, cfg, clientRec, SessionParams{
		AccountID: record.UserID, ApplicationID: app.ID, RealmID: app.RealmID,
		TenantID: tenantID, UserID: record.UserID, ClientID: clientRec.ID,
		ContextType: contextType, AssuranceLevel: "aal1", AuthMethods: []string{"device_code"},
	}, scope, record.Audience, now)
	if err != nil {
		return OAuthTokenResponse{}, err
	}
	return resp, nil
}
