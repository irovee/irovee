package employee

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employees"

var ResourceDefinition = metadata.BaseResource("Employee", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"birth_country_id":        metadata.UUIDField("BirthCountryID", "birth_country_id", true),
	"birth_place":             metadata.NullableStringField("BirthPlace", "birth_place"),
	"blood_group_id":          metadata.UUIDField("BloodGroupID", "blood_group_id", true),
	"date_of_birth":           metadata.NullableTimeField("DateOfBirth", "date_of_birth"),
	"deceased_date":           metadata.NullableTimeField("DeceasedDate", "deceased_date"),
	"display_name":            metadata.StringField("DisplayName", "display_name", ""),
	"employee_record_number":  metadata.StringField("EmployeeRecordNumber", "employee_record_number", ""),
	"first_name":              metadata.StringField("FirstName", "first_name", ""),
	"gender_id":               metadata.UUIDField("GenderID", "gender_id", true),
	"is_deceased":             metadata.BoolField("IsDeceased", "is_deceased", "false"),
	"last_name":               metadata.NullableStringField("LastName", "last_name"),
	"marital_status_id":       metadata.UUIDField("MaritalStatusID", "marital_status_id", true),
	"middle_name":             metadata.NullableStringField("MiddleName", "middle_name"),
	"preferred_language_code": metadata.NullableStringField("PreferredLanguageCode", "preferred_language_code"),
	"preferred_name":          metadata.NullableStringField("PreferredName", "preferred_name"),
	"previous_name":           metadata.NullableStringField("PreviousName", "previous_name"),
	"profile_photo_file_id":   metadata.UUIDField("ProfilePhotoFileID", "profile_photo_file_id", true),
	"profile_status":          metadata.EnumField("ProfileStatus", "profile_status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED", "DECEASED"}),
	"timezone":                metadata.NullableStringField("Timezone", "timezone"),
	"title_id":                metadata.UUIDField("TitleID", "title_id", true),
	"user_id":                 metadata.UUIDField("UserID", "user_id", true),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
