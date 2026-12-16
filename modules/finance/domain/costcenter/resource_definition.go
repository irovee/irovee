package costcenter

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cost_centers"

var ResourceDefinition = metadata.BaseResource("CostCenter", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"code":                    metadata.StringField("Code", "code", ""),
	"effective_from":          metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":            metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"legal_entity_id":         metadata.UUIDField("LegalEntityID", "legal_entity_id", true),
	"name":                    metadata.StringField("Name", "name", ""),
	"parent_cost_center_id":   metadata.UUIDField("ParentCostCenterID", "parent_cost_center_id", true),
	"posting_rules_json":      metadata.JSONField("PostingRulesJson", "posting_rules_json"),
	"responsible_employee_id": metadata.UUIDField("ResponsibleEmployeeID", "responsible_employee_id", true),
	"status":                  metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"version":                 metadata.BigIntField("Version", "version", false),
	"created_by":              metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":              metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":              metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
