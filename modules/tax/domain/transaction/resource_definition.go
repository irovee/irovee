package transaction

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transactions"

var ResourceDefinition = metadata.BaseResource("Transaction", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"command_id":                    metadata.UUIDField("CommandID", "command_id", false),
	"quote_id":                      metadata.UUIDField("QuoteID", "quote_id", false),
	"source_module":                 metadata.StringField("SourceModule", "source_module", ""),
	"source_id":                     metadata.StringField("SourceID", "source_id", ""),
	"source_version":                metadata.BigIntField("SourceVersion", "source_version", false),
	"decision_digest":               metadata.StringField("DecisionDigest", "decision_digest", ""),
	"status":                        metadata.EnumField("Status", "status", []string{"committed", "reversed"}),
	"committed_at":                  metadata.TimeField("CommittedAt", "committed_at"),
	"reversed_at":                   metadata.NullableTimeField("ReversedAt", "reversed_at"),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"version":                       metadata.BigIntField("Version", "version", false),
	"recovery_status":               metadata.EnumField("RecoveryStatus", "recovery_status", []string{"none", "confirm_commit", "confirm_reversal", "defer", "reversal_confirmed"}),
	"recovery_command_id":           metadata.UUIDField("RecoveryCommandID", "recovery_command_id", true),
	"recovery_reason":               metadata.TextField("RecoveryReason", "recovery_reason"),
	"recovery_source_evidence_refs": metadata.JSONField("RecoverySourceEvidenceRefs", "recovery_source_evidence_refs"),
	"recovery_request_digest":       metadata.NullableStringField("RecoveryRequestDigest", "recovery_request_digest"),
	"recovery_result_digest":        metadata.NullableStringField("RecoveryResultDigest", "recovery_result_digest"),
	"recovery_event_id":             metadata.UUIDField("RecoveryEventID", "recovery_event_id", true),
	"recovery_audit_event_id":       metadata.UUIDField("RecoveryAuditEventID", "recovery_audit_event_id", true),
})
