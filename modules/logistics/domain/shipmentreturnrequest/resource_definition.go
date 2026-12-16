package shipmentreturnrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_return_requests"

var ResourceDefinition = metadata.BaseResource("ShipmentReturnRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"shipment_id":  metadata.UUIDField("ShipmentID", "shipment_id", false),
	"reason_code":  metadata.StringField("ReasonCode", "reason_code", ""),
	"package_ids":  metadata.JSONField("PackageIds", "package_ids"),
	"status":       metadata.EnumField("Status", "status", []string{"requested", "accepted", "in_transit", "received", "rejected"}),
	"requested_at": metadata.TimeField("RequestedAt", "requested_at"),
})
