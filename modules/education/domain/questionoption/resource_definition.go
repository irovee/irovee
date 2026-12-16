package questionoption

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "question_options"

var ResourceDefinition = metadata.BaseResource("QuestionOption", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"body":          metadata.TextField("Body", "body"),
	"display_order": metadata.IntField("DisplayOrder", "display_order", "0"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"option_key":    metadata.StringField("OptionKey", "option_key", ""),
	"question_id":   metadata.StringField("QuestionID", "question_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
