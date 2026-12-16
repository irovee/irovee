package capture

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "captures"

var ResourceDefinition = metadata.BaseResource("Capture", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"command_id":             metadata.UUIDField("CommandID", "command_id", false),
	"payment_intent_id":      metadata.UUIDField("PaymentIntentID", "payment_intent_id", false),
	"payment_id":             metadata.UUIDField("PaymentID", "payment_id", false),
	"authorization_id":       metadata.UUIDField("AuthorizationID", "authorization_id", false),
	"provider_operation_ref": metadata.NullableStringField("ProviderOperationRef", "provider_operation_ref"),
	"status":                 metadata.EnumField("Status", "status", []string{"succeeded", "failed", "unknown"}),
	"amount_minor":           metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":      metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"receivable_targets":     metadata.JSONField("ReceivableTargets", "receivable_targets"),
	"resolution_deadline":    metadata.NullableTimeField("ResolutionDeadline", "resolution_deadline"),
	"captured_at":            metadata.TimeField("CapturedAt", "captured_at"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
})
