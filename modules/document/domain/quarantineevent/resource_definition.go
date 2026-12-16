package quarantineevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quarantine_events"

var ResourceDefinition = metadata.BaseResource("QuarantineEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"case_id":         metadata.UUIDField("CaseID", "case_id", false),
	"from_status":     metadata.NullableStringField("FromStatus", "from_status"),
	"to_status":       metadata.StringField("ToStatus", "to_status", ""),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"actor_ref":       metadata.StringField("ActorRef", "actor_ref", ""),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"audit_event_ref": metadata.StringField("AuditEventRef", "audit_event_ref", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
})
