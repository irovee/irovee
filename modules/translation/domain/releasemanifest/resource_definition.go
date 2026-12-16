package releasemanifest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "release_manifests"

var ResourceDefinition = metadata.BaseResource("ReleaseManifest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"release_id":               metadata.StringField("ReleaseID", "release_id", ""),
	"schema_version":           metadata.StringField("SchemaVersion", "schema_version", ""),
	"runtime_contract_version": metadata.NullableStringField("RuntimeContractVersion", "runtime_contract_version"),
	"manifest_document_id":     metadata.NullableStringField("ManifestDocumentID", "manifest_document_id"),
	"manifest_hash":            metadata.StringField("ManifestHash", "manifest_hash", ""),
	"locale_count":             metadata.IntField("LocaleCount", "locale_count", "0"),
	"message_count":            metadata.IntField("MessageCount", "message_count", "0"),
	"generated_at":             metadata.TimeField("GeneratedAt", "generated_at"),
	"validated_at":             metadata.NullableTimeField("ValidatedAt", "validated_at"),
	"status":                   metadata.StringField("Status", "status", ""),
})
