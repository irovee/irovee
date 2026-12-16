package channel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "channels"

var ResourceDefinition = metadata.BaseResource("Channel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"capabilities":        metadata.JSONField("Capabilities", "capabilities"),
	"currency_code":       metadata.StringField("CurrencyCode", "currency_code", ""),
	"default_location_id": metadata.NullableStringField("DefaultLocationID", "default_location_id"),
	"locale":              metadata.NullableStringField("Locale", "locale"),
	"name":                metadata.StringField("Name", "name", ""),
	"status":              metadata.StringField("Status", "status", ""),
	"store_id":            metadata.StringField("StoreID", "store_id", ""),
	"type":                metadata.StringField("Type", "type", ""),
	"created_by":          metadata.TextField("CreatedBy", "created_by"),
	"updated_by":          metadata.TextField("UpdatedBy", "updated_by"),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
