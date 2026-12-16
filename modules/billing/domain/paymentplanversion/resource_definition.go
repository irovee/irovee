package paymentplanversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "payment_plan_versions"

var ResourceDefinition = metadata.BaseResource("PaymentPlanVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"allocation_policy":       metadata.StringField("AllocationPolicy", "allocation_policy", ""),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"payment_plan_id":         metadata.UUIDField("PaymentPlanID", "payment_plan_id", false),
	"plan_type":               metadata.StringField("PlanType", "plan_type", ""),
	"source_contract_version": metadata.IntField("SourceContractVersion", "source_contract_version", ""),
	"source_event_id":         metadata.UUIDField("SourceEventID", "source_event_id", false),
	"status":                  metadata.EnumField("Status", "status", []string{"active", "superseded", "cancelled"}),
	"total_amount":            metadata.NumericField("TotalAmount", "total_amount", false),
	"version_number":          metadata.IntField("VersionNumber", "version_number", ""),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
