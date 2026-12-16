package studentcourseenrollment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_course_enrollments"

var ResourceDefinition = metadata.BaseResource("StudentCourseEnrollment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"course_offering_id":    metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"enrollment_status":     metadata.EnumField("EnrollmentStatus", "enrollment_status", []string{"PLANNED", "ACTIVE", "COMPLETED", "DROPPED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
