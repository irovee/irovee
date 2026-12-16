package classinstructor

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "class_instructors"

var ResourceDefinition = metadata.BaseResource("ClassInstructor", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"class_id":      metadata.StringField("ClassID", "class_id", ""),
	"instructor_id": metadata.StringField("InstructorID", "instructor_id", ""),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"status":        metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
