package city

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cities"

var ResourceDefinition = metadata.BaseResource("City", TableName, map[string]metadata.FieldDefinition{
	"code":              metadata.NullableStringField("Code", "code"),
	"country_id":        metadata.UUIDField("CountryID", "country_id", false),
	"effective_from":    metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":      metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"last_verified_at":  metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"name":              metadata.StringField("Name", "name", ""),
	"source_reference":  metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":     metadata.NullableStringField("SourceSystem", "source_system"),
	"state_province_id": metadata.UUIDField("StateProvinceID", "state_province_id", true),
	"status":            metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"timezone":          metadata.NullableStringField("Timezone", "timezone"),
	"version":           metadata.BigIntField("Version", "version", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
