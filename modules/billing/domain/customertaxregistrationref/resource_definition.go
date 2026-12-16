package customertaxregistrationref

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "customer_tax_registration_refs"

var ResourceDefinition = metadata.BaseResource("CustomerTaxRegistrationRef", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":  metadata.LegacyTenantField(false),
	"created_by": metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by": metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at": metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
