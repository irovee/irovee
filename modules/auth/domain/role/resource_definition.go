package role

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "roles"

var ResourceDefinition = metadata.BaseResource("Role", TableName, map[string]metadata.FieldDefinition{
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":   metadata.LegacyTenantField(false),
	"name":        metadata.StringField("Name", "name", ""),
	"description": metadata.TextField("Description", "description"),
	"is_managed":  metadata.BoolField("IsManaged", "is_managed", "false"),
})
