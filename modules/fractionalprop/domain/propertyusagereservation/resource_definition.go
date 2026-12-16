package propertyusagereservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "property_usage_reservations"

var ResourceDefinition = metadata.BaseResource("PropertyUsageReservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"approval_status": metadata.EnumField("ApprovalStatus", "approval_status", []string{"pending", "approved", "rejected", "needs_review"}),
	"end_date":        metadata.StringField("EndDate", "end_date", ""),
	"nights":          metadata.BigIntField("Nights", "nights", false),
	"notes":           metadata.NullableStringField("Notes", "notes"),
	"property_id":     metadata.StringField("PropertyID", "property_id", ""),
	"purpose":         metadata.EnumField("Purpose", "purpose", []string{"stay", "maintenance", "inspection", "guest", "blocked"}),
	"requester_id":    metadata.StringField("RequesterID", "requester_id", ""),
	"start_date":      metadata.StringField("StartDate", "start_date", ""),
	"status":          metadata.EnumField("Status", "status", []string{"requested", "approved", "rejected", "cancelled", "checked_in", "checked_out", "completed"}),
	"created_by":      metadata.TextField("CreatedBy", "created_by"),
	"updated_by":      metadata.TextField("UpdatedBy", "updated_by"),
})
