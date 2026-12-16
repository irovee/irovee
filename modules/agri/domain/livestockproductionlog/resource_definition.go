package livestockproductionlog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "livestock_production_logs"

var ResourceDefinition = metadata.BaseResource("LivestockProductionLog", TableName, map[string]metadata.FieldDefinition{
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"livestock_id":    metadata.StringField("LivestockID", "livestock_id", ""),
	"production_type": metadata.StringField("ProductionType", "production_type", ""),
	"quantity":        metadata.FloatField("Quantity", "quantity", false),
	"unit":            metadata.StringField("Unit", "unit", ""),
	"production_date": metadata.TimeField("ProductionDate", "production_date"),
	"notes":           metadata.TextField("Notes", "notes"),
})
