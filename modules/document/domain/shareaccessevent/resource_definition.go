package shareaccessevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "share_access_events"

var ResourceDefinition = metadata.BaseResource("ShareAccessEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"share_grant_id":  metadata.UUIDField("ShareGrantID", "share_grant_id", false),
	"request_id":      metadata.UUIDField("RequestID", "request_id", false),
	"recipient_hash":  metadata.NullableStringField("RecipientHash", "recipient_hash"),
	"action":          metadata.StringField("Action", "action", ""),
	"decision":        metadata.EnumField("Decision", "decision", []string{"allow", "deny"}),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"audit_event_ref": metadata.StringField("AuditEventRef", "audit_event_ref", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
})
