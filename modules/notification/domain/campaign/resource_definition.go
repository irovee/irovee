package campaign

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "campaigns"

var ResourceDefinition = metadata.BaseResource("Campaign", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"audience_id":  metadata.StringField("AudienceID", "audience_id", ""),
	"template_id":  metadata.NullableStringField("TemplateID", "template_id"),
	"provider_id":  metadata.NullableStringField("ProviderID", "provider_id"),
	"name":         metadata.StringField("Name", "name", ""),
	"subject":      metadata.NullableStringField("Subject", "subject"),
	"type":         metadata.StringField("Type", "type", ""),
	"status":       metadata.StringField("Status", "status", ""),
	"settings":     metadata.JSONField("Settings", "settings"),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
	"scheduled_at": metadata.NullableTimeField("ScheduledAt", "scheduled_at"),
	"sent_at":      metadata.NullableTimeField("SentAt", "sent_at"),
})
