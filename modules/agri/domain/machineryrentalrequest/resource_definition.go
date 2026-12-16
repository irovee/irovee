package machineryrentalrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "machinery_rental_requests"

var ResourceDefinition = metadata.BaseResource("MachineryRentalRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"end_at":              metadata.TimeField("EndAt", "end_at"),
	"equipment_type":      metadata.StringField("EquipmentType", "equipment_type", ""),
	"farm_id":             metadata.StringField("FarmID", "farm_id", ""),
	"field_id":            metadata.NullableStringField("FieldID", "field_id"),
	"notes":               metadata.TextField("Notes", "notes"),
	"provider_booking_id": metadata.NullableStringField("ProviderBookingID", "provider_booking_id"),
	"quantity":            metadata.IntField("Quantity", "quantity", "1"),
	"start_at":            metadata.TimeField("StartAt", "start_at"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "requested", "reserved", "cancelled", "completed", "failed"}),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
})
