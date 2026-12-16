package salaryrange

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "salary_ranges"

var ResourceDefinition = metadata.BaseResource("SalaryRange", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"currency_id":     metadata.UUIDField("CurrencyID", "currency_id", false),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"frequency_id":    metadata.UUIDField("FrequencyID", "frequency_id", false),
	"grade_id":        metadata.UUIDField("GradeID", "grade_id", false),
	"legal_entity_id": metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"maximum_amount":  metadata.NumericField("MaximumAmount", "maximum_amount", false),
	"midpoint_amount": metadata.NumericField("MidpointAmount", "midpoint_amount", false),
	"minimum_amount":  metadata.NumericField("MinimumAmount", "minimum_amount", false),
	"status":          metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE"}),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
