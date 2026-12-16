package roleassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "role_assignments"

var ResourceDefinition = metadata.BaseResource("RoleAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"auth_user_id":     metadata.UUIDField("AuthUserID", "auth_user_id", false),
	"ends_at":          metadata.NullableTimeField("EndsAt", "ends_at"),
	"role_id":          metadata.UUIDField("RoleID", "role_id", false),
	"school_id":        metadata.UUIDField("SchoolID", "school_id", false),
	"scope_id":         metadata.UUIDField("ScopeID", "scope_id", false),
	"scope_type":       metadata.EnumField("ScopeType", "scope_type", []string{"SCHOOL", "CAMPUS", "CLASS_GROUP", "COURSE_OFFERING"}),
	"staff_profile_id": metadata.UUIDField("StaffProfileID", "staff_profile_id", true),
	"starts_at":        metadata.TimeField("StartsAt", "starts_at"),
	"status":           metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "REVOKED"}),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
