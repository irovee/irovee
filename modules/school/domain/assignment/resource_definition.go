package assignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assignments"

var ResourceDefinition = metadata.BaseResource("Assignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"course_offering_id": metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"description":        metadata.TextField("Description", "description"),
	"due_at":             metadata.NullableTimeField("DueAt", "due_at"),
	"maximum_score":      metadata.NumericField("MaximumScore", "maximum_score", false),
	"published_at":       metadata.NullableTimeField("PublishedAt", "published_at"),
	"school_id":          metadata.UUIDField("SchoolID", "school_id", false),
	"status":             metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "CLOSED", "ARCHIVED"}),
	"teacher_staff_id":   metadata.UUIDField("TeacherStaffID", "teacher_staff_id", false),
	"title":              metadata.StringField("Title", "title", ""),
	"version":            metadata.BigIntField("Version", "version", false),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
