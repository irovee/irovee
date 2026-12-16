package schemareceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "schema_receipts"

var ResourceDefinition = metadata.BaseResource("SchemaReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"command_id":      metadata.UUIDField("CommandID", "command_id", false),
	"command_digest":  metadata.StringField("CommandDigest", "command_digest", ""),
	"document_ref":    metadata.UUIDField("DocumentRef", "document_ref", false),
	"checksum_sha256": metadata.StringField("ChecksumSha256", "checksum_sha256", ""),
	"size_bytes":      metadata.BigIntField("SizeBytes", "size_bytes", false),
	"schema_version":  metadata.EnumField("SchemaVersion", "schema_version", []string{"base.postgresql-schema-catalog-fingerprint.v1"}),
	"database_digest": metadata.StringField("DatabaseDigest", "database_digest", ""),
	"source_revision": metadata.StringField("SourceRevision", "source_revision", ""),
	"purpose":         metadata.EnumField("Purpose", "purpose", []string{"phase1_schema_receipt"}),
	"input_digest":    metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest":   metadata.StringField("ResultDigest", "result_digest", ""),
	"audit_event_ref": metadata.StringField("AuditEventRef", "audit_event_ref", ""),
	"verified_at":     metadata.TimeField("VerifiedAt", "verified_at"),
})
