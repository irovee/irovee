package studenthealthcondition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_health_conditions"

var ResourceDefinition = metadata.BaseResource("StudentHealthCondition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"care_instructions": metadata.TextField("CareInstructions", "care_instructions"),
	"condition_name":    metadata.StringField("ConditionName", "condition_name", ""),
	"diagnosed_on":      metadata.NullableTimeField("DiagnosedOn", "diagnosed_on"),
	"status":            metadata.EnumField("Status", "status", []string{"ACTIVE", "MANAGED", "RESOLVED"}),
	"student_id":        metadata.UUIDField("StudentID", "student_id", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
