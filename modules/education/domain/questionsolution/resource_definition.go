package questionsolution

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "question_solutions"

var ResourceDefinition = metadata.BaseResource("QuestionSolution", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"approach":      metadata.TextField("Approach", "approach"),
	"code":          metadata.TextField("Code", "code"),
	"code_language": metadata.NullableStringField("CodeLanguage", "code_language"),
	"explanation":   metadata.TextField("Explanation", "explanation"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"question_id":   metadata.StringField("QuestionID", "question_id", ""),
	"references":    metadata.JSONField("References", "references"),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
