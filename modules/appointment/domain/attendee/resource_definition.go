package attendee

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendees"

var ResourceDefinition = metadata.BaseResource("Attendee", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"appointment_id":   metadata.StringField("AppointmentID", "appointment_id", ""),
	"attendee_type":    metadata.EnumField("AttendeeType", "attendee_type", []string{"customer", "guest", "staff"}),
	"auth_user_id":     metadata.NullableStringField("AuthUserID", "auth_user_id"),
	"contact_snapshot": metadata.JSONField("ContactSnapshot", "contact_snapshot"),
	"crm_contact_id":   metadata.NullableStringField("CrmContactID", "crm_contact_id"),
	"email":            metadata.NullableStringField("Email", "email"),
	"name":             metadata.StringField("Name", "name", ""),
	"phone":            metadata.NullableStringField("Phone", "phone"),
	"status":           metadata.EnumField("Status", "status", []string{"booked", "confirmed", "checked_in", "cancelled", "no_show"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
