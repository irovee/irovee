package api

// SCIM 2.0 inbound provisioning HTTP surface (plain net/http handlers in the
// pilot style). Mounted explicitly via MountSCIM without editing generated
// routes.
//
// All endpoints are connection-bound and credential-authenticated by the
// SCIM service (Bearer provisioning credential matching an exact active
// identity_connections row). SCIM routes are protocol surfaces, not session
// authenticated management routes; they never issue sessions/tokens and never
// accept tenant/realm/application authority selectors in payloads or query
// strings. Bodies are strictly decoded with bounded sizes, duplicate-key and
// unknown-field rejection. Updates/deletes require ETag If-Match concurrency.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const scimContentType = "application/scim+json; charset=utf-8"

// SCIMHTTPOptions wires the SCIM provisioning service and runtime controls.
type SCIMHTTPOptions struct {
	Service            *ceremony.SCIMService
	Config             ceremony.Config
	Enabled            bool
	AllowedConnections []string
	SecretResolver     ceremony.SCIMSecretResolver
	Now                func() time.Time
	MaxBodyBytes       int64
	MaxPageSize        int
	DefaultPageSize    int
	MaxFilterLength    int
}

type scimHTTP struct {
	service *ceremony.SCIMService
}

// MountSCIM registers SCIM v2 Users/Groups provisioning routes on mux for
// both /v1/scim/v2/{connectionID}/... and /scim/v2/{connectionID}/...
// Construction performs no network I/O; disabled services stay mounted and
// fail closed with a stable SCIM error.
func (h *Handler) MountSCIM(mux *http.ServeMux, options ...SCIMHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	var opts SCIMHTTPOptions
	if len(options) > 0 {
		opts = options[0]
	}
	svc := opts.Service
	if svc == nil {
		cfg := opts.Config
		if strings.TrimSpace(cfg.TokenSecret) == "" {
			cfg = h.ceremonyCfg
		}
		built, err := ceremony.NewSCIMService(h.store, ceremony.SCIMServiceOptions{
			Config: cfg, Enabled: opts.Enabled,
			AllowedConnections: opts.AllowedConnections,
			SecretResolver:     opts.SecretResolver,
			Now:                opts.Now,
			MaxBodyBytes:       opts.MaxBodyBytes,
			MaxPageSize:        opts.MaxPageSize,
			DefaultPageSize:    opts.DefaultPageSize,
			MaxFilterLength:    opts.MaxFilterLength,
		})
		if err != nil {
			return
		}
		svc = built
	}
	sh := &scimHTTP{service: svc}
	for _, prefix := range []string{"/v1/scim/v2/{connectionID}", "/scim/v2/{connectionID}"} {
		mux.HandleFunc("GET "+prefix+"/ServiceProviderConfig", sh.serviceProviderConfig)
		mux.HandleFunc("GET "+prefix+"/Users", sh.listUsers)
		mux.HandleFunc("POST "+prefix+"/Users", sh.createUser)
		mux.HandleFunc("GET "+prefix+"/Users/{id}", sh.getUser)
		mux.HandleFunc("PUT "+prefix+"/Users/{id}", sh.replaceUser)
		mux.HandleFunc("PATCH "+prefix+"/Users/{id}", sh.patchUser)
		mux.HandleFunc("DELETE "+prefix+"/Users/{id}", sh.deleteUser)
		mux.HandleFunc("GET "+prefix+"/Groups", sh.listGroups)
		mux.HandleFunc("POST "+prefix+"/Groups", sh.createGroup)
		mux.HandleFunc("GET "+prefix+"/Groups/{id}", sh.getGroup)
		mux.HandleFunc("PUT "+prefix+"/Groups/{id}", sh.replaceGroup)
		mux.HandleFunc("PATCH "+prefix+"/Groups/{id}", sh.patchGroup)
		mux.HandleFunc("DELETE "+prefix+"/Groups/{id}", sh.deleteGroup)
	}
}

// --- response projections ---

