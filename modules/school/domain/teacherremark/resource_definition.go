package teacherremark

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "teacher_remarks"

var ResourceDefinition = metadata.BaseResource("TeacherRemark", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"body":                  metadata.TextField("Body", "body"),
	"course_offering_id":    metadata.UUIDField("CourseOfferingID", "course_offering_id", true),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"remark_type_id":        metadata.UUIDField("RemarkTypeID", "remark_type_id", true),
	"school_id":             metadata.UUIDField("SchoolID", "school_id", false),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "ARCHIVED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"teacher_staff_id":      metadata.UUIDField("TeacherStaffID", "teacher_staff_id", false),
	"version":               metadata.BigIntField("Version", "version", false),
	"visibility":            metadata.EnumField("Visibility", "visibility", []string{"PRIVATE", "STAFF", "GUARDIAN", "STUDENT"}),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
