package language

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "languages"

var ResourceDefinition = metadata.BaseResource("Language", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"language_code":  metadata.StringField("LanguageCode", "language_code", ""),
	"iso_639_3_code": metadata.NullableStringField("Iso6393Code", "iso_639_3_code"),
	"name":           metadata.StringField("Name", "name", ""),
	"native_name":    metadata.NullableStringField("NativeName", "native_name"),
	"script_id":      metadata.UUIDField("ScriptID", "script_id", true),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
})
