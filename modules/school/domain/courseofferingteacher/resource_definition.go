package courseofferingteacher

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "course_offering_teachers"

var ResourceDefinition = metadata.BaseResource("CourseOfferingTeacher", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"course_offering_id": metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_primary":         metadata.BoolField("IsPrimary", "is_primary", "false"),
	"role_type_id":       metadata.UUIDField("RoleTypeID", "role_type_id", true),
	"staff_profile_id":   metadata.UUIDField("StaffProfileID", "staff_profile_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
