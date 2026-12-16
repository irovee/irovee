package leavetype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_types"

var ResourceDefinition = metadata.BaseResource("LeaveType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"accrual_rules":     metadata.JSONField("AccrualRules", "accrual_rules"),
	"code":              metadata.StringField("Code", "code", ""),
	"description":       metadata.TextField("Description", "description"),
	"name":              metadata.StringField("Name", "name", ""),
	"paid":              metadata.BoolField("Paid", "paid", "true"),
	"requires_approval": metadata.BoolField("RequiresApproval", "requires_approval", "true"),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"unit":              metadata.EnumField("Unit", "unit", []string{"day", "hour", "minute"}),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
