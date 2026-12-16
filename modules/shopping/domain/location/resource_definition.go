package location

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locations"

var ResourceDefinition = metadata.BaseResource("Location", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"name":       metadata.StringField("Name", "name", ""),
	"code":       metadata.StringField("Code", "code", ""),
	"active":     metadata.BoolField("Active", "active", "true"),
	"address1":   metadata.NullableStringField("Address1", "address1"),
	"address2":   metadata.NullableStringField("Address2", "address2"),
	"city":       metadata.NullableStringField("City", "city"),
	"province":   metadata.NullableStringField("Province", "province"),
	"country":    metadata.NullableStringField("Country", "country"),
	"zip":        metadata.NullableStringField("Zip", "zip"),
	"phone":      metadata.NullableStringField("Phone", "phone"),
	"timezone":   metadata.NullableStringField("Timezone", "timezone"),
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
})
