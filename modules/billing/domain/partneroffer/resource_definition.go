package partneroffer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "partner_offers"

var ResourceDefinition = metadata.BaseResource("PartnerOffer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"current_version":        metadata.IntField("CurrentVersion", "current_version", "0"),
	"description":            metadata.TextField("Description", "description"),
	"display_name":           metadata.StringField("DisplayName", "display_name", ""),
	"offer_key":              metadata.StringField("OfferKey", "offer_key", ""),
	"product_key":            metadata.EnumField("ProductKey", "product_key", []string{"school", "real_estate", "erp", "shopping", "site", "pebbleauth", "realestate", "algotrade"}),
	"sales_authorization_id": metadata.UUIDField("SalesAuthorizationID", "sales_authorization_id", false),
	"status":                 metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"public_package_name":    metadata.StringField("PublicPackageName", "public_package_name", ""),
	"public_product_name":    metadata.StringField("PublicProductName", "public_product_name", ""),
})
