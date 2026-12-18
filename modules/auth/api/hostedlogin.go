package api

// Wave-3c hosted-login multi-context routes (plain net/http handlers,
// mounted explicitly like jwks.go so generated api.gen.go stays
// untouched).
//
// POST /v1/public/hosted-login/context
//   Resolves the login context for the request host and context_type
//   for the authenticated subject (Authorization: Bearer <session>).
// POST /v1/public/hosted-login/session
//   Resolves the context and issues a new session/refresh pair bound
//   to that context.
//
// Tenant discipline: the request body never accepts tenant/app/
// partner ids or keys. Unknown fields (including tenant_id,
// tenant_key, app_id, partner_id) are rejected. Tenant authority comes
// only from the exact host binding + live membership/client binding
// or an existing support grant for that resolved tenant.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const hostedLoginMaxBodyBytes = 64 << 10

// HostedLoginHTTPOptions wires ceremony secrets and the emergency
// break-glass policy into the hosted-login routes. Zero Emergency
// policy keeps emergency context disabled.
type HostedLoginHTTPOptions struct {
	Ceremony  ceremony.Config
	Emergency ceremony.HostedLoginEmergencyPolicy
}

type hostedLoginRequestBody struct {
	ContextType       string   `json:"context_type"`
	ClientID          string   `json:"client_id"`
	DelegationGrantID string   `json:"delegation_grant_id"`
	AssuranceLevel    string   `json:"assurance_level"`
	AuthMethods       []string `json:"auth_methods"`
}

type hostedLoginContextView struct {
	ContextType             string `json:"context_type"`
	RequestedContextType    string `json:"requested_context_type,omitempty"`
	Host                    string `json:"host"`
	DomainSource            string `json:"domain_source,omitempty"`
	ApplicationID           string `json:"application_id"`
	RealmID                 string `json:"realm_id"`
	AppSlug                 string `json:"app_slug,omitempty"`
	TenantID                string `json:"tenant_id,omitempty"`
	TenantSlug              string `json:"tenant_slug,omitempty"`
	MembershipID            string `json:"membership_id,omitempty"`
	ApplicationMembershipID string `json:"application_membership_id,omitempty"`
	PartnerID               string `json:"partner_id,omitempty"`
	PartnerSlug             string `json:"partner_slug,omitempty"`
	ClientID                string `json:"client_id,omitempty"`
	DelegationGrantID       string `json:"delegation_grant_id,omitempty"`
}

func hostedLoginContextViewFrom(ctx ceremony.HostedLoginContext) hostedLoginContextView {
	return hostedLoginContextView{
		ContextType:             ctx.ContextType,
		RequestedContextType:    ctx.RequestedContextType,
		Host:                    ctx.Host,
		DomainSource:            ctx.DomainSource,
		ApplicationID:           ctx.ApplicationID,
		RealmID:                 ctx.RealmID,
		AppSlug:                 ctx.AppSlug,
		TenantID:                ctx.TenantID,
		TenantSlug:              ctx.TenantSlug,
		MembershipID:            ctx.MembershipID,
		ApplicationMembershipID: ctx.ApplicationMembershipID,
		PartnerID:               ctx.PartnerID,
		PartnerSlug:             ctx.PartnerSlug,
		ClientID:                ctx.ClientID,
		DelegationGrantID:       ctx.DelegationGrantID,
	}
}

// MountHostedLogin registers the wave-3c hosted-login routes on mux.
func (h *Handler) MountHostedLogin(mux *http.ServeMux, opts HostedLoginHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	mux.HandleFunc("/v1/public/hosted-login/context", h.serveHostedLoginContext(opts))
	mux.HandleFunc("/v1/public/hosted-login/session", h.serveHostedLoginSession(opts))
}

