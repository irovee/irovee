package productidentifier

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "product_identifiers"

var ResourceDefinition = metadata.BaseResource("ProductIdentifier", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"catalog_id":         metadata.UUIDField("CatalogID", "catalog_id", false),
	"is_primary":         metadata.BoolField("IsPrimary", "is_primary", "false"),
	"kind":               metadata.EnumField("Kind", "kind", []string{"sku", "gtin", "mpn"}),
	"normalized_value":   metadata.StringField("NormalizedValue", "normalized_value", ""),
	"product_id":         metadata.UUIDField("ProductID", "product_id", false),
	"product_variant_id": metadata.UUIDField("ProductVariantID", "product_variant_id", true),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
