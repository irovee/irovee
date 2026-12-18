package api

// SCIM 2.0 connection configuration and provisioning-credential lifecycle
// admin surface. Mounted via MountSCIMAdmin and permission-wrapped with
// auth.scim.read / auth.scim.manage; edge routes remain closed. Tenant,
// application, and realm authority comes only from authenticated token claims;
// connection_id selects the governed connection resource inside that scope.

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

// SCIMAdminHTTPOptions wires the SCIM service used by admin configuration
// routes. Nil service fails closed with a stable SCIM error.
type SCIMAdminHTTPOptions struct {
	Service *ceremony.SCIMService
}

type scimAdminHTTP struct {
	service *ceremony.SCIMService
}

func scimAdminWriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := ceremony.SCIMCodeInternalError
	message := "scim provisioning operation failed"
	var se *ceremony.SCIMError
	if errors.As(err, &se) {
		if se.Status >= 400 && se.Status <= 599 {
			status = se.Status
		}
		if strings.TrimSpace(se.Code) != "" {
			code = se.Code
		}
		if strings.TrimSpace(se.Message) != "" {
			message = se.Message
		}
	}
	identityConnectionWriteJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func (sah *scimAdminHTTP) requireService(w http.ResponseWriter) bool {
	if sah != nil && sah.service != nil {
		return true
	}
	scimAdminWriteError(w, &ceremony.SCIMError{
		Code: ceremony.SCIMCodeFeatureDisabled, Status: http.StatusForbidden,
		Message: "scim provisioning is disabled",
	})
	return false
}

// MountSCIMAdmin registers SCIM connection configuration/credential admin
// routes on mux. Routes remain mounted when SCIM runtime provisioning is
// disabled and fail closed with stable SCIM errors when unconfigured.
func (h *Handler) MountSCIMAdmin(mux *http.ServeMux, options ...SCIMAdminHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts SCIMAdminHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	sah := &scimAdminHTTP{service: opts.Service}
	mux.HandleFunc("GET /v1/scim/connections/{connectionID}", requireRoutePermission(PermissionSCIMRead, sah.getConnectionConfig))
	mux.HandleFunc("PUT /v1/scim/connections/{connectionID}", requireRoutePermission(PermissionSCIMManage, sah.configureConnection))
	mux.HandleFunc("POST /v1/scim/connections/{connectionID}/rotate-credential", requireRoutePermission(PermissionSCIMManage, sah.rotateCredential))
	mux.HandleFunc("POST /v1/scim/connections/{connectionID}/revoke-credential", requireRoutePermission(PermissionSCIMManage, sah.revokeCredential))
}

type scimConnectionConfigBody struct {
	ConnectionID              string              `json:"connection_id,omitempty"`
	Enabled                   bool                `json:"enabled"`
	GroupRoleMappings         map[string][]string `json:"group_role_mappings,omitempty"`
	AllowPrivilegedGroups     bool                `json:"allow_privileged_groups,omitempty"`
	DeprovisionRevokeSessions *bool               `json:"deprovision_revoke_sessions,omitempty"`
	ExpectedVersion           *int                `json:"expected_version,omitempty"`
}

func (sah *scimAdminHTTP) getConnectionConfig(w http.ResponseWriter, r *http.Request) {
	if !sah.requireService(w) {
		return
	}
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	view, err := sah.service.GetSCIMConnectionConfig(r.Context(), actor, r.PathValue("connectionID"))
	if err != nil {
		scimAdminWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, view)
}

func (sah *scimAdminHTTP) configureConnection(w http.ResponseWriter, r *http.Request) {
	if !sah.requireService(w) {
		return
	}
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var body scimConnectionConfigBody
	if err := identityConnectionDecodeJSON(r, &body, true); err != nil {
		scimAdminWriteError(w, &ceremony.SCIMError{
			Code: ceremony.SCIMCodeInvalidRequest, Status: http.StatusBadRequest,
			SCIMType: "invalidSyntax", Message: err.Error(),
		})
		return
	}
	connectionID := strings.TrimSpace(r.PathValue("connectionID"))
	if body.ConnectionID != "" && !strings.EqualFold(strings.TrimSpace(body.ConnectionID), connectionID) {
		scimAdminWriteError(w, &ceremony.SCIMError{
			Code: ceremony.SCIMCodeInvalidValue, Status: http.StatusBadRequest,
			SCIMType: "invalidValue", Message: "connection_id in request body does not match path",
		})
		return
	}
	view, err := sah.service.ConfigureSCIMConnection(r.Context(), actor, ceremony.SCIMConnectionConfigRequest{
		ConnectionID:              connectionID,
		Enabled:                   body.Enabled,
		GroupRoleMappings:         body.GroupRoleMappings,
		AllowPrivilegedGroups:     body.AllowPrivilegedGroups,
		DeprovisionRevokeSessions: body.DeprovisionRevokeSessions,
		ExpectedVersion:           body.ExpectedVersion,
	})
	if err != nil {
		scimAdminWriteError(w, err)
		return
	}
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	identityConnectionWriteJSON(w, http.StatusOK, view)
}

type scimCredentialRotateBody struct {
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

func (sah *scimAdminHTTP) rotateCredential(w http.ResponseWriter, r *http.Request) {
	if !sah.requireService(w) {
		return
	}
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	var body scimCredentialRotateBody
	if err := identityConnectionDecodeJSON(r, &body, false); err != nil {
		scimAdminWriteError(w, &ceremony.SCIMError{
			Code: ceremony.SCIMCodeInvalidRequest, Status: http.StatusBadRequest,
			SCIMType: "invalidSyntax", Message: err.Error(),
		})
		return
	}
	rotation, err := sah.service.RotateSCIMCredential(r.Context(), actor, r.PathValue("connectionID"), body.ExpiresAt)
	if err != nil {
		scimAdminWriteError(w, err)
		return
	}
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	identityConnectionWriteJSON(w, http.StatusOK, rotation)
}

func (sah *scimAdminHTTP) revokeCredential(w http.ResponseWriter, r *http.Request) {
	if !sah.requireService(w) {
		return
	}
	actor, ok := identityConnectionRequireManagement(w, r, true)
	if !ok {
		return
	}
	view, err := sah.service.RevokeSCIMCredential(r.Context(), actor, r.PathValue("connectionID"))
	if err != nil {
		scimAdminWriteError(w, err)
		return
	}
	identityConnectionWriteJSON(w, http.StatusOK, view)
}
