package currency

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "currencies"

var ResourceDefinition = metadata.BaseResource("Currency", TableName, map[string]metadata.FieldDefinition{
	"decimal_places":   metadata.IntField("DecimalPlaces", "decimal_places", "2"),
	"effective_from":   metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"iso_code":         metadata.StringField("IsoCode", "iso_code", ""),
	"last_verified_at": metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"name":             metadata.StringField("Name", "name", ""),
	"source_reference": metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":    metadata.NullableStringField("SourceSystem", "source_system"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"symbol":           metadata.NullableStringField("Symbol", "symbol"),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
