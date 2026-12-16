package jurisdiction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "jurisdictions"

var ResourceDefinition = metadata.BaseResource("Jurisdiction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"code":         metadata.StringField("Code", "code", ""),
	"country_code": metadata.StringField("CountryCode", "country_code", ""),
	"level":        metadata.EnumField("Level", "level", []string{"country", "state", "province", "city", "special"}),
	"name":         metadata.StringField("Name", "name", ""),
	"parent_ref":   metadata.NullableStringField("ParentRef", "parent_ref"),
	"status":       metadata.EnumField("Status", "status", []string{"active", "inactive"}),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
