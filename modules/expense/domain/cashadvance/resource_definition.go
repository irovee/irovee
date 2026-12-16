package cashadvance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cash_advances"

var ResourceDefinition = metadata.BaseResource("CashAdvance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"advance_number":          metadata.StringField("AdvanceNumber", "advance_number", ""),
	"claimant_ref":            metadata.StringField("ClaimantRef", "claimant_ref", ""),
	"policy_version_id":       metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"requested_amount":        metadata.NumericField("RequestedAmount", "requested_amount", false),
	"approved_amount":         metadata.NumericField("ApprovedAmount", "approved_amount", true),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"workflow_ref":            metadata.NullableStringField("WorkflowRef", "workflow_ref"),
	"payment_instruction_ref": metadata.NullableStringField("PaymentInstructionRef", "payment_instruction_ref"),
	"due_at":                  metadata.NullableTimeField("DueAt", "due_at"),
	"status":                  metadata.EnumField("Status", "status", []string{"requested", "approved", "rejected", "paying", "paid", "partially_settled", "settled", "overdue", "cancelled"}),
	"row_version":             metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":          metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":          metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
