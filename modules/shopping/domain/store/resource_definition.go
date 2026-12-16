package store

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "stores"

var ResourceDefinition = metadata.BaseResource("Store", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"name":          metadata.StringField("Name", "name", ""),
	"handle":        metadata.StringField("Handle", "handle", ""),
	"domain":        metadata.NullableStringField("Domain", "domain"),
	"currency_code": metadata.StringField("CurrencyCode", "currency_code", ""),
	"timezone":      metadata.NullableStringField("Timezone", "timezone"),
	"status":        metadata.StringField("Status", "status", ""),
	"created_by":    metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":    metadata.NullableStringField("UpdatedBy", "updated_by"),
})
