package location

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "locations"

var ResourceDefinition = metadata.BaseResource("Location", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"active":     metadata.BoolField("Active", "active", "true"),
	"address1":   metadata.NullableStringField("Address1", "address1"),
	"address2":   metadata.NullableStringField("Address2", "address2"),
	"city":       metadata.NullableStringField("City", "city"),
	"code":       metadata.StringField("Code", "code", ""),
	"country":    metadata.NullableStringField("Country", "country"),
	"name":       metadata.StringField("Name", "name", ""),
	"phone":      metadata.NullableStringField("Phone", "phone"),
	"province":   metadata.NullableStringField("Province", "province"),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"timezone":   metadata.NullableStringField("Timezone", "timezone"),
	"zip":        metadata.NullableStringField("Zip", "zip"),
	"created_by": metadata.TextField("CreatedBy", "created_by"),
	"updated_by": metadata.TextField("UpdatedBy", "updated_by"),
})
