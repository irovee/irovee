package transaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transactions"

var ResourceDefinition = metadata.BaseResource("Transaction", TableName, map[string]metadata.FieldDefinition{
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":         metadata.LegacyTenantField(false),
	"account_id":        metadata.StringField("AccountID", "account_id", ""),
	"category_id":       metadata.NullableStringField("CategoryID", "category_id"),
	"credit_card_id":    metadata.NullableStringField("CreditCardID", "credit_card_id"),
	"kind":              metadata.StringField("Kind", "kind", ""),
	"amount_cents":      metadata.BigIntField("AmountCents", "amount_cents", false),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"occurred_at":       metadata.StringField("OccurredAt", "occurred_at", ""),
	"merchant":          metadata.NullableStringField("Merchant", "merchant"),
	"notes":             metadata.NullableStringField("Notes", "notes"),
	"tags":              metadata.NullableStringField("Tags", "tags"),
	"external_ref":      metadata.NullableStringField("ExternalRef", "external_ref"),
	"reconciled":        metadata.BoolField("Reconciled", "reconciled", "false"),
	"recurring_rule_id": metadata.NullableStringField("RecurringRuleID", "recurring_rule_id"),
	"status":            metadata.StringField("Status", "status", ""),
})
