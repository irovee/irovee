package repositorysyncrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "repository_sync_runs"

var ResourceDefinition = metadata.BaseResource("RepositorySyncRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"branch":           metadata.StringField("Branch", "branch", ""),
	"commit_sha":       metadata.NullableStringField("CommitSha", "commit_sha"),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"created_count":    metadata.IntField("CreatedCount", "created_count", "0"),
	"failed_count":     metadata.IntField("FailedCount", "failed_count", "0"),
	"file_count":       metadata.IntField("FileCount", "file_count", "0"),
	"idempotency_hash": metadata.NullableStringField("IdempotencyHash", "idempotency_hash"),
	"idempotency_key":  metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"parsed_count":     metadata.IntField("ParsedCount", "parsed_count", "0"),
	"published_count":  metadata.IntField("PublishedCount", "published_count", "0"),
	"repository_id":    metadata.StringField("RepositoryID", "repository_id", ""),
	"requested_by":     metadata.NullableStringField("RequestedBy", "requested_by"),
	"root_path":        metadata.StringField("RootPath", "root_path", ""),
	"skipped_count":    metadata.IntField("SkippedCount", "skipped_count", "0"),
	"started_at":       metadata.NullableTimeField("StartedAt", "started_at"),
	"status":           metadata.EnumField("Status", "status", []string{"queued", "running", "completed", "completed_with_issues", "failed", "cancelled"}),
	"updated_count":    metadata.IntField("UpdatedCount", "updated_count", "0"),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
