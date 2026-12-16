package payout

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payouts"

var ResourceDefinition = metadata.BaseResource("Payout", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"amount_minor":      metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency":          metadata.StringField("Currency", "currency", ""),
	"destination_kind":  metadata.EnumField("DestinationKind", "destination_kind", []string{"bank_account", "upi"}),
	"ifsc":              metadata.NullableStringField("Ifsc", "ifsc"),
	"destination_token": metadata.StringField("DestinationToken", "destination_token", ""),
	"display_hint":      metadata.StringField("DisplayHint", "display_hint", ""),
	"commission_bps":    metadata.IntField("CommissionBps", "commission_bps", "10"),
	"commission_minor":  metadata.BigIntField("CommissionMinor", "commission_minor", false),
	"status":            metadata.EnumField("Status", "status", []string{"pending", "submitted", "confirmed", "failed"}),
	"provider_code":     metadata.StringField("ProviderCode", "provider_code", ""),
	"provider_ref":      metadata.StringField("ProviderRef", "provider_ref", ""),
	"funding_ref":       metadata.StringField("FundingRef", "funding_ref", ""),
	"error_code":        metadata.StringField("ErrorCode", "error_code", ""),
})
