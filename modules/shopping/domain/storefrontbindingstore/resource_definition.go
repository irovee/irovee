package storefrontbindingstore

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_binding_stores"

var ResourceDefinition = metadata.BaseResource("StorefrontBindingStore", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"binding_id": metadata.UUIDField("BindingID", "binding_id", false),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"status":     metadata.EnumField("Status", "status", []string{"active", "disabled"}),
})
