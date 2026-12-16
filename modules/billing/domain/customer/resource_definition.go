package customer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customers"

var ResourceDefinition = metadata.BaseResource("Customer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"billing_country": metadata.StringField("BillingCountry", "billing_country", ""),
	"customer_key":    metadata.StringField("CustomerKey", "customer_key", ""),
	"customer_type":   metadata.EnumField("CustomerType", "customer_type", []string{"individual", "organization"}),
	"display_name":    metadata.StringField("DisplayName", "display_name", ""),
	"email":           metadata.NullableStringField("Email", "email"),
	"external_refs":   metadata.JSONField("ExternalRefs", "external_refs"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "delinquent", "suspended", "archived"}),
	"tax_identifier":  metadata.NullableStringField("TaxIdentifier", "tax_identifier"),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"auth_subject_id": metadata.UUIDField("AuthSubjectID", "auth_subject_id", true),
})
