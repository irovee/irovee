package shipmentreturninspection

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_return_inspections"

var ResourceDefinition = metadata.BaseResource("ShipmentReturnInspection", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"command_id":              metadata.UUIDField("CommandID", "command_id", false),
	"inspection_id":           metadata.UUIDField("InspectionID", "inspection_id", false),
	"return_receipt_id":       metadata.UUIDField("ReturnReceiptID", "return_receipt_id", false),
	"return_request_id":       metadata.UUIDField("ReturnRequestID", "return_request_id", false),
	"return_authorization_id": metadata.UUIDField("ReturnAuthorizationID", "return_authorization_id", false),
	"shipment_id":             metadata.UUIDField("ShipmentID", "shipment_id", false),
	"shipment_version":        metadata.BigIntField("ShipmentVersion", "shipment_version", false),
	"outcome":                 metadata.EnumField("Outcome", "outcome", []string{"accepted", "rejected"}),
	"condition_code":          metadata.StringField("ConditionCode", "condition_code", ""),
	"evidence_ref":            metadata.StringField("EvidenceRef", "evidence_ref", ""),
	"evidence_digest":         metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"request_digest":          metadata.StringField("RequestDigest", "request_digest", ""),
	"payload_json":            metadata.JSONField("PayloadJson", "payload_json"),
	"event_id":                metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":          metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"actor_user_id":           metadata.UUIDField("ActorUserID", "actor_user_id", false),
	"request_id":              metadata.UUIDField("RequestID", "request_id", false),
	"correlation_id":          metadata.StringField("CorrelationID", "correlation_id", ""),
	"causation_id":            metadata.UUIDField("CausationID", "causation_id", false),
	"inspected_at":            metadata.TimeField("InspectedAt", "inspected_at"),
})
