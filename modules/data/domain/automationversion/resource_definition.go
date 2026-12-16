package automationversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "automation_versions"

var ResourceDefinition = metadata.BaseResource("AutomationVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"app_id":                   metadata.StringField("AppID", "app_id", ""),
	"automation_definition_id": metadata.StringField("AutomationDefinitionID", "automation_definition_id", ""),
	"automation_version":       metadata.IntField("AutomationVersion", "automation_version", ""),
	"definition_json":          metadata.JSONField("DefinitionJson", "definition_json"),
	"definition_digest":        metadata.StringField("DefinitionDigest", "definition_digest", ""),
	"state":                    metadata.EnumField("State", "state", []string{"draft", "published", "superseded"}),
	"published_at":             metadata.NullableTimeField("PublishedAt", "published_at"),
})
