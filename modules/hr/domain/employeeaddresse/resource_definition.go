package employeeaddresse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_addresses"

var ResourceDefinition = metadata.BaseResource("EmployeeAddresse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"address_id":      metadata.UUIDField("AddressID", "address_id", false),
	"address_type_id": metadata.UUIDField("AddressTypeID", "address_type_id", true),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":     metadata.UUIDField("EmployeeID", "employee_id", false),
	"is_primary":      metadata.BoolField("IsPrimary", "is_primary", "false"),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
