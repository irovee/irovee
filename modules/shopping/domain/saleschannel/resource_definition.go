package saleschannel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "sales_channels"

var ResourceDefinition = metadata.BaseResource("SalesChannel", TableName, map[string]metadata.FieldDefinition{
	"created_by":          metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":          metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":           metadata.LegacyTenantField(false),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"name":                metadata.StringField("Name", "name", ""),
	"type":                metadata.EnumField("Type", "type", []string{"storefront", "pos", "amazon", "flipkart", "marketplace", "custom_site", "api"}),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "active", "paused", "error", "archived"}),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"locale":              metadata.NullableStringField("Locale", "locale"),
	"default_location_id": metadata.NullableStringField("DefaultLocationID", "default_location_id"),
	"capabilities":        metadata.JSONField("Capabilities", "capabilities"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
