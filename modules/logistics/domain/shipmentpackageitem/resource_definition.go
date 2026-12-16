package shipmentpackageitem

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_package_items"

var ResourceDefinition = metadata.BaseResource("ShipmentPackageItem", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"package_id":          metadata.UUIDField("PackageID", "package_id", false),
	"order_line_id":       metadata.UUIDField("OrderLineID", "order_line_id", false),
	"inventory_item_ref":  metadata.UUIDField("InventoryItemRef", "inventory_item_ref", false),
	"inventory_issue_ref": metadata.NullableStringField("InventoryIssueRef", "inventory_issue_ref"),
	"quantity":            metadata.BigIntField("Quantity", "quantity", false),
	"capture_total_minor": metadata.BigIntField("CaptureTotalMinor", "capture_total_minor", false),
})
