package unitholdevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "unit_hold_events"

var ResourceDefinition = metadata.BaseResource("UnitHoldEvent", TableName, map[string]metadata.FieldDefinition{
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"hold_id":         metadata.StringField("HoldID", "hold_id", ""),
	"previous_status": metadata.NullableStringField("PreviousStatus", "previous_status"),
	"new_status":      metadata.EnumField("NewStatus", "new_status", []string{"active", "expired", "released", "converted"}),
	"reason":          metadata.NullableStringField("Reason", "reason"),
})
