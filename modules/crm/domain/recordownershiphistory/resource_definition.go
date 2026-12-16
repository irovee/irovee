package recordownershiphistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "record_ownership_history"

var ResourceDefinition = metadata.BaseResource("RecordOwnershipHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"crm_entity_id":              metadata.StringField("CrmEntityID", "crm_entity_id", ""),
	"owner_type":                 metadata.StringField("OwnerType", "owner_type", ""),
	"owner_ref_id":               metadata.StringField("OwnerRefID", "owner_ref_id", ""),
	"assignment_rule_version_id": metadata.NullableStringField("AssignmentRuleVersionID", "assignment_rule_version_id"),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"change_reason":              metadata.NullableStringField("ChangeReason", "change_reason"),
	"changed_by":                 metadata.NullableStringField("ChangedBy", "changed_by"),
	"created_by":                 metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                 metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                 metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
