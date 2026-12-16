package sery

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "series"

var ResourceDefinition = metadata.BaseResource("Sery", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"ends_at":          metadata.NullableTimeField("EndsAt", "ends_at"),
	"occurrence_limit": metadata.IntField("OccurrenceLimit", "occurrence_limit", "1"),
	"recurrence_rule":  metadata.StringField("RecurrenceRule", "recurrence_rule", ""),
	"service_id":       metadata.StringField("ServiceID", "service_id", ""),
	"starts_at":        metadata.NullableTimeField("StartsAt", "starts_at"),
	"status":           metadata.EnumField("Status", "status", []string{"active", "completed", "cancelled"}),
	"timezone":         metadata.StringField("Timezone", "timezone", ""),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
