package contentsubject

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "content_subjects"

var ResourceDefinition = metadata.BaseResource("ContentSubject", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"content_id":    metadata.StringField("ContentID", "content_id", ""),
	"content_type":  metadata.EnumField("ContentType", "content_type", []string{"tutorial", "question", "test", "interview_pack", "mock_interview", "learning_path"}),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"subject_id":    metadata.StringField("SubjectID", "subject_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
