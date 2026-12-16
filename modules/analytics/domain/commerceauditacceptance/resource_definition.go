package commerceauditacceptance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "commerce_audit_acceptances"

var ResourceDefinition = metadata.BaseResource("CommerceAuditAcceptance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"report_command_id":    metadata.UUIDField("ReportCommandID", "report_command_id", false),
	"audit_event_id":       metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"ledger_event_id":      metadata.UUIDField("LedgerEventID", "ledger_event_id", false),
	"result_digest":        metadata.StringField("ResultDigest", "result_digest", ""),
	"checkpoint_reference": metadata.UUIDField("CheckpointReference", "checkpoint_reference", false),
	"checkpoint_digest":    metadata.StringField("CheckpointDigest", "checkpoint_digest", ""),
	"accepted_at":          metadata.TimeField("AcceptedAt", "accepted_at"),
})
