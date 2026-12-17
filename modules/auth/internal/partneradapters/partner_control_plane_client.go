package partneradapters

// Strict HTTP implementation of ceremony.PartnerControlPlaneProvisioner.
//
// The client calls POST {BaseURL}/v1/internal/partner-onboardings/{id}/control-plane
// with the fixed internal Auth control-plane wire shape:
//
//	request:  {"expected_version": <positive int>}
//	response: {"onboarding_ref","onboarding_digest","application_id","app_id",
//	           "oauth_client_id","erp_hostname","admin_hostname","status"}
//
// Response decoding rejects unknown fields and trailing JSON, validates that
// the receipt matches the pinned onboarding ref/digest, and classifies
// configuration, contract, transport, timeout, cancellation, HTTP status,
// auth, size, and decode failures as *PartnerParticipantError with a bounded
// raw-response snippet safe to log. Construction never performs network or
// token calls.
//
// The optimistic onboarding version is carried on context via
// partneradapters.WithExpectedVersion because the ceremony
// PartnerControlPlaneProvisionRequest port intentionally does not carry a
// version. This wire contract and configuration shape are compatible with the
// internal clone in internal/partnerworker (ControlPlaneHTTPClient), which
// exists only because the worker predates this exported adapter; new wiring
// should use this client with partneradapters.WithExpectedVersion. The two
// context helpers are intentionally distinct: partnerworker.WithExpectedVersion
// is only understood by partnerworker.ControlPlaneHTTPClient.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	partnerControlPlanePath      = "/v1/internal/partner-onboardings/"
	partnerControlPlaneScope     = "auth.partner_onboarding.execute"
	partnerControlPlaneAudience  = "auth-api"
	partnerControlPlaneDefaultOp = "provision"
)

type expectedVersionContextKey struct{}

// WithExpectedVersion attaches the optimistic onboarding run version to ctx
// for PartnerControlPlaneHTTPClient. Construction of the body fails closed
// when the context carries no positive version.
func WithExpectedVersion(ctx context.Context, version int) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, expectedVersionContextKey{}, version)
}

func expectedVersionFromContext(ctx context.Context) int {
	if ctx == nil {
		return 0
	}
	if value, ok := ctx.Value(expectedVersionContextKey{}).(int); ok && value > 0 {
		return value
	}
	return 0
}

// PartnerControlPlaneHTTPClient is the strict HTTP client for the Auth
// partner control-plane provisioner port.
type PartnerControlPlaneHTTPClient struct {
	transport *partnerHTTPTransport
}

// NewPartnerControlPlaneHTTPClient validates configuration and builds the
// control-plane client without network or token calls. Audience defaults to
// "auth-api" when empty.
func NewPartnerControlPlaneHTTPClient(cfg PartnerHTTPClientConfig) (*PartnerControlPlaneHTTPClient, error) {
	if strings.TrimSpace(cfg.Audience) == "" {
		cfg.Audience = partnerControlPlaneAudience
	}
	transport, err := newPartnerHTTPTransport("auth-partner-control-plane", cfg)
	if err != nil {
		return nil, err
	}
	return &PartnerControlPlaneHTTPClient{transport: transport}, nil
}

