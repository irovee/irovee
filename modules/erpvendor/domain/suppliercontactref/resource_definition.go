package suppliercontactref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "supplier_contact_refs"

var ResourceDefinition = metadata.BaseResource("SupplierContactRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"status":           metadata.StringField("Status", "status", ""),
	"row_version":      metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":   metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":   metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
	"supplier_id":      metadata.UUIDField("SupplierID", "supplier_id", false),
	"supplier_site_id": metadata.UUIDField("SupplierSiteID", "supplier_site_id", true),
	"crm_contact_ref":  metadata.StringField("CrmContactRef", "crm_contact_ref", ""),
	"contact_role":     metadata.StringField("ContactRole", "contact_role", ""),
	"primary_flag":     metadata.BoolField("PrimaryFlag", "primary_flag", "false"),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
