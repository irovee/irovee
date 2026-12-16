package shipmentexception

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_exceptions"

var ResourceDefinition = metadata.BaseResource("ShipmentException", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"shipment_id":           metadata.UUIDField("ShipmentID", "shipment_id", false),
	"reason_code":           metadata.StringField("ReasonCode", "reason_code", ""),
	"evidence_document_ref": metadata.NullableStringField("EvidenceDocumentRef", "evidence_document_ref"),
	"source_ref":            metadata.StringField("SourceRef", "source_ref", ""),
	"status":                metadata.EnumField("Status", "status", []string{"open", "resolved"}),
	"occurred_at":           metadata.TimeField("OccurredAt", "occurred_at"),
})
