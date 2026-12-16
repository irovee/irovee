package returninspectionfact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "return_inspection_facts"

var ResourceDefinition = metadata.BaseResource("ReturnInspectionFact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"event_id":                metadata.UUIDField("EventID", "event_id", false),
	"inspection_id":           metadata.UUIDField("InspectionID", "inspection_id", false),
	"return_authorization_id": metadata.UUIDField("ReturnAuthorizationID", "return_authorization_id", false),
	"order_id":                metadata.UUIDField("OrderID", "order_id", false),
	"return_receipt_id":       metadata.UUIDField("ReturnReceiptID", "return_receipt_id", false),
	"return_request_id":       metadata.UUIDField("ReturnRequestID", "return_request_id", false),
	"shipment_id":             metadata.UUIDField("ShipmentID", "shipment_id", false),
	"shipment_version":        metadata.BigIntField("ShipmentVersion", "shipment_version", false),
	"outcome":                 metadata.EnumField("Outcome", "outcome", []string{"accepted", "rejected"}),
	"condition_code":          metadata.StringField("ConditionCode", "condition_code", ""),
	"evidence_ref":            metadata.StringField("EvidenceRef", "evidence_ref", ""),
	"evidence_digest":         metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"correlation_id":          metadata.StringField("CorrelationID", "correlation_id", ""),
	"causation_id":            metadata.StringField("CausationID", "causation_id", ""),
	"inspected_at":            metadata.TimeField("InspectedAt", "inspected_at"),
	"recorded_at":             metadata.TimeField("RecordedAt", "recorded_at"),
})
