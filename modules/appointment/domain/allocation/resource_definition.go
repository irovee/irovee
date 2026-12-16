package allocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocations"

var ResourceDefinition = metadata.BaseResource("Allocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"appointment_id": metadata.StringField("AppointmentID", "appointment_id", ""),
	"ends_at":        metadata.NullableTimeField("EndsAt", "ends_at"),
	"resource_id":    metadata.StringField("ResourceID", "resource_id", ""),
	"starts_at":      metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":         metadata.EnumField("Status", "status", []string{"reserved", "released"}),
	"units":          metadata.IntField("Units", "units", "1"),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
