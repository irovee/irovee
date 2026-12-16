package allocationrule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "allocation_rules"

var ResourceDefinition = metadata.BaseResource("AllocationRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"accounting_book_id":  metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"code":                metadata.StringField("Code", "code", ""),
	"basis":               metadata.EnumField("Basis", "basis", []string{"fixed_percentage", "source_balance", "external_driver"}),
	"source_account_id":   metadata.UUIDField("SourceAccountID", "source_account_id", false),
	"external_driver_ref": metadata.NullableStringField("ExternalDriverRef", "external_driver_ref"),
	"status":              metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"version":             metadata.BigIntField("Version", "version", false),
	"effective_from":      metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":        metadata.NullableTimeField("EffectiveTo", "effective_to"),
})
