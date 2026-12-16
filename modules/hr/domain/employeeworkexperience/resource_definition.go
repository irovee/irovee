package employeeworkexperience

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_work_experiences"

var ResourceDefinition = metadata.BaseResource("EmployeeWorkExperience", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"city_name":              metadata.NullableStringField("CityName", "city_name"),
	"country_code":           metadata.NullableStringField("CountryCode", "country_code"),
	"currency_id":            metadata.UUIDField("CurrencyID", "currency_id", true),
	"department_name":        metadata.NullableStringField("DepartmentName", "department_name"),
	"document_id":            metadata.UUIDField("DocumentID", "document_id", true),
	"employee_id":            metadata.UUIDField("EmployeeID", "employee_id", true),
	"employer_name":          metadata.NullableStringField("EmployerName", "employer_name"),
	"end_date":               metadata.NullableTimeField("EndDate", "end_date"),
	"is_verified":            metadata.BoolField("IsVerified", "is_verified", "false"),
	"job_title":              metadata.NullableStringField("JobTitle", "job_title"),
	"last_drawn_salary":      metadata.NumericField("LastDrawnSalary", "last_drawn_salary", true),
	"reason_for_leaving":     metadata.TextField("ReasonForLeaving", "reason_for_leaving"),
	"start_date":             metadata.NullableTimeField("StartDate", "start_date"),
	"verification_status_id": metadata.UUIDField("VerificationStatusID", "verification_status_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
