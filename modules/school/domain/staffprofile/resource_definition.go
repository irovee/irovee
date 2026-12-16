package staffprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "staff_profiles"

var ResourceDefinition = metadata.BaseResource("StaffProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"auth_user_id":          metadata.UUIDField("AuthUserID", "auth_user_id", true),
	"display_name_snapshot": metadata.StringField("DisplayNameSnapshot", "display_name_snapshot", ""),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"email_snapshot":        metadata.NullableStringField("EmailSnapshot", "email_snapshot"),
	"employee_id":           metadata.UUIDField("EmployeeID", "employee_id", true),
	"phone_snapshot":        metadata.NullableStringField("PhoneSnapshot", "phone_snapshot"),
	"school_id":             metadata.UUIDField("SchoolID", "school_id", false),
	"staff_category_id":     metadata.UUIDField("StaffCategoryID", "staff_category_id", true),
	"staff_number":          metadata.StringField("StaffNumber", "staff_number", ""),
	"status":                metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "SUSPENDED"}),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
