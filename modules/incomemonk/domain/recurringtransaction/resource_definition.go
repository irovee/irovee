package recurringtransaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "recurring_transactions"

var ResourceDefinition = metadata.BaseResource("RecurringTransaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"account_id":     metadata.StringField("AccountID", "account_id", ""),
	"category_id":    metadata.NullableStringField("CategoryID", "category_id"),
	"name":           metadata.StringField("Name", "name", ""),
	"kind":           metadata.StringField("Kind", "kind", ""),
	"amount_cents":   metadata.BigIntField("AmountCents", "amount_cents", false),
	"frequency":      metadata.StringField("Frequency", "frequency", ""),
	"interval_count": metadata.IntField("IntervalCount", "interval_count", "1"),
	"next_run_at":    metadata.NullableStringField("NextRunAt", "next_run_at"),
	"end_at":         metadata.NullableStringField("EndAt", "end_at"),
	"auto_post":      metadata.BoolField("AutoPost", "auto_post", "false"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":     metadata.NullableStringField("UpdatedBy", "updated_by"),
})
