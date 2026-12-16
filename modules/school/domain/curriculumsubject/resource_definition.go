package curriculumsubject

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "curriculum_subjects"

var ResourceDefinition = metadata.BaseResource("CurriculumSubject", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"credits":                    metadata.NumericField("Credits", "credits", true),
	"curriculum_id":              metadata.UUIDField("CurriculumID", "curriculum_id", false),
	"display_order":              metadata.IntField("DisplayOrder", "display_order", "0"),
	"is_mandatory":               metadata.BoolField("IsMandatory", "is_mandatory", "true"),
	"minimum_passing_percentage": metadata.NumericField("MinimumPassingPercentage", "minimum_passing_percentage", true),
	"status":                     metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"subject_id":                 metadata.UUIDField("SubjectID", "subject_id", false),
	"version":                    metadata.BigIntField("Version", "version", false),
	"weekly_periods":             metadata.NullableIntField("WeeklyPeriods", "weekly_periods"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
