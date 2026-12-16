package dunningpolicyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dunning_policy_versions"

var ResourceDefinition = metadata.BaseResource("DunningPolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                 metadata.LegacyTenantField(false),
	"created_by":                metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"policy_id":                 metadata.UUIDField("PolicyID", "policy_id", true),
	"version":                   metadata.BigIntField("Version", "version", true),
	"effective_from":            metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_to":              metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"grace_days":                metadata.NullableIntField("GraceDays", "grace_days"),
	"minimum_due_minor":         metadata.BigIntField("MinimumDueMinor", "minimum_due_minor", true),
	"workflow_definition_ref":   metadata.NullableStringField("WorkflowDefinitionRef", "workflow_definition_ref"),
	"notification_template_ref": metadata.NullableStringField("NotificationTemplateRef", "notification_template_ref"),
	"status":                    metadata.NullableStringField("Status", "status"),
	"policy_digest":             metadata.NullableStringField("PolicyDigest", "policy_digest"),
})
