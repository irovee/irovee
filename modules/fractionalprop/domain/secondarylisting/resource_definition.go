package secondarylisting

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "secondary_listings"

var ResourceDefinition = metadata.BaseResource("SecondaryListing", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"asset_id":    metadata.UUIDField("AssetID", "asset_id", false),
	"currency":    metadata.StringField("Currency", "currency", ""),
	"expires_at":  metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"filled":      metadata.NumericField("Filled", "filled", false),
	"holder_ref":  metadata.StringField("HolderRef", "holder_ref", ""),
	"price":       metadata.NumericField("Price", "price", false),
	"quantity":    metadata.NumericField("Quantity", "quantity", false),
	"row_version": metadata.BigIntField("RowVersion", "row_version", false),
	"side":        metadata.EnumField("Side", "side", []string{"buy", "sell"}),
	"status":      metadata.EnumField("Status", "status", []string{"open", "partial", "filled", "cancelled", "expired"}),
	"created_by":  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":  metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
