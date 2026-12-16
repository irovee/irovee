package trademarketdataimportrow

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_market_data_import_rows"

var ResourceDefinition = metadata.BaseResource("TradeMarketDataImportRow", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"snapshot_id":     metadata.UUIDField("SnapshotID", "snapshot_id", false),
	"logical_key":     metadata.StringField("LogicalKey", "logical_key", ""),
	"session_date":    metadata.TimeField("SessionDate", "session_date"),
	"symbol":          metadata.StringField("Symbol", "symbol", ""),
	"isin":            metadata.StringField("Isin", "isin", ""),
	"payload":         metadata.JSONField("Payload", "payload"),
	"source_checksum": metadata.StringField("SourceChecksum", "source_checksum", ""),
	"evidence_tier":   metadata.EnumField("EvidenceTier", "evidence_tier", []string{"research", "certified"}),
	"created_by":      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":      metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
