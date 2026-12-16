package guardian

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "guardians"

var ResourceDefinition = metadata.BaseResource("Guardian", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                       metadata.LegacyTenantField(false),
	"address_id":                      metadata.UUIDField("AddressID", "address_id", true),
	"auth_user_id":                    metadata.UUIDField("AuthUserID", "auth_user_id", true),
	"date_of_birth":                   metadata.NullableTimeField("DateOfBirth", "date_of_birth"),
	"email":                           metadata.NullableStringField("Email", "email"),
	"employer_name":                   metadata.NullableStringField("EmployerName", "employer_name"),
	"first_name":                      metadata.StringField("FirstName", "first_name", ""),
	"identity_verification_status":    metadata.EnumField("IdentityVerificationStatus", "identity_verification_status", []string{"PENDING", "VERIFIED", "REJECTED", "EXPIRED"}),
	"last_name":                       metadata.StringField("LastName", "last_name", ""),
	"middle_name":                     metadata.NullableStringField("MiddleName", "middle_name"),
	"occupation":                      metadata.NullableStringField("Occupation", "occupation"),
	"phone":                           metadata.NullableStringField("Phone", "phone"),
	"preferred_communication_channel": metadata.EnumField("PreferredCommunicationChannel", "preferred_communication_channel", []string{"EMAIL", "SMS", "PUSH", "WHATSAPP", "PHONE"}),
	"preferred_language_code":         metadata.NullableStringField("PreferredLanguageCode", "preferred_language_code"),
	"profile_photo_file_id":           metadata.UUIDField("ProfilePhotoFileID", "profile_photo_file_id", true),
	"status":                          metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "BLOCKED"}),
	"version":                         metadata.BigIntField("Version", "version", false),
	"created_by":                      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
