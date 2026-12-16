package subject

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subjects"

var ResourceDefinition = metadata.BaseResource("Subject", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"assessment_required":  metadata.BoolField("AssessmentRequired", "assessment_required", "true"),
	"attendance_required":  metadata.BoolField("AttendanceRequired", "attendance_required", "true"),
	"code":                 metadata.StringField("Code", "code", ""),
	"default_credit_value": metadata.NumericField("DefaultCreditValue", "default_credit_value", true),
	"description":          metadata.TextField("Description", "description"),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grading_scale_id":     metadata.UUIDField("GradingScaleID", "grading_scale_id", true),
	"name":                 metadata.StringField("Name", "name", ""),
	"school_id":            metadata.UUIDField("SchoolID", "school_id", false),
	"short_name":           metadata.NullableStringField("ShortName", "short_name"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"subject_group_id":     metadata.UUIDField("SubjectGroupID", "subject_group_id", true),
	"subject_type_id":      metadata.UUIDField("SubjectTypeID", "subject_type_id", true),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
