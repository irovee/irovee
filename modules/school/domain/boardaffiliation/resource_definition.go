package boardaffiliation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "board_affiliations"

var ResourceDefinition = metadata.BaseResource("BoardAffiliation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"affiliation_number":  metadata.NullableStringField("AffiliationNumber", "affiliation_number"),
	"education_board_id":  metadata.UUIDField("EducationBoardID", "education_board_id", false),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_level_from_id": metadata.UUIDField("GradeLevelFromID", "grade_level_from_id", true),
	"grade_level_to_id":   metadata.UUIDField("GradeLevelToID", "grade_level_to_id", true),
	"school_id":           metadata.UUIDField("SchoolID", "school_id", false),
	"status":              metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE", "SUSPENDED"}),
	"version":             metadata.BigIntField("Version", "version", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
