package repositorydocument

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "repository_documents"

var ResourceDefinition = metadata.BaseResource("RepositoryDocument", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"branch":                 metadata.StringField("Branch", "branch", ""),
	"commit_sha":             metadata.StringField("CommitSha", "commit_sha", ""),
	"content_key":            metadata.StringField("ContentKey", "content_key", ""),
	"content_sha":            metadata.StringField("ContentSha", "content_sha", ""),
	"document_type":          metadata.EnumField("DocumentType", "document_type", []string{"book", "chapter", "tutorial", "question"}),
	"file_path":              metadata.StringField("FilePath", "file_path", ""),
	"metadata_json":          metadata.JSONField("MetadataJson", "metadata_json"),
	"parse_status":           metadata.EnumField("ParseStatus", "parse_status", []string{"parsed", "skipped", "failed", "upserted"}),
	"produced_resource_id":   metadata.NullableStringField("ProducedResourceID", "produced_resource_id"),
	"produced_resource_type": metadata.NullableStringField("ProducedResourceType", "produced_resource_type"),
	"repository_id":          metadata.StringField("RepositoryID", "repository_id", ""),
	"sync_run_id":            metadata.StringField("SyncRunID", "sync_run_id", ""),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
})
