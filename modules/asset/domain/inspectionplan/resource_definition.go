package inspectionplan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inspection_plans"

var ResourceDefinition = metadata.BaseResource("InspectionPlan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"version_no":              metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"class_id":                metadata.UUIDField("ClassID", "class_id", true),
	"asset_id":                metadata.UUIDField("AssetID", "asset_id", true),
	"plan_code":               metadata.StringField("PlanCode", "plan_code", ""),
	"interval_days":           metadata.IntField("IntervalDays", "interval_days", ""),
	"workflow_definition_ref": metadata.NullableStringField("WorkflowDefinitionRef", "workflow_definition_ref"),
	"status":                  metadata.EnumField("Status", "status", []string{"active", "retired"}),
})
