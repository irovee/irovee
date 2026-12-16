package audience

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "audiences"

var ResourceDefinition = metadata.BaseResource("Audience", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"name":               metadata.StringField("Name", "name", ""),
	"description":        metadata.TextField("Description", "description"),
	"default_from_name":  metadata.NullableStringField("DefaultFromName", "default_from_name"),
	"default_from_email": metadata.NullableStringField("DefaultFromEmail", "default_from_email"),
	"default_reply_to":   metadata.NullableStringField("DefaultReplyTo", "default_reply_to"),
	"settings":           metadata.JSONField("Settings", "settings"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
