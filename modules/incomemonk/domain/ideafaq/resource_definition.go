package ideafaq

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_faqs"

var ResourceDefinition = metadata.BaseResource("IdeaFaq", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"answer":     metadata.TextField("Answer", "answer"),
	"idea_id":    metadata.StringField("IdeaID", "idea_id", ""),
	"position":   metadata.IntField("Position", "position", ""),
	"question":   metadata.StringField("Question", "question", ""),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by": metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by": metadata.StringField("UpdatedBy", "updated_by", ""),
})
