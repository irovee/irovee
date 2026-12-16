package provisioningrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provisioning_runs"

var ResourceDefinition = metadata.BaseResource("ProvisioningRun", TableName, map[string]metadata.FieldDefinition{
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":       metadata.LegacyTenantField(false),
	"admin_user_id":   metadata.UUIDField("AdminUserID", "admin_user_id", false),
	"status":          metadata.StringField("Status", "status", ""),
	"response_body":   metadata.TextField("ResponseBody", "response_body"),
	"saga_run_id":     metadata.UUIDField("SagaRunID", "saga_run_id", true),
	"failure_code":    metadata.StringField("FailureCode", "failure_code", ""),
	"failure_message": metadata.StringField("FailureMessage", "failure_message", ""),
	"attempt_count":   metadata.IntField("AttemptCount", "attempt_count", "1"),
	"version":         metadata.BigIntField("Version", "version", false),
})
