package pricebookentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "price_book_entries"

var ResourceDefinition = metadata.BaseResource("PriceBookEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"amount_minor":          metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":         metadata.StringField("CurrencyCode", "currency_code", ""),
	"effective_from":        metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"minimum_quantity":      metadata.NumericField("MinimumQuantity", "minimum_quantity", false),
	"price_book_version_id": metadata.UUIDField("PriceBookVersionID", "price_book_version_id", false),
	"priority":              metadata.IntField("Priority", "priority", "0"),
	"product_id":            metadata.UUIDField("ProductID", "product_id", false),
	"product_variant_id":    metadata.UUIDField("ProductVariantID", "product_variant_id", true),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