type scimMetaResource struct {
	ResourceType string `json:"resourceType"`
	Created      string `json:"created,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
	Version      string `json:"version"`
}

type scimNameResource struct {
	Formatted  string `json:"formatted,omitempty"`
	GivenName  string `json:"givenName,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
}

type scimEmailResource struct {
	Value   string `json:"value"`
	Primary bool   `json:"primary"`
	Type    string `json:"type,omitempty"`
	Display string `json:"display,omitempty"`
}

type scimUserResource struct {
	Schemas     []string            `json:"schemas"`
	ID          string              `json:"id"`
	ExternalID  string              `json:"externalId,omitempty"`
	UserName    string              `json:"userName"`
	Name        *scimNameResource   `json:"name,omitempty"`
	DisplayName string              `json:"displayName,omitempty"`
	Emails      []scimEmailResource `json:"emails,omitempty"`
	Active      bool                `json:"active"`
	Meta        scimMetaResource    `json:"meta"`
}

type scimMemberResource struct {
	Value   string `json:"value"`
	Display string `json:"display,omitempty"`
	Ref     string `json:"$ref,omitempty"`
}

type scimGroupResource struct {
	Schemas     []string             `json:"schemas"`
	ID          string               `json:"id"`
	ExternalID  string               `json:"externalId,omitempty"`
	DisplayName string               `json:"displayName"`
	Members     []scimMemberResource `json:"members"`
	Meta        scimMetaResource     `json:"meta"`
}

type scimListResponse struct {
	Schemas      []string `json:"schemas"`
	TotalResults int      `json:"totalResults"`
	StartIndex   int      `json:"startIndex"`
	ItemsPerPage int      `json:"itemsPerPage"`
	Resources    any      `json:"Resources"`
}

type scimErrorResponse struct {
	Schemas  []string `json:"schemas"`
	Status   string   `json:"status"`
	SCIMType string   `json:"scimType,omitempty"`
	Detail   string   `json:"detail"`
	Code     string   `json:"code,omitempty"`
}

func scimVersionString(version int64) string {
	return fmt.Sprintf("W/\"%d\"", version)
}

func scimUserResourceFrom(user *ceremony.SCIMUser) scimUserResource {
	if user == nil {
		return scimUserResource{}
	}
	res := scimUserResource{
		Schemas: []string{scimUserSchema}, ID: user.ID,
		ExternalID: user.ExternalID, UserName: user.UserName,
		DisplayName: user.DisplayName, Active: user.Active,
		Meta: scimMetaResource{
			ResourceType: "User", Created: user.CreatedAt.UTC().Format(time.RFC3339),
			LastModified: user.LastModified.UTC().Format(time.RFC3339),
			Version:      scimVersionString(user.Version),
		},
	}
	if user.GivenName != "" || user.FamilyName != "" || user.DisplayName != "" {
		res.Name = &scimNameResource{
			Formatted:  user.DisplayName,
			GivenName:  user.GivenName,
			FamilyName: user.FamilyName,
		}
	}
	if len(user.Emails) > 0 {
		res.Emails = make([]scimEmailResource, 0, len(user.Emails))
		for _, email := range user.Emails {
			res.Emails = append(res.Emails, scimEmailResource{
				Value: email.Value, Primary: email.Primary,
				Type: email.Type, Display: email.Display,
			})
		}
	}
	return res
}

func scimGroupResourceFrom(group *ceremony.SCIMGroup) scimGroupResource {
	if group == nil {
		return scimGroupResource{}
	}
	members := make([]scimMemberResource, 0, len(group.Members))
	for _, member := range group.Members {
		members = append(members, scimMemberResource{
			Value: member.Value, Display: member.Display, Ref: member.Ref,
		})
	}
	return scimGroupResource{
		Schemas: []string{scimGroupSchema}, ID: group.ID,
		ExternalID: group.ExternalID, DisplayName: group.DisplayName,
		Members: members,
		Meta: scimMetaResource{
			ResourceType: "Group", Created: group.CreatedAt.UTC().Format(time.RFC3339),
			LastModified: group.LastModified.UTC().Format(time.RFC3339),
			Version:      scimVersionString(group.Version),
		},
	}
}

