package suppliersite

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_sites"

var ResourceDefinition = metadata.BaseResource("SupplierSite", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"status":         metadata.StringField("Status", "status", ""),
	"row_version":    metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref": metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref": metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":    metadata.UUIDField("SupplierID", "supplier_id", false),
	"site_number":    metadata.StringField("SiteNumber", "site_number", ""),
	"site_name":      metadata.StringField("SiteName", "site_name", ""),
	"address_ref":    metadata.StringField("AddressRef", "address_ref", ""),
	"country_ref":    metadata.StringField("CountryRef", "country_ref", ""),
	"site_type":      metadata.StringField("SiteType", "site_type", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
