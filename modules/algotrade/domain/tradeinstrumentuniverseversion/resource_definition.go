package tradeinstrumentuniverseversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_instrument_universe_versions"

var ResourceDefinition = metadata.BaseResource("TradeInstrumentUniverseVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"available_at":   metadata.TimeField("AvailableAt", "available_at"),
	"content_hash":   metadata.TextField("ContentHash", "content_hash"),
	"selection_spec": metadata.JSONField("SelectionSpec", "selection_spec"),
	"universe_id":    metadata.UUIDField("UniverseID", "universe_id", false),
	"version":        metadata.IntField("Version", "version", ""),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
