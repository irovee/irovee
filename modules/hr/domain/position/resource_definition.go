package position

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "positions"

var ResourceDefinition = metadata.BaseResource("Position", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"allows_job_sharing":     metadata.BoolField("AllowsJobSharing", "allows_job_sharing", "false"),
	"available_from":         metadata.NullableTimeField("AvailableFrom", "available_from"),
	"available_to":           metadata.NullableTimeField("AvailableTo", "available_to"),
	"budget_reference_id":    metadata.UUIDField("BudgetReferenceID", "budget_reference_id", true),
	"budgeted_headcount":     metadata.IntField("BudgetedHeadcount", "budgeted_headcount", "1"),
	"description":            metadata.TextField("Description", "description"),
	"designation_id":         metadata.UUIDField("DesignationID", "designation_id", true),
	"effective_from":         metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":           metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"freeze_reason":          metadata.TextField("FreezeReason", "freeze_reason"),
	"fte":                    metadata.NumericField("Fte", "fte", false),
	"grade_id":               metadata.UUIDField("GradeID", "grade_id", true),
	"grade_level_id":         metadata.UUIDField("GradeLevelID", "grade_level_id", true),
	"headcount_type":         metadata.EnumField("HeadcountType", "headcount_type", []string{"FIXED", "POOLED"}),
	"hiring_status":          metadata.EnumField("HiringStatus", "hiring_status", []string{"OPEN", "CLOSED", "ON_HOLD"}),
	"incumbent_limit":        metadata.IntField("IncumbentLimit", "incumbent_limit", "1"),
	"job_id":                 metadata.UUIDField("JobID", "job_id", false),
	"legal_entity_id":        metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"name":                   metadata.StringField("Name", "name", ""),
	"position_category":      metadata.NullableStringField("PositionCategory", "position_category"),
	"position_code":          metadata.StringField("PositionCode", "position_code", ""),
	"position_status":        metadata.EnumField("PositionStatus", "position_status", []string{"DRAFT", "ACTIVE", "INACTIVE", "FROZEN", "CLOSED"}),
	"reports_to_position_id": metadata.UUIDField("ReportsToPositionID", "reports_to_position_id", true),
	"vacancy_date":           metadata.NullableTimeField("VacancyDate", "vacancy_date"),
	"version":                metadata.BigIntField("Version", "version", false),
	"work_location_id":       metadata.UUIDField("WorkLocationID", "work_location_id", true),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
