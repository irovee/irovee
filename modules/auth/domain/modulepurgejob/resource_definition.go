package modulepurgejob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "module_purge_jobs"

var ResourceDefinition = metadata.BaseResource("ModulePurgeJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"app_id":              metadata.UUIDField("AppID", "app_id", false),
	"module_key":          metadata.TextField("ModuleKey", "module_key"),
	"status":              metadata.TextField("Status", "status"),
	"due_at":              metadata.TimeField("DueAt", "due_at"),
	"attempts":            metadata.IntField("Attempts", "attempts", "0"),
	"last_error":          metadata.TextField("LastError", "last_error"),
	"deletion_request_id": metadata.UUIDField("DeletionRequestID", "deletion_request_id", true),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"generation":          metadata.IntField("Generation", "generation", "1"),
	"current_attempt_id":  metadata.UUIDField("CurrentAttemptID", "current_attempt_id", true),
})
