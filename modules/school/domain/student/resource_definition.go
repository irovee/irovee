package student

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "students"

var ResourceDefinition = metadata.BaseResource("Student", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"auth_user_id":            metadata.UUIDField("AuthUserID", "auth_user_id", true),
	"birth_country_id":        metadata.UUIDField("BirthCountryID", "birth_country_id", true),
	"date_of_birth":           metadata.NullableTimeField("DateOfBirth", "date_of_birth"),
	"display_name":            metadata.StringField("DisplayName", "display_name", ""),
	"first_name":              metadata.StringField("FirstName", "first_name", ""),
	"gender_id":               metadata.UUIDField("GenderID", "gender_id", true),
	"last_name":               metadata.StringField("LastName", "last_name", ""),
	"medical_alert_flag":      metadata.BoolField("MedicalAlertFlag", "medical_alert_flag", "false"),
	"middle_name":             metadata.NullableStringField("MiddleName", "middle_name"),
	"nationality_country_id":  metadata.UUIDField("NationalityCountryID", "nationality_country_id", true),
	"preferred_language_code": metadata.NullableStringField("PreferredLanguageCode", "preferred_language_code"),
	"preferred_name":          metadata.NullableStringField("PreferredName", "preferred_name"),
	"profile_photo_file_id":   metadata.UUIDField("ProfilePhotoFileID", "profile_photo_file_id", true),
	"profile_status":          metadata.EnumField("ProfileStatus", "profile_status", []string{"DRAFT", "ACTIVE", "ARCHIVED"}),
	"student_record_number":   metadata.StringField("StudentRecordNumber", "student_record_number", ""),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
