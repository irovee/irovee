package timetableversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "timetable_versions"

var ResourceDefinition = metadata.BaseResource("TimetableVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"academic_term_id": metadata.UUIDField("AcademicTermID", "academic_term_id", true),
	"academic_year_id": metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"campus_id":        metadata.UUIDField("CampusID", "campus_id", true),
	"code":             metadata.StringField("Code", "code", ""),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"published_at":     metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":     metadata.UUIDField("PublishedBy", "published_by", true),
	"school_id":        metadata.UUIDField("SchoolID", "school_id", false),
	"status":           metadata.EnumField("Status", "status", []string{"DRAFT", "PUBLISHED", "RETIRED"}),
	"version":          metadata.BigIntField("Version", "version", false),
	"version_number":   metadata.IntField("VersionNumber", "version_number", "1"),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
