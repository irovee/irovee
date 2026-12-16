package customer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customers"

var ResourceDefinition = metadata.BaseResource("Customer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"account_id":                metadata.UUIDField("AccountID", "account_id", false),
	"primary_contact_id":        metadata.UUIDField("PrimaryContactID", "primary_contact_id", false),
	"classification":            metadata.EnumField("Classification", "classification", []string{"b2b", "b2c"}),
	"status":                    metadata.EnumField("Status", "status", []string{"active", "pending_duplicate_review", "suspended", "closed", "merged"}),
	"billing_contact_point_id":  metadata.UUIDField("BillingContactPointID", "billing_contact_point_id", false),
	"shipping_contact_point_id": metadata.UUIDField("ShippingContactPointID", "shipping_contact_point_id", false),
	"credit_profile_ref":        metadata.TextField("CreditProfileRef", "credit_profile_ref"),
	"credit_profile_version":    metadata.TextField("CreditProfileVersion", "credit_profile_version"),
	"credit_profile_digest":     metadata.StringField("CreditProfileDigest", "credit_profile_digest", ""),
	"merged_into_customer_id":   metadata.UUIDField("MergedIntoCustomerID", "merged_into_customer_id", true),
	"aggregate_version":         metadata.BigIntField("AggregateVersion", "aggregate_version", false),
	"billing_account_ref":       metadata.UUIDField("BillingAccountRef", "billing_account_ref", true),
	"billing_account_version":   metadata.StringField("BillingAccountVersion", "billing_account_version", ""),
	"billing_account_digest":    metadata.StringField("BillingAccountDigest", "billing_account_digest", ""),
})
