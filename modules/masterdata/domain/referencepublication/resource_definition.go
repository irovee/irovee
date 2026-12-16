package referencepublication

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reference_publications"

var ResourceDefinition = metadata.BaseResource("ReferencePublication", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"publication_key":       metadata.StringField("PublicationKey", "publication_key", ""),
	"domain_code":           metadata.StringField("DomainCode", "domain_code", ""),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"manifest_checksum":     metadata.StringField("ManifestChecksum", "manifest_checksum", ""),
	"workflow_instance_ref": metadata.NullableStringField("WorkflowInstanceRef", "workflow_instance_ref"),
	"published_at":          metadata.TimeField("PublishedAt", "published_at"),
	"published_by":          metadata.UUIDField("PublishedBy", "published_by", false),
	"supersedes_id":         metadata.UUIDField("SupersedesID", "supersedes_id", true),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
})
