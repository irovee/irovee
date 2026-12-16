package employeedependent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_dependents"

var ResourceDefinition = metadata.BaseResource("EmployeeDependent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"date_of_birth":            metadata.NullableTimeField("DateOfBirth", "date_of_birth"),
	"dependent_employee_id":    metadata.UUIDField("DependentEmployeeID", "dependent_employee_id", true),
	"effective_from":           metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":              metadata.UUIDField("EmployeeID", "employee_id", false),
	"gender_id":                metadata.UUIDField("GenderID", "gender_id", true),
	"is_disabled":              metadata.BoolField("IsDisabled", "is_disabled", "false"),
	"is_financially_dependent": metadata.BoolField("IsFinanciallyDependent", "is_financially_dependent", "true"),
	"is_student":               metadata.BoolField("IsStudent", "is_student", "false"),
	"name":                     metadata.StringField("Name", "name", ""),
	"nationality_country_code": metadata.NullableStringField("NationalityCountryCode", "nationality_country_code"),
	"relationship_type_id":     metadata.UUIDField("RelationshipTypeID", "relationship_type_id", true),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
