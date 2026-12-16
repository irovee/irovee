package release

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "releases"

var ResourceDefinition = metadata.BaseResource("Release", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                      metadata.LegacyTenantField(false),
	"release_definition_id":          metadata.StringField("ReleaseDefinitionID", "release_definition_id", ""),
	"release_number":                 metadata.IntField("ReleaseNumber", "release_number", ""),
	"parent_release_id":              metadata.NullableStringField("ParentReleaseID", "parent_release_id"),
	"application_version_id":         metadata.StringField("ApplicationVersionID", "application_version_id", ""),
	"source_snapshot_id":             metadata.NullableStringField("SourceSnapshotID", "source_snapshot_id"),
	"translation_snapshot_refs_json": metadata.JSONField("TranslationSnapshotRefsJson", "translation_snapshot_refs_json"),
	"manifest_id":                    metadata.NullableStringField("ManifestID", "manifest_id"),
	"status":                         metadata.StringField("Status", "status", ""),
	"published_at":                   metadata.NullableTimeField("PublishedAt", "published_at"),
	"checksum":                       metadata.StringField("Checksum", "checksum", ""),
})
