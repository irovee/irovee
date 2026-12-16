package sourcesnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "source_snapshots"

var ResourceDefinition = metadata.BaseResource("SourceSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"project_id":           metadata.NullableStringField("ProjectID", "project_id"),
	"source_version":       metadata.NullableStringField("SourceVersion", "source_version"),
	"manifest_document_id": metadata.NullableStringField("ManifestDocumentID", "manifest_document_id"),
	"message_count":        metadata.IntField("MessageCount", "message_count", "0"),
	"checksum":             metadata.NullableStringField("Checksum", "checksum"),
	"captured_at":          metadata.TimeField("CapturedAt", "captured_at"),
	"status":               metadata.StringField("Status", "status", ""),
})
