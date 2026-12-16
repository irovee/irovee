package assessmentschedule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assessment_schedules"

var ResourceDefinition = metadata.BaseResource("AssessmentSchedule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"assessment_definition_id": metadata.UUIDField("AssessmentDefinitionID", "assessment_definition_id", false),
	"class_group_id":           metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"ends_at":                  metadata.TimeField("EndsAt", "ends_at"),
	"room_id":                  metadata.UUIDField("RoomID", "room_id", true),
	"starts_at":                metadata.TimeField("StartsAt", "starts_at"),
	"status":                   metadata.EnumField("Status", "status", []string{"PLANNED", "OPEN", "COMPLETED", "CANCELLED"}),
	"version":                  metadata.BigIntField("Version", "version", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
