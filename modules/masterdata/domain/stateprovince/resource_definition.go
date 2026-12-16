package stateprovince

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "state_provinces"

var ResourceDefinition = metadata.BaseResource("StateProvince", TableName, map[string]metadata.FieldDefinition{
	"code":             metadata.StringField("Code", "code", ""),
	"country_id":       metadata.UUIDField("CountryID", "country_id", false),
	"effective_from":   metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"last_verified_at": metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"name":             metadata.StringField("Name", "name", ""),
	"source_reference": metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":    metadata.NullableStringField("SourceSystem", "source_system"),
	"state_type":       metadata.NullableStringField("StateType", "state_type"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
