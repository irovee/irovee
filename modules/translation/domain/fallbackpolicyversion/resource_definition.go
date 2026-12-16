package fallbackpolicyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fallback_policy_versions"

var ResourceDefinition = metadata.BaseResource("FallbackPolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"policy_id":      metadata.StringField("PolicyID", "policy_id", ""),
	"version":        metadata.BigIntField("Version", "version", false),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"published_by":   metadata.NullableStringField("PublishedBy", "published_by"),
	"status":         metadata.StringField("Status", "status", ""),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
