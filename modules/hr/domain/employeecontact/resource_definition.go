package employeecontact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_contacts"

var ResourceDefinition = metadata.BaseResource("EmployeeContact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"contact_type":       metadata.EnumField("ContactType", "contact_type", []string{"phone", "email"}),
	"country_phone_code": metadata.NullableStringField("CountryPhoneCode", "country_phone_code"),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"email_address":      metadata.NullableStringField("EmailAddress", "email_address"),
	"employee_id":        metadata.UUIDField("EmployeeID", "employee_id", false),
	"extension":          metadata.NullableStringField("Extension", "extension"),
	"is_primary":         metadata.BoolField("IsPrimary", "is_primary", "false"),
	"is_verified":        metadata.BoolField("IsVerified", "is_verified", "false"),
	"phone_number":       metadata.NullableStringField("PhoneNumber", "phone_number"),
	"usage_type_id":      metadata.UUIDField("UsageTypeID", "usage_type_id", true),
	"verified_at":        metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
