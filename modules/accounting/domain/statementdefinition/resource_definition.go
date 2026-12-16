package statementdefinition

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "statement_definitions"

var ResourceDefinition = metadata.BaseResource("StatementDefinition", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"accounting_book_id": metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"code":               metadata.StringField("Code", "code", ""),
	"statement_type":     metadata.EnumField("StatementType", "statement_type", []string{"trial_balance", "profit_loss", "balance_sheet", "cash_flow"}),
	"name":               metadata.StringField("Name", "name", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"version":            metadata.BigIntField("Version", "version", false),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
