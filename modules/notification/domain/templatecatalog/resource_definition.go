package templatecatalog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "template_catalog"

var ResourceDefinition = metadata.BaseResource("TemplateCatalog", TableName, map[string]metadata.FieldDefinition{
	"legacy_id":                 metadata.NullableStringField("LegacyID", "legacy_id"),
	"scope_type":                metadata.EnumField("ScopeType", "scope_type", []string{"platform", "partner"}),
	"scope_id":                  metadata.StringField("ScopeID", "scope_id", ""),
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
