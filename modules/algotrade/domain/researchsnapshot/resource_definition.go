package researchsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "research_snapshots"

var ResourceDefinition = metadata.BaseResource("ResearchSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"content_hash":  metadata.StringField("ContentHash", "content_hash", ""),
	"data":          metadata.JSONField("Data", "data"),
	"effective_at":  metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"facts":         metadata.JSONField("Facts", "facts"),
	"fresh_until":   metadata.NullableTimeField("FreshUntil", "fresh_until"),
	"instrument_id": metadata.StringField("InstrumentID", "instrument_id", ""),
	"observed_at":   metadata.TimeField("ObservedAt", "observed_at"),
	"provider":      metadata.StringField("Provider", "provider", ""),
	"source_ref":    metadata.StringField("SourceRef", "source_ref", ""),
	"status":        metadata.EnumField("Status", "status", []string{"active", "stale", "superseded", "invalid"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
