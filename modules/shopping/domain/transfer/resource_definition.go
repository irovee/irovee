package transfer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfers"

var ResourceDefinition = metadata.BaseResource("Transfer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"store_id":         metadata.StringField("StoreID", "store_id", ""),
	"number":           metadata.StringField("Number", "number", ""),
	"from_location_id": metadata.StringField("FromLocationID", "from_location_id", ""),
	"to_location_id":   metadata.StringField("ToLocationID", "to_location_id", ""),
	"status":           metadata.StringField("Status", "status", ""),
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"requested_at":     metadata.NullableTimeField("RequestedAt", "requested_at"),
	"shipped_at":       metadata.NullableTimeField("ShippedAt", "shipped_at"),
	"received_at":      metadata.NullableTimeField("ReceivedAt", "received_at"),
})
