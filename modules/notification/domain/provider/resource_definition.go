package provider

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "providers"

var ResourceDefinition = metadata.BaseResource("Provider", TableName, map[string]metadata.FieldDefinition{
	"name":       metadata.StringField("Name", "name", ""),
	"channel":    metadata.StringField("Channel", "channel", ""),
	"type":       metadata.StringField("Type", "type", ""),
	"settings":   metadata.JSONField("Settings", "settings"),
	"enabled":    metadata.BoolField("Enabled", "enabled", "true"),
	"is_default": metadata.BoolField("IsDefault", "is_default", "false"),
	"status":     metadata.StringField("Status", "status", ""),
	"from_name":  metadata.StringField("FromName", "from_name", ""),
	"from_email": metadata.StringField("FromEmail", "from_email", ""),
})
