package casestateevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "case_state_events"

var ResourceDefinition = metadata.BaseResource("CaseStateEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"case_id":     metadata.UUIDField("CaseID", "case_id", false),
	"from_status": metadata.NullableStringField("FromStatus", "from_status"),
	"to_status":   metadata.StringField("ToStatus", "to_status", ""),
	"reason_code": metadata.StringField("ReasonCode", "reason_code", ""),
	"actor_ref":   metadata.StringField("ActorRef", "actor_ref", ""),
	"occurred_at": metadata.TimeField("OccurredAt", "occurred_at"),
	"version":     metadata.BigIntField("Version", "version", false),
})
