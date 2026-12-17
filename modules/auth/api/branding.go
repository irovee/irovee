package api

// Wave-5 branding HTTP surface (plain net/http handlers, pilot style).
// Mounted explicitly via MountBranding; generated api.gen.go is not edited.
// All tenant/partner authority comes from authenticated token claims in
// request context or the authorized partner path parameter. Unknown JSON
// fields (including tenant_id/partner_id/app_id authority selectors) are
// rejected.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/irovee/starter-base/httpx"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const wave5JSONBodyLimit = 1 << 20

type BrandingHTTPOptions struct {
	Service       *ceremony.BrandingService
	DomainService *ceremony.BrandingDomainService
	Assets        ceremony.BrandingAssetStore
	Resolver      ceremony.BrandingDNSResolver
	Publisher     ceremony.BrandingPublisher
	PublicBase    string
	DomainPolicy  ceremony.BrandingDomainVerificationPolicy
	Now           func() time.Time
}

type brandingHTTP struct {
	store   *store.Store
	svc     *ceremony.BrandingService
	domains *ceremony.BrandingDomainService
}

// MountBranding registers branding profile, asset, base-domain, partner,
// and internal evidence routes on mux.
func (h *Handler) MountBranding(mux *http.ServeMux, opts BrandingHTTPOptions) {
	if h == nil || h.store == nil || mux == nil {
		return
	}
	svc := opts.Service
	if svc == nil {
		svc = ceremony.NewBrandingService(h.store, ceremony.BrandingOptions{
			Assets: opts.Assets, Publisher: opts.Publisher,
			PublicBase: opts.PublicBase, Now: opts.Now,
		})
	}
	domSvc := opts.DomainService
	if domSvc == nil {
		domSvc = ceremony.NewBrandingDomainService(h.store, svc, ceremony.BrandingDomainOptions{
			Resolver: opts.Resolver, Policy: opts.DomainPolicy, Now: opts.Now,
		})
	}
	bh := &brandingHTTP{store: h.store, svc: svc, domains: domSvc}

	mux.HandleFunc("GET /v1/branding", requireRoutePermission(PermissionBrandingRead, bh.get))
	mux.HandleFunc("PUT /v1/branding/draft", requireRoutePermission(PermissionBrandingManage, bh.saveDraft))
	mux.HandleFunc("POST /v1/branding/publish", requireRoutePermission(PermissionBrandingManage, bh.publish))
	mux.HandleFunc("POST /v1/branding/restore-inherited", requireRoutePermission(PermissionBrandingManage, bh.restoreInherited))
	mux.HandleFunc("POST /v1/branding/assets", requireRoutePermission(PermissionBrandingManage, bh.upload))
	mux.HandleFunc("GET /v1/public/branding/assets/{id}", bh.publicAsset)

	mux.HandleFunc("GET /v1/partners/{id}/branding", requireRoutePermission(PermissionBrandingRead, bh.getPartner))
	mux.HandleFunc("PUT /v1/partners/{id}/branding/draft", requireRoutePermission(PermissionBrandingManage, bh.savePartnerDraft))
	mux.HandleFunc("POST /v1/partners/{id}/branding/publish", requireRoutePermission(PermissionBrandingManage, bh.publishPartner))
	mux.HandleFunc("POST /v1/partners/{id}/branding/assets", requireRoutePermission(PermissionBrandingManage, bh.uploadPartner))

	mux.HandleFunc("GET /v1/branding/base-domains", requireRoutePermission(PermissionBrandingRead, bh.listDomains))
	mux.HandleFunc("POST /v1/branding/base-domains", requireRoutePermission(PermissionBrandingManage, bh.createDomain))
	mux.HandleFunc("POST /v1/branding/base-domains/{domainID}/verify", requireRoutePermission(PermissionBrandingManage, bh.verifyDomain))
	mux.HandleFunc("POST /v1/branding/base-domains/{domainID}/rotate-challenge", requireRoutePermission(PermissionBrandingManage, bh.rotateDomainChallenge))
	mux.HandleFunc("POST /v1/branding/base-domains/{domainID}/disable", requireRoutePermission(PermissionBrandingManage, bh.disableDomain))

	mux.HandleFunc("GET /v1/partners/{id}/branding/base-domains", requireRoutePermission(PermissionBrandingRead, bh.listPartnerDomains))
	mux.HandleFunc("POST /v1/partners/{id}/branding/base-domains", requireRoutePermission(PermissionBrandingManage, bh.createPartnerDomain))
	mux.HandleFunc("POST /v1/partners/{id}/branding/base-domains/{domainID}/verify", requireRoutePermission(PermissionBrandingManage, bh.verifyPartnerDomain))
	mux.HandleFunc("POST /v1/partners/{id}/branding/base-domains/{domainID}/rotate-challenge", requireRoutePermission(PermissionBrandingManage, bh.rotatePartnerDomainChallenge))
	mux.HandleFunc("POST /v1/partners/{id}/branding/base-domains/{domainID}/disable", requireRoutePermission(PermissionBrandingManage, bh.disablePartnerDomain))

	mux.HandleFunc("GET /v1/internal/partner-branding-domains/{domainID}/evidence", requireRoutePermission(PermissionBrandingRead, bh.evidence))
	mux.HandleFunc("GET /v1/internal/partner-branding-domains:resolve-evidence", requireRoutePermission(PermissionBrandingRead, bh.resolveEvidence))
}

