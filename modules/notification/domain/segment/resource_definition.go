package segment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "segments"

var ResourceDefinition = metadata.BaseResource("Segment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"audience_id": metadata.StringField("AudienceID", "audience_id", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"type":        metadata.StringField("Type", "type", ""),
	"definition":  metadata.JSONField("Definition", "definition"),
	"status":      metadata.StringField("Status", "status", ""),
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
})
