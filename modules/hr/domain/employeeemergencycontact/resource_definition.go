package employeeemergencycontact

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_emergency_contacts"

var ResourceDefinition = metadata.BaseResource("EmployeeEmergencyContact", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"address_id":             metadata.UUIDField("AddressID", "address_id", true),
	"alternate_phone_number": metadata.NullableStringField("AlternatePhoneNumber", "alternate_phone_number"),
	"contact_person_name":    metadata.StringField("ContactPersonName", "contact_person_name", ""),
	"country_phone_code":     metadata.NullableStringField("CountryPhoneCode", "country_phone_code"),
	"email_address":          metadata.NullableStringField("EmailAddress", "email_address"),
	"employee_id":            metadata.UUIDField("EmployeeID", "employee_id", false),
	"is_primary":             metadata.BoolField("IsPrimary", "is_primary", "false"),
	"phone_number":           metadata.StringField("PhoneNumber", "phone_number", ""),
	"relationship_type_id":   metadata.UUIDField("RelationshipTypeID", "relationship_type_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
