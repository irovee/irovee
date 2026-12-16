package shipmentreturnreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_return_receipts"

var ResourceDefinition = metadata.BaseResource("ShipmentReturnReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"command_id":              metadata.UUIDField("CommandID", "command_id", false),
	"return_request_id":       metadata.UUIDField("ReturnRequestID", "return_request_id", false),
	"return_authorization_id": metadata.UUIDField("ReturnAuthorizationID", "return_authorization_id", false),
	"shipment_id":             metadata.UUIDField("ShipmentID", "shipment_id", false),
	"quantity":                metadata.BigIntField("Quantity", "quantity", false),
	"reason_code":             metadata.StringField("ReasonCode", "reason_code", ""),
	"evidence_digest":         metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"event_id":                metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":          metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"correlation_id":          metadata.StringField("CorrelationID", "correlation_id", ""),
	"causation_id":            metadata.UUIDField("CausationID", "causation_id", false),
	"received_at":             metadata.TimeField("ReceivedAt", "received_at"),
})
