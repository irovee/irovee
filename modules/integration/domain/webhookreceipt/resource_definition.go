package webhookreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "webhook_receipts"

var ResourceDefinition = metadata.BaseResource("WebhookReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"connection_id":     metadata.UUIDField("ConnectionID", "connection_id", false),
	"event_type":        metadata.StringField("EventType", "event_type", ""),
	"external_event_id": metadata.UUIDField("ExternalEventID", "external_event_id", false),
	"payload_json":      metadata.JSONField("PayloadJson", "payload_json"),
	"received_at":       metadata.TimeField("ReceivedAt", "received_at"),
	"signature_status":  metadata.EnumField("SignatureStatus", "signature_status", []string{"verified", "rejected", "not_configured"}),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
