package tradeinstrumentuniversemember

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_instrument_universe_members"

var ResourceDefinition = metadata.BaseResource("TradeInstrumentUniverseMember", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"available_at":        metadata.TimeField("AvailableAt", "available_at"),
	"dataset_snapshot_id": metadata.UUIDField("DatasetSnapshotID", "dataset_snapshot_id", false),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"instrument_id":       metadata.UUIDField("InstrumentID", "instrument_id", false),
	"reason":              metadata.JSONField("Reason", "reason"),
	"universe_version_id": metadata.UUIDField("UniverseVersionID", "universe_version_id", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
