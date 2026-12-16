package gradelevel

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "grade_levels"

var ResourceDefinition = metadata.BaseResource("GradeLevel", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                       metadata.LegacyTenantField(false),
	"age_validation_mode":             metadata.EnumField("AgeValidationMode", "age_validation_mode", []string{"DISABLED", "ADVISORY", "ENFORCED"}),
	"code":                            metadata.StringField("Code", "code", ""),
	"display_order":                   metadata.IntField("DisplayOrder", "display_order", "0"),
	"education_board_id":              metadata.UUIDField("EducationBoardID", "education_board_id", true),
	"education_stage_id":              metadata.UUIDField("EducationStageID", "education_stage_id", true),
	"effective_from":                  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"maximum_age_months":              metadata.NullableIntField("MaximumAgeMonths", "maximum_age_months"),
	"minimum_age_months":              metadata.NullableIntField("MinimumAgeMonths", "minimum_age_months"),
	"name":                            metadata.StringField("Name", "name", ""),
	"promotion_target_grade_level_id": metadata.UUIDField("PromotionTargetGradeLevelID", "promotion_target_grade_level_id", true),
	"school_id":                       metadata.UUIDField("SchoolID", "school_id", false),
	"sequence_number":                 metadata.IntField("SequenceNumber", "sequence_number", ""),
	"status":                          metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":                         metadata.BigIntField("Version", "version", false),
	"created_by":                      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
