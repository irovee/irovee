package paygroup

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pay_groups"

var ResourceDefinition = metadata.BaseResource("PayGroup", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"code":               metadata.StringField("Code", "code", ""),
	"country_code":       metadata.StringField("CountryCode", "country_code", ""),
	"currency_id":        metadata.TextField("CurrencyID", "currency_id"),
	"effective_from":     metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":       metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"legal_entity_id":    metadata.TextField("LegalEntityID", "legal_entity_id"),
	"name":               metadata.StringField("Name", "name", ""),
	"pay_frequency_id":   metadata.TextField("PayFrequencyID", "pay_frequency_id"),
	"payment_day":        metadata.IntField("PaymentDay", "payment_day", ""),
	"payroll_cutoff_day": metadata.IntField("PayrollCutoffDay", "payroll_cutoff_day", ""),
	"status":             metadata.EnumField("Status", "status", []string{"draft", "active", "inactive"}),
	"created_by":         metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":         metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
