package repositorysyncissue

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "repository_sync_issues"

var ResourceDefinition = metadata.BaseResource("RepositorySyncIssue", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"code":          metadata.StringField("Code", "code", ""),
	"column":        metadata.IntField("Column", "column", "0"),
	"file_path":     metadata.NullableStringField("FilePath", "file_path"),
	"line":          metadata.IntField("Line", "line", "0"),
	"message":       metadata.TextField("Message", "message"),
	"metadata_json": metadata.JSONField("MetadataJson", "metadata_json"),
	"repository_id": metadata.StringField("RepositoryID", "repository_id", ""),
	"severity":      metadata.EnumField("Severity", "severity", []string{"warning", "error"}),
	"sync_run_id":   metadata.StringField("SyncRunID", "sync_run_id", ""),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
