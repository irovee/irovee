package authorization

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "authorizations"

var ResourceDefinition = metadata.BaseResource("Authorization", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"command_id":             metadata.UUIDField("CommandID", "command_id", false),
	"payment_intent_id":      metadata.UUIDField("PaymentIntentID", "payment_intent_id", false),
	"payment_id":             metadata.UUIDField("PaymentID", "payment_id", false),
	"payment_method_ref":     metadata.StringField("PaymentMethodRef", "payment_method_ref", ""),
	"provider_account_id":    metadata.UUIDField("ProviderAccountID", "provider_account_id", false),
	"provider_operation_ref": metadata.NullableStringField("ProviderOperationRef", "provider_operation_ref"),
	"status":                 metadata.EnumField("Status", "status", []string{"succeeded", "requires_action", "failed", "unknown", "voided"}),
	"amount_minor":           metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":      metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"action_type":            metadata.NullableStringField("ActionType", "action_type"),
	"action_ref":             metadata.NullableStringField("ActionRef", "action_ref"),
	"expires_at":             metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"resolution_deadline":    metadata.NullableTimeField("ResolutionDeadline", "resolution_deadline"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
})
