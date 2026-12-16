package trademarketdatasnapshotpart

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_market_data_snapshot_parts"

var ResourceDefinition = metadata.BaseResource("TradeMarketDataSnapshotPart", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"available_through": metadata.TimeField("AvailableThrough", "available_through"),
	"checksum":          metadata.TextField("Checksum", "checksum"),
	"document_ref":      metadata.TextField("DocumentRef", "document_ref"),
	"part_key":          metadata.TextField("PartKey", "part_key"),
	"row_count":         metadata.BigIntField("RowCount", "row_count", false),
	"snapshot_id":       metadata.UUIDField("SnapshotID", "snapshot_id", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