// --- wire helpers ---

func scimWriteJSON(w http.ResponseWriter, status int, value any) {
	if w == nil {
		return
	}
	body, err := json.Marshal(value)
	if err != nil {
		scimWriteError(w, &ceremony.SCIMError{
			Code: ceremony.SCIMCodeInternalError, Message: "scim response encoding failed", Status: 500,
		})
		return
	}
	w.Header().Set("content-type", scimContentType)
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func scimWriteError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	code := ceremony.SCIMCodeInternalError
	scimType := ""
	detail := "scim provisioning operation failed"
	var se *ceremony.SCIMError
	if errors.As(err, &se) {
		if se.Status >= 400 && se.Status <= 599 {
			status = se.Status
		}
		if strings.TrimSpace(se.Code) != "" {
			code = se.Code
		}
		scimType = se.SCIMType
		if strings.TrimSpace(se.Message) != "" {
			detail = se.Message
		}
	}
	resp := scimErrorResponse{
		Schemas: []string{scimErrorSchema}, Status: strconv.Itoa(status),
		Detail: detail, Code: code,
	}
	if scimType != "" {
		resp.SCIMType = scimType
	}
	w.Header().Set("content-type", scimContentType)
	w.Header().Set("cache-control", "no-store")
	w.Header().Set("pragma", "no-cache")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func scimQueryAllowed(r *http.Request, allowed map[string]bool) error {
	if r == nil || r.URL == nil {
		return nil
	}
	for key, values := range r.URL.Query() {
		if !allowed[key] {
			return scimInvalidValue("query parameter " + key + " is not accepted")
		}
		if len(values) > 1 {
			return scimInvalidValue("duplicate query parameter " + key + " is not accepted")
		}
	}
	return nil
}

func scimRequireContentType(r *http.Request) error {
	raw := strings.TrimSpace(r.Header.Get("Content-Type"))
	if raw == "" {
		return scimDecodeError(ceremony.SCIMCodeUnsupportedMediaType, 415, "", "content-type must be application/scim+json or application/json")
	}
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return scimDecodeError(ceremony.SCIMCodeUnsupportedMediaType, 415, "", "content-type must be application/scim+json or application/json")
	}
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType != "application/scim+json" && mediaType != "application/json" {
		return scimDecodeError(ceremony.SCIMCodeUnsupportedMediaType, 415, "", "content-type must be application/scim+json or application/json")
	}
	return nil
}

func scimReadBody(r *http.Request, maxBytes int64) ([]byte, error) {
	if r == nil || r.Body == nil {
		return nil, scimInvalidSyntax("request body is required")
	}
	if r.ContentLength > maxBytes && r.ContentLength > 0 {
		return nil, scimDecodeError(ceremony.SCIMCodePayloadTooLarge, 413, "", "scim request body is too large")
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBytes+1))
	if err != nil {
		return nil, scimInvalidSyntax("request body could not be read")
	}
	if int64(len(raw)) > maxBytes {
		return nil, scimDecodeError(ceremony.SCIMCodePayloadTooLarge, 413, "", "scim request body is too large")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, scimInvalidSyntax("request body is required")
	}
	return raw, nil
}

func scimParseIfMatch(header string) (int64, error) {
	raw := strings.TrimSpace(header)
	if raw == "" {
		return 0, scimDecodeError(ceremony.SCIMCodePreconditionFailed, 412, "", "If-Match header is required")
	}
	if strings.Contains(raw, ",") || raw == "*" {
		return 0, scimDecodeError(ceremony.SCIMCodePreconditionFailed, 412, "", "If-Match header must contain one exact version")
	}
	if strings.HasPrefix(raw, "W/") || strings.HasPrefix(raw, "w/") {
		raw = strings.TrimSpace(raw[2:])
	}
	if len(raw) < 3 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return 0, scimDecodeError(ceremony.SCIMCodePreconditionFailed, 412, "", "If-Match header is invalid")
	}
	version, err := strconv.ParseInt(raw[1:len(raw)-1], 10, 64)
	if err != nil || version <= 0 {
		return 0, scimDecodeError(ceremony.SCIMCodePreconditionFailed, 412, "", "If-Match header is invalid")
	}
	return version, nil
}

