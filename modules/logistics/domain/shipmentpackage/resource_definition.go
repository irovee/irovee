package shipmentpackage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_packages"

var ResourceDefinition = metadata.BaseResource("ShipmentPackage", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"shipment_id":        metadata.UUIDField("ShipmentID", "shipment_id", false),
	"sequence_no":        metadata.IntField("SequenceNo", "sequence_no", ""),
	"length_mm":          metadata.BigIntField("LengthMm", "length_mm", false),
	"width_mm":           metadata.BigIntField("WidthMm", "width_mm", false),
	"height_mm":          metadata.BigIntField("HeightMm", "height_mm", false),
	"weight_grams":       metadata.BigIntField("WeightGrams", "weight_grams", false),
	"status":             metadata.EnumField("Status", "status", []string{"planned", "booked", "dispatched", "delivered", "returned", "exception"}),
	"tracking_ref":       metadata.NullableStringField("TrackingRef", "tracking_ref"),
	"label_document_ref": metadata.NullableStringField("LabelDocumentRef", "label_document_ref"),
})
