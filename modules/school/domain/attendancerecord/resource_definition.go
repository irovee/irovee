package attendancerecord

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "attendance_records"

var ResourceDefinition = metadata.BaseResource("AttendanceRecord", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"attendance_date":       metadata.TimeField("AttendanceDate", "attendance_date"),
	"attendance_session_id": metadata.UUIDField("AttendanceSessionID", "attendance_session_id", false),
	"class_group_id":        metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"course_offering_id":    metadata.UUIDField("CourseOfferingID", "course_offering_id", true),
	"evidence_json":         metadata.JSONField("EvidenceJson", "evidence_json"),
	"marked_at":             metadata.TimeField("MarkedAt", "marked_at"),
	"marked_by":             metadata.UUIDField("MarkedBy", "marked_by", false),
	"minutes_late":          metadata.IntField("MinutesLate", "minutes_late", "0"),
	"minutes_present":       metadata.IntField("MinutesPresent", "minutes_present", "0"),
	"notes":                 metadata.TextField("Notes", "notes"),
	"source":                metadata.EnumField("Source", "source", []string{"MANUAL", "IMPORT", "CAMERA", "DEVICE", "API"}),
	"status_code":           metadata.EnumField("StatusCode", "status_code", []string{"PRESENT", "ABSENT", "LATE", "LEAVE", "EXCUSED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