// ProvisionPartnerControlPlane starts the Auth-owned application control plane
// for a pinned approved onboarding run.
func (c *PartnerControlPlaneHTTPClient) ProvisionPartnerControlPlane(ctx context.Context, req ceremony.PartnerControlPlaneProvisionRequest) (ceremony.PartnerControlPlaneReceipt, error) {
	var out ceremony.PartnerControlPlaneReceipt
	if c == nil || c.transport == nil {
		return out, participantContractError("auth-partner-control-plane", partnerControlPlaneDefaultOp, errors.New("client is not configured"))
	}
	if err := validateControlPlaneRequest(req); err != nil {
		return out, participantContractError("auth-partner-control-plane", partnerControlPlaneDefaultOp, err)
	}
	expectedVersion := expectedVersionFromContext(ctx)
	if expectedVersion < 1 {
		return out, participantContractError("auth-partner-control-plane", partnerControlPlaneDefaultOp,
			errors.New("expected_version context is required (use partneradapters.WithExpectedVersion)"))
	}
	onboardingRef := strings.TrimSpace(req.OnboardingRef)
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = "partner-control-plane:" + onboardingRef + ":" + strings.ToLower(strings.TrimSpace(req.OnboardingDigest))
	}
	body := struct {
		ExpectedVersion int `json:"expected_version"`
	}{ExpectedVersion: expectedVersion}
	headers := map[string]string{"Idempotency-Key": idempotencyKey}
	var response controlPlaneResponse
	err := c.transport.doStrict(ctx, partnerControlPlaneDefaultOp, partnerCall{
		method:  http.MethodPost,
		path:    partnerControlPlanePath + url.PathEscape(onboardingRef) + "/control-plane",
		headers: headers,
		body:    body,
		scopes:  []string{partnerControlPlaneScope},
	}, &response)
	if err != nil {
		return out, err
	}
	applicationID := strings.TrimSpace(response.ApplicationID)
	appIDAlias := strings.TrimSpace(response.AppID)
	if applicationID != "" && appIDAlias != "" && !strings.EqualFold(applicationID, appIDAlias) {
		return out, participantContractError("auth-partner-control-plane", partnerControlPlaneDefaultOp,
			errors.New("control-plane response application id aliases disagree"))
	}
	if applicationID == "" {
		applicationID = appIDAlias
	}
	if strings.TrimSpace(response.OnboardingRef) != onboardingRef ||
		!strings.EqualFold(strings.TrimSpace(response.OnboardingDigest), strings.TrimSpace(req.OnboardingDigest)) ||
		applicationID == "" || strings.TrimSpace(response.Status) == "" {
		return out, participantContractError("auth-partner-control-plane", partnerControlPlaneDefaultOp,
			errors.New("control-plane receipt does not match the pinned onboarding request"))
	}
	out = ceremony.PartnerControlPlaneReceipt{
		OnboardingRef:    strings.TrimSpace(response.OnboardingRef),
		OnboardingDigest: strings.TrimSpace(response.OnboardingDigest),
		ApplicationID:    applicationID,
		OAuthClientID:    strings.TrimSpace(response.OAuthClientID),
		ERPHostname:      strings.TrimSpace(response.ERPHostname),
		AdminHostname:    strings.TrimSpace(response.AdminHostname),
		Status:           strings.TrimSpace(response.Status),
	}
	return out, nil
}

type controlPlaneResponse struct {
	OnboardingRef    string `json:"onboarding_ref"`
	OnboardingDigest string `json:"onboarding_digest"`
	ApplicationID    string `json:"application_id"`
	AppID            string `json:"app_id"`
	OAuthClientID    string `json:"oauth_client_id"`
	ERPHostname      string `json:"erp_hostname"`
	AdminHostname    string `json:"admin_hostname"`
	Status           string `json:"status"`
}

func validateControlPlaneRequest(req ceremony.PartnerControlPlaneProvisionRequest) error {
	if strings.TrimSpace(req.OnboardingRef) == "" ||
		!isControlPlaneSHA256(req.OnboardingDigest) ||
		strings.TrimSpace(req.PartnerRef) == "" ||
		strings.TrimSpace(req.PartnerSlug) == "" ||
		strings.TrimSpace(req.PartnerName) == "" ||
		strings.TrimSpace(req.AdminName) == "" ||
		strings.TrimSpace(req.AdminEmail) == "" ||
		strings.TrimSpace(req.BaseDomain) == "" {
		return errors.New("control-plane provisioning request is incomplete")
	}
	return nil
}

func isControlPlaneSHA256(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) != 64 {
		return false
	}
	for _, c := range value {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

var _ ceremony.PartnerControlPlaneProvisioner = (*PartnerControlPlaneHTTPClient)(nil)
