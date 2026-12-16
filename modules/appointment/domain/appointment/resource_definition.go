package appointment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "appointments"

var ResourceDefinition = metadata.BaseResource("Appointment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"appointment_number": metadata.StringField("AppointmentNumber", "appointment_number", ""),
	"capacity":           metadata.IntField("Capacity", "capacity", "1"),
	"ends_at":            metadata.NullableTimeField("EndsAt", "ends_at"),
	"metadata_json":      metadata.JSONField("MetadataJson", "metadata_json"),
	"notes":              metadata.TextField("Notes", "notes"),
	"payment_reference":  metadata.NullableStringField("PaymentReference", "payment_reference"),
	"payment_required":   metadata.BoolField("PaymentRequired", "payment_required", "false"),
	"series_id":          metadata.NullableStringField("SeriesID", "series_id"),
	"service_id":         metadata.StringField("ServiceID", "service_id", ""),
	"source":             metadata.EnumField("Source", "source", []string{"admin", "public", "portal", "import"}),
	"starts_at":          metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":             metadata.EnumField("Status", "status", []string{"pending", "confirmed", "checked_in", "completed", "cancelled", "no_show"}),
	"timezone":           metadata.StringField("Timezone", "timezone", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
})
