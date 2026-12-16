package equipmentreservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "equipment_reservations"

var ResourceDefinition = metadata.BaseResource("EquipmentReservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"end_at":       metadata.TimeField("EndAt", "end_at"),
	"equipment_id": metadata.StringField("EquipmentID", "equipment_id", ""),
	"rental_id":    metadata.StringField("RentalID", "rental_id", ""),
	"start_at":     metadata.TimeField("StartAt", "start_at"),
	"status":       metadata.EnumField("Status", "status", []string{"reserved", "cancelled", "completed"}),
	"created_by":   metadata.TextField("CreatedBy", "created_by"),
	"updated_by":   metadata.TextField("UpdatedBy", "updated_by"),
})
