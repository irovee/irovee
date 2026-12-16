package customfieldregistrydefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_field_registry_definitions"

var ResourceDefinition = metadata.BaseResource("CustomFieldRegistryDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"entity_type":       metadata.StringField("EntityType", "entity_type", ""),
	"code":              metadata.StringField("Code", "code", ""),
	"active_version_id": metadata.UUIDField("ActiveVersionID", "active_version_id", true),
	"status":            metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"source_event_id":   metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_updated_at": metadata.TimeField("SourceUpdatedAt", "source_updated_at"),
	"synced_at":         metadata.TimeField("SyncedAt", "synced_at"),
})
