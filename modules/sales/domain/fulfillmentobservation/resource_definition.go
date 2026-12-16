package fulfillmentobservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fulfillment_observations"

var ResourceDefinition = metadata.BaseResource("FulfillmentObservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"fulfillment_demand_id": metadata.UUIDField("FulfillmentDemandID", "fulfillment_demand_id", false),
	"logistics_ref":         metadata.StringField("LogisticsRef", "logistics_ref", ""),
	"observation_type":      metadata.StringField("ObservationType", "observation_type", ""),
	"line_quantities":       metadata.JSONField("LineQuantities", "line_quantities"),
	"observed_at":           metadata.TimeField("ObservedAt", "observed_at"),
	"source_event_id":       metadata.UUIDField("SourceEventID", "source_event_id", false),
})
