package api

// Support delegation HTTP routes (plain net/http pilot style). Mounted
// explicitly through MountSupportDelegation; api.gen.go is untouched.
//
// Tenant/partner authority comes only from authenticated token claims in
// request context. JSON bodies are decoded strictly (unknown/authority
// fields such as tenant_id are rejected), and query authority selectors
// are refused.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

type SupportDelegationHTTPOptions struct {
	Service *ceremony.SupportDelegationService
	Now     func() time.Time
}

type supportDelegationHTTP struct {
	service *ceremony.SupportDelegationService
}

// MountSupportDelegation registers the support delegation grant routes.
// Options are optional so callers may mount with zero ceremony config.
func (h *Handler) MountSupportDelegation(mux *http.ServeMux, options ...SupportDelegationHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts SupportDelegationHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	svc := opts.Service
	if svc == nil {
		serviceOpts := []ceremony.SupportDelegationOption{}
		if opts.Now != nil {
			serviceOpts = append(serviceOpts, ceremony.WithSupportDelegationClock(opts.Now))
		}
		built, err := ceremony.NewSupportDelegationService(h.store, serviceOpts...)
		if err != nil {
			return
		}
		svc = built
	}
	sh := &supportDelegationHTTP{service: svc}
	mux.HandleFunc("POST /v1/support-delegation-grants", requireRoutePermission(
		PermissionSupportDelegationManage, sh.create))
	mux.HandleFunc("GET /v1/support-delegation-grants", requireRoutePermission(
		PermissionSupportDelegationRead, sh.list))
	mux.HandleFunc("GET /v1/support-delegation-grants/{id}", requireRoutePermission(
		PermissionSupportDelegationRead, sh.get))
	mux.HandleFunc("POST /v1/support-delegation-grants/{id}/sessions", requireRoutePermission(
		PermissionSupportDelegationManage, sh.linkSession))
	mux.HandleFunc("POST /v1/support-delegation-grants/{id}/revoke", requireRoutePermission(
		PermissionSupportDelegationManage, sh.revoke))
}

type supportDelegationGrantRequest struct {
	PartnerRef  string    `json:"partner_ref"`
	Permissions []string  `json:"permissions"`
	ExpiresAt   time.Time `json:"expires_at"`
	Reason      string    `json:"reason"`
}

type supportDelegationSessionRequest struct {
	SessionID string `json:"session_id"`
}

type supportDelegationRevokeRequest struct {
	Reason string `json:"reason"`
}

func supportDelegationTenantClaims(r *http.Request) (string, string, bool) {
	claims, ok := httpx.ClaimsFromContext(r.Context())
	if !ok || claims == nil {
		return "", "", false
	}
	subject := strings.TrimSpace(claims.Subject)
	tenantID := strings.TrimSpace(claims.TenantID)
	if subject == "" || tenantID == "" {
		return "", "", false
	}
	if strings.EqualFold(strings.TrimSpace(claims.ScopeType), "app") {
		return "", "", false
	}
	return tenantID, subject, true
}

func supportDelegationGrantJSON(g store.SupportDelegationGrant) map[string]any {
	out := map[string]any{
		"id":          g.ID,
		"partner_ref": g.PartnerID,
		"permissions": g.Permissions,
		"status":      g.Status,
		"expires_at":  g.ExpiresAt,
		"created_at":  g.CreatedAt,
	}
	if g.RevokedAt != nil {
		out["revoked_at"] = *g.RevokedAt
	}
	if g.RevokedBy != "" {
		out["revoked_by"] = g.RevokedBy
	}
	if g.RevokedReason != "" {
		out["revoked_reason"] = g.RevokedReason
	}
	return out
}

func supportDelegationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrSupportDelegationInvalidRequest),
		errors.Is(err, ceremony.ErrSupportDelegationExpiryInvalid),
		errors.Is(err, ceremony.ErrSupportDelegationPermissionInvalid):
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrSupportDelegationPartnerIneligible):
		partnerWriteError(w, http.StatusForbidden, "auth.support_delegation.partner_not_eligible", "partner is not assigned to this tenant")
	case errors.Is(err, ceremony.ErrSupportDelegationGrantInactive):
		partnerWriteError(w, http.StatusForbidden, "auth.support_delegation.grant_inactive", "support delegation grant is inactive or expired")
	case errors.Is(err, ceremony.ErrSupportDelegationPermissionDenied):
		partnerWriteError(w, http.StatusForbidden, "auth.support_delegation.permission_denied", "support delegation permission is not granted")
	case errors.Is(err, ceremony.ErrSupportDelegationSessionLinkFailed):
		partnerWriteError(w, http.StatusForbidden, "auth.support_delegation.session_not_eligible", "delegated session is not eligible for this grant")
	case errors.Is(err, ceremony.ErrSupportDelegationDuplicateLink):
		partnerWriteError(w, http.StatusConflict, "auth.support_delegation.session_already_linked", "delegated session is already linked")
	case errors.Is(err, ceremony.ErrSupportDelegationGrantNotFound):
		partnerWriteError(w, http.StatusNotFound, "auth.support_delegation.grant_not_found", "support delegation grant was not found")
	default:
		partnerWriteError(w, http.StatusInternalServerError, "internal_error", "support delegation operation failed")
	}
}

func (sh *supportDelegationHTTP) forbidden(w http.ResponseWriter, r *http.Request) bool {
	if field := partnerForbiddenAuthorityQuery(r); field != "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return true
	}
	return false
}

func (sh *supportDelegationHTTP) create(w http.ResponseWriter, r *http.Request) {
	if sh.forbidden(w, r) {
		return
	}
	tenantID, actorID, ok := supportDelegationTenantClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req supportDelegationGrantRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	grant, err := sh.service.ApproveGrant(r.Context(), tenantID, req.PartnerRef, actorID, req.Reason, req.Permissions, req.ExpiresAt)
	if err != nil {
		supportDelegationError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusCreated, supportDelegationGrantJSON(grant))
}

func (sh *supportDelegationHTTP) list(w http.ResponseWriter, r *http.Request) {
	if sh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := supportDelegationTenantClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	grants, err := sh.service.ListGrants(r.Context(), tenantID)
	if err != nil {
		supportDelegationError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(grants))
	for _, grant := range grants {
		items = append(items, supportDelegationGrantJSON(grant))
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (sh *supportDelegationHTTP) get(w http.ResponseWriter, r *http.Request) {
	if sh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := supportDelegationTenantClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	grant, err := sh.service.GetGrant(r.Context(), tenantID, r.PathValue("id"))
	if err != nil {
		supportDelegationError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, supportDelegationGrantJSON(grant))
}

func (sh *supportDelegationHTTP) linkSession(w http.ResponseWriter, r *http.Request) {
	if sh.forbidden(w, r) {
		return
	}
	tenantID, _, ok := supportDelegationTenantClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req supportDelegationSessionRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	grantID := strings.TrimSpace(r.PathValue("id"))
	if err := sh.service.LinkSession(r.Context(), tenantID, grantID, req.SessionID); err != nil {
		supportDelegationError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{
		"status": "linked", "grant_id": grantID, "session_id": strings.TrimSpace(req.SessionID),
	})
}

func (sh *supportDelegationHTTP) revoke(w http.ResponseWriter, r *http.Request) {
	if sh.forbidden(w, r) {
		return
	}
	tenantID, actorID, ok := supportDelegationTenantClaims(r)
	if !ok {
		partnerWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated tenant user is required")
		return
	}
	var req supportDelegationRevokeRequest
	if err := partnerDecodeJSON(r, &req); err != nil {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
		return
	}
	if strings.TrimSpace(req.Reason) == "" {
		partnerWriteError(w, http.StatusBadRequest, "invalid_request", "reason is required")
		return
	}
	result, err := sh.service.RevokeGrant(r.Context(), tenantID, actorID, r.PathValue("id"), req.Reason)
	if err != nil {
		supportDelegationError(w, err)
		return
	}
	partnerWriteJSON(w, http.StatusOK, map[string]any{
		"grant": supportDelegationGrantJSON(result.Grant), "revoked_sessions": result.RevokedSessions,
	})
}
