package carrierservice

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "carrier_services"

var ResourceDefinition = metadata.BaseResource("CarrierService", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"carrier_account_code": metadata.StringField("CarrierAccountCode", "carrier_account_code", ""),
	"code":                 metadata.StringField("Code", "code", ""),
	"provider_service_ref": metadata.StringField("ProviderServiceRef", "provider_service_ref", ""),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":    metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"base_amount_minor":    metadata.BigIntField("BaseAmountMinor", "base_amount_minor", false),
	"per_kg_amount_minor":  metadata.BigIntField("PerKgAmountMinor", "per_kg_amount_minor", false),
	"default_length_mm":    metadata.BigIntField("DefaultLengthMm", "default_length_mm", false),
	"default_width_mm":     metadata.BigIntField("DefaultWidthMm", "default_width_mm", false),
	"default_height_mm":    metadata.BigIntField("DefaultHeightMm", "default_height_mm", false),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "active", "retired"}),
	"effective_from":       metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":         metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"version":              metadata.BigIntField("Version", "version", false),
})
