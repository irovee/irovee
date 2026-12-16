package reportdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "report_definitions"

var ResourceDefinition = metadata.BaseResource("ReportDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"code":        metadata.StringField("Code", "code", ""),
	"definition":  metadata.JSONField("Definition", "definition"),
	"name":        metadata.StringField("Name", "name", ""),
	"report_type": metadata.EnumField("ReportType", "report_type", []string{"trial_balance", "general_ledger", "balance_sheet", "profit_loss", "cash_flow", "ar_aging", "ap_aging", "budget_variance", "tax_summary", "asset_register", "consolidated"}),
	"status":      metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"version":     metadata.IntField("Version", "version", "1"),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":  metadata.StringField("UpdatedBy", "updated_by", ""),
})
