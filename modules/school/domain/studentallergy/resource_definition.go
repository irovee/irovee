package studentallergy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "student_allergies"

var ResourceDefinition = metadata.BaseResource("StudentAllergy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"allergen":      metadata.StringField("Allergen", "allergen", ""),
	"reaction":      metadata.TextField("Reaction", "reaction"),
	"response_plan": metadata.TextField("ResponsePlan", "response_plan"),
	"severity":      metadata.EnumField("Severity", "severity", []string{"MILD", "MODERATE", "SEVERE", "LIFE_THREATENING"}),
	"status":        metadata.EnumField("Status", "status", []string{"ACTIVE", "RESOLVED", "INACTIVE"}),
	"student_id":    metadata.UUIDField("StudentID", "student_id", false),
	"created_by":    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
