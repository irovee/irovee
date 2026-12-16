package classgroup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "class_groups"

var ResourceDefinition = metadata.BaseResource("ClassGroup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"academic_term_id":          metadata.UUIDField("AcademicTermID", "academic_term_id", true),
	"academic_year_id":          metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"campus_id":                 metadata.UUIDField("CampusID", "campus_id", true),
	"capacity":                  metadata.NullableIntField("Capacity", "capacity"),
	"code":                      metadata.StringField("Code", "code", ""),
	"curriculum_id":             metadata.UUIDField("CurriculumID", "curriculum_id", true),
	"default_room_id":           metadata.UUIDField("DefaultRoomID", "default_room_id", true),
	"end_date":                  metadata.NullableTimeField("EndDate", "end_date"),
	"grade_level_id":            metadata.UUIDField("GradeLevelID", "grade_level_id", false),
	"homeroom_teacher_staff_id": metadata.UUIDField("HomeroomTeacherStaffID", "homeroom_teacher_staff_id", true),
	"instruction_language_id":   metadata.UUIDField("InstructionLanguageID", "instruction_language_id", true),
	"name":                      metadata.StringField("Name", "name", ""),
	"school_id":                 metadata.UUIDField("SchoolID", "school_id", false),
	"section_label":             metadata.NullableStringField("SectionLabel", "section_label"),
	"shift_id":                  metadata.UUIDField("ShiftID", "shift_id", true),
	"start_date":                metadata.TimeField("StartDate", "start_date"),
	"status":                    metadata.EnumField("Status", "status", []string{"PLANNED", "ACTIVE", "CLOSED"}),
	"version":                   metadata.BigIntField("Version", "version", false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
