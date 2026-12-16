package financialaccount

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "financial_accounts"

var ResourceDefinition = metadata.BaseResource("FinancialAccount", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"name":          metadata.StringField("Name", "name", ""),
	"account_type":  metadata.StringField("AccountType", "account_type", ""),
	"institution":   metadata.NullableStringField("Institution", "institution"),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"balance_cents": metadata.BigIntField("BalanceCents", "balance_cents", false),
	"status":        metadata.StringField("Status", "status", ""),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
})
