package subject

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subjects"

var ResourceDefinition = metadata.BaseResource("Subject", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"category_id":     metadata.NullableStringField("CategoryID", "category_id"),
	"description":     metadata.TextField("Description", "description"),
	"difficulty_max":  metadata.NullableStringField("DifficultyMax", "difficulty_max"),
	"difficulty_min":  metadata.NullableStringField("DifficultyMin", "difficulty_min"),
	"display_order":   metadata.IntField("DisplayOrder", "display_order", "0"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"name":            metadata.StringField("Name", "name", ""),
	"published_at":    metadata.NullableTimeField("PublishedAt", "published_at"),
	"slug":            metadata.StringField("Slug", "slug", ""),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "in_review", "changes_requested", "approved", "published", "rejected", "archived", "retired"}),
	"target_audience": metadata.NullableStringField("TargetAudience", "target_audience"),
	"visibility":      metadata.EnumField("Visibility", "visibility", []string{"private", "tenant", "public"}),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"is_free":         metadata.BoolField("IsFree", "is_free", "false"),
})
