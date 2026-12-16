package retentionpolicyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "retention_policy_versions"

var ResourceDefinition = metadata.BaseResource("RetentionPolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"policy_id":                   metadata.UUIDField("PolicyID", "policy_id", false),
	"version":                     metadata.IntField("Version", "version", ""),
	"retention_days":              metadata.IntField("RetentionDays", "retention_days", ""),
	"after_retention_disposition": metadata.EnumField("AfterRetentionDisposition", "after_retention_disposition", []string{"delete", "anonymize"}),
	"effective_from":              metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"content_hash":                metadata.TextField("ContentHash", "content_hash"),
	"status":                      metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"approved_by":                 metadata.TextField("ApprovedBy", "approved_by"),
	"approved_at":                 metadata.TimeField("ApprovedAt", "approved_at"),
})
