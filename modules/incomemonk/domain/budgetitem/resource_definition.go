package budgetitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "budget_items"

var ResourceDefinition = metadata.BaseResource("BudgetItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"budget_id":       metadata.StringField("BudgetID", "budget_id", ""),
	"category_id":     metadata.StringField("CategoryID", "category_id", ""),
	"limit_cents":     metadata.BigIntField("LimitCents", "limit_cents", false),
	"alert_threshold": metadata.BigIntField("AlertThreshold", "alert_threshold", false),
	"status":          metadata.StringField("Status", "status", ""),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
})
