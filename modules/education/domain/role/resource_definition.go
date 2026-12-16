package role

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "roles"

var ResourceDefinition = metadata.BaseResource("Role", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"family":        metadata.NullableStringField("Family", "family"),
	"level":         metadata.NullableStringField("Level", "level"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"name":          metadata.StringField("Name", "name", ""),
	"slug":          metadata.StringField("Slug", "slug", ""),
	"status":        metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
