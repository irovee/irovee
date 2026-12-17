package api

// Pilot tenant-member and tenant-invite/onboarding HTTP helpers plus member
// routes. Plain net/http handlers mounted through MountTenantMember,
// MountTenantInvite, and MountTenantOnboarding so generated api.gen.go stays
// untouched.
//
// Strict JSON decoding rejects unknown fields and authority selectors
// (tenant_id, actor_id, membership_id, ...). Query authority selectors are
// rejected before any service call. Tenant authority comes only from
// authenticated token claims in request context.

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const tmMaxBodyBytes = 64 << 10

var tmForbiddenAuthorityBodyKeys = map[string]struct{}{
	"tenant_id": {}, "tenant": {}, "tenant_slug": {}, "tenant_ref_id": {}, "tenant_key": {},
	"actor_id": {}, "invited_by": {}, "accepted_by": {}, "principal_type": {}, "principal_id": {},
	"platform_admin": {}, "user_id": {}, "subject": {}, "membership_id": {}, "scope_type": {},
	"role_id": {}, "partner_id": {}, "partner": {}, "partner_slug": {}, "app_id": {},
	"application_id": {}, "realm_id": {}, "is_platform_admin": {}, "admin": {},
}

var tmForbiddenAuthorityQueryKeys = map[string]struct{}{
	"tenant_id": {}, "tenant": {}, "tenant_slug": {}, "tenant_ref_id": {}, "tenant_key": {},
	"actor_id": {}, "user_id": {}, "subject": {}, "membership_id": {}, "scope_type": {},
	"partner_id": {}, "partner": {}, "app_id": {}, "application_id": {}, "realm_id": {},
	"account_id": {}, "email": {}, "role": {}, "status": {},
}

func tmForbiddenAuthorityQuery(r *http.Request) string {
	for key := range r.URL.Query() {
		if _, bad := tmForbiddenAuthorityQueryKeys[strings.ToLower(strings.TrimSpace(key))]; bad {
			return key
		}
	}
	return ""
}

func tmDecodeJSON(r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, tmMaxBodyBytes+1))
	if err != nil {
		return err
	}
	if len(raw) > tmMaxBodyBytes {
		return errors.New("request body too large")
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}
	for key := range fields {
		if _, bad := tmForbiddenAuthorityBodyKeys[strings.ToLower(strings.TrimSpace(key))]; bad {
			return errors.New(key + " is not accepted")
		}
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}

func tmWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func tmWriteError(w http.ResponseWriter, status int, code, message string) {
	tmWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func tmServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ceremony.ErrMisconfigured):
		tmWriteError(w, http.StatusInternalServerError, "auth.not_configured", "authentication is not configured")
	case errors.Is(err, ceremony.ErrTenantUnauthorized):
		tmWriteError(w, http.StatusUnauthorized, "unauthorized", "authenticated user is required")
	case errors.Is(err, ceremony.ErrTenantScopeForbidden):
		tmWriteError(w, http.StatusForbidden, "auth.tenant_scope_forbidden", "tenant scope forbidden")
	case errors.Is(err, ceremony.ErrTenantAdminRequired):
		tmWriteError(w, http.StatusForbidden, "auth.tenant_admin_required", "tenant administrator is required")
	case errors.Is(err, ceremony.ErrTenantInviteEmailMismatch):
		tmWriteError(w, http.StatusForbidden, "auth.tenant_invite_email_mismatch", "invitation does not belong to the authenticated account")
	case errors.Is(err, ceremony.ErrPlatformAdminForbidden):
		tmWriteError(w, http.StatusForbidden, "auth.platform_admin_forbidden", "platform administrator is required")
	case errors.Is(err, ceremony.ErrTenantInvalidRequest),
		errors.Is(err, ceremony.ErrTenantOnboardingInvalid),
		errors.Is(err, ceremony.ErrPlatformAdminInvalidRequest):
		tmWriteError(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ceremony.ErrTenantOnboardingOrganizationRequired):
		tmWriteError(w, http.StatusBadRequest, "auth.tenant_onboarding.organization_required", "an organization is required before creating a legal entity")
	case errors.Is(err, ceremony.ErrTenantMemberNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.tenant_member_not_found", "tenant member not found")
	case errors.Is(err, ceremony.ErrTenantMemberAccountNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.tenant_member_account_not_found", "account not found in the tenant realm")
	case errors.Is(err, ceremony.ErrTenantInviteNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.tenant_invite_not_found", "tenant invite not found")
	case errors.Is(err, ceremony.ErrPlatformAdminInviteNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.platform_admin_invite_not_found", "platform admin invite not found")
	case errors.Is(err, ceremony.ErrPlatformAdminInviteEmailMismatch):
		tmWriteError(w, http.StatusForbidden, "auth.platform_admin_invite_email_mismatch", "invite email does not match authenticated user")
	case errors.Is(err, ceremony.ErrPlatformAdminMembershipNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.platform_admin_membership_not_found", "platform admin membership not found")
	case errors.Is(err, ceremony.ErrTenantOnboardingNotFound):
		tmWriteError(w, http.StatusNotFound, "auth.tenant_onboarding_not_found", "tenant onboarding data not found")
	case errors.Is(err, ceremony.ErrTenantInviteExpired):
		tmWriteError(w, http.StatusConflict, "auth.tenant_invite_expired", "tenant invite expired")
	case errors.Is(err, ceremony.ErrTenantInviteNotPending):
		tmWriteError(w, http.StatusConflict, "auth.tenant_invite_not_pending", "tenant invite is not pending")
	case errors.Is(err, ceremony.ErrTenantInviteDuplicate):
		tmWriteError(w, http.StatusConflict, "auth.tenant_invite_duplicate", "a pending invitation already exists for this email")
	case errors.Is(err, ceremony.ErrTenantInviteAlreadyMember):
		tmWriteError(w, http.StatusConflict, "auth.tenant_invite_already_member", "email already belongs to an active tenant member")
	case errors.Is(err, ceremony.ErrTenantInviteIdempotencyConflict):
		tmWriteError(w, http.StatusConflict, "idempotency_conflict", "Idempotency-Key was already used for a different request")
	case errors.Is(err, ceremony.ErrPlatformAdminIdempotencyConflict):
		tmWriteError(w, http.StatusConflict, "idempotency_conflict", "Idempotency-Key was already used for a different request")
	case errors.Is(err, ceremony.ErrTenantInviteRoleNotConfigured),
		errors.Is(err, ceremony.ErrTenantMemberRoleNotConfigured):
		tmWriteError(w, http.StatusConflict, "auth.tenant_role_not_configured", "tenant membership role is not configured")
	case errors.Is(err, ceremony.ErrTenantMemberNotActive):
		tmWriteError(w, http.StatusConflict, "auth.tenant_member_not_active", "tenant member is not active")
	case errors.Is(err, ceremony.ErrTenantOnboardingConflict):
		tmWriteError(w, http.StatusConflict, "auth.tenant_onboarding_conflict", "tenant onboarding values conflict with an existing record")
	default:
		tmWriteError(w, http.StatusInternalServerError, "internal_error", "request failed")
	}
}

type TenantMemberHTTPOptions struct {
	Ceremony ceremony.Config
	Now      func() time.Time
	Audit    ceremony.TenantMemberAuditHook
}

type tenantMemberHTTP struct {
	svc *ceremony.TenantMemberService
}

// MountTenantMember registers tenant member routes on mux.
func (h *Handler) MountTenantMember(mux *http.ServeMux, opts TenantMemberHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svcOpts := []ceremony.TenantMemberOption{}
	if opts.Now != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantMemberClock(opts.Now))
	}
	if opts.Audit != nil {
		svcOpts = append(svcOpts, ceremony.WithTenantMemberAuditHook(opts.Audit))
	}
	svc, err := ceremony.NewTenantMemberService(h.store, opts.Ceremony, svcOpts...)
	if err != nil {
		return
	}
	tm := &tenantMemberHTTP{svc: svc}
	mux.HandleFunc("/v1/tenant-members", requireRoutePermissionByMethod(
		PermissionTenantMemberRead, PermissionTenantMemberManage, tm.membersRoot))
	mux.HandleFunc("/v1/tenant-members/", requireRoutePermission(
		PermissionTenantMemberManage, tm.membersSubroute))
}

type tenantMemberAddBody struct {
	AccountID string `json:"account_id"`
	Role      string `json:"role"`
	Reason    string `json:"reason"`
}

type tenantMemberRemoveBody struct {
	Reason string `json:"reason"`
}

type tenantMemberRoleBody struct {
	Role   string `json:"role"`
	Reason string `json:"reason"`
}

type tenantMemberSuspendBody struct {
	Reason string `json:"reason"`
}

func tenantMemberJSON(m ceremony.TenantMember) map[string]any {
	out := map[string]any{
		"id": m.ID, "tenant_id": m.TenantID, "account_id": m.AccountID,
		"role": m.Role, "status": m.Status,
		"membership_version": m.MembershipVersion,
		"created_at":         m.CreatedAt.UTC().Format(time.RFC3339),
		"updated_at":         m.UpdatedAt.UTC().Format(time.RFC3339),
	}
	if m.AcceptedAt != nil {
		out["accepted_at"] = m.AcceptedAt.UTC().Format(time.RFC3339)
	}
	if m.SuspendedAt != nil {
		out["suspended_at"] = m.SuspendedAt.UTC().Format(time.RFC3339)
	}
	if m.RevokedAt != nil {
		out["revoked_at"] = m.RevokedAt.UTC().Format(time.RFC3339)
	}
	return out
}

func (tm *tenantMemberHTTP) membersRoot(w http.ResponseWriter, r *http.Request) {
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	switch r.Method {
	case http.MethodGet:
		rows, err := tm.svc.List(r.Context())
		if err != nil {
			tmServiceError(w, err)
			return
		}
		items := make([]map[string]any, 0, len(rows))
		for _, row := range rows {
			items = append(items, tenantMemberJSON(row))
		}
		tmWriteJSON(w, http.StatusOK, map[string]any{"items": items})
	case http.MethodPost:
		var body tenantMemberAddBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		member, err := tm.svc.Add(r.Context(), body.AccountID, body.Role, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusCreated, tenantMemberJSON(member))
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func (tm *tenantMemberHTTP) membersSubroute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, "/v1/tenant-members/")
	memberID, action, ok := strings.Cut(rest, "/")
	if !ok || memberID == "" || action == "" || strings.Contains(action, "/") {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	if field := tmForbiddenAuthorityQuery(r); field != "" {
		tmWriteError(w, http.StatusBadRequest, "invalid_request", field+" is not accepted")
		return
	}
	switch action {
	case "remove":
		var body tenantMemberRemoveBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		member, err := tm.svc.Remove(r.Context(), memberID, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, tenantMemberJSON(member))
	case "suspend":
		var body tenantMemberSuspendBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		member, err := tm.svc.Suspend(r.Context(), memberID, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, tenantMemberJSON(member))
	case "role":
		var body tenantMemberRoleBody
		if err := tmDecodeJSON(r, &body); err != nil {
			tmWriteError(w, http.StatusBadRequest, "invalid_request", "invalid request body")
			return
		}
		member, err := tm.svc.ChangeRole(r.Context(), memberID, body.Role, body.Reason)
		if err != nil {
			tmServiceError(w, err)
			return
		}
		tmWriteJSON(w, http.StatusOK, tenantMemberJSON(member))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}
