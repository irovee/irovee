package workrelationshiptype

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "work_relationship_types"

var ResourceDefinition = metadata.BaseResource("WorkRelationshipType", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"allow_multiple_active": metadata.BoolField("AllowMultipleActive", "allow_multiple_active", "false"),
	"code":                  metadata.StringField("Code", "code", ""),
	"description":           metadata.TextField("Description", "description"),
	"display_order":         metadata.IntField("DisplayOrder", "display_order", "0"),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"eligible_for_rehire":   metadata.BoolField("EligibleForRehire", "eligible_for_rehire", "true"),
	"name":                  metadata.StringField("Name", "name", ""),
	"requires_employment":   metadata.BoolField("RequiresEmployment", "requires_employment", "true"),
	"requires_end_date":     metadata.BoolField("RequiresEndDate", "requires_end_date", "false"),
	"requires_legal_entity": metadata.BoolField("RequiresLegalEntity", "requires_legal_entity", "true"),
	"status":                metadata.EnumField("Status", "status", []string{"DRAFT", "ACTIVE", "INACTIVE", "ARCHIVED"}),
	"system_category":       metadata.EnumField("SystemCategory", "system_category", []string{"EMPLOYEE", "CONTINGENT_WORKER", "CONTRACTOR", "INTERN", "CONSULTANT"}),
	"version":               metadata.BigIntField("Version", "version", false),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
