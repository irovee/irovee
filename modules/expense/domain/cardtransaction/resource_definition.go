package cardtransaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "card_transactions"

var ResourceDefinition = metadata.BaseResource("CardTransaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"card_account_ref":         metadata.StringField("CardAccountRef", "card_account_ref", ""),
	"provider_transaction_ref": metadata.StringField("ProviderTransactionRef", "provider_transaction_ref", ""),
	"transaction_type":         metadata.EnumField("TransactionType", "transaction_type", []string{"purchase", "refund", "fee", "adjustment"}),
	"transaction_at":           metadata.TimeField("TransactionAt", "transaction_at"),
	"posted_at":                metadata.NullableTimeField("PostedAt", "posted_at"),
	"merchant_name":            metadata.NullableStringField("MerchantName", "merchant_name"),
	"merchant_category_code":   metadata.NullableStringField("MerchantCategoryCode", "merchant_category_code"),
	"amount":                   metadata.NumericField("Amount", "amount", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"payload_digest":           metadata.StringField("PayloadDigest", "payload_digest", ""),
	"created_by_ref":           metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
