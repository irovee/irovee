package blackoutperiod

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "blackout_periods"

var ResourceDefinition = metadata.BaseResource("BlackoutPeriod", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"ends_at":     metadata.NullableTimeField("EndsAt", "ends_at"),
	"reason":      metadata.NullableStringField("Reason", "reason"),
	"resource_id": metadata.StringField("ResourceID", "resource_id", ""),
	"starts_at":   metadata.NullableTimeField("StartsAt", "starts_at"),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":  metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":  metadata.StringField("UpdatedBy", "updated_by", ""),
})
