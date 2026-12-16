package questionrole

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "question_roles"

var ResourceDefinition = metadata.BaseResource("QuestionRole", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"question_id":   metadata.StringField("QuestionID", "question_id", ""),
	"role_id":       metadata.StringField("RoleID", "role_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
