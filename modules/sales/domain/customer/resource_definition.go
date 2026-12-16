package customer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customers"

var ResourceDefinition = metadata.BaseResource("Customer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"accepts_marketing": metadata.BoolField("AcceptsMarketing", "accepts_marketing", "false"),
	"email":             metadata.StringField("Email", "email", ""),
	"first_name":        metadata.NullableStringField("FirstName", "first_name"),
	"last_name":         metadata.NullableStringField("LastName", "last_name"),
	"note":              metadata.TextField("Note", "note"),
	"phone":             metadata.NullableStringField("Phone", "phone"),
	"state":             metadata.StringField("State", "state", ""),
	"store_id":          metadata.StringField("StoreID", "store_id", ""),
	"tags":              metadata.TextField("Tags", "tags"),
	"created_by":        metadata.TextField("CreatedBy", "created_by"),
	"updated_by":        metadata.TextField("UpdatedBy", "updated_by"),
})
