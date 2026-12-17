package api

// Pilot platform-administration HTTP routes mounted explicitly via
// MountPlatformAdmin. Privileged reads/mutations require an authenticated
// principal whose claims carry platform_admin AND whose account holds a live
// platform_memberships row with the schema-valid 'user' principal type.
// Acceptance only requires an authenticated subject with the matching verified
// email identifier. Payload/query authority selectors are rejected.

import (
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

type PlatformAdminHTTPOptions struct {
	Ceremony      ceremony.Config
	InviteBaseURL string
	Issuer        string
	Now           func() time.Time
	Audit         ceremony.PlatformAdminAuditHook
}

type platformAdminHTTP struct {
	svc *ceremony.PlatformAdminService
}

// MountPlatformAdmin registers platform administrator invite and membership
// routes on mux.
func (h *Handler) MountPlatformAdmin(mux *http.ServeMux, opts PlatformAdminHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svcOpts := []ceremony.PlatformAdminOption{}
	base := strings.TrimSpace(opts.InviteBaseURL)
	if base == "" {
		base = strings.TrimSpace(opts.Issuer)
	}
	if base != "" {
		svcOpts = append(svcOpts, ceremony.WithPlatformAdminInviteBaseURL(base))
	}
	if opts.Now != nil {
		svcOpts = append(svcOpts, ceremony.WithPlatformAdminClock(opts.Now))
	}
	if opts.Audit != nil {
		svcOpts = append(svcOpts, ceremony.WithPlatformAdminAuditHook(opts.Audit))
	}
	svc, err := ceremony.NewPlatformAdminService(h.store, opts.Ceremony, svcOpts...)
	if err != nil {
		return
	}
	pa := &platformAdminHTTP{svc: svc}
	mux.HandleFunc("/v1/platform-admin-invites", requireRoutePermissionByMethod(
		PermissionPlatformAdminRead, PermissionPlatformAdminManage, pa.invitesRoot))
	mux.HandleFunc("/v1/platform-admin-invites/", requireRoutePermission(
		PermissionPlatformAdminManage, pa.invitesSubroute))
	mux.HandleFunc("/v1/platform-admins", requireRoutePermission(
		PermissionPlatformAdminRead, pa.adminsRoot))
	mux.HandleFunc("/v1/platform-admins/", requireRoutePermission(
		PermissionPlatformAdminManage, pa.adminsSubroute))
}

type platformAdminCreateInviteBody struct {
	Email          string `json:"email"`
	ExpiresInHours int    `json:"expires_in_hours"`
}

type platformAdminAcceptInviteBody struct {
	Token string `json:"token"`
}

type platformAdminRevokeBody struct {
	Reason string `json:"reason"`
}

func platformAdminPrincipalFromRequest(r *http.Request) (ceremony.PlatformAdminPrincipal, string, bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil || strings.TrimSpace(claims.Subject) == "" {
		return ceremony.PlatformAdminPrincipal{}, "", false
	}
	subject := strings.TrimSpace(claims.Subject)
	return ceremony.PlatformAdminPrincipal{
		UserID: subject, PlatformAdmin: claims.PlatformAdmin,
	}, subject, true
}

func platformAdminInviteJSON(invite ceremony.PlatformAdminInvite) map[string]any {
	out := map[string]any{
		"id": invite.ID, "email": invite.Email, "status": invite.Status,
		"invited_by": invite.InvitedBy,
		"expires_at": invite.ExpiresAt.UTC().Format(time.RFC3339),
		"created_at": invite.CreatedAt.UTC().Format(time.RFC3339),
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

func platformAdminMembershipJSON(m ceremony.PlatformAdminMembership) map[string]any {
	out := map[string]any{
		"id": m.ID, "principal_type": m.PrincipalType, "principal_id": m.PrincipalID,
		"email": m.Email, "status": m.Status,
		"created_at": m.CreatedAt.UTC().Format(time.RFC3339),
	}
	if m.ActivatedAt != nil {
		out["activated_at"] = m.ActivatedAt.UTC().Format(time.RFC3339)
	}
	if m.RevokedAt != nil {
		out["revoked_at"] = m.RevokedAt.UTC().Format(time.RFC3339)
	}
	if m.RevokedReason != "" {
		out["revoked_reason"] = m.RevokedReason
	}
	return out
}

func (pa *platformAdminHTTP) invitesRoot(w http.ResponseWriter, r *http.Request) {
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	switch r.Method {
	case http.MethodGet:
		principal, _, ok := platformAdminPrincipalFromRequest(r)
		if !ok {
			tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		rows, err := pa.svc.ListInvites(r.Context(), principal)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, platformAdminInviteJSON(row))
		}
		tmWriteJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		principal, _, ok := platformAdminPrincipalFromRequest(r)
		if !ok {
			tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		var body platformAdminCreateInviteBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := pa.svc.CreateInvite(r.Context(), principal, ceremony.PlatformAdminInviteCreateRequest{
			Email: body.Email, ExpiresInHours: body.ExpiresInHours,
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
		})
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusCreated, platformAdminInviteJSON(invite))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (pa *platformAdminHTTP) invitesSubroute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/platform-admin-invites/")
	if rest == "accept" {
		principal, subject, ok := platformAdminPrincipalFromRequest(r)
		if !ok {
			tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		_ = principal
		var body platformAdminAcceptInviteBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		membership, err := pa.svc.AcceptInvite(r.Context(), subject, body.Token)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, platformAdminMembershipJSON(membership))
		return
	}
	if strings.HasSuffix(rest, "/revoke") {
		inviteID := strings.TrimSuffix(rest, "/revoke")
		if inviteID == "" || strings.Contains(inviteID, "/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		principal, _, ok := platformAdminPrincipalFromRequest(r)
		if !ok {
			tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		var body platformAdminRevokeBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := pa.svc.RevokeInvite(r.Context(), principal, inviteID, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, platformAdminInviteJSON(invite))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (pa *platformAdminHTTP) adminsRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, _, ok := platformAdminPrincipalFromRequest(r)
	if !ok {
		tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	rows, err := pa.svc.List(r.Context(), principal)
	if err != nil {
		tmServiceError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, platformAdminMembershipJSON(row))
	}
	tmWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (pa *platformAdminHTTP) adminsSubroute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/platform-admins/")
	rest = strings.TrimPrefix(rest, "/")
	if !strings.HasSuffix(rest, "/revoke") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	membershipID := strings.TrimSuffix(rest, "/revoke")
	if membershipID == "" || strings.Contains(membershipID, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, _, ok := platformAdminPrincipalFromRequest(r)
	if !ok {
		tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	var body platformAdminRevokeBody
	if err := tmDecodeJSON(r, &body); err != nil {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	membership, err := pa.svc.RevokeMembership(r.Context(), principal, membershipID, body.Reason)
	if err != nil {
		tmServiceError(w, err)
		return
	}
	tmWriteJSON(w, http.StatusOK, platformAdminMembershipJSON(membership))
}
