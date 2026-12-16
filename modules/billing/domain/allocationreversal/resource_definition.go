package allocationreversal

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_reversals"

var ResourceDefinition = metadata.BaseResource("AllocationReversal", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"command_id":                 metadata.UUIDField("CommandID", "command_id", false),
	"original_allocation_id":     metadata.UUIDField("OriginalAllocationID", "original_allocation_id", false),
	"refund_event_id":            metadata.UUIDField("RefundEventID", "refund_event_id", false),
	"refund_id":                  metadata.UUIDField("RefundID", "refund_id", false),
	"amount_minor":               metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":              metadata.StringField("CurrencyCode", "currency_code", ""),
	"original_financial_fact_id": metadata.UUIDField("OriginalFinancialFactID", "original_financial_fact_id", false),
	"financial_fact_id":          metadata.UUIDField("FinancialFactID", "financial_fact_id", false),
	"fact_digest":                metadata.StringField("FactDigest", "fact_digest", ""),
	"result_digest":              metadata.StringField("ResultDigest", "result_digest", ""),
	"event_id":                   metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":             metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"correlation_id":             metadata.StringField("CorrelationID", "correlation_id", ""),
	"causation_id":               metadata.UUIDField("CausationID", "causation_id", false),
	"reversed_at":                metadata.TimeField("ReversedAt", "reversed_at"),
})
