package account

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "accounts"

var ResourceDefinition = metadata.BaseResource("Account", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"account_type":         metadata.EnumField("AccountType", "account_type", []string{"asset", "liability", "equity", "revenue", "expense"}),
	"accounting_book_id":   metadata.TextField("AccountingBookID", "accounting_book_id"),
	"allow_manual_posting": metadata.BoolField("AllowManualPosting", "allow_manual_posting", "true"),
	"code":                 metadata.StringField("Code", "code", ""),
	"control_type":         metadata.EnumField("ControlType", "control_type", []string{"none", "receivable", "payable", "cash", "tax", "asset", "payroll"}),
	"name":                 metadata.StringField("Name", "name", ""),
	"normal_balance":       metadata.EnumField("NormalBalance", "normal_balance", []string{"debit", "credit"}),
	"parent_account_id":    metadata.TextField("ParentAccountID", "parent_account_id"),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "active", "blocked", "archived"}),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
})
