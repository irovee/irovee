package shipmentprovidercallback

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_provider_callbacks"

var ResourceDefinition = metadata.BaseResource("ShipmentProviderCallback", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"shipment_id":           metadata.UUIDField("ShipmentID", "shipment_id", false),
	"provider":              metadata.StringField("Provider", "provider", ""),
	"provider_event_id":     metadata.StringField("ProviderEventID", "provider_event_id", ""),
	"provider_shipment_ref": metadata.StringField("ProviderShipmentRef", "provider_shipment_ref", ""),
	"event_code":            metadata.EnumField("EventCode", "event_code", []string{"dispatched", "delivered", "exception", "returned"}),
	"evidence_digest":       metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"occurred_at":           metadata.TimeField("OccurredAt", "occurred_at"),
	"status":                metadata.EnumField("Status", "status", []string{"applied", "rejected"}),
	"rejection_code":        metadata.NullableStringField("RejectionCode", "rejection_code"),
})
