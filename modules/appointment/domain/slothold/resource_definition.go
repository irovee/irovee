package slothold

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "slot_holds"

var ResourceDefinition = metadata.BaseResource("SlotHold", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"ends_at":         metadata.NullableTimeField("EndsAt", "ends_at"),
	"expires_at":      metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"hold_token_hash": metadata.StringField("HoldTokenHash", "hold_token_hash", ""),
	"resource_id":     metadata.StringField("ResourceID", "resource_id", ""),
	"service_id":      metadata.StringField("ServiceID", "service_id", ""),
	"starts_at":       metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":          metadata.EnumField("Status", "status", []string{"active", "consumed", "released", "expired"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
