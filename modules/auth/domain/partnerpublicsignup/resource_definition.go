package partnerpublicsignup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_public_signups"

var ResourceDefinition = metadata.BaseResource("PartnerPublicSignup", TableName, map[string]metadata.FieldDefinition{
	"entry_host":             metadata.TextField("EntryHost", "entry_host"),
	"signup_session_id":      metadata.UUIDField("SignupSessionID", "signup_session_id", false),
	"idempotency_key":        metadata.TextField("IdempotencyKey", "idempotency_key"),
	"offer_version_ref":      metadata.UUIDField("OfferVersionRef", "offer_version_ref", false),
	"customer_name":          metadata.TextField("CustomerName", "customer_name"),
	"customer_code":          metadata.TextField("CustomerCode", "customer_code"),
	"administrator_name":     metadata.TextField("AdministratorName", "administrator_name"),
	"branding_json":          metadata.JSONField("BrandingJson", "branding_json"),
	"billing_enrollment_ref": metadata.TextField("BillingEnrollmentRef", "billing_enrollment_ref"),
	"status":                 metadata.TextField("Status", "status"),
	"customer_url":           metadata.TextField("CustomerUrl", "customer_url"),
	"checkout_json":          metadata.JSONField("CheckoutJson", "checkout_json"),
	"failure_code":           metadata.TextField("FailureCode", "failure_code"),
	"request_digest":         metadata.TextField("RequestDigest", "request_digest"),
})
