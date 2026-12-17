package api

// Wave-5 partner administration routes: partner admin invites (create,
// accept, revoke), membership revocation, and scoped partner/invite reads.
// Handlers are plain net/http funcs mounted via MountPartnerAdmin.
//
// Authority discipline: the acting principal comes only from authenticated
// httpx claims in request context (subject, tenant/app, platform_admin,
// partner_admin, partner_id); partner scope is verified against active
// partner_memberships rows. Payload tenant_id/partner_id fields are
// rejected by strict JSON decoding. Platform admins target a partner via
// the resource path POST /v1/partners/{partner_id}/admin-invites.

import (
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// PartnerAdminHTTPOptions configures the mounted partner admin routes.
type PartnerAdminHTTPOptions struct {
	Ceremony      ceremony.Config
	InviteBaseURL string
	Now           func() time.Time
	Audit         ceremony.PartnerLifecycleAuditHook
}

type partnerAdminHTTP struct {
	svc *ceremony.PartnerAdminService
}

// MountPartnerAdmin registers the partner admin routes on mux.
func (h *Handler) MountPartnerAdmin(mux *http.ServeMux, opts PartnerAdminHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svcOpts := []ceremony.PartnerAdminOption{}
	if opts.InviteBaseURL != "" {
		svcOpts = append(svcOpts, ceremony.WithPartnerAdminInviteBaseURL(opts.InviteBaseURL))
	}
	if opts.Now != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerAdminClock(opts.Now))
	}
	if opts.Audit != nil {
		svcOpts = append(svcOpts, ceremony.WithPartnerAdminAuditHook(opts.Audit))
	}
	svc, err := ceremony.NewPartnerAdminService(h.store, opts.Ceremony, svcOpts...)
	if err != nil {
		return
	}
	pa := &partnerAdminHTTP{svc: svc}
	mux.HandleFunc("/v1/partners", requireRoutePermissionByMethod(
		PermissionPartnerAdminRead, PermissionPartnerAdminManage, pa.listPartners))
	mux.HandleFunc("/v1/partners/", requireRoutePermission(
		PermissionPartnerAdminManage, pa.partnerSubroute))
	mux.HandleFunc("/v1/partner-admin-invites", requireRoutePermissionByMethod(
		PermissionPartnerAdminRead, PermissionPartnerAdminManage, pa.invitesRoot))
	mux.HandleFunc("/v1/partner-admin-invites/", requireRoutePermission(
		PermissionPartnerAdminManage, pa.invitesSubroute))
	mux.HandleFunc("/v1/partner-admins/", requireRoutePermission(
		PermissionPartnerAdminManage, pa.adminsSubroute))
}

type partnerAdminCreateInviteBody struct {
	Email          string `json:"email"`
	Role           string `json:"role"`
	ExpiresInHours int    `json:"expires_in_hours"`
}

type partnerAdminRevokeBody struct {
	Reason string `json:"reason"`
}

type partnerAdminAcceptBody struct {
	Token string `json:"token"`
}

func partnerPrincipalFromRequest(r *http.Request) (ceremony.PartnerAdminPrincipal, bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return ceremony.PartnerAdminPrincipal{}, false
	}
	subject := strings.TrimSpace(claims.Subject)
	if subject == "" {
		return ceremony.PartnerAdminPrincipal{}, false
	}
	tenantID := strings.TrimSpace(claims.TenantID)
	if tenantID == "" {
		tenantID = strings.TrimSpace(claims.AppID)
	}
	return ceremony.PartnerAdminPrincipal{
		UserID: subject, TenantID: tenantID, ApplicationID: strings.TrimSpace(claims.AppID),
		PlatformAdmin: claims.PlatformAdmin, PartnerAdmin: claims.PartnerAdmin,
		PartnerID: strings.TrimSpace(claims.PartnerID),
	}, true
}