func (h *Handler) serveHostedLoginContext(opts HostedLoginHTTPOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := hostedLoginDecodeRequestBody(r)
		if err != nil {
			hostedLoginWriteError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		ctx := r.Context()
		tx, err := h.store.Pool().Begin(ctx)
		if err != nil {
			hostedLoginWriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		committed := false
		defer func() {
			if !committed {
				_ = tx.Rollback(ctx)
			}
		}()
		accountID, status, code := h.hostedLoginAccount(ctx, tx, opts.Ceremony, r)
		if status != 0 {
			hostedLoginWriteError(w, status, code)
			return
		}
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, h.store, tx, ceremony.HostedLoginParams{
			Host: hostedLoginRequestHost(r), AccountID: accountID,
			RequestedContext: body.ContextType, ClientID: body.ClientID,
			DelegationGrantID: body.DelegationGrantID,
		}, ceremony.HostedLoginOptions{Emergency: opts.Emergency}, time.Now().UTC())
		if err != nil {
			status, code := hostedLoginErrorStatus(err)
			hostedLoginWriteError(w, status, code)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			hostedLoginWriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		committed = true
		w.Header().Set("cache-control", "no-store")
		writeJSON(w, map[string]any{"context": hostedLoginContextViewFrom(resolved)})
	}
}

func (h *Handler) serveHostedLoginSession(opts HostedLoginHTTPOptions) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		body, err := hostedLoginDecodeRequestBody(r)
		if err != nil {
			hostedLoginWriteError(w, http.StatusBadRequest, "invalid_request")
			return
		}
		ctx := r.Context()
		now := time.Now().UTC()
		tx, err := h.store.Pool().Begin(ctx)
		if err != nil {
			hostedLoginWriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		committed := false
		defer func() {
			if !committed {
				_ = tx.Rollback(ctx)
			}
		}()
		accountID, status, code := h.hostedLoginAccount(ctx, tx, opts.Ceremony, r)
		if status != 0 {
			hostedLoginWriteError(w, status, code)
			return
		}
		params := ceremony.HostedLoginParams{
			Host: hostedLoginRequestHost(r), AccountID: accountID,
			RequestedContext: body.ContextType, ClientID: body.ClientID,
			DelegationGrantID: body.DelegationGrantID,
			AssuranceLevel:    body.AssuranceLevel, AuthMethods: body.AuthMethods,
			IPAddress: hostedLoginRemoteIP(r), UserAgent: r.UserAgent(),
		}
		resolved, err := ceremony.ResolveHostedLoginContext(ctx, h.store, tx, params,
			ceremony.HostedLoginOptions{Emergency: opts.Emergency}, now)
		if err != nil {
			status, code := hostedLoginErrorStatus(err)
			hostedLoginWriteError(w, status, code)
			return
		}
		issued, err := ceremony.IssueHostedLoginSession(ctx, h.store, tx, opts.Ceremony, resolved, params,
			ceremony.HostedLoginOptions{Emergency: opts.Emergency}, now)
		if err != nil {
			status, code := hostedLoginErrorStatus(err)
			hostedLoginWriteError(w, status, code)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			hostedLoginWriteError(w, http.StatusInternalServerError, "internal_error")
			return
		}
		committed = true
		w.Header().Set("cache-control", "no-store")
		writeJSON(w, map[string]any{
			"status":                   "authenticated",
			"context":                  hostedLoginContextViewFrom(issued.Context),
			"session_token":            issued.Pair.SessionToken,
			"refresh_token":            issued.Pair.RefreshToken,
			"expires_at":               issued.Pair.ExpiresAt.UTC().Format(time.RFC3339),
			"assurance_level":          issued.AssuranceLevel,
			"auth_methods":             issued.AuthMethods,
			"delegated_session_linked": issued.DelegatedSessionLinked,
			"emergency_audit_recorded": issued.EmergencyAuditRecorded,
		})
	}
}

// hostedLoginAccount authenticates the caller by validating the bearer
// session token (the carried wave-2 session authority). The account ID
// comes from that validated session, never from the request body.
func (h *Handler) hostedLoginAccount(ctx context.Context, tx pgx.Tx, cfg ceremony.Config, r *http.Request) (string, int, string) {
	raw := hostedLoginBearerToken(r)
	if raw == "" {
		return "", http.StatusUnauthorized, "unauthorized"
	}
	sess, err := ceremony.ValidateSessionToken(ctx, h.store, tx, cfg, raw, time.Now().UTC())
	if err != nil {
		status, code := hostedLoginErrorStatus(err)
		return "", status, code
	}
	if sess == nil || strings.TrimSpace(sess.AccountID) == "" {
		return "", http.StatusUnauthorized, "unauthorized"
	}
	return strings.TrimSpace(sess.AccountID), 0, ""
}

