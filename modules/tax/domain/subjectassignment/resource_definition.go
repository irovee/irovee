package subjectassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "subject_assignments"

var ResourceDefinition = metadata.BaseResource("SubjectAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"effective_from":   metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":     metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"subject_ref":      metadata.StringField("SubjectRef", "subject_ref", ""),
	"subject_type":     metadata.EnumField("SubjectType", "subject_type", []string{"product", "customer"}),
	"tax_category_ref": metadata.StringField("TaxCategoryRef", "tax_category_ref", ""),
	"created_by":       metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":       metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
