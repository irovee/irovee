package version

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "versions"

var ResourceDefinition = metadata.BaseResource("Version", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"record_id":                  metadata.UUIDField("RecordID", "record_id", false),
	"version_number":             metadata.BigIntField("VersionNumber", "version_number", false),
	"source_version_id":          metadata.UUIDField("SourceVersionID", "source_version_id", true),
	"metadata_schema_version_id": metadata.UUIDField("MetadataSchemaVersionID", "metadata_schema_version_id", true),
	"content_manifest_checksum":  metadata.StringField("ContentManifestChecksum", "content_manifest_checksum", ""),
	"change_summary":             metadata.TextField("ChangeSummary", "change_summary"),
	"published_at":               metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":               metadata.UUIDField("PublishedBy", "published_by", true),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
})