type brandingDraftRequest struct {
	CompanyName    string `json:"company_name"`
	PrimaryColor   string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	AccentColor    string `json:"accent_color"`
	LogoLightAsset string `json:"logo_light_asset_id"`
	LogoDarkAsset  string `json:"logo_dark_asset_id"`
	FaviconAsset   string `json:"favicon_asset_id"`
}

type brandingBaseDomainRequest struct {
	BaseDomain string `json:"base_domain"`
}

type brandingBaseDomainRotateRequest struct {
	Reason string `json:"reason"`
}

var wave5ForbiddenAuthorityFields = map[string]struct{}{
	"tenant_id": {}, "tenant_ref_id": {}, "tenant_slug": {},
	"partner_id": {}, "partner_ref_id": {}, "partner_slug": {},
	"app_id": {}, "application_id": {}, "app_slug": {},
	"realm_id": {}, "user_id": {}, "subject": {}, "membership_id": {},
	"scope_type": {},
}

func wave5ForbiddenAuthorityKey(key string) bool {
	_, found := wave5ForbiddenAuthorityFields[strings.ToLower(strings.TrimSpace(key))]
	return found
}

func wave5ForbiddenQueryField(r *http.Request) string {
	for key := range r.URL.Query() {
		if wave5ForbiddenAuthorityKey(key) {
			return key
		}
	}
	return ""
}

func wave5DecodeJSONBody(r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return nil
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, wave5JSONBodyLimit+1))
	if err != nil {
		return err
	}
	if len(raw) > wave5JSONBodyLimit {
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
		if wave5ForbiddenAuthorityKey(key) {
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

func brandingWriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, v)
}

func brandingWriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("content-type", "application/json")
	w.WriteHeader(status)
	writeJSON(w, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}

func brandingWriteServiceError(w http.ResponseWriter, err error) {
	var appErr *ceremony.BrandingError
	if errors.As(err, &appErr) {
		status := http.StatusInternalServerError
		switch appErr.Kind {
		case ceremony.BrandingErrorUnauthorized:
			status = http.StatusUnauthorized
		case ceremony.BrandingErrorForbidden:
			status = http.StatusForbidden
		case ceremony.BrandingErrorValidation:
			status = http.StatusBadRequest
		case ceremony.BrandingErrorNotFound:
			status = http.StatusNotFound
		case ceremony.BrandingErrorConflict:
			status = http.StatusConflict
		}
		code := appErr.Code
		if code == "" {
			code = "auth.branding.error"
		}
		message := appErr.Message
		if message == "" {
			message = appErr.Error()
		}
		brandingWriteError(w, status, code, message)
		return
	}
	brandingWriteError(w, http.StatusInternalServerError, "auth.branding.internal_error", "branding request failed")
}

func (bh *brandingHTTP) forbidClientAuthority(w http.ResponseWriter, r *http.Request) bool {
	if field := wave5ForbiddenQueryField(r); field != "" {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.forbidden_authority_field", field+" is not accepted")
		return true
	}
	return false
}

func (bh *brandingHTTP) get(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	view, err := bh.svc.Get(r.Context())
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, view)
}

