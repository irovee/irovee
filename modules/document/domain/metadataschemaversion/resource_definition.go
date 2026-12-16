package metadataschemaversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "metadata_schema_versions"

var ResourceDefinition = metadata.BaseResource("MetadataSchemaVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"schema_id":       metadata.UUIDField("SchemaID", "schema_id", false),
	"version_number":  metadata.IntField("VersionNumber", "version_number", ""),
	"definition_json": metadata.JSONField("DefinitionJson", "definition_json"),
	"checksum":        metadata.StringField("Checksum", "checksum", ""),
	"published_at":    metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":    metadata.UUIDField("PublishedBy", "published_by", true),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
})
