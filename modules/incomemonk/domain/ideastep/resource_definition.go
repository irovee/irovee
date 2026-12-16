package ideastep

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "idea_steps"

var ResourceDefinition = metadata.BaseResource("IdeaStep", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"description":    metadata.TextField("Description", "description"),
	"estimated_time": metadata.NullableStringField("EstimatedTime", "estimated_time"),
	"idea_id":        metadata.StringField("IdeaID", "idea_id", ""),
	"position":       metadata.IntField("Position", "position", ""),
	"required":       metadata.BoolField("Required", "required", "true"),
	"title":          metadata.StringField("Title", "title", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
