package policyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_versions"

var ResourceDefinition = metadata.BaseResource("PolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"code":                  metadata.StringField("Code", "code", ""),
	"currency_code":         metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":     metadata.IntField("CurrencyExponent", "currency_exponent", "2"),
	"effective_from":        metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":          metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"provider":              metadata.EnumField("Provider", "provider", []string{"local"}),
	"published_at":          metadata.NullableTimeField("PublishedAt", "published_at"),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"status":                metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"version_number":        metadata.IntField("VersionNumber", "version_number", ""),
	"workflow_decision_ref": metadata.NullableStringField("WorkflowDecisionRef", "workflow_decision_ref"),
	"created_by":            metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":            metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
