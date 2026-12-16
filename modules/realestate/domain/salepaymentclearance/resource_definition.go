package salepaymentclearance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sale_payment_clearances"

var ResourceDefinition = metadata.BaseResource("SalePaymentClearance", TableName, map[string]metadata.FieldDefinition{
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"tenant_id":        metadata.LegacyTenantField(false),
	"balance_digest":   metadata.NullableStringField("BalanceDigest", "balance_digest"),
	"billing_plan_id":  metadata.UUIDField("BillingPlanID", "billing_plan_id", false),
	"clearance_type":   metadata.EnumField("ClearanceType", "clearance_type", []string{"handover", "registration", "transfer", "cancellation"}),
	"decided_at":       metadata.NullableTimeField("DecidedAt", "decided_at"),
	"decision_id":      metadata.UUIDField("DecisionID", "decision_id", true),
	"request_event_id": metadata.UUIDField("RequestEventID", "request_event_id", false),
	"sale_id":          metadata.UUIDField("SaleID", "sale_id", false),
	"status":           metadata.EnumField("Status", "status", []string{"requested", "approved", "blocked"}),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
