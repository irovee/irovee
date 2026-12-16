package timezone

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "time_zones"

var ResourceDefinition = metadata.BaseResource("TimeZone", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"iana_name":      metadata.StringField("IanaName", "iana_name", ""),
	"windows_name":   metadata.NullableStringField("WindowsName", "windows_name"),
	"country_id":     metadata.UUIDField("CountryID", "country_id", true),
	"tzdb_version":   metadata.StringField("TzdbVersion", "tzdb_version", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
})
