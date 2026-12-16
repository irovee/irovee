package revieweventdeadletter

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "review_event_dead_letters"

var ResourceDefinition = metadata.BaseResource("ReviewEventDeadLetter", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"provisioning_run_id":  metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"source_event_id":      metadata.TextField("SourceEventID", "source_event_id"),
	"workflow_instance_id": metadata.UUIDField("WorkflowInstanceID", "workflow_instance_id", false),
	"payload_sha256":       metadata.StringField("PayloadSha256", "payload_sha256", ""),
	"attempt_count":        metadata.IntField("AttemptCount", "attempt_count", ""),
	"failure_code":         metadata.StringField("FailureCode", "failure_code", ""),
	"failed_at":            metadata.TimeField("FailedAt", "failed_at"),
})
