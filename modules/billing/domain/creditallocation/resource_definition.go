package creditallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_allocations"

var ResourceDefinition = metadata.BaseResource("CreditAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"invoice_id":                  metadata.UUIDField("InvoiceID", "invoice_id", false),
	"number":                      metadata.StringField("Number", "number", ""),
	"amount_cents":                metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":               metadata.StringField("CurrencyCode", "currency_code", ""),
	"status":                      metadata.EnumField("Status", "status", []string{"issued"}),
	"reason":                      metadata.TextField("Reason", "reason"),
	"original_fact_id":            metadata.UUIDField("OriginalFactID", "original_fact_id", false),
	"original_allocation_fact_id": metadata.UUIDField("OriginalAllocationFactID", "original_allocation_fact_id", true),
	"financial_fact_id":           metadata.UUIDField("FinancialFactID", "financial_fact_id", false),
	"fact_digest":                 metadata.StringField("FactDigest", "fact_digest", ""),
	"event_id":                    metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":              metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"result_digest":               metadata.StringField("ResultDigest", "result_digest", ""),
})
