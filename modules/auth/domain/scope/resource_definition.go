package scope

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "scopes"

var ResourceDefinition = metadata.BaseResource("Scope", TableName, map[string]metadata.FieldDefinition{
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
	"application_id": metadata.UUIDField("ApplicationID", "application_id", false),
	"name":           metadata.StringField("Name", "name", ""),
	"description":    metadata.TextField("Description", "description"),
})
