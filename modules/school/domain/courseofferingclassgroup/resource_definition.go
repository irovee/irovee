package courseofferingclassgroup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "course_offering_class_groups"

var ResourceDefinition = metadata.BaseResource("CourseOfferingClassGroup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"class_group_id":     metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"course_offering_id": metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
