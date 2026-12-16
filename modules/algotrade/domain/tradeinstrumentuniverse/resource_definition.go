package tradeinstrumentuniverse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_instrument_universes"

var ResourceDefinition = metadata.BaseResource("TradeInstrumentUniverse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"key":        metadata.TextField("Key", "key"),
	"name":       metadata.TextField("Name", "name"),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
