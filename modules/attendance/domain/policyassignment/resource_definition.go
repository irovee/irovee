package policyassignment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_assignments"

var ResourceDefinition = metadata.BaseResource("PolicyAssignment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"effective_from":    metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":   metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"policy_version_id": metadata.StringField("PolicyVersionID", "policy_version_id", ""),
	"priority":          metadata.IntField("Priority", "priority", "100"),
	"status":            metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"subject_id":        metadata.StringField("SubjectID", "subject_id", ""),
	"subject_type":      metadata.EnumField("SubjectType", "subject_type", []string{"tenant", "scope", "person_group", "person"}),
	"created_by":        metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":        metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