func scimAuthenticate(sh *scimHTTP, r *http.Request) (*ceremony.SCIMAuthContext, error) {
	if sh == nil || sh.service == nil {
		return nil, scimDecodeError(ceremony.SCIMCodeFeatureDisabled, 403, "", "scim provisioning is disabled")
	}
	connectionID := strings.TrimSpace(r.PathValue("connectionID"))
	if connectionID == "" {
		return nil, scimDecodeError(ceremony.SCIMCodeUnauthorized, 401, "", "scim connection is not authorized")
	}
	return sh.service.Authenticate(r.Context(), connectionID, r.Header.Get("Authorization"))
}

func scimParsePagination(r *http.Request, svc *ceremony.SCIMService) (string, int, int, error) {
	q := r.URL.Query()
	filter := q.Get("filter")
	startIndex := 1
	count := svc.DefaultPageSize()
	if raw := strings.TrimSpace(q.Get("startIndex")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return "", 0, 0, scimInvalidValue("startIndex must be an integer")
		}
		if parsed <= 0 {
			parsed = 1
		}
		startIndex = parsed
	}
	if raw := strings.TrimSpace(q.Get("count")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			return "", 0, 0, scimInvalidValue("count must be an integer")
		}
		if parsed < 0 {
			return "", 0, 0, scimInvalidValue("count must not be negative")
		}
		if parsed > svc.MaxPageSize() {
			parsed = svc.MaxPageSize()
		}
		count = parsed
	}
	return filter, startIndex, count, nil
}

func scimCollectionQueryAllowed() map[string]bool {
	return map[string]bool{"filter": true, "startIndex": true, "count": true}
}

func scimEmptyQueryAllowed() map[string]bool { return map[string]bool{} }

// --- handlers ---

