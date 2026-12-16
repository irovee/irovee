package transfer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "transfers"

var ResourceDefinition = metadata.BaseResource("Transfer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"from_location_id": metadata.StringField("FromLocationID", "from_location_id", ""),
	"number":           metadata.StringField("Number", "number", ""),
	"received_at":      metadata.NullableTimeField("ReceivedAt", "received_at"),
	"requested_at":     metadata.NullableTimeField("RequestedAt", "requested_at"),
	"shipped_at":       metadata.NullableTimeField("ShippedAt", "shipped_at"),
	"status":           metadata.StringField("Status", "status", ""),
	"store_id":         metadata.StringField("StoreID", "store_id", ""),
	"to_location_id":   metadata.StringField("ToLocationID", "to_location_id", ""),
	"created_by":       metadata.TextField("CreatedBy", "created_by"),
	"updated_by":       metadata.TextField("UpdatedBy", "updated_by"),
})
