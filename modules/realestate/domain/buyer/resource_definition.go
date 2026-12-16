package buyer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "buyers"

var ResourceDefinition = metadata.BaseResource("Buyer", TableName, map[string]metadata.FieldDefinition{
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":        metadata.LegacyTenantField(false),
	"lead_id":          metadata.NullableStringField("LeadID", "lead_id"),
	"full_name":        metadata.StringField("FullName", "full_name", ""),
	"email":            metadata.NullableStringField("Email", "email"),
	"phone":            metadata.StringField("Phone", "phone", ""),
	"kyc_status":       metadata.StringField("KycStatus", "kyc_status", ""),
	"pan":              metadata.NullableStringField("Pan", "pan"),
	"address":          metadata.NullableStringField("Address", "address"),
	"status":           metadata.StringField("Status", "status", ""),
	"normalized_email": metadata.NullableStringField("NormalizedEmail", "normalized_email"),
	"normalized_phone": metadata.NullableStringField("NormalizedPhone", "normalized_phone"),
	"public_pending":   metadata.BoolField("PublicPending", "public_pending", "false"),
})
