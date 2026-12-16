package customeraddresse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_addresses"

var ResourceDefinition = metadata.BaseResource("CustomerAddresse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id": metadata.LegacyTenantField(false),
	"store_id":  metadata.StringField("StoreID", "store_id", ""),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id":  metadata.LegacyCarried(metadata.StringField("CustomerID", "customer_id", "")),
	"first_name":   metadata.NullableStringField("FirstName", "first_name"),
	"last_name":    metadata.NullableStringField("LastName", "last_name"),
	"company":      metadata.NullableStringField("Company", "company"),
	"address1":     metadata.StringField("Address1", "address1", ""),
	"address2":     metadata.NullableStringField("Address2", "address2"),
	"city":         metadata.StringField("City", "city", ""),
	"province":     metadata.NullableStringField("Province", "province"),
	"country":      metadata.StringField("Country", "country", ""),
	"zip":          metadata.NullableStringField("Zip", "zip"),
	"phone":        metadata.NullableStringField("Phone", "phone"),
	"is_default":   metadata.BoolField("IsDefault", "is_default", "false"),
	"address_type": metadata.StringField("AddressType", "address_type", ""),
	"created_by":   metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":   metadata.NullableStringField("UpdatedBy", "updated_by"),
})
