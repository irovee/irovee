package advancesettlement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "advance_settlements"

var ResourceDefinition = metadata.BaseResource("AdvanceSettlement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"cash_advance_id":    metadata.UUIDField("CashAdvanceID", "cash_advance_id", false),
	"expense_report_id":  metadata.UUIDField("ExpenseReportID", "expense_report_id", true),
	"applied_amount":     metadata.NumericField("AppliedAmount", "applied_amount", false),
	"returned_amount":    metadata.NumericField("ReturnedAmount", "returned_amount", false),
	"outstanding_amount": metadata.NumericField("OutstandingAmount", "outstanding_amount", false),
	"settlement_ref":     metadata.NullableStringField("SettlementRef", "settlement_ref"),
	"settled_at":         metadata.TimeField("SettledAt", "settled_at"),
	"settlement_digest":  metadata.StringField("SettlementDigest", "settlement_digest", ""),
	"created_by_ref":     metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
