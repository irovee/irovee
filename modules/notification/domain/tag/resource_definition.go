package tag

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tags"

var ResourceDefinition = metadata.BaseResource("Tag", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"audience_id": metadata.StringField("AudienceID", "audience_id", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
})
