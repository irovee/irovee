package preference

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "preferences"

var ResourceDefinition = metadata.BaseResource("Preference", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"user_id":    metadata.StringField("UserID", "user_id", ""),
	"channel":    metadata.StringField("Channel", "channel", ""),
	"enabled":    metadata.BoolField("Enabled", "enabled", "false"),
	"settings":   metadata.JSONField("Settings", "settings"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"user_ref":   metadata.NullableStringField("UserRef", "user_ref"),
	"topic":      metadata.NullableStringField("Topic", "topic"),
})
