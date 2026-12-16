package activityevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "activity_events"

var ResourceDefinition = metadata.BaseResource("ActivityEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"event_type":   metadata.StringField("EventType", "event_type", ""),
	"member_id":    metadata.UUIDField("MemberID", "member_id", false),
	"occurred_at":  metadata.TimeField("OccurredAt", "occurred_at"),
	"payload_json": metadata.JSONField("PayloadJson", "payload_json"),
	"quantity":     metadata.IntField("Quantity", "quantity", "1"),
	"source_ref":   metadata.StringField("SourceRef", "source_ref", ""),
	"created_by":   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
