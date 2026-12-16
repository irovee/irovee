package planversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "plan_versions"

var ResourceDefinition = metadata.BaseResource("PlanVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"billing_interval":     metadata.EnumField("BillingInterval", "billing_interval", []string{"one_time", "day", "week", "month", "year", "custom"}),
	"effective_from":       metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":      metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"entitlement_template": metadata.JSONField("EntitlementTemplate", "entitlement_template"),
	"interval_count":       metadata.IntField("IntervalCount", "interval_count", "1"),
	"plan_id":              metadata.UUIDField("PlanID", "plan_id", false),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"trial_days":           metadata.IntField("TrialDays", "trial_days", "0"),
	"version":              metadata.IntField("Version", "version", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
