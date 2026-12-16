package policyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_versions"

var ResourceDefinition = metadata.BaseResource("PolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"policy_set_id":  metadata.UUIDField("PolicySetID", "policy_set_id", false),
	"version_number": metadata.IntField("VersionNumber", "version_number", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":   metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"currency_code":  metadata.StringField("CurrencyCode", "currency_code", ""),
	"checksum":       metadata.StringField("Checksum", "checksum", ""),
	"workflow_ref":   metadata.NullableStringField("WorkflowRef", "workflow_ref"),
	"published_at":   metadata.NullableTimeField("PublishedAt", "published_at"),
	"created_by_ref": metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
