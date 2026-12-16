package bundleartifact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "bundle_artifacts"

var ResourceDefinition = metadata.BaseResource("BundleArtifact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"bundle_build_id": metadata.StringField("BundleBuildID", "bundle_build_id", ""),
	"format":          metadata.StringField("Format", "format", ""),
	"compression":     metadata.NullableStringField("Compression", "compression"),
	"content_hash":    metadata.StringField("ContentHash", "content_hash", ""),
	"size_bytes":      metadata.BigIntField("SizeBytes", "size_bytes", false),
	"entry_count":     metadata.IntField("EntryCount", "entry_count", "0"),
	"etag":            metadata.NullableStringField("Etag", "etag"),
	"artifact_ref":    metadata.NullableStringField("ArtifactRef", "artifact_ref"),
})
