package partneradapters

// Strict HTTP implementation of ceremony.PartnerSignupGateway for the
// Billing-owned public partner signup participant. Fixed-shape responses and
// contract validation fail closed; tests use httptest servers.

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/irovee/irovee/modules/auth/internal/ceremony"
	"github.com/irovee/irovee/modules/auth/store"
)

const (
	partnerSignupOfferReadScope     = "billing.partner_signup.offer.read"
	partnerSignupEnrollmentWriteScp = "billing.partner_signup.enrollment.create"
	partnerSignupEnrollmentReadScp  = "billing.partner_signup.enrollment.read"
)

// PartnerSignupHTTPClient talks to the Billing partner-signup endpoints.
type PartnerSignupHTTPClient struct {
	transport *partnerHTTPTransport
}

// NewPartnerSignupHTTPClient validates config and builds the signup client.
func NewPartnerSignupHTTPClient(cfg PartnerHTTPClientConfig) (*PartnerSignupHTTPClient, error) {
	transport, err := newPartnerHTTPTransport("billing-partner-signup", cfg)
	if err != nil {
		return nil, err
	}
	return &PartnerSignupHTTPClient{transport: transport}, nil
}

type partnerSignupOffersEnvelope struct {
	Offers *[]ceremony.PartnerSignupOffer `json:"offers"`
}

func partnerSignupIdentityHeaders(partnerID, applicationID, tenantID string) map[string]string {
	headers := map[string]string{}
	if strings.TrimSpace(partnerID) != "" {
		headers["X-Partner-Ref"] = strings.TrimSpace(partnerID)
	}
	if strings.TrimSpace(applicationID) != "" {
		headers["X-Application-ID"] = strings.TrimSpace(applicationID)
	}
	if strings.TrimSpace(tenantID) != "" {
		headers["X-TENANT-ID"] = strings.TrimSpace(tenantID)
	}
	return headers
}

// Offers lists public signup offers scoped to the resolved partner host.
func (c *PartnerSignupHTTPClient) Offers(ctx context.Context, p store.PartnerEntryPartner) ([]ceremony.PartnerSignupOffer, error) {
	if c == nil || c.transport == nil {
		return nil, participantContractError("billing-partner-signup", "offers", errors.New("client is not configured"))
	}
	if strings.TrimSpace(p.ID) == "" {
		return nil, participantContractError("billing-partner-signup", "offers", errors.New("partner identity is required"))
	}
	var envelope partnerSignupOffersEnvelope
	err := c.transport.doStrict(ctx, "offers", partnerCall{
		method:  http.MethodGet,
		path:    "/v1/internal/partner-signup/offers?partner_ref=" + url.QueryEscape(strings.TrimSpace(p.ID)),
		headers: partnerSignupIdentityHeaders(p.ID, p.ApplicationID, p.BillingTenantID),
		scopes:  []string{partnerSignupOfferReadScope},
	}, &envelope)
	if err != nil {
		return nil, err
	}
	if envelope.Offers == nil {
		return nil, participantContractError("billing-partner-signup", "offers", errors.New("response missing offers field"))
	}
	offers := append([]ceremony.PartnerSignupOffer(nil), (*envelope.Offers)...)
	for i := range offers {
		offers[i].OfferVersionRef = strings.TrimSpace(offers[i].OfferVersionRef)
		if offers[i].OfferVersionRef == "" {
			return nil, participantContractError("billing-partner-signup", "offers", errors.New("offer lacks offer_version_ref"))
		}
	}
	return offers, nil
}

// Enroll creates (or idempotently replays) a partner signup enrollment.
func (c *PartnerSignupHTTPClient) Enroll(ctx context.Context, req ceremony.PartnerSignupEnrollmentRequest) (ceremony.PartnerSignupEnrollment, error) {
	var out ceremony.PartnerSignupEnrollment
	if c == nil || c.transport == nil {
		return out, participantContractError("billing-partner-signup", "enroll", errors.New("client is not configured"))
	}
	if strings.TrimSpace(req.SignupRef) == "" || strings.TrimSpace(req.PartnerRef) == "" ||
		strings.TrimSpace(req.OfferVersionRef) == "" || strings.TrimSpace(req.CustomerName) == "" ||
		strings.TrimSpace(req.CustomerCode) == "" || strings.TrimSpace(req.AdministratorName) == "" {
		return out, participantContractError("billing-partner-signup", "enroll", errors.New("signup enrollment request is incomplete"))
	}
	err := c.transport.doStrict(ctx, "enroll", partnerCall{
		method:  http.MethodPost,
		path:    "/v1/internal/partner-signup/enrollments",
		headers: partnerSignupIdentityHeaders(req.PartnerRef, req.ApplicationID, req.BillingTenantID),
		body:    req,
		scopes:  []string{partnerSignupEnrollmentWriteScp},
	}, &out)
	if err != nil {
		return ceremony.PartnerSignupEnrollment{}, err
	}
	if err := validatePartnerSignupEnrollment(out, ""); err != nil {
		return ceremony.PartnerSignupEnrollment{}, participantContractError("billing-partner-signup", "enroll", err)
	}
	return out, nil
}

// Status reads the enrollment status for the exact enrollment reference.
func (c *PartnerSignupHTTPClient) Status(ctx context.Context, p store.PartnerEntryPartner, ref string) (ceremony.PartnerSignupEnrollment, error) {
	var out ceremony.PartnerSignupEnrollment
	if c == nil || c.transport == nil {
		return out, participantContractError("billing-partner-signup", "status", errors.New("client is not configured"))
	}
	ref = strings.TrimSpace(ref)
	if strings.TrimSpace(p.ID) == "" || ref == "" {
		return out, participantContractError("billing-partner-signup", "status", errors.New("partner and enrollment reference are required"))
	}
	err := c.transport.doStrict(ctx, "status", partnerCall{
		method:  http.MethodGet,
		path:    "/v1/internal/partner-signup/enrollments/" + url.PathEscape(ref),
		headers: partnerSignupIdentityHeaders(p.ID, p.ApplicationID, p.BillingTenantID),
		scopes:  []string{partnerSignupEnrollmentReadScp},
	}, &out)
	if err != nil {
		return ceremony.PartnerSignupEnrollment{}, err
	}
	if err := validatePartnerSignupEnrollment(out, ref); err != nil {
		return ceremony.PartnerSignupEnrollment{}, participantContractError("billing-partner-signup", "status", err)
	}
	return out, nil
}

func validatePartnerSignupEnrollment(out ceremony.PartnerSignupEnrollment, expectedRef string) error {
	if strings.TrimSpace(out.EnrollmentRef) == "" {
		return errors.New("enrollment response lacks enrollment_ref")
	}
	if expectedRef != "" && strings.TrimSpace(out.EnrollmentRef) != strings.TrimSpace(expectedRef) {
		return errors.New("enrollment response reference does not match the request")
	}
	switch strings.TrimSpace(out.Status) {
	case "submitted", "payment_required", "provisioning", "active", "failed":
	default:
		return errors.New("enrollment response has an unsupported status")
	}
	return nil
}

var _ ceremony.PartnerSignupGateway = (*PartnerSignupHTTPClient)(nil)
