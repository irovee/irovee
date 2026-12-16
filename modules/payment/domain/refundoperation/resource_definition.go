package refundoperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refund_operations"

var ResourceDefinition = metadata.BaseResource("RefundOperation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"command_id":             metadata.UUIDField("CommandID", "command_id", false),
	"payment_id":             metadata.UUIDField("PaymentID", "payment_id", false),
	"capture_id":             metadata.UUIDField("CaptureID", "capture_id", false),
	"provider_operation_ref": metadata.NullableStringField("ProviderOperationRef", "provider_operation_ref"),
	"status":                 metadata.EnumField("Status", "status", []string{"succeeded", "failed", "unknown"}),
	"reason_code":            metadata.StringField("ReasonCode", "reason_code", ""),
	"amount_minor":           metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":      metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"allocation_reversals":   metadata.JSONField("AllocationReversals", "allocation_reversals"),
	"resolution_deadline":    metadata.NullableTimeField("ResolutionDeadline", "resolution_deadline"),
	"refunded_at":            metadata.TimeField("RefundedAt", "refunded_at"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
})
