package payout

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payouts"

var ResourceDefinition = metadata.BaseResource("Payout", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"store_id":      metadata.StringField("StoreID", "store_id", ""),
	"provider":      metadata.StringField("Provider", "provider", ""),
	"external_ref":  metadata.NullableStringField("ExternalRef", "external_ref"),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"amount_cents":  metadata.BigIntField("AmountCents", "amount_cents", false),
	"fee_cents":     metadata.BigIntField("FeeCents", "fee_cents", false),
	"net_cents":     metadata.BigIntField("NetCents", "net_cents", false),
	"status":        metadata.StringField("Status", "status", ""),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
	"paid_at":       metadata.NullableTimeField("PaidAt", "paid_at"),
})
