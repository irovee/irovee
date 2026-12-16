package citizen

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "citizens"

var ResourceDefinition = metadata.BaseResource("Citizen", TableName, map[string]metadata.FieldDefinition{
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":    metadata.LegacyTenantField(false),
	"full_name":    metadata.StringField("FullName", "full_name", ""),
	"email":        metadata.NullableStringField("Email", "email"),
	"phone":        metadata.NullableStringField("Phone", "phone"),
	"national_id":  metadata.NullableStringField("NationalID", "national_id"),
	"address":      metadata.NullableStringField("Address", "address"),
	"verification": metadata.EnumField("Verification", "verification", []string{"pending", "verified", "rejected", "expired"}),
	"status":       metadata.EnumField("Status", "status", []string{"active", "inactive", "blocked", "archived"}),
})
