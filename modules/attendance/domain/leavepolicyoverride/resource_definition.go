package leavepolicyoverride

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_policy_overrides"

var ResourceDefinition = metadata.BaseResource("LeavePolicyOverride", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"effective_from":  metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until": metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"leave_type_id":   metadata.StringField("LeaveTypeID", "leave_type_id", ""),
	"name":            metadata.StringField("Name", "name", ""),
	"policy":          metadata.JSONField("Policy", "policy"),
	"priority":        metadata.IntField("Priority", "priority", "100"),
	"scope_id":        metadata.NullableStringField("ScopeID", "scope_id"),
	"scope_type":      metadata.EnumField("ScopeType", "scope_type", []string{"tenant", "organization", "legal_entity", "department", "group", "person"}),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "active", "inactive", "archived"}),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
