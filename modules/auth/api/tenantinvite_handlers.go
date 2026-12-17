package api

// Pilot tenant-invite HTTP routes mounted explicitly via MountTenantInvite.
// Tenant authority for create/list/revoke comes only from authenticated token
// claims; acceptance is authenticated by subject plus the hashed single-use
// token. Payload/query tenant selectors are rejected by strict parsing.

import (
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type TenantInviteHTTPOptions struct {
	Ceremony      ceremony.Config
	InviteBaseURL string
	Issuer        string
	Now           func() time.Time
	Audit         ceremony.TenantInviteAuditHook
}

type tenantInviteHTTP struct {
	svc *ceremony.TenantInviteService
}

// MountTenantInvite registers tenant invitation routes on mux.
func (h *Handler) MountTenantInvite(mux *http.ServeMux, opts TenantInviteHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svcOpts := []ceremony.TenantInviteOption{}
	base := strings.TrimSpace(opts.InviteBaseURL)
	if base == "" {
		base = strings.TrimSpace(opts.Issuer)
	}
	if base != "" {
		svcOpts = append(svcOpts, ceremony.WithTenantInviteBaseURL(base))
	}
	if opts.Now != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantInviteClock(opts.Now))
	}
	if opts.Audit != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantInviteAuditHook(opts.Audit))
	}
	svc, err := ceremony.NewTenantInviteService(h.store, opts.Ceremony, svcOpts...)
	if err != nil {
		return
	}
	ti := &tenantInviteHTTP{svc: svc}
	mux.HandleFunc("/v1/tenant-invites", requireRoutePermissionByMethod(
		PermissionTenantInviteRead, PermissionTenantInviteManage, ti.invitesRoot))
	mux.HandleFunc("/v1/tenant-invites/", requireRoutePermission(
		PermissionTenantInviteManage, ti.invitesSubroute))
}

type tenantInviteCreateBody struct {
	Email          string `json:"email"`
	Name           string `json:"name"`
	Role           string `json:"role"`
	Reason         string `json:"reason"`
	ExpiresInHours int    `json:"expires_in_hours"`
}

type tenantInviteAcceptBody struct {
	Token string `json:"token"`
}

type tenantInviteRevokeBody struct {
	Reason string `json:"reason"`
}

func tenantInviteJSON(invite ceremony.TenantInvite) map[string]any {
	out := map[string]any{
		"id": invite.ID, "tenant_id": invite.TenantID, "email": invite.Email,
		"role": invite.Role, "status": invite.Status,
		"invited_by": invite.InvitedBy,
		"expires_at": invite.ExpiresAt.UTC().Format(time.RFC3339),
		"created_at": invite.CreatedAt.UTC().Format(time.RFC3339),
	}
	if invite.Name != "" {
		out["name"] = invite.Name
	}
	if invite.AcceptedBy != "" {
		out["accepted_by"] = invite.AcceptedBy
	}
	if invite.AcceptedAt != nil {
		out["accepted_at"] = invite.AcceptedAt.UTC().Format(time.RFC3339)
	}
	if invite.RevokedAt != nil {
		out["revoked_at"] = invite.RevokedAt.UTC().Format(time.RFC3339)
	}
	if invite.RevokedReason != "" {
		out["revoked_reason"] = invite.RevokedReason
	}
	if invite.Token != "" {
		out["token"] = invite.Token
	}
	if invite.InviteURL != "" {
		out["invite_url"] = invite.InviteURL
	}
	return out
}

func (ti *tenantInviteHTTP) invitesRoot(w http.ResponseWriter, r *http.Request) {
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := ti.svc.List(r.Context())
		if err != nil {
			tmServiceError(w, err)
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, tenantInviteJSON(row))
		}
		tmWriteJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var body tenantInviteCreateBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := ti.svc.Create(r.Context(), ceremony.TenantInviteCreateRequest{
			Email: body.Email, Name: body.Name, Role: body.Role, Reason: body.Reason,
			ExpiresInHours: body.ExpiresInHours, IdempotencyKey: r.Header.Get("Idempotency-Key"),
		})
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusCreated, tenantInviteJSON(invite))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (ti *tenantInviteHTTP) invitesSubroute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/tenant-invites/")
	if rest == "accept" {
		var body tenantInviteAcceptBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		result, err := ti.svc.Accept(r.Context(), body.Token)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, map[string]any{
			"status": result.Status, "next_action": result.NextAction,
			"tenant_id": result.TenantID, "account_id": result.AccountID,
			"membership": tenantMemberJSON(result.Membership),
		})
		return
	}
	if strings.HasSuffix(rest, "/revoke") {
		inviteID := strings.TrimSuffix(rest, "/revoke")
		if inviteID == "" || strings.Contains(inviteID, "/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body tenantInviteRevokeBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := ti.svc.Revoke(r.Context(), inviteID, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, tenantInviteJSON(invite))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}
