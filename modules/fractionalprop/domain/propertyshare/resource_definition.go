package propertyshare

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "property_shares"

var ResourceDefinition = metadata.BaseResource("PropertyShare", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"acquired_at":          metadata.StringField("AcquiredAt", "acquired_at", ""),
	"owner_id":             metadata.StringField("OwnerID", "owner_id", ""),
	"property_id":          metadata.StringField("PropertyID", "property_id", ""),
	"purchase_price_cents": metadata.BigIntField("PurchasePriceCents", "purchase_price_cents", false),
	"shares_owned":         metadata.BigIntField("SharesOwned", "shares_owned", false),
	"status":               metadata.EnumField("Status", "status", []string{"pending", "active", "cancelled", "transferred", "suspended", "archived"}),
	"created_by":           metadata.TextField("CreatedBy", "created_by"),
	"updated_by":           metadata.TextField("UpdatedBy", "updated_by"),
})
