package fosymbolboard

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fo_symbol_board"

var ResourceDefinition = metadata.BaseResource("FoSymbolBoard", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"session_date":    metadata.TimeField("SessionDate", "session_date"),
	"symbol":          metadata.StringField("Symbol", "symbol", ""),
	"expiry":          metadata.NullableTimeField("Expiry", "expiry"),
	"calls":           metadata.JSONField("Calls", "calls"),
	"puts":            metadata.JSONField("Puts", "puts"),
	"source_checksum": metadata.StringField("SourceChecksum", "source_checksum", ""),
	"provider":        metadata.StringField("Provider", "provider", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"source":          metadata.StringField("Source", "source", ""),
})
