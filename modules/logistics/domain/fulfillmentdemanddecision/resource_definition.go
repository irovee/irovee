package fulfillmentdemanddecision

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillment_demand_decisions"

var ResourceDefinition = metadata.BaseResource("FulfillmentDemandDecision", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"demand_id":       metadata.UUIDField("DemandID", "demand_id", false),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", false),
	"order_id":        metadata.UUIDField("OrderID", "order_id", false),
	"order_version":   metadata.BigIntField("OrderVersion", "order_version", false),
	"payload_digest":  metadata.StringField("PayloadDigest", "payload_digest", ""),
	"shipment_id":     metadata.UUIDField("ShipmentID", "shipment_id", true),
	"status":          metadata.EnumField("Status", "status", []string{"accepted", "rejected"}),
	"failure_code":    metadata.NullableStringField("FailureCode", "failure_code"),
	"decided_at":      metadata.TimeField("DecidedAt", "decided_at"),
})
