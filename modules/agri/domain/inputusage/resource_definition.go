package inputusage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "input_usages"

var ResourceDefinition = metadata.BaseResource("InputUsage", TableName, map[string]metadata.FieldDefinition{
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
	"farm_id":             metadata.StringField("FarmID", "farm_id", ""),
	"field_id":            metadata.NullableStringField("FieldID", "field_id"),
	"task_id":             metadata.NullableStringField("TaskID", "task_id"),
	"crop_plan_id":        metadata.NullableStringField("CropPlanID", "crop_plan_id"),
	"livestock_id":        metadata.NullableStringField("LivestockID", "livestock_id"),
	"input_type":          metadata.StringField("InputType", "input_type", ""),
	"quantity":            metadata.FloatField("Quantity", "quantity", false),
	"unit":                metadata.StringField("Unit", "unit", ""),
	"cost_amount":         metadata.FloatField("CostAmount", "cost_amount", false),
	"currency_code":       metadata.NullableStringField("CurrencyCode", "currency_code"),
	"usage_date":          metadata.TimeField("UsageDate", "usage_date"),
	"shopping_product_id": metadata.NullableStringField("ShoppingProductID", "shopping_product_id"),
	"shopping_order_id":   metadata.NullableStringField("ShoppingOrderID", "shopping_order_id"),
	"notes":               metadata.TextField("Notes", "notes"),
})
