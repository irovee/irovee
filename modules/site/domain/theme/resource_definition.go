package theme

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "themes"

var ResourceDefinition = metadata.BaseResource("Theme", TableName, map[string]metadata.FieldDefinition{
	"category":      metadata.NullableStringField("Category", "category"),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"metadata":      metadata.JSONField("Metadata", "metadata"),
	"name":          metadata.StringField("Name", "name", ""),
	// legacy: carried-over owner_tenant_id (descriptor/reference, not a scope discriminator).
	"owner_tenant_id": metadata.LegacyCarried(metadata.NullableStringField("OwnerTenantID", "owner_tenant_id")),
	"preview_assets":  metadata.JSONField("PreviewAssets", "preview_assets"),
	"price_cents":     metadata.BigIntField("PriceCents", "price_cents", false),
	"pricing_model":   metadata.EnumField("PricingModel", "pricing_model", []string{"free", "paid", "private"}),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "deprecated", "archived"}),
	"theme_key":       metadata.StringField("ThemeKey", "theme_key", ""),
	"visibility":      metadata.EnumField("Visibility", "visibility", []string{"public", "private", "tenant_private"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":      metadata.NullableStringField("UpdatedBy", "updated_by"),
})