func hostedLoginDecodeRequestBody(r *http.Request) (hostedLoginRequestBody, error) {
	var body hostedLoginRequestBody
	if r.Body == nil {
		return body, nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, hostedLoginMaxBodyBytes+1))
	if err != nil {
		return hostedLoginRequestBody{}, err
	}
	if len(raw) > hostedLoginMaxBodyBytes {
		return hostedLoginRequestBody{}, errors.New("request body too large")
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return body, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		return hostedLoginRequestBody{}, err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return hostedLoginRequestBody{}, errors.New("unexpected trailing JSON")
	}
	return body, nil
}

func hostedLoginBearerToken(r *http.Request) string {
	header := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(header) <= len("Bearer ") || !strings.EqualFold(header[:len("Bearer ")], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(header[len("Bearer "):])
}

func hostedLoginRequestHost(r *http.Request) string {
	raw := strings.TrimSpace(r.Header.Get("X-PebbleMonk-Request-Host"))
	if raw == "" {
		if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" {
			if parsed, err := url.Parse(origin); err == nil {
				raw = parsed.Hostname()
			}
		}
	}
	if raw == "" {
		raw = r.Host
	}
	if strings.Contains(raw, "://") {
		if parsed, err := url.Parse(raw); err == nil {
			raw = parsed.Hostname()
		}
	} else if host, _, err := net.SplitHostPort(raw); err == nil {
		raw = host
	}
	raw = strings.TrimPrefix(strings.TrimSuffix(strings.TrimSpace(raw), "]"), "[")
	return strings.ToLower(raw)
}

func hostedLoginRemoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}

func hostedLoginErrorStatus(err error) (int, string) {
	switch {
	case errors.Is(err, ceremony.ErrHostedLoginHostUnknown):
		return http.StatusNotFound, "host_not_found"
	case errors.Is(err, ceremony.ErrHostedLoginHostAmbiguous):
		return http.StatusConflict, "host_ambiguous"
	case errors.Is(err, ceremony.ErrHostedLoginContextInvalid):
		return http.StatusBadRequest, "invalid_context_type"
	case errors.Is(err, ceremony.ErrHostedLoginInvalidAssurance):
		return http.StatusBadRequest, "invalid_assurance_level"
	case errors.Is(err, ceremony.ErrHostedLoginClientInvalid):
		return http.StatusBadRequest, "invalid_client"
	case errors.Is(err, ceremony.ErrHostedLoginEmergencyDisabled):
		return http.StatusForbidden, "emergency_disabled"
	case errors.Is(err, ceremony.ErrHostedLoginEmergencyDenied):
		return http.StatusForbidden, "emergency_denied"
	case errors.Is(err, ceremony.ErrHostedLoginGrantRequired):
		return http.StatusForbidden, "delegation_grant_required"
	case errors.Is(err, ceremony.ErrHostedLoginGrantInvalid):
		return http.StatusForbidden, "delegation_grant_invalid"
	case errors.Is(err, ceremony.ErrHostedLoginTenantRequired):
		return http.StatusForbidden, "tenant_not_resolved"
	case errors.Is(err, ceremony.ErrHostedLoginTenantBindingMismatch):
		return http.StatusForbidden, "tenant_binding_mismatch"
	case errors.Is(err, ceremony.ErrHostedLoginApplicationMembershipRequired):
		return http.StatusForbidden, "application_membership_required"
	case errors.Is(err, ceremony.ErrHostedLoginMembershipRequired):
		return http.StatusForbidden, "tenant_membership_required"
	case errors.Is(err, ceremony.ErrHostedLoginPartnerUnavailable):
		return http.StatusForbidden, "partner_unavailable"
	case errors.Is(err, ceremony.ErrHostedLoginPartnerMembershipRequired):
		return http.StatusForbidden, "partner_membership_required"
	case errors.Is(err, ceremony.ErrHostedLoginPlatformMembershipRequired):
		return http.StatusForbidden, "platform_membership_required"
	case errors.Is(err, ceremony.ErrTokenUnknown), errors.Is(err, ceremony.ErrTokenExpired),
		errors.Is(err, ceremony.ErrTokenConsumed), errors.Is(err, ceremony.ErrSessionRevoked):
		return http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, ceremony.ErrMisconfigured):
		return http.StatusInternalServerError, "auth_not_configured"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}

func hostedLoginWriteError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("cache-control", "no-store")
	w.WriteHeader(status)
	writeJSON(w, map[string]any{"error": code})
}
