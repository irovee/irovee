package storefrontbinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "storefront_bindings"

var ResourceDefinition = metadata.BaseResource("StorefrontBinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"host_digest":             metadata.StringField("HostDigest", "host_digest", ""),
	"store_id":                metadata.StringField("StoreID", "store_id", ""),
	"store_ref":               metadata.StringField("StoreRef", "store_ref", ""),
	"channel_id":              metadata.StringField("ChannelID", "channel_id", ""),
	"currency_code":           metadata.StringField("CurrencyCode", "currency_code", ""),
	"origin_jurisdiction_ref": metadata.StringField("OriginJurisdictionRef", "origin_jurisdiction_ref", ""),
	"status":                  metadata.EnumField("Status", "status", []string{"active", "disabled"}),
})
