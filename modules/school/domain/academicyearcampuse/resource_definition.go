package academicyearcampuse

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "academic_year_campuses"

var ResourceDefinition = metadata.BaseResource("AcademicYearCampuse", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"academic_year_id": metadata.UUIDField("AcademicYearID", "academic_year_id", false),
	"campus_id":        metadata.UUIDField("CampusID", "campus_id", false),
	"status":           metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":          metadata.BigIntField("Version", "version", false),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
