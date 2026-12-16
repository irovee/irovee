package submission

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "submissions"

var ResourceDefinition = metadata.BaseResource("Submission", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"assignment_id":         metadata.UUIDField("AssignmentID", "assignment_id", false),
	"content_json":          metadata.JSONField("ContentJson", "content_json"),
	"file_id":               metadata.UUIDField("FileID", "file_id", true),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "SUBMITTED", "LATE", "RETURNED", "GRADED"}),
	"student_enrollment_id": metadata.UUIDField("StudentEnrollmentID", "student_enrollment_id", false),
	"submitted_at":          metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
