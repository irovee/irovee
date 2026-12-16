package unappliedcashbalance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unapplied_cash_balances"

var ResourceDefinition = metadata.BaseResource("UnappliedCashBalance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"billing_account_id": metadata.UUIDField("BillingAccountID", "billing_account_id", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"available_minor":    metadata.BigIntField("AvailableMinor", "available_minor", false),
	"reserved_minor":     metadata.BigIntField("ReservedMinor", "reserved_minor", false),
	"row_version":        metadata.BigIntField("RowVersion", "row_version", false),
	"last_activity_at":   metadata.NullableTimeField("LastActivityAt", "last_activity_at"),
})
