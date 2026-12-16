package provisioningstepreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provisioning_step_receipts"

var ResourceDefinition = metadata.BaseResource("ProvisioningStepReceipt", TableName, map[string]metadata.FieldDefinition{
	"provisioning_run_id": metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"tenant_id":           metadata.LegacyTenantField(false),
	"step_key":            metadata.StringField("StepKey", "step_key", ""),
	"participant":         metadata.StringField("Participant", "participant", ""),
	"command_id":          metadata.UUIDField("CommandID", "command_id", false),
	"source_revision":     metadata.StringField("SourceRevision", "source_revision", ""),
	"input_digest":        metadata.StringField("InputDigest", "input_digest", ""),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"receipt_version":     metadata.BigIntField("ReceiptVersion", "receipt_version", false),
	"event_type":          metadata.StringField("EventType", "event_type", ""),
	"event_version":       metadata.IntField("EventVersion", "event_version", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"evidence":            metadata.JSONField("Evidence", "evidence"),
	"completed_at":        metadata.TimeField("CompletedAt", "completed_at"),
})
