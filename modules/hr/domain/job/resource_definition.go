package job

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "jobs"

var ResourceDefinition = metadata.BaseResource("Job", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"career_level_id":            metadata.UUIDField("CareerLevelID", "career_level_id", true),
	"code":                       metadata.StringField("Code", "code", ""),
	"default_employment_type_id": metadata.UUIDField("DefaultEmploymentTypeID", "default_employment_type_id", true),
	"default_grade_id":           metadata.UUIDField("DefaultGradeID", "default_grade_id", true),
	"default_worker_type_id":     metadata.UUIDField("DefaultWorkerTypeID", "default_worker_type_id", true),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"is_critical":                metadata.BoolField("IsCritical", "is_critical", "false"),
	"is_executive":               metadata.BoolField("IsExecutive", "is_executive", "false"),
	"is_managerial":              metadata.BoolField("IsManagerial", "is_managerial", "false"),
	"is_people_manager":          metadata.BoolField("IsPeopleManager", "is_people_manager", "false"),
	"job_family_id":              metadata.UUIDField("JobFamilyID", "job_family_id", true),
	"job_function_id":            metadata.UUIDField("JobFunctionID", "job_function_id", true),
	"management_level_id":        metadata.UUIDField("ManagementLevelID", "management_level_id", true),
	"name":                       metadata.StringField("Name", "name", ""),
	"status":                     metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"version":                    metadata.BigIntField("Version", "version", false),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
