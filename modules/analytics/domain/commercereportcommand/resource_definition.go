package commercereportcommand

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_report_commands"

var ResourceDefinition = metadata.BaseResource("CommerceReportCommand", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"command_id":                metadata.TextField("CommandID", "command_id"),
	"actor_id":                  metadata.TextField("ActorID", "actor_id"),
	"actor_type":                metadata.EnumField("ActorType", "actor_type", []string{"user", "service"}),
	"input_digest":              metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest":             metadata.StringField("ResultDigest", "result_digest", ""),
	"report_json":               metadata.JSONField("ReportJson", "report_json"),
	"reconciliation_receipt_id": metadata.UUIDField("ReconciliationReceiptID", "reconciliation_receipt_id", false),
	"audit_event_id":            metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"recorded_at":               metadata.TimeField("RecordedAt", "recorded_at"),
	"request_id":                metadata.TextField("RequestID", "request_id"),
})
