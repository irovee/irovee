package translationsnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "translation_snapshots"

var ResourceDefinition = metadata.BaseResource("TranslationSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"project_id":           metadata.NullableStringField("ProjectID", "project_id"),
	"locale_id":            metadata.StringField("LocaleID", "locale_id", ""),
	"snapshot_at":          metadata.TimeField("SnapshotAt", "snapshot_at"),
	"approved_only":        metadata.BoolField("ApprovedOnly", "approved_only", "true"),
	"member_count":         metadata.IntField("MemberCount", "member_count", "0"),
	"manifest_document_id": metadata.NullableStringField("ManifestDocumentID", "manifest_document_id"),
	"checksum":             metadata.NullableStringField("Checksum", "checksum"),
	"status":               metadata.StringField("Status", "status", ""),
})
