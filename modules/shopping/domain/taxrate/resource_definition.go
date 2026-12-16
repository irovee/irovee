package taxrate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tax_rates"

var ResourceDefinition = metadata.BaseResource("TaxRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"tax_profile_id": metadata.NullableStringField("TaxProfileID", "tax_profile_id"),
	"country":        metadata.StringField("Country", "country", ""),
	"province":       metadata.NullableStringField("Province", "province"),
	"city":           metadata.NullableStringField("City", "city"),
	"name":           metadata.StringField("Name", "name", ""),
	"rate_percent":   metadata.FloatField("RatePercent", "rate_percent", false),
	"inclusive":      metadata.BoolField("Inclusive", "inclusive", "false"),
	"priority":       metadata.IntField("Priority", "priority", "1"),
	"active":         metadata.BoolField("Active", "active", "true"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
