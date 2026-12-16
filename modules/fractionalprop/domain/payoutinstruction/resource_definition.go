package payoutinstruction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payout_instructions"

var ResourceDefinition = metadata.BaseResource("PayoutInstruction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"amount":          metadata.NumericField("Amount", "amount", false),
	"beneficiary_ref": metadata.StringField("BeneficiaryRef", "beneficiary_ref", ""),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"entitlement_id":  metadata.UUIDField("EntitlementID", "entitlement_id", false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"paid_at":         metadata.NullableTimeField("PaidAt", "paid_at"),
	"payment_ref":     metadata.NullableStringField("PaymentRef", "payment_ref"),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"status":          metadata.EnumField("Status", "status", []string{"pending", "instructed", "paid", "failed"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
