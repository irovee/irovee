package waitlistentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "waitlist_entries"

var ResourceDefinition = metadata.BaseResource("WaitlistEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"email":            metadata.NullableStringField("Email", "email"),
	"name":             metadata.StringField("Name", "name", ""),
	"offer_expires_at": metadata.NullableTimeField("OfferExpiresAt", "offer_expires_at"),
	"phone":            metadata.NullableStringField("Phone", "phone"),
	"preferred_from":   metadata.NullableTimeField("PreferredFrom", "preferred_from"),
	"preferred_until":  metadata.NullableTimeField("PreferredUntil", "preferred_until"),
	"priority":         metadata.IntField("Priority", "priority", "0"),
	"resource_id":      metadata.NullableStringField("ResourceID", "resource_id"),
	"service_id":       metadata.StringField("ServiceID", "service_id", ""),
	"status":           metadata.EnumField("Status", "status", []string{"waiting", "offered", "booked", "expired", "cancelled"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
