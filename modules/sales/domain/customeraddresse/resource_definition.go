package customeraddresse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_addresses"

var ResourceDefinition = metadata.BaseResource("CustomerAddresse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":    metadata.LegacyTenantField(false),
	"address1":     metadata.StringField("Address1", "address1", ""),
	"address2":     metadata.NullableStringField("Address2", "address2"),
	"address_type": metadata.StringField("AddressType", "address_type", ""),
	"city":         metadata.StringField("City", "city", ""),
	"company":      metadata.NullableStringField("Company", "company"),
	"country":      metadata.StringField("Country", "country", ""),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id": metadata.LegacyCarried(metadata.StringField("CustomerID", "customer_id", "")),
	"first_name":  metadata.NullableStringField("FirstName", "first_name"),
	"is_default":  metadata.BoolField("IsDefault", "is_default", "false"),
	"last_name":   metadata.NullableStringField("LastName", "last_name"),
	"phone":       metadata.NullableStringField("Phone", "phone"),
	"province":    metadata.NullableStringField("Province", "province"),
	"store_id":    metadata.StringField("StoreID", "store_id", ""),
	"zip":         metadata.NullableStringField("Zip", "zip"),
	"created_by":  metadata.TextField("CreatedBy", "created_by"),
	"updated_by":  metadata.TextField("UpdatedBy", "updated_by"),
})
