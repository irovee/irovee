package gatesnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "gate_snapshots"

var ResourceDefinition = metadata.BaseResource("GateSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"session_date":    metadata.TimeField("SessionDate", "session_date"),
	"symbol":          metadata.StringField("Symbol", "symbol", ""),
	"mwpl_pct":        metadata.NumericField("MwplPct", "mwpl_pct", true),
	"delivery_pct":    metadata.NumericField("DeliveryPct", "delivery_pct", true),
	"pcrx100":         metadata.NumericField("Pcrx100", "pcrx100", true),
	"banned":          metadata.BoolField("Banned", "banned", "false"),
	"source_checksum": metadata.StringField("SourceChecksum", "source_checksum", ""),
	"provider":        metadata.StringField("Provider", "provider", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"source":          metadata.StringField("Source", "source", ""),
})
