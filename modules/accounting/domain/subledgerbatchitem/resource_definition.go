package subledgerbatchitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subledger_batch_items"

var ResourceDefinition = metadata.BaseResource("SubledgerBatchItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"batch_id":        metadata.UUIDField("BatchID", "batch_id", false),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_ref":      metadata.StringField("SourceRef", "source_ref", ""),
	"source_digest":   metadata.StringField("SourceDigest", "source_digest", ""),
	"debit":           metadata.NumericField("Debit", "debit", false),
	"credit":          metadata.NumericField("Credit", "credit", false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"status":          metadata.EnumField("Status", "status", []string{"accepted", "rejected", "posted"}),
	"failure_code":    metadata.NullableStringField("FailureCode", "failure_code"),
	"source_line_id":  metadata.UUIDField("SourceLineID", "source_line_id", true),
})
