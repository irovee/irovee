package payouttransaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payout_transactions"

var ResourceDefinition = metadata.BaseResource("PayoutTransaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"store_id":       metadata.StringField("StoreID", "store_id", ""),
	"payout_id":      metadata.StringField("PayoutID", "payout_id", ""),
	"transaction_id": metadata.StringField("TransactionID", "transaction_id", ""),
	"type":           metadata.StringField("Type", "type", ""),
	"amount_cents":   metadata.BigIntField("AmountCents", "amount_cents", false),
	"fee_cents":      metadata.BigIntField("FeeCents", "fee_cents", false),
	"net_cents":      metadata.BigIntField("NetCents", "net_cents", false),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
