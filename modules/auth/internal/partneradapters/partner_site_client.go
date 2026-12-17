package partneradapters

// Strict HTTP implementation of the Site partner-hub participant port.
// Fixed-shape request/response, fail-closed contract validation.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	partnerSiteProvisionPath  = "/v1/internal/partner-hubs:provision"
	partnerSiteProvisionScope = "site.partner_provisioning.execute"
)

// PartnerSiteHTTPClient talks to the Site partner-hub endpoint.
type PartnerSiteHTTPClient struct {
	transport *partnerHTTPTransport
}

// NewPartnerSiteHTTPClient validates config and builds the Site client.
func NewPartnerSiteHTTPClient(cfg PartnerHTTPClientConfig) (*PartnerSiteHTTPClient, error) {
	transport, err := newPartnerHTTPTransport("site-partner-hub", cfg)
	if err != nil {
		return nil, err
	}
	return &PartnerSiteHTTPClient{transport: transport}, nil
}

// ProvisionPartnerSite provisions the partner hub projection.
func (c *PartnerSiteHTTPClient) ProvisionPartnerSite(ctx context.Context, req ceremony.PartnerSiteProvisionRequest) (ceremony.PartnerSiteReceipt, error) {
	var out ceremony.PartnerSiteReceipt
	if c == nil || c.transport == nil {
		return out, participantContractError("site-partner-hub", "provision", errors.New("client is not configured"))
	}
	if err := req.Validate(); err != nil {
		return out, participantContractError("site-partner-hub", "provision", err)
	}
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = strings.TrimSpace(req.OnboardingRef) + ":site-runtime-v2"
	}
	headers := map[string]string{
		"Idempotency-Key": idempotencyKey,
		"X-Partner-Ref":   strings.TrimSpace(req.PartnerRef),
	}
	err := c.transport.doStrict(ctx, "provision", partnerCall{
		method:  http.MethodPost,
		path:    partnerSiteProvisionPath,
		headers: headers,
		body:    req,
		scopes:  []string{partnerSiteProvisionScope},
	}, &out)
	if err != nil {
		return ceremony.PartnerSiteReceipt{}, err
	}
	if strings.TrimSpace(out.OnboardingRef) != strings.TrimSpace(req.OnboardingRef) {
		return ceremony.PartnerSiteReceipt{}, participantContractError("site-partner-hub", "provision",
			errors.New("site receipt does not match the onboarding run"))
	}
	if !out.Ready() {
		return ceremony.PartnerSiteReceipt{}, participantContractError("site-partner-hub", "provision",
			errors.New("site receipt is not terminal/ready"))
	}
	if len(req.Domains) > 0 && len(out.Domains) != len(req.Domains) {
		return ceremony.PartnerSiteReceipt{}, participantContractError("site-partner-hub", "provision",
			errors.New("site receipt domain count does not match the request"))
	}
	return out, nil
}

var _ ceremony.PartnerSiteParticipant = (*PartnerSiteHTTPClient)(nil)
