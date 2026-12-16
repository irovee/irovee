package paymenteventreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_event_receipts"

var ResourceDefinition = metadata.BaseResource("PaymentEventReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"amount_minor":          metadata.IntField("AmountMinor", "amount_minor", "0"),
	"attempt_count":         metadata.IntField("AttemptCount", "attempt_count", "1"),
	"billing_account_id":    metadata.UUIDField("BillingAccountID", "billing_account_id", true),
	"currency_code":         metadata.NullableStringField("CurrencyCode", "currency_code"),
	"currency_exponent":     metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"event_type":            metadata.StringField("EventType", "event_type", ""),
	"event_version":         metadata.IntField("EventVersion", "event_version", ""),
	"failure_code":          metadata.NullableStringField("FailureCode", "failure_code"),
	"occurred_at":           metadata.TimeField("OccurredAt", "occurred_at"),
	"operation_id":          metadata.UUIDField("OperationID", "operation_id", true),
	"operation_type":        metadata.EnumField("OperationType", "operation_type", []string{"capture", "refund", "delivery_failure"}),
	"payload_json":          metadata.JSONField("PayloadJson", "payload_json"),
	"payload_sha256":        metadata.StringField("PayloadSha256", "payload_sha256", ""),
	"payment_id":            metadata.UUIDField("PaymentID", "payment_id", true),
	"processing_status":     metadata.EnumField("ProcessingStatus", "processing_status", []string{"received", "applied", "failed"}),
	"source_contract_id":    metadata.UUIDField("SourceContractID", "source_contract_id", true),
	"source_event_id":       metadata.UUIDField("SourceEventID", "source_event_id", false),
	"source_milestone_id":   metadata.UUIDField("SourceMilestoneID", "source_milestone_id", true),
	"source_module":         metadata.StringField("SourceModule", "source_module", ""),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"source_correlation_id": metadata.TextField("SourceCorrelationID", "source_correlation_id"),
	"source_causation_id":   metadata.TextField("SourceCausationID", "source_causation_id"),
})
