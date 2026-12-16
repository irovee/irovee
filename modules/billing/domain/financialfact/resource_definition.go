package financialfact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "financial_facts"

var ResourceDefinition = metadata.BaseResource("FinancialFact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"source_type":              metadata.StringField("SourceType", "source_type", ""),
	"source_id":                metadata.UUIDField("SourceID", "source_id", false),
	"source_version":           metadata.BigIntField("SourceVersion", "source_version", false),
	"source_digest":            metadata.StringField("SourceDigest", "source_digest", ""),
	"fact_digest":              metadata.StringField("FactDigest", "fact_digest", ""),
	"payload_json":             metadata.JSONField("PayloadJson", "payload_json"),
	"effective_at":             metadata.TimeField("EffectiveAt", "effective_at"),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"source_correlation_id":    metadata.TextField("SourceCorrelationID", "source_correlation_id"),
	"source_causation_id":      metadata.TextField("SourceCausationID", "source_causation_id"),
	"original_payment_id":      metadata.UUIDField("OriginalPaymentID", "original_payment_id", true),
	"original_capture_id":      metadata.UUIDField("OriginalCaptureID", "original_capture_id", true),
	"original_receivable_type": metadata.NullableStringField("OriginalReceivableType", "original_receivable_type"),
	"original_receivable_id":   metadata.UUIDField("OriginalReceivableID", "original_receivable_id", true),
})
