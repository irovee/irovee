package timetableentry

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "timetable_entries"

var ResourceDefinition = metadata.BaseResource("TimetableEntry", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"class_group_id":       metadata.UUIDField("ClassGroupID", "class_group_id", false),
	"course_offering_id":   metadata.UUIDField("CourseOfferingID", "course_offering_id", false),
	"day_of_week":          metadata.IntField("DayOfWeek", "day_of_week", ""),
	"end_time":             metadata.TimeField("EndTime", "end_time"),
	"period_definition_id": metadata.UUIDField("PeriodDefinitionID", "period_definition_id", true),
	"recurrence_rule":      metadata.NullableStringField("RecurrenceRule", "recurrence_rule"),
	"room_id":              metadata.UUIDField("RoomID", "room_id", true),
	"start_time":           metadata.TimeField("StartTime", "start_time"),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "CANCELLED", "SUPERSEDED"}),
	"teacher_staff_id":     metadata.UUIDField("TeacherStaffID", "teacher_staff_id", true),
	"timetable_version_id": metadata.UUIDField("TimetableVersionID", "timetable_version_id", false),
	"valid_from":           metadata.TimeField("ValidFrom", "valid_from"),
	"valid_to":             metadata.NullableTimeField("ValidTo", "valid_to"),
	"version":              metadata.BigIntField("Version", "version", false),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
