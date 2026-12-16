package subjectrepository

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subject_repositories"

var ResourceDefinition = metadata.BaseResource("SubjectRepository", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"auto_publish":     metadata.BoolField("AutoPublish", "auto_publish", "false"),
	"credential_ref":   metadata.NullableStringField("CredentialRef", "credential_ref"),
	"default_branch":   metadata.StringField("DefaultBranch", "default_branch", ""),
	"is_private":       metadata.BoolField("IsPrivate", "is_private", "false"),
	"last_sync_run_id": metadata.NullableStringField("LastSyncRunID", "last_sync_run_id"),
	"last_synced_at":   metadata.NullableTimeField("LastSyncedAt", "last_synced_at"),
	"metadata_json":    metadata.JSONField("MetadataJson", "metadata_json"),
	"provider":         metadata.EnumField("Provider", "provider", []string{"github", "generic_git_https"}),
	"repository_url":   metadata.StringField("RepositoryUrl", "repository_url", ""),
	"root_path":        metadata.StringField("RootPath", "root_path", ""),
	"status":           metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"subject_id":       metadata.StringField("SubjectID", "subject_id", ""),
	"sync_mode":        metadata.EnumField("SyncMode", "sync_mode", []string{"manual", "scheduled"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
