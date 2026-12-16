package delegation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "delegations"

var ResourceDefinition = metadata.BaseResource("Delegation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"delegator_user_id": metadata.StringField("DelegatorUserID", "delegator_user_id", ""),
	"delegatee_user_id": metadata.StringField("DelegateeUserID", "delegatee_user_id", ""),
	"workflow_key":      metadata.NullableStringField("WorkflowKey", "workflow_key"),
	"starts_at":         metadata.TimeField("StartsAt", "starts_at"),
	"ends_at":           metadata.TimeField("EndsAt", "ends_at"),
	"reason":            metadata.TextField("Reason", "reason"),
	"status":            metadata.StringField("Status", "status", ""),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
})
