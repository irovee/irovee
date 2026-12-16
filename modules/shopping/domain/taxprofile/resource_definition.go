package taxprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "tax_profiles"

var ResourceDefinition = metadata.BaseResource("TaxProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":   metadata.LegacyTenantField(false),
	"store_id":    metadata.StringField("StoreID", "store_id", ""),
	"name":        metadata.StringField("Name", "name", ""),
	"handle":      metadata.StringField("Handle", "handle", ""),
	"description": metadata.TextField("Description", "description"),
	"active":      metadata.BoolField("Active", "active", "true"),
	"created_by":  metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":  metadata.NullableStringField("UpdatedBy", "updated_by"),
})
