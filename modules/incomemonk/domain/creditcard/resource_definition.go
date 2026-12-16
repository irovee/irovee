package creditcard

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "credit_cards"

var ResourceDefinition = metadata.BaseResource("CreditCard", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"name":               metadata.StringField("Name", "name", ""),
	"issuer":             metadata.NullableStringField("Issuer", "issuer"),
	"last4":              metadata.NullableStringField("Last4", "last4"),
	"network":            metadata.NullableStringField("Network", "network"),
	"credit_limit_cents": metadata.BigIntField("CreditLimitCents", "credit_limit_cents", false),
	"available_cents":    metadata.BigIntField("AvailableCents", "available_cents", false),
	"statement_day":      metadata.IntField("StatementDay", "statement_day", "1"),
	"due_day":            metadata.IntField("DueDay", "due_day", "1"),
	"apr_percent":        metadata.NumericField("AprPercent", "apr_percent", true),
	"autopay_account_id": metadata.NullableStringField("AutopayAccountID", "autopay_account_id"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
