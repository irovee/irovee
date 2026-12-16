package assessmentcomponent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "assessment_components"

var ResourceDefinition = metadata.BaseResource("AssessmentComponent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"assessment_definition_id": metadata.UUIDField("AssessmentDefinitionID", "assessment_definition_id", false),
	"code":                     metadata.StringField("Code", "code", ""),
	"display_order":            metadata.IntField("DisplayOrder", "display_order", "0"),
	"maximum_score":            metadata.NumericField("MaximumScore", "maximum_score", false),
	"name":                     metadata.StringField("Name", "name", ""),
	"status":                   metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"weight_percentage":        metadata.NumericField("WeightPercentage", "weight_percentage", false),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
