package customer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customers"

var ResourceDefinition = metadata.BaseResource("Customer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"email":             metadata.StringField("Email", "email", ""),
	"first_name":        metadata.NullableStringField("FirstName", "first_name"),
	"last_name":         metadata.NullableStringField("LastName", "last_name"),
	"phone":             metadata.NullableStringField("Phone", "phone"),
	"accepts_marketing": metadata.BoolField("AcceptsMarketing", "accepts_marketing", "false"),
	"state":             metadata.StringField("State", "state", ""),
	"tags":              metadata.TextField("Tags", "tags"),
	"note":              metadata.TextField("Note", "note"),
	"created_by":        metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":        metadata.NullableStringField("UpdatedBy", "updated_by"),
})
