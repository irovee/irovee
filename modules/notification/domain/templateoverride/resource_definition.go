package templateoverride

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "template_overrides"

var ResourceDefinition = metadata.BaseResource("TemplateOverride", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"template_key":              metadata.StringField("TemplateKey", "template_key", ""),
	"channel":                   metadata.StringField("Channel", "channel", ""),
	"locale":                    metadata.StringField("Locale", "locale", ""),
	"version":                   metadata.IntField("Version", "version", ""),
	"notification_class":        metadata.EnumField("NotificationClass", "notification_class", []string{"transactional", "operational", "marketing"}),
	"subject":                   metadata.TextField("Subject", "subject"),
	"body":                      metadata.TextField("Body", "body"),
	"variables":                 metadata.JSONField("Variables", "variables"),
	"platform_delivery_allowed": metadata.BoolField("PlatformDeliveryAllowed", "platform_delivery_allowed", "false"),
	"status":                    metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"created_by":                metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                metadata.StringField("UpdatedBy", "updated_by", ""),
})
