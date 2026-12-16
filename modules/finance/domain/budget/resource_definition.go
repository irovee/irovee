package budget

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "budgets"

var ResourceDefinition = metadata.BaseResource("Budget", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"code":            metadata.StringField("Code", "code", ""),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"ends_on":         metadata.TimeField("EndsOn", "ends_on"),
	"finance_book_id": metadata.TextField("FinanceBookID", "finance_book_id"),
	"name":            metadata.StringField("Name", "name", ""),
	"scenario":        metadata.EnumField("Scenario", "scenario", []string{"budget", "forecast", "best_case", "worst_case"}),
	"starts_on":       metadata.TimeField("StartsOn", "starts_on"),
	"status":          metadata.EnumField("Status", "status", []string{"draft", "submitted", "approved", "locked", "archived"}),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"legal_entity_id": metadata.TextField("LegalEntityID", "legal_entity_id"),
	"created_by":      metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":      metadata.StringField("UpdatedBy", "updated_by", ""),
})
