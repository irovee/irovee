package provisioningreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "provisioning_receipts"

var ResourceDefinition = metadata.BaseResource("ProvisioningReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"command_id":          metadata.UUIDField("CommandID", "command_id", false),
	"provisioning_run_id": metadata.UUIDField("ProvisioningRunID", "provisioning_run_id", false),
	"input_digest":        metadata.StringField("InputDigest", "input_digest", ""),
	"status":              metadata.EnumField("Status", "status", []string{"accepted"}),
	"result_digest":       metadata.StringField("ResultDigest", "result_digest", ""),
	"notification_id":     metadata.UUIDField("NotificationID", "notification_id", false),
	"send_job_id":         metadata.UUIDField("SendJobID", "send_job_id", false),
	"administrator_id":    metadata.UUIDField("AdministratorID", "administrator_id", false),
	"actor_ref":           metadata.StringField("ActorRef", "actor_ref", ""),
})
