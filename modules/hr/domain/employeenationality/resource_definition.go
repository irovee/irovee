package employeenationality

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_nationalities"

var ResourceDefinition = metadata.BaseResource("EmployeeNationality", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"country_code":   metadata.StringField("CountryCode", "country_code", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":    metadata.UUIDField("EmployeeID", "employee_id", false),
	"is_primary":     metadata.BoolField("IsPrimary", "is_primary", "false"),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
