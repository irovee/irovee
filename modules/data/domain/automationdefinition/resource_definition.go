package automationdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "automation_definitions"

var ResourceDefinition = metadata.BaseResource("AutomationDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"app_id":             metadata.StringField("AppID", "app_id", ""),
	"automation_key":     metadata.StringField("AutomationKey", "automation_key", ""),
	"trigger_object_key": metadata.StringField("TriggerObjectKey", "trigger_object_key", ""),
	"trigger_event":      metadata.EnumField("TriggerEvent", "trigger_event", []string{"before_create", "after_create", "before_update", "after_update", "before_delete", "after_delete"}),
	"priority":           metadata.IntField("Priority", "priority", "100"),
	"condition_json":     metadata.JSONField("ConditionJson", "condition_json"),
	"actions_json":       metadata.JSONField("ActionsJson", "actions_json"),
	"enabled":            metadata.BoolField("Enabled", "enabled", "false"),
	"version":            metadata.BigIntField("Version", "version", false),
	"current_version":    metadata.IntField("CurrentVersion", "current_version", "1"),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
})
