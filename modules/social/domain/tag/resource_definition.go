package tag

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tags"

var ResourceDefinition = metadata.BaseResource("Tag", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"name":       metadata.StringField("Name", "name", ""),
	"color":      metadata.NullableStringField("Color", "color"),
	"status":     metadata.StringField("Status", "status", ""),
	"metadata":   metadata.JSONField("Metadata", "metadata"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
