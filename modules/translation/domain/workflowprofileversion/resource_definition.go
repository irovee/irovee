package workflowprofileversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workflow_profile_versions"

var ResourceDefinition = metadata.BaseResource("WorkflowProfileVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                  metadata.LegacyTenantField(false),
	"profile_id":                 metadata.StringField("ProfileID", "profile_id", ""),
	"version":                    metadata.BigIntField("Version", "version", false),
	"workflow_definition_id":     metadata.NullableStringField("WorkflowDefinitionID", "workflow_definition_id"),
	"state_mapping_json":         metadata.JSONField("StateMappingJson", "state_mapping_json"),
	"auto_transition_rules_json": metadata.JSONField("AutoTransitionRulesJson", "auto_transition_rules_json"),
	"effective_from":             metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":               metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"status":                     metadata.StringField("Status", "status", ""),
	"created_by":                 metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":                 metadata.StringField("UpdatedBy", "updated_by", ""),
})
