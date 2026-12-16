package subjectcategory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subject_categories"

var ResourceDefinition = metadata.BaseResource("SubjectCategory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"description":   metadata.TextField("Description", "description"),
	"display_order": metadata.IntField("DisplayOrder", "display_order", "0"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"slug":          metadata.StringField("Slug", "slug", ""),
	"status":        metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
