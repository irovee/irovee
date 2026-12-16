package journallinesource

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "journal_line_sources"

var ResourceDefinition = metadata.BaseResource("JournalLineSource", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"journal_line_id":      metadata.UUIDField("JournalLineID", "journal_line_id", false),
	"source_module":        metadata.StringField("SourceModule", "source_module", ""),
	"source_type":          metadata.StringField("SourceType", "source_type", ""),
	"source_ref":           metadata.StringField("SourceRef", "source_ref", ""),
	"source_event_id":      metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_event_version": metadata.IntField("SourceEventVersion", "source_event_version", ""),
	"source_digest":        metadata.StringField("SourceDigest", "source_digest", ""),
	"allocated_amount":     metadata.NumericField("AllocatedAmount", "allocated_amount", false),
})
