package mfapolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mfa_policies"

var ResourceDefinition = metadata.BaseResource("MfaPolicy", TableName, map[string]metadata.FieldDefinition{
	"created_by":           metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":           metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":            metadata.LegacyTenantField(false),
	"required":             metadata.BoolField("Required", "required", "false"),
	"allowed_factors_json": metadata.TextField("AllowedFactorsJson", "allowed_factors_json"),
	"step_up_actions_json": metadata.TextField("StepUpActionsJson", "step_up_actions_json"),
})
