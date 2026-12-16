package configurationaudit

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "configuration_audits"

var ResourceDefinition = metadata.BaseResource("ConfigurationAudit", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"action":        metadata.StringField("Action", "action", ""),
	"resource_type": metadata.StringField("ResourceType", "resource_type", ""),
	"resource_key":  metadata.StringField("ResourceKey", "resource_key", ""),
	"metadata":      metadata.JSONField("Metadata", "metadata"),
	"actor_id":      metadata.StringField("ActorID", "actor_id", ""),
})
