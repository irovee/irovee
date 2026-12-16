package taxoverride

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tax_overrides"

var ResourceDefinition = metadata.BaseResource("TaxOverride", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"tax_profile_id": metadata.NullableStringField("TaxProfileID", "tax_profile_id"),
	"target_type":    metadata.StringField("TargetType", "target_type", ""),
	"target_id":      metadata.StringField("TargetID", "target_id", ""),
	"taxable":        metadata.BoolField("Taxable", "taxable", "true"),
	"rate_percent":   metadata.FloatField("RatePercent", "rate_percent", false),
	"inclusive":      metadata.BoolField("Inclusive", "inclusive", "false"),
	"active":         metadata.BoolField("Active", "active", "true"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
