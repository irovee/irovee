package salarystructure

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "salary_structures"

var ResourceDefinition = metadata.BaseResource("SalaryStructure", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"description":     metadata.TextField("Description", "description"),
	"metadata_json":   metadata.JSONField("MetadataJson", "metadata_json"),
	"name":            metadata.StringField("Name", "name", ""),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "inactive"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"currency_id":     metadata.TextField("CurrencyID", "currency_id"),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":    metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grade_id":        metadata.TextField("GradeID", "grade_id"),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"pay_group_id":    metadata.TextField("PayGroupID", "pay_group_id"),
})
