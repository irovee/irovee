package commandrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "command_runs"

var ResourceDefinition = metadata.BaseResource("CommandRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"command_key":       metadata.StringField("CommandKey", "command_key", ""),
	"expected_revision": metadata.IntField("ExpectedRevision", "expected_revision", "0"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"input":             metadata.JSONField("Input", "input"),
	"result":            metadata.JSONField("Result", "result"),
	"status":            metadata.EnumField("Status", "status", []string{"queued", "running", "succeeded", "failed", "cancelled"}),
	"subject_id":        metadata.StringField("SubjectID", "subject_id", ""),
	"subject_module":    metadata.StringField("SubjectModule", "subject_module", ""),
	"subject_resource":  metadata.StringField("SubjectResource", "subject_resource", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"worker_id":         metadata.NullableStringField("WorkerID", "worker_id"),
	"lease_expires_at":  metadata.NullableTimeField("LeaseExpiresAt", "lease_expires_at"),
	"attempts":          metadata.IntField("Attempts", "attempts", "0"),
	"next_attempt_at":   metadata.NullableTimeField("NextAttemptAt", "next_attempt_at"),
	"last_error":        metadata.TextField("LastError", "last_error"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"request_digest":    metadata.StringField("RequestDigest", "request_digest", ""),
})
