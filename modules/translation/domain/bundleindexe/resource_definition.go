package bundleindexe

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bundle_indexes"

var ResourceDefinition = metadata.BaseResource("BundleIndexe", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"release_id":              metadata.StringField("ReleaseID", "release_id", ""),
	"locale_id":               metadata.StringField("LocaleID", "locale_id", ""),
	"index_document_id":       metadata.StringField("IndexDocumentID", "index_document_id", ""),
	"partition_manifest_json": metadata.JSONField("PartitionManifestJson", "partition_manifest_json"),
	"checksum":                metadata.StringField("Checksum", "checksum", ""),
})
