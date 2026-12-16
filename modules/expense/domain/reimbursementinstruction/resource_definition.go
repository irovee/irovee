package reimbursementinstruction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reimbursement_instructions"

var ResourceDefinition = metadata.BaseResource("ReimbursementInstruction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"report_id":                metadata.UUIDField("ReportID", "report_id", false),
	"report_version":           metadata.BigIntField("ReportVersion", "report_version", false),
	"payee_ref":                metadata.StringField("PayeeRef", "payee_ref", ""),
	"payment_profile_ref":      metadata.StringField("PaymentProfileRef", "payment_profile_ref", ""),
	"route_type":               metadata.StringField("RouteType", "route_type", ""),
	"amount":                   metadata.NumericField("Amount", "amount", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"idempotency_key":          metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"external_instruction_ref": metadata.NullableStringField("ExternalInstructionRef", "external_instruction_ref"),
	"status":                   metadata.EnumField("Status", "status", []string{"pending", "accepted", "unknown", "settled", "failed", "cancelled", "returned"}),
	"row_version":              metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":           metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":           metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