func (sh *scimHTTP) serviceProviderConfig(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	_ = auth
	scimWriteJSON(w, http.StatusOK, map[string]any{
		"schemas": []string{"urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"},
		"patch":   map[string]any{"supported": true},
		"filter":  map[string]any{"supported": true, "maxResults": sh.service.MaxPageSize()},
		"bulk":    map[string]any{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
	})
}

func (sh *scimHTTP) listUsers(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimCollectionQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	filter, startIndex, count, err := scimParsePagination(r, sh.service)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	list, err := sh.service.ListUsers(r.Context(), *auth, filter, startIndex, count)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	resources := make([]scimUserResource, 0, len(list.Resources))
	for i := range list.Resources {
		resources = append(resources, scimUserResourceFrom(&list.Resources[i]))
	}
	scimWriteJSON(w, http.StatusOK, scimListResponse{
		Schemas: []string{scimListSchema}, TotalResults: list.TotalResults,
		StartIndex: list.StartIndex, ItemsPerPage: list.ItemsPerPage, Resources: resources,
	})
}

func (sh *scimHTTP) createUser(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	input, err := scimDecodeUserCreate(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	user, err := sh.service.CreateUser(r.Context(), *auth, *input)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(user.Version))
	w.Header().Set("Location", strings.TrimSuffix(r.URL.Path, "/")+"/"+user.ID)
	scimWriteJSON(w, http.StatusCreated, scimUserResourceFrom(user))
}

func (sh *scimHTTP) getUser(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	user, err := sh.service.GetUser(r.Context(), *auth, r.PathValue("id"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(user.Version))
	scimWriteJSON(w, http.StatusOK, scimUserResourceFrom(user))
}

func (sh *scimHTTP) replaceUser(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	decoded, err := scimDecodeUserReplace(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	id := r.PathValue("id")
	if decoded.ID != "" && !strings.EqualFold(decoded.ID, id) {
		scimWriteError(w, scimInvalidValue("id in request body does not match path"))
		return
	}
	user, err := sh.service.ReplaceUser(r.Context(), *auth, id, version, decoded.Input)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(user.Version))
	scimWriteJSON(w, http.StatusOK, scimUserResourceFrom(user))
}

func (sh *scimHTTP) patchUser(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	patch, err := scimDecodeUserPatch(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	user, err := sh.service.PatchUser(r.Context(), *auth, r.PathValue("id"), version, patch)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(user.Version))
	scimWriteJSON(w, http.StatusOK, scimUserResourceFrom(user))
}

func (sh *scimHTTP) deleteUser(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := sh.service.DeleteUser(r.Context(), *auth, r.PathValue("id"), version); err != nil {
		scimWriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (sh *scimHTTP) listGroups(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimCollectionQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	filter, startIndex, count, err := scimParsePagination(r, sh.service)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	list, err := sh.service.ListGroups(r.Context(), *auth, filter, startIndex, count)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	resources := make([]scimGroupResource, 0, len(list.Resources))
	for i := range list.Resources {
		resources = append(resources, scimGroupResourceFrom(&list.Resources[i]))
	}
	scimWriteJSON(w, http.StatusOK, scimListResponse{
		Schemas: []string{scimListSchema}, TotalResults: list.TotalResults,
		StartIndex: list.StartIndex, ItemsPerPage: list.ItemsPerPage, Resources: resources,
	})
}

func (sh *scimHTTP) createGroup(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	input, err := scimDecodeGroupCreate(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	group, err := sh.service.CreateGroup(r.Context(), *auth, *input)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(group.Version))
	w.Header().Set("Location", strings.TrimSuffix(r.URL.Path, "/")+"/"+group.ID)
	scimWriteJSON(w, http.StatusCreated, scimGroupResourceFrom(group))
}

func (sh *scimHTTP) getGroup(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	group, err := sh.service.GetGroup(r.Context(), *auth, r.PathValue("id"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(group.Version))
	scimWriteJSON(w, http.StatusOK, scimGroupResourceFrom(group))
}

func (sh *scimHTTP) replaceGroup(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	decoded, err := scimDecodeGroupReplace(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	id := r.PathValue("id")
	if decoded.ID != "" && !strings.EqualFold(decoded.ID, id) {
		scimWriteError(w, scimInvalidValue("id in request body does not match path"))
		return
	}
	group, err := sh.service.ReplaceGroup(r.Context(), *auth, id, version, decoded.Input)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(group.Version))
	scimWriteJSON(w, http.StatusOK, scimGroupResourceFrom(group))
}

func (sh *scimHTTP) patchGroup(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimRequireContentType(r); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	raw, err := scimReadBody(r, sh.service.MaxBodyBytes())
	if err != nil {
		scimWriteError(w, err)
		return
	}
	patch, err := scimDecodeGroupPatch(raw)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	group, err := sh.service.PatchGroup(r.Context(), *auth, r.PathValue("id"), version, patch)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	w.Header().Set("ETag", scimVersionString(group.Version))
	scimWriteJSON(w, http.StatusOK, scimGroupResourceFrom(group))
}

func (sh *scimHTTP) deleteGroup(w http.ResponseWriter, r *http.Request) {
	auth, err := scimAuthenticate(sh, r)
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := scimQueryAllowed(r, scimEmptyQueryAllowed()); err != nil {
		scimWriteError(w, err)
		return
	}
	version, err := scimParseIfMatch(r.Header.Get("If-Match"))
	if err != nil {
		scimWriteError(w, err)
		return
	}
	if err := sh.service.DeleteGroup(r.Context(), *auth, r.PathValue("id"), version); err != nil {
		scimWriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
