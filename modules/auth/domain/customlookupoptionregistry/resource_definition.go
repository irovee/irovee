package customlookupoptionregistry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "custom_lookup_option_registry"

var ResourceDefinition = metadata.BaseResource("CustomLookupOptionRegistry", TableName, map[string]metadata.FieldDefinition{
	"option_id":         metadata.UUIDField("OptionID", "option_id", false),
	"tenant_id":         metadata.LegacyTenantField(false),
	"lookup_id":         metadata.UUIDField("LookupID", "lookup_id", false),
	"code":              metadata.StringField("Code", "code", ""),
	"status":            metadata.StringField("Status", "status", ""),
	"source_event_id":   metadata.StringField("SourceEventID", "source_event_id", ""),
	"source_updated_at": metadata.TimeField("SourceUpdatedAt", "source_updated_at"),
	"synced_at":         metadata.TimeField("SyncedAt", "synced_at"),
})
