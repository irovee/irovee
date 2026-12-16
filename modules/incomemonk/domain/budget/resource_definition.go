package budget

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "budgets"

var ResourceDefinition = metadata.BaseResource("Budget", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"name":              metadata.StringField("Name", "name", ""),
	"period":            metadata.StringField("Period", "period", ""),
	"start_date":        metadata.StringField("StartDate", "start_date", ""),
	"end_date":          metadata.NullableStringField("EndDate", "end_date"),
	"currency_code":     metadata.StringField("CurrencyCode", "currency_code", ""),
	"total_limit_cents": metadata.BigIntField("TotalLimitCents", "total_limit_cents", false),
	"status":            metadata.StringField("Status", "status", ""),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
