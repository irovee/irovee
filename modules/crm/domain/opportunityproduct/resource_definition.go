package opportunityproduct

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "opportunity_products"

var ResourceDefinition = metadata.BaseResource("OpportunityProduct", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"catalog_product_id": metadata.NullableStringField("CatalogProductID", "catalog_product_id"),
	"currency_code":      metadata.StringField("CurrencyCode", "currency_code", ""),
	"description":        metadata.TextField("Description", "description"),
	"discount_rate":      metadata.NumericField("DiscountRate", "discount_rate", false),
	"name":               metadata.StringField("Name", "name", ""),
	"opportunity_id":     metadata.StringField("OpportunityID", "opportunity_id", ""),
	"quantity":           metadata.NumericField("Quantity", "quantity", false),
	"sku":                metadata.NullableStringField("Sku", "sku"),
	"unit_price_minor":   metadata.BigIntField("UnitPriceMinor", "unit_price_minor", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":    metadata.UUIDField("OrganizationID", "organization_id", false),
})
