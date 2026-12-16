package country

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "countries"

var ResourceDefinition = metadata.BaseResource("Country", TableName, map[string]metadata.FieldDefinition{
	"currency_id":      metadata.UUIDField("CurrencyID", "currency_id", true),
	"effective_from":   metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"iso_alpha2":       metadata.StringField("IsoAlpha2", "iso_alpha2", ""),
	"iso_alpha3":       metadata.StringField("IsoAlpha3", "iso_alpha3", ""),
	"iso_numeric":      metadata.StringField("IsoNumeric", "iso_numeric", ""),
	"last_verified_at": metadata.NullableTimeField("LastVerifiedAt", "last_verified_at"),
	"name":             metadata.StringField("Name", "name", ""),
	"nationality_name": metadata.NullableStringField("NationalityName", "nationality_name"),
	"phone_code":       metadata.NullableStringField("PhoneCode", "phone_code"),
	"source_reference": metadata.NullableStringField("SourceReference", "source_reference"),
	"source_system":    metadata.NullableStringField("SourceSystem", "source_system"),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"timezone_json":    metadata.JSONField("TimezoneJson", "timezone_json"),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
