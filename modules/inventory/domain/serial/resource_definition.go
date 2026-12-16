package serial

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "serials"

var ResourceDefinition = metadata.BaseResource("Serial", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"item_binding_id":           metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"serial_number":             metadata.StringField("SerialNumber", "serial_number", ""),
	"manufacturer_serial":       metadata.NullableStringField("ManufacturerSerial", "manufacturer_serial"),
	"lot_id":                    metadata.UUIDField("LotID", "lot_id", true),
	"current_stock_identity_id": metadata.UUIDField("CurrentStockIdentityID", "current_stock_identity_id", true),
	"lifecycle_status":          metadata.EnumField("LifecycleStatus", "lifecycle_status", []string{"new", "active", "sold", "damaged", "disposed", "scrapped", "expired"}),
	"commissioned_at":           metadata.NullableTimeField("CommissionedAt", "commissioned_at"),
	"expiry_at":                 metadata.NullableTimeField("ExpiryAt", "expiry_at"),
	"warranty_ref":              metadata.TextField("WarrantyRef", "warranty_ref"),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", true),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", true),
	"row_version":               metadata.BigIntField("RowVersion", "row_version", false),
})
