package curricula

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "curricula"

var ResourceDefinition = metadata.BaseResource("Curricula", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"academic_year_id":   metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"code":               metadata.StringField("Code", "code", ""),
	"education_board_id": metadata.UUIDField("EducationBoardID", "education_board_id", true),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_level_id":     metadata.UUIDField("GradeLevelID", "grade_level_id", false),
	"name":               metadata.StringField("Name", "name", ""),
	"school_id":          metadata.UUIDField("SchoolID", "school_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "RETIRED"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"version_number":     metadata.IntField("VersionNumber", "version_number", "1"),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
