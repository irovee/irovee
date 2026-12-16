package jobskillrequirement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "job_skill_requirements"

var ResourceDefinition = metadata.BaseResource("JobSkillRequirement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                    metadata.LegacyTenantField(false),
	"effective_from":               metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                 metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"job_id":                       metadata.UUIDField("JobID", "job_id", false),
	"minimum_experience_months":    metadata.NullableIntField("MinimumExperienceMonths", "minimum_experience_months"),
	"minimum_proficiency_level_id": metadata.UUIDField("MinimumProficiencyLevelID", "minimum_proficiency_level_id", true),
	"requirement_type":             metadata.EnumField("RequirementType", "requirement_type", []string{"required", "preferred"}),
	"skill_id":                     metadata.UUIDField("SkillID", "skill_id", false),
	"status":                       metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":                      metadata.BigIntField("Version", "version", false),
	"weight":                       metadata.NumericField("Weight", "weight", true),
	"created_by":                   metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                   metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                   metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
