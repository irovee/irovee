package incomesource

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "income_sources"

var ResourceDefinition = metadata.BaseResource("IncomeSource", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"name":               metadata.StringField("Name", "name", ""),
	"kind":               metadata.StringField("Kind", "kind", ""),
	"employer":           metadata.NullableStringField("Employer", "employer"),
	"default_account_id": metadata.NullableStringField("DefaultAccountID", "default_account_id"),
	"expected_cents":     metadata.BigIntField("ExpectedCents", "expected_cents", false),
	"pay_frequency":      metadata.StringField("PayFrequency", "pay_frequency", ""),
	"next_pay_date":      metadata.NullableStringField("NextPayDate", "next_pay_date"),
	"status":             metadata.StringField("Status", "status", ""),
	"created_by":         metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":         metadata.NullableStringField("UpdatedBy", "updated_by"),
})