func (bh *brandingHTTP) getPartner(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	view, err := bh.svc.GetPartner(r.Context(), r.PathValue("id"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, view)
}

func (bh *brandingHTTP) readDraftRequest(w http.ResponseWriter, r *http.Request) (ceremony.BrandingDraftInput, bool) {
	if bh.forbidClientAuthority(w, r) {
		return ceremony.BrandingDraftInput{}, false
	}
	var req brandingDraftRequest
	if err := wave5DecodeJSONBody(r, &req); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.invalid_request", "request body is invalid")
		return ceremony.BrandingDraftInput{}, false
	}
	return ceremony.BrandingDraftInput{
		CompanyName:    strings.TrimSpace(req.CompanyName),
		PrimaryColor:   strings.TrimSpace(req.PrimaryColor),
		SecondaryColor: strings.TrimSpace(req.SecondaryColor),
		AccentColor:    strings.TrimSpace(req.AccentColor),
		LogoLightAsset: strings.TrimSpace(req.LogoLightAsset),
		LogoDarkAsset:  strings.TrimSpace(req.LogoDarkAsset),
		FaviconAsset:   strings.TrimSpace(req.FaviconAsset),
	}, true
}

func (bh *brandingHTTP) saveDraft(w http.ResponseWriter, r *http.Request) {
	input, ok := bh.readDraftRequest(w, r)
	if !ok {
		return
	}
	result, err := bh.svc.SaveDraft(r.Context(), input)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) savePartnerDraft(w http.ResponseWriter, r *http.Request) {
	input, ok := bh.readDraftRequest(w, r)
	if !ok {
		return
	}
	result, err := bh.svc.SavePartnerDraft(r.Context(), r.PathValue("id"), input)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) publish(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	result, err := bh.svc.Publish(r.Context())
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) publishPartner(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	result, err := bh.svc.PublishPartner(r.Context(), r.PathValue("id"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) restoreInherited(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	result, err := bh.svc.RestoreInherited(r.Context())
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) parseUploadForm(w http.ResponseWriter, r *http.Request) bool {
	if bh.forbidClientAuthority(w, r) {
		return false
	}
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.invalid_request", "request body is invalid")
		return false
	}
	for key := range r.MultipartForm.Value {
		if wave5ForbiddenAuthorityKey(key) {
			brandingWriteError(w, http.StatusBadRequest, "auth.branding.forbidden_authority_field", key+" is not accepted")
			return false
		}
	}
	for key := range r.MultipartForm.File {
		if wave5ForbiddenAuthorityKey(key) {
			brandingWriteError(w, http.StatusBadRequest, "auth.branding.forbidden_authority_field", key+" is not accepted")
			return false
		}
	}
	return true
}

func (bh *brandingHTTP) upload(w http.ResponseWriter, r *http.Request) {
	bh.serveUpload(w, r, "")
}

func (bh *brandingHTTP) uploadPartner(w http.ResponseWriter, r *http.Request) {
	bh.serveUpload(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveUpload(w http.ResponseWriter, r *http.Request, partnerID string) {
	if !bh.parseUploadForm(w, r) {
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.invalid_request", "file is required")
		return
	}
	defer file.Close()
	kind := r.FormValue("kind")
	mediaType := header.Header.Get("Content-Type")
	var asset ceremony.BrandingAsset
	if partnerID == "" {
		asset, err = bh.svc.Upload(r.Context(), kind, header.Filename, mediaType, file)
	} else {
		asset, err = bh.svc.UploadPartner(r.Context(), partnerID, kind, header.Filename, mediaType, file)
	}
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusCreated, asset)
}

func (bh *brandingHTTP) publicAsset(w http.ResponseWriter, r *http.Request) {
	body, mediaType, size, ok, err := bh.svc.OpenPublishedAsset(r.Context(), r.PathValue("id"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	if !ok {
		brandingWriteError(w, http.StatusNotFound, "auth.branding.asset_not_found", "branding asset not found")
		return
	}
	defer body.Close()
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Length", strconv.FormatInt(size, 10))
	w.Header().Set("Content-Type", mediaType)
	w.WriteHeader(http.StatusOK)
	_, _ = io.Copy(w, body)
}

func (bh *brandingHTTP) listDomains(w http.ResponseWriter, r *http.Request) {
	bh.serveListDomains(w, r, "")
}

func (bh *brandingHTTP) listPartnerDomains(w http.ResponseWriter, r *http.Request) {
	bh.serveListDomains(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveListDomains(w http.ResponseWriter, r *http.Request, partnerID string) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	items, err := bh.domains.List(r.Context(), partnerID)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (bh *brandingHTTP) createDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveCreateDomain(w, r, "")
}

func (bh *brandingHTTP) createPartnerDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveCreateDomain(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveCreateDomain(w http.ResponseWriter, r *http.Request, partnerID string) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	var req brandingBaseDomainRequest
	if err := wave5DecodeJSONBody(r, &req); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.invalid_base_domain_request", "request body is invalid")
		return
	}
	result, err := bh.domains.Create(r.Context(), partnerID, req.BaseDomain)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusCreated, result)
}

func (bh *brandingHTTP) verifyDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveVerifyDomain(w, r, "")
}

func (bh *brandingHTTP) verifyPartnerDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveVerifyDomain(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveVerifyDomain(w http.ResponseWriter, r *http.Request, partnerID string) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	result, err := bh.domains.Verify(r.Context(), partnerID, r.PathValue("domainID"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) rotateDomainChallenge(w http.ResponseWriter, r *http.Request) {
	bh.serveRotateChallenge(w, r, "")
}

func (bh *brandingHTTP) rotatePartnerDomainChallenge(w http.ResponseWriter, r *http.Request) {
	bh.serveRotateChallenge(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveRotateChallenge(w http.ResponseWriter, r *http.Request, partnerID string) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	var req brandingBaseDomainRotateRequest
	if err := wave5DecodeJSONBody(r, &req); err != nil {
		brandingWriteError(w, http.StatusBadRequest, "auth.branding.invalid_challenge_rotation_request", "request body is invalid")
		return
	}
	result, err := bh.domains.RotateChallenge(r.Context(), partnerID, r.PathValue("domainID"), req.Reason)
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) disableDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveDisableDomain(w, r, "")
}

func (bh *brandingHTTP) disablePartnerDomain(w http.ResponseWriter, r *http.Request) {
	bh.serveDisableDomain(w, r, r.PathValue("id"))
}

func (bh *brandingHTTP) serveDisableDomain(w http.ResponseWriter, r *http.Request, partnerID string) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	if err := bh.domains.Disable(r.Context(), partnerID, r.PathValue("domainID")); err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, map[string]any{"status": "disabled"})
}

func (bh *brandingHTTP) evidence(w http.ResponseWriter, r *http.Request) {
	claims, ok := brandingPartnerServiceClaims(r.Context())
	if !ok {
		brandingWriteError(w, http.StatusForbidden, "auth.branding.partner_forbidden", "trusted partner identity is required")
		return
	}
	result, err := bh.domains.VerifiedEvidence(r.Context(), claims.PartnerID, r.PathValue("domainID"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

func (bh *brandingHTTP) resolveEvidence(w http.ResponseWriter, r *http.Request) {
	if bh.forbidClientAuthority(w, r) {
		return
	}
	claims, ok := brandingPartnerServiceClaims(r.Context())
	if !ok {
		brandingWriteError(w, http.StatusForbidden, "auth.branding.partner_forbidden", "trusted partner identity is required")
		return
	}
	result, err := bh.domains.ResolveVerifiedEvidence(r.Context(), claims.PartnerID, r.URL.Query().Get("hostname"))
	if err != nil {
		brandingWriteServiceError(w, err)
		return
	}
	brandingWriteJSON(w, http.StatusOK, result)
}

type brandingPartnerServiceClaimsValue struct {
	PartnerID string
}

func brandingPartnerServiceClaims(ctx context.Context) (brandingPartnerServiceClaimsValue, bool) {
	claims, ok := httpx.ClaimsFromContext(ctx)
	if !ok || claims == nil {
		return brandingPartnerServiceClaimsValue{}, false
	}
	if !strings.EqualFold(strings.TrimSpace(claims.ScopeType), "service") || strings.TrimSpace(claims.PartnerID) == "" {
		return brandingPartnerServiceClaimsValue{}, false
	}
	return brandingPartnerServiceClaimsValue{PartnerID: strings.TrimSpace(claims.PartnerID)}, true
}
