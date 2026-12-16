package employmentactionchange

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employment_action_changes"

var ResourceDefinition = metadata.BaseResource("EmploymentActionChange", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"change_sequence":             metadata.IntField("ChangeSequence", "change_sequence", ""),
	"effective_date":              metadata.TimeField("EffectiveDate", "effective_date"),
	"employment_action_id":        metadata.UUIDField("EmploymentActionID", "employment_action_id", false),
	"field_code":                  metadata.StringField("FieldCode", "field_code", ""),
	"field_definition_id":         metadata.UUIDField("FieldDefinitionID", "field_definition_id", true),
	"field_definition_version_id": metadata.UUIDField("FieldDefinitionVersionID", "field_definition_version_id", true),
	"new_value_json":              metadata.JSONField("NewValueJson", "new_value_json"),
	"old_value_json":              metadata.JSONField("OldValueJson", "old_value_json"),
	"target_type":                 metadata.EnumField("TargetType", "target_type", []string{"EMPLOYEE_CUSTOM_FIELD", "EMPLOYMENT_FIELD", "ASSIGNMENT_FIELD", "ORGANIZATION_UNIT"}),
	"unit_category":               metadata.NullableStringField("UnitCategory", "unit_category"),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
