package projectionoffset

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "projection_offsets"

var ResourceDefinition = metadata.BaseResource("ProjectionOffset", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"projection_name":  metadata.StringField("ProjectionName", "projection_name", ""),
	"partition_key":    metadata.StringField("PartitionKey", "partition_key", ""),
	"last_entry_id":    metadata.UUIDField("LastEntryID", "last_entry_id", true),
	"last_recorded_at": metadata.NullableTimeField("LastRecordedAt", "last_recorded_at"),
	"version":          metadata.BigIntField("Version", "version", false),
})
