package shipmentexceptionoperation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_exception_operations"

var ResourceDefinition = metadata.BaseResource("ShipmentExceptionOperation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"shipment_id":      metadata.UUIDField("ShipmentID", "shipment_id", false),
	"operation":        metadata.EnumField("Operation", "operation", []string{"record_exception", "request_cancellation", "cancel_before_dispatch", "request_replacement"}),
	"expected_version": metadata.BigIntField("ExpectedVersion", "expected_version", false),
	"result_version":   metadata.BigIntField("ResultVersion", "result_version", false),
	"request_digest":   metadata.StringField("RequestDigest", "request_digest", ""),
	"payload_json":     metadata.JSONField("PayloadJson", "payload_json"),
	"event_id":         metadata.UUIDField("EventID", "event_id", false),
	"audit_event_id":   metadata.UUIDField("AuditEventID", "audit_event_id", false),
	"occurred_at":      metadata.TimeField("OccurredAt", "occurred_at"),
})
