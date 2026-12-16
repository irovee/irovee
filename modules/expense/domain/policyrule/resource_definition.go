package policyrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_rules"

var ResourceDefinition = metadata.BaseResource("PolicyRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"policy_version_id":    metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"rule_key":             metadata.StringField("RuleKey", "rule_key", ""),
	"rule_type":            metadata.StringField("RuleType", "rule_type", ""),
	"expense_category_ref": metadata.NullableStringField("ExpenseCategoryRef", "expense_category_ref"),
	"configuration_json":   metadata.JSONField("ConfigurationJson", "configuration_json"),
	"priority":             metadata.IntField("Priority", "priority", "0"),
	"blocking":             metadata.BoolField("Blocking", "blocking", "true"),
	"created_by_ref":       metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
