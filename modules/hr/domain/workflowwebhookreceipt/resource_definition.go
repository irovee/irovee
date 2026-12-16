package workflowwebhookreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workflow_webhook_receipts"

var ResourceDefinition = metadata.BaseResource("WorkflowWebhookReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"instance_id":  metadata.UUIDField("InstanceID", "instance_id", false),
	"processed_at": metadata.TimeField("ProcessedAt", "processed_at"),
})
