package webhook

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "webhooks"

var ResourceDefinition = metadata.BaseResource("Webhook", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"audience_id": metadata.NullableStringField("AudienceID", "audience_id"),
	"url":         metadata.TextField("Url", "url"),
	"secret":      metadata.NullableStringField("Secret", "secret"),
	"events":      metadata.JSONField("Events", "events"),
	"enabled":     metadata.BoolField("Enabled", "enabled", "false"),
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
})
