package journey

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journeys"

var ResourceDefinition = metadata.BaseResource("Journey", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"audience_id":    metadata.StringField("AudienceID", "audience_id", ""),
	"name":           metadata.StringField("Name", "name", ""),
	"status":         metadata.StringField("Status", "status", ""),
	"trigger_type":   metadata.StringField("TriggerType", "trigger_type", ""),
	"trigger_config": metadata.JSONField("TriggerConfig", "trigger_config"),
	"entry_rules":    metadata.JSONField("EntryRules", "entry_rules"),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
