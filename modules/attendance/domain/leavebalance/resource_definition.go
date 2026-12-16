package leavebalance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_balances"

var ResourceDefinition = metadata.BaseResource("LeaveBalance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"accrued":           metadata.NumericField("Accrued", "accrued", false),
	"balance":           metadata.NumericField("Balance", "balance", false),
	"carried_over":      metadata.NumericField("CarriedOver", "carried_over", false),
	"consumed":          metadata.NumericField("Consumed", "consumed", false),
	"last_effective_at": metadata.NullableTimeField("LastEffectiveAt", "last_effective_at"),
	"leave_type_id":     metadata.StringField("LeaveTypeID", "leave_type_id", ""),
	"pending":           metadata.NumericField("Pending", "pending", false),
	"person_id":         metadata.StringField("PersonID", "person_id", ""),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
