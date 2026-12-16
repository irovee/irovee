package academicyear

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "academic_years"

var ResourceDefinition = metadata.BaseResource("AcademicYear", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"admission_end_date":      metadata.NullableTimeField("AdmissionEndDate", "admission_end_date"),
	"admission_start_date":    metadata.NullableTimeField("AdmissionStartDate", "admission_start_date"),
	"attendance_end_date":     metadata.NullableTimeField("AttendanceEndDate", "attendance_end_date"),
	"attendance_start_date":   metadata.NullableTimeField("AttendanceStartDate", "attendance_start_date"),
	"code":                    metadata.StringField("Code", "code", ""),
	"end_date":                metadata.TimeField("EndDate", "end_date"),
	"is_current":              metadata.BoolField("IsCurrent", "is_current", "false"),
	"label":                   metadata.StringField("Label", "label", ""),
	"lock_status":             metadata.EnumField("LockStatus", "lock_status", []string{"UNLOCKED", "LOCKED"}),
	"locked_at":               metadata.NullableTimeField("LockedAt", "locked_at"),
	"locked_by":               metadata.UUIDField("LockedBy", "locked_by", true),
	"result_publication_date": metadata.NullableTimeField("ResultPublicationDate", "result_publication_date"),
	"school_id":               metadata.UUIDField("SchoolID", "school_id", false),
	"sequence_number":         metadata.IntField("SequenceNumber", "sequence_number", "0"),
	"start_date":              metadata.TimeField("StartDate", "start_date"),
	"status":                  metadata.EnumField("Status", "status", []string{"PLANNED", "ACTIVE", "CLOSED", "ARCHIVED"}),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":              metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
