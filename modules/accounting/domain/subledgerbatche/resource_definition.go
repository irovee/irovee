package subledgerbatche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subledger_batches"

var ResourceDefinition = metadata.BaseResource("SubledgerBatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"source_stream_id": metadata.UUIDField("SourceStreamID", "source_stream_id", false),
	"source_batch_ref": metadata.StringField("SourceBatchRef", "source_batch_ref", ""),
	"source_watermark": metadata.StringField("SourceWatermark", "source_watermark", ""),
	"source_count":     metadata.BigIntField("SourceCount", "source_count", false),
	"source_debit":     metadata.NumericField("SourceDebit", "source_debit", false),
	"source_credit":    metadata.NumericField("SourceCredit", "source_credit", false),
	"payload_digest":   metadata.StringField("PayloadDigest", "payload_digest", ""),
	"status":           metadata.EnumField("Status", "status", []string{"received", "validated", "posted", "rejected", "reconciliation_required"}),
	"journal_id":       metadata.UUIDField("JournalID", "journal_id", true),
	"failure_code":     metadata.NullableStringField("FailureCode", "failure_code"),
	"received_at":      metadata.TimeField("ReceivedAt", "received_at"),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
})
