package partner

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partners"

var ResourceDefinition = metadata.BaseResource("Partner", TableName, map[string]metadata.FieldDefinition{
	"name":              metadata.StringField("Name", "name", ""),
	"slug":              metadata.StringField("Slug", "slug", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"brand_config_json": metadata.JSONField("BrandConfigJson", "brand_config_json"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	// legacy: carried-over signup_billing_tenant_id (descriptor/reference, not a scope discriminator).
	"signup_billing_tenant_id": metadata.LegacyCarried(metadata.UUIDField("SignupBillingTenantID", "signup_billing_tenant_id", true)),
})
