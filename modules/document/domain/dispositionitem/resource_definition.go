package dispositionitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "disposition_items"

var ResourceDefinition = metadata.BaseResource("DispositionItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"run_id":                       metadata.UUIDField("RunID", "run_id", false),
	"record_id":                    metadata.UUIDField("RecordID", "record_id", true),
	"blob_id":                      metadata.UUIDField("BlobID", "blob_id", true),
	"audit_retention_evidence_ref": metadata.StringField("AuditRetentionEvidenceRef", "audit_retention_evidence_ref", ""),
	"outcome":                      metadata.EnumField("Outcome", "outcome", []string{"deleted", "retained", "failed"}),
	"provider_response_digest":     metadata.NullableStringField("ProviderResponseDigest", "provider_response_digest"),
	"affected_rows":                metadata.BigIntField("AffectedRows", "affected_rows", false),
	"processed_at":                 metadata.TimeField("ProcessedAt", "processed_at"),
	"terminal_audit_ref":           metadata.StringField("TerminalAuditRef", "terminal_audit_ref", ""),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
})
