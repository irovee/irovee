package template

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "templates"

var ResourceDefinition = metadata.BaseResource("Template", TableName, map[string]metadata.FieldDefinition{
	"name":        metadata.StringField("Name", "name", ""),
	"channel":     metadata.StringField("Channel", "channel", ""),
	"subject":     metadata.StringField("Subject", "subject", ""),
	"body":        metadata.TextField("Body", "body"),
	"locale":      metadata.StringField("Locale", "locale", ""),
	"provider_id": metadata.UUIDField("ProviderID", "provider_id", true),
	"enabled":     metadata.BoolField("Enabled", "enabled", "true"),
})
