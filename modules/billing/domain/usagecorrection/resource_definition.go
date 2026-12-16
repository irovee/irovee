package usagecorrection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "usage_corrections"

var ResourceDefinition = metadata.BaseResource("UsageCorrection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"command_id":         metadata.UUIDField("CommandID", "command_id", false),
	"corrected_at":       metadata.TimeField("CorrectedAt", "corrected_at"),
	"corrected_quantity": metadata.NumericField("CorrectedQuantity", "corrected_quantity", false),
	"customer_ref":       metadata.StringField("CustomerRef", "customer_ref", ""),
	"license_period_key": metadata.StringField("LicensePeriodKey", "license_period_key", ""),
	"prior_quantity":     metadata.NumericField("PriorQuantity", "prior_quantity", false),
	"reason":             metadata.StringField("Reason", "reason", ""),
	"usage_event_id":     metadata.UUIDField("UsageEventID", "usage_event_id", false),
})