func (pa *partnerAdminHTTP) listPartners(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, ok := partnerPrincipalFromRequest(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	rows, err := pa.svc.ListPartners(r.Context(), principal, "")
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{
			"id": row.ID, "name": row.Name, "slug": row.Slug, "status": row.Status,
			"brand_config": row.BrandConfig,
			"created_at":   row.CreatedAt.UTC().Format(time.RFC3339),
			"updated_at":   row.UpdatedAt.UTC().Format(time.RFC3339),
		})
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (pa *partnerAdminHTTP) partnerSubroute(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/partners/")
	if !strings.HasSuffix(rest, "/admin-invites") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	partnerID := strings.TrimSuffix(rest, "/admin-invites")
	if partnerID == "" || strings.Contains(partnerID, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, ok := partnerPrincipalFromRequest(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	var body partnerAdminCreateInviteBody
	if err := partnerDecodeJSON(r, &body); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	invite, err := pa.svc.CreateInvite(r.Context(), principal, principal.UserID, ceremony.PartnerAdminInviteCreateRequest{
		PartnerID: partnerID, Email: body.Email, Role: body.Role, ExpiresInHours: body.ExpiresInHours,
	})
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, partnerAdminInviteJSON(invite))
}

func (pa *partnerAdminHTTP) invitesRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		if field := partnerForbiddenAuthorityQuery(r); field != "" {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
			return
		}
		principal, ok := partnerPrincipalFromRequest(r)
		if !ok {
			partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		rows, err := pa.svc.ListInvites(r.Context(), principal, "")
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, partnerAdminInviteJSON(row))
		}
		partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		if field := partnerForbiddenAuthorityQuery(r); field != "" {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
			return
		}
		principal, ok := partnerPrincipalFromRequest(r)
		if !ok {
			partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
			return
		}
		var body partnerAdminCreateInviteBody
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := pa.svc.CreateInvite(r.Context(), principal, principal.UserID, ceremony.PartnerAdminInviteCreateRequest{
			PartnerID: principal.PartnerID, Email: body.Email, Role: body.Role, ExpiresInHours: body.ExpiresInHours,
		})
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusCreated, partnerAdminInviteJSON(invite))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (pa *partnerAdminHTTP) invitesSubroute(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/partner-admin-invites/")
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, ok := partnerPrincipalFromRequest(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	if rest == "accept" {
		var body partnerAdminAcceptBody
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		membership, err := pa.svc.AcceptInvite(r.Context(), principal.UserID, body.Token)
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusOK, partnerAdminMembershipJSON(membership))
		return
	}
	if strings.HasSuffix(rest, "/revoke") {
		inviteID := strings.TrimSuffix(rest, "/revoke")
		if inviteID == "" || strings.Contains(inviteID, "/") {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var body partnerAdminRevokeBody
		if err := partnerDecodeJSON(r, &body); err != nil {
			partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		invite, err := pa.svc.RevokeInvite(r.Context(), principal, principal.UserID, inviteID, body.Reason)
		if err != nil {
			status, code, msg := partnerErrorStatus(err)
			partnerWriteError(w, status, code, msg)
			return
		}
		partnerWriteJSON(w, http.StatusOK, partnerAdminInviteJSON(invite))
		return
	}
	w.WriteHeader(http.StatusNotFound)
}

func (pa *partnerAdminHTTP) adminsSubroute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/partner-admins/")
	if !strings.HasSuffix(rest, "/revoke") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	membershipID := strings.TrimSuffix(rest, "/revoke")
	if membershipID == "" || strings.Contains(membershipID, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	principal, ok := partnerPrincipalFromRequest(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
		return
	}
	var body partnerAdminRevokeBody
	if err := partnerDecodeJSON(r, &body); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	membership, err := pa.svc.RevokeMembership(r.Context(), principal, principal.UserID, membershipID, body.Reason)
	if err != nil {
		status, code, msg := partnerErrorStatus(err)
		partnerWriteError(w, status, code, msg)
		return
	}
	partnerWriteJSON(w, http.StatusOK, partnerAdminMembershipJSON(membership))
}

func partnerAdminInviteJSON(invite ceremony.PartnerAdminInvite) map[string]any {
	out := map[string]any{
		"id": invite.ID, "partner_id": invite.PartnerID, "email": invite.Email,
		"role": invite.Role, "status": invite.Status, "invited_by": invite.InvitedBy,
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
	if invite.InviteURL != "" {
		out["invite_url"] = invite.InviteURL
	}
	if invite.Token != "" {
		out["token"] = invite.Token
	}
	return out
}

func partnerAdminMembershipJSON(m ceremony.PartnerAdminMembership) map[string]any {
	out := map[string]any{
		"id": m.ID, "partner_id": m.PartnerID, "principal_type": m.PrincipalType,
		"principal_id": m.PrincipalID, "role": m.Role, "status": m.Status,
		"created_at": m.CreatedAt.UTC().Format(time.RFC3339),
	}
	if m.Email != "" {
		out["email"] = m.Email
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
