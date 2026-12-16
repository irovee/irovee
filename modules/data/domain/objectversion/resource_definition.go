package objectversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "object_versions"

var ResourceDefinition = metadata.BaseResource("ObjectVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"app_id":               metadata.StringField("AppID", "app_id", ""),
	"object_definition_id": metadata.StringField("ObjectDefinitionID", "object_definition_id", ""),
	"definition_version":   metadata.IntField("DefinitionVersion", "definition_version", ""),
	"definition_json":      metadata.JSONField("DefinitionJson", "definition_json"),
	"definition_digest":    metadata.StringField("DefinitionDigest", "definition_digest", ""),
	"state":                metadata.EnumField("State", "state", []string{"draft", "published", "superseded"}),
	"published_at":         metadata.NullableTimeField("PublishedAt", "published_at"),
})
