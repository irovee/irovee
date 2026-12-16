package orderstateevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_state_events"

var ResourceDefinition = metadata.BaseResource("OrderStateEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"order_id":        metadata.UUIDField("OrderID", "order_id", false),
	"from_status":     metadata.StringField("FromStatus", "from_status", ""),
	"to_status":       metadata.StringField("ToStatus", "to_status", ""),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"order_version":   metadata.BigIntField("OrderVersion", "order_version", false),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", true),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
})
