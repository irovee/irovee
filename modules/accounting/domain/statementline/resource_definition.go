package statementline

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "statement_lines"

var ResourceDefinition = metadata.BaseResource("StatementLine", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"statement_definition_id": metadata.UUIDField("StatementDefinitionID", "statement_definition_id", false),
	"parent_line_id":          metadata.UUIDField("ParentLineID", "parent_line_id", true),
	"line_code":               metadata.StringField("LineCode", "line_code", ""),
	"label":                   metadata.StringField("Label", "label", ""),
	"sequence":                metadata.IntField("Sequence", "sequence", ""),
	"line_type":               metadata.EnumField("LineType", "line_type", []string{"heading", "account_total", "formula", "subtotal", "total"}),
	"account_type":            metadata.NullableStringField("AccountType", "account_type"),
	"account_ref":             metadata.UUIDField("AccountRef", "account_ref", true),
	"formula_json":            metadata.JSONField("FormulaJson", "formula_json"),
	"cash_flow_class":         metadata.NullableStringField("CashFlowClass", "cash_flow_class"),
})
