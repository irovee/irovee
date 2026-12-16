package accessevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "access_events"

var ResourceDefinition = metadata.BaseResource("AccessEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"record_id":       metadata.UUIDField("RecordID", "record_id", false),
	"version_id":      metadata.UUIDField("VersionID", "version_id", true),
	"principal_ref":   metadata.StringField("PrincipalRef", "principal_ref", ""),
	"action":          metadata.StringField("Action", "action", ""),
	"purpose_code":    metadata.NullableStringField("PurposeCode", "purpose_code"),
	"decision":        metadata.EnumField("Decision", "decision", []string{"allow", "deny"}),
	"reason_code":     metadata.NullableStringField("ReasonCode", "reason_code"),
	"request_id":      metadata.UUIDField("RequestID", "request_id", false),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"audit_event_ref": metadata.StringField("AuditEventRef", "audit_event_ref", ""),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
})
