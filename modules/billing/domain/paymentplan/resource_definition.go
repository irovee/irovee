package paymentplan

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_plans"

var ResourceDefinition = metadata.BaseResource("PaymentPlan", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"allocated_amount":   metadata.NumericField("AllocatedAmount", "allocated_amount", false),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"current_version":    metadata.IntField("CurrentVersion", "current_version", "1"),
	"customer_ref":       metadata.StringField("CustomerRef", "customer_ref", ""),
	"outstanding_amount": metadata.NumericField("OutstandingAmount", "outstanding_amount", false),
	"principal_amount":   metadata.NumericField("PrincipalAmount", "principal_amount", false),
	"source_contract_id": metadata.UUIDField("SourceContractID", "source_contract_id", false),
	"source_module":      metadata.StringField("SourceModule", "source_module", ""),
	"status":             metadata.EnumField("Status", "status", []string{"active", "completed", "delinquent", "cancelled", "reconciliation_required"}),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
