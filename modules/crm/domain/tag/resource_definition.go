package tag

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tags"

var ResourceDefinition = metadata.BaseResource("Tag", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"color":           metadata.NullableStringField("Color", "color"),
	"description":     metadata.TextField("Description", "description"),
	"name":            metadata.StringField("Name", "name", ""),
	"status":          metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id": metadata.UUIDField("OrganizationID", "organization_id", false),
})
