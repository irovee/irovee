package transaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transactions"

var ResourceDefinition = metadata.BaseResource("Transaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"transaction_number":         metadata.StringField("TransactionNumber", "transaction_number", ""),
	"transaction_type":           metadata.StringField("TransactionType", "transaction_type", ""),
	"legal_entity_id":            metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"occurred_at":                metadata.TimeField("OccurredAt", "occurred_at"),
	"recorded_at":                metadata.TimeField("RecordedAt", "recorded_at"),
	"effective_at":               metadata.NullableTimeField("EffectiveAt", "effective_at"),
	"source_module":              metadata.NullableStringField("SourceModule", "source_module"),
	"source_type":                metadata.NullableStringField("SourceType", "source_type"),
	"source_id":                  metadata.UUIDField("SourceID", "source_id", true),
	"source_line_id":             metadata.UUIDField("SourceLineID", "source_line_id", true),
	"idempotency_key":            metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"correlation_id":             metadata.UUIDField("CorrelationID", "correlation_id", true),
	"causation_id":               metadata.UUIDField("CausationID", "causation_id", true),
	"reversal_of_transaction_id": metadata.UUIDField("ReversalOfTransactionID", "reversal_of_transaction_id", true),
	"posting_status":             metadata.EnumField("PostingStatus", "posting_status", []string{"draft", "posted", "reversed", "rejected"}),
	"posted_at":                  metadata.NullableTimeField("PostedAt", "posted_at"),
	"posted_by":                  metadata.UUIDField("PostedBy", "posted_by", true),
	"description":                metadata.TextField("Description", "description"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", true),
	"command_payload_hash":       metadata.NullableStringField("CommandPayloadHash", "command_payload_hash"),
	"movement_status":            metadata.NullableStringField("MovementStatus", "movement_status"),
	"evidence_digest":            metadata.NullableStringField("EvidenceDigest", "evidence_digest"),
	"row_version":                metadata.BigIntField("RowVersion", "row_version", false),
})
