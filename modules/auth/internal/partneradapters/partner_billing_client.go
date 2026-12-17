package partneradapters

// Strict HTTP implementation of the Billing partner activation participant
// port. Fixed-shape request/response, fail-closed contract validation.

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
)

const (
	partnerBillingActivatePath  = "/v1/internal/partner-sales-authorizations:activate"
	partnerBillingActivateScope = "billing.partner_sales_authorization.activate"
)

// PartnerBillingHTTPClient talks to the Billing partner activation endpoint.
type PartnerBillingHTTPClient struct {
	transport *partnerHTTPTransport
}

// NewPartnerBillingHTTPClient validates config and builds the Billing client.
func NewPartnerBillingHTTPClient(cfg PartnerHTTPClientConfig) (*PartnerBillingHTTPClient, error) {
	transport, err := newPartnerHTTPTransport("billing-partner-activation", cfg)
	if err != nil {
		return nil, err
	}
	return &PartnerBillingHTTPClient{transport: transport}, nil
}

// ActivatePartnerAuthorizations activates pinned partner sales authorizations.
func (c *PartnerBillingHTTPClient) ActivatePartnerAuthorizations(ctx context.Context, req ceremony.PartnerBillingActivationRequest) (ceremony.PartnerBillingActivationReceipt, error) {
	var out ceremony.PartnerBillingActivationReceipt
	if c == nil || c.transport == nil {
		return out, participantContractError("billing-partner-activation", "activate", errors.New("client is not configured"))
	}
	if err := req.Validate(); err != nil {
		return out, participantContractError("billing-partner-activation", "activate", err)
	}
	headers := map[string]string{"X-Partner-Ref": strings.TrimSpace(req.PartnerRef)}
	err := c.transport.doStrict(ctx, "activate", partnerCall{
		method:  http.MethodPost,
		path:    partnerBillingActivatePath,
		headers: headers,
		body:    req,
		scopes:  []string{partnerBillingActivateScope},
	}, &out)
	if err != nil {
		return ceremony.PartnerBillingActivationReceipt{}, err
	}
	if strings.TrimSpace(out.OnboardingRef) != strings.TrimSpace(req.OnboardingRef) ||
		!strings.EqualFold(strings.TrimSpace(out.SnapshotDigest), strings.TrimSpace(req.OnboardingDigest)) ||
		strings.TrimSpace(out.Status) != "ready" {
		return ceremony.PartnerBillingActivationReceipt{}, participantContractError("billing-partner-activation", "activate",
			errors.New("billing receipt does not match the pinned onboarding request"))
	}
	if len(out.AuthorizationRefs) != len(req.Packages) {
		return ceremony.PartnerBillingActivationReceipt{}, participantContractError("billing-partner-activation", "activate",
			errors.New("billing receipt authorization count does not match packages"))
	}
	seen := map[string]bool{}
	for i, ref := range out.AuthorizationRefs {
		ref = strings.TrimSpace(ref)
		if ref == "" || seen[ref] {
			return ceremony.PartnerBillingActivationReceipt{}, participantContractError("billing-partner-activation", "activate",
				errors.New("billing receipt authorization refs are incomplete or duplicate"))
		}
		seen[ref] = true
		out.AuthorizationRefs[i] = ref
	}
	return out, nil
}

var _ ceremony.PartnerBillingParticipant = (*PartnerBillingHTTPClient)(nil)
