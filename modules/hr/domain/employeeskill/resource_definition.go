package employeeskill

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_skills"

var ResourceDefinition = metadata.BaseResource("EmployeeSkill", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"effective_from":         metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":            metadata.UUIDField("EmployeeID", "employee_id", true),
	"is_primary":             metadata.BoolField("IsPrimary", "is_primary", "false"),
	"last_used_date":         metadata.NullableTimeField("LastUsedDate", "last_used_date"),
	"proficiency_level_id":   metadata.UUIDField("ProficiencyLevelID", "proficiency_level_id", true),
	"skill_id":               metadata.UUIDField("SkillID", "skill_id", true),
	"verification_status_id": metadata.UUIDField("VerificationStatusID", "verification_status_id", true),
	"verified_at":            metadata.NullableTimeField("VerifiedAt", "verified_at"),
	"verified_by":            metadata.UUIDField("VerifiedBy", "verified_by", true),
	"years_of_experience":    metadata.NumericField("YearsOfExperience", "years_of_experience", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
