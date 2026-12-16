package creditcardtransaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_card_transactions"

var ResourceDefinition = metadata.BaseResource("CreditCardTransaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"credit_card_id":         metadata.StringField("CreditCardID", "credit_card_id", ""),
	"category_id":            metadata.NullableStringField("CategoryID", "category_id"),
	"posted_at":              metadata.StringField("PostedAt", "posted_at", ""),
	"amount_cents":           metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"merchant":               metadata.NullableStringField("Merchant", "merchant"),
	"notes":                  metadata.NullableStringField("Notes", "notes"),
	"statement_ref":          metadata.NullableStringField("StatementRef", "statement_ref"),
	"payment_transaction_id": metadata.NullableStringField("PaymentTransactionID", "payment_transaction_id"),
	"status":                 metadata.StringField("Status", "status", ""),
	"created_by":             metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":             metadata.NullableStringField("UpdatedBy", "updated_by"),
})
