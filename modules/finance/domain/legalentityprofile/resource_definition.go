package legalentityprofile

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "legal_entity_profiles"

var ResourceDefinition = metadata.BaseResource("LegalEntityProfile", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"base_currency_id":       metadata.UUIDField("BaseCurrencyID", "base_currency_id", false),
	"finance_book_id":        metadata.UUIDField("FinanceBookID", "finance_book_id", true),
	"fiscal_calendar_id":     metadata.UUIDField("FiscalCalendarID", "fiscal_calendar_id", true),
	"legal_entity_id":        metadata.UUIDField("LegalEntityID", "legal_entity_id", false),
	"posting_status":         metadata.EnumField("PostingStatus", "posting_status", []string{"DISABLED", "ENABLED", "SUSPENDED"}),
	"tax_configuration_json": metadata.JSONField("TaxConfigurationJson", "tax_configuration_json"),
	"version":                metadata.BigIntField("Version", "version", false),
	"created_by":             metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":             metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
