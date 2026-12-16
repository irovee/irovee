package cropplan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "crop_plans"

var ResourceDefinition = metadata.BaseResource("CropPlan", TableName, map[string]metadata.FieldDefinition{
	"created_by":            metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":            metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":             metadata.LegacyTenantField(false),
	"field_id":              metadata.StringField("FieldID", "field_id", ""),
	"season_id":             metadata.StringField("SeasonID", "season_id", ""),
	"crop_type":             metadata.StringField("CropType", "crop_type", ""),
	"planned_area_acres":    metadata.FloatField("PlannedAreaAcres", "planned_area_acres", false),
	"planned_start_date":    metadata.NullableTimeField("PlannedStartDate", "planned_start_date"),
	"planned_end_date":      metadata.NullableTimeField("PlannedEndDate", "planned_end_date"),
	"budget_amount":         metadata.FloatField("BudgetAmount", "budget_amount", false),
	"expected_yield_amount": metadata.FloatField("ExpectedYieldAmount", "expected_yield_amount", false),
	"actual_yield_amount":   metadata.FloatField("ActualYieldAmount", "actual_yield_amount", false),
	"missing_yield_reason":  metadata.NullableStringField("MissingYieldReason", "missing_yield_reason"),
	"status":                metadata.EnumField("Status", "status", []string{"draft", "approved", "in_progress", "completed", "cancelled"}),
})
