package lot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "lots"

var ResourceDefinition = metadata.BaseResource("Lot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"item_binding_id":        metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"lot_number":             metadata.StringField("LotNumber", "lot_number", ""),
	"vendor_lot_number":      metadata.NullableStringField("VendorLotNumber", "vendor_lot_number"),
	"manufactured_at":        metadata.NullableTimeField("ManufacturedAt", "manufactured_at"),
	"received_first_at":      metadata.NullableTimeField("ReceivedFirstAt", "received_first_at"),
	"expiry_at":              metadata.NullableTimeField("ExpiryAt", "expiry_at"),
	"retest_at":              metadata.NullableTimeField("RetestAt", "retest_at"),
	"country_of_origin_code": metadata.NullableStringField("CountryOfOriginCode", "country_of_origin_code"),
	"manufacturer_party_id":  metadata.UUIDField("ManufacturerPartyID", "manufacturer_party_id", true),
	"status":                 metadata.EnumField("Status", "status", []string{"active", "quarantine", "expired", "released", "recalled"}),
	"attributes_json":        metadata.JSONField("AttributesJson", "attributes_json"),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", true),
	"row_version":            metadata.BigIntField("RowVersion", "row_version", false),
})
