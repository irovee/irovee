package storefrontaddressbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_address_bindings"

var ResourceDefinition = metadata.BaseResource("StorefrontAddressBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"store_id":         metadata.StringField("StoreID", "store_id", ""),
	"owner_ref":        metadata.StringField("OwnerRef", "owner_ref", ""),
	"address_ref":      metadata.StringField("AddressRef", "address_ref", ""),
	"address_snapshot": metadata.JSONField("AddressSnapshot", "address_snapshot"),
	"jurisdiction_ref": metadata.StringField("JurisdictionRef", "jurisdiction_ref", ""),
	"owner_version":    metadata.BigIntField("OwnerVersion", "owner_version", false),
	"status":           metadata.EnumField("Status", "status", []string{"active", "retired"}),
})
