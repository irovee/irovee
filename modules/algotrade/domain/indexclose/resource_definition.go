package indexclose

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "index_closes"

var ResourceDefinition = metadata.BaseResource("IndexClose", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"session_date":    metadata.TimeField("SessionDate", "session_date"),
	"index_name":      metadata.StringField("IndexName", "index_name", ""),
	"close":           metadata.NumericField("Close", "close", false),
	"source_checksum": metadata.StringField("SourceChecksum", "source_checksum", ""),
	"provider":        metadata.StringField("Provider", "provider", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"source":          metadata.StringField("Source", "source", ""),
})
