package currencyconfiguration

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "currency_configurations"

var ResourceDefinition = metadata.BaseResource("CurrencyConfiguration", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"currency_id":          metadata.UUIDField("CurrencyID", "currency_id", false),
	"enabled_for_posting":  metadata.BoolField("EnabledForPosting", "enabled_for_posting", "false"),
	"exchange_rate_source": metadata.NullableStringField("ExchangeRateSource", "exchange_rate_source"),
	"rounding_mode":        metadata.EnumField("RoundingMode", "rounding_mode", []string{"HALF_UP", "HALF_EVEN", "UP", "DOWN"}),
	"status":               metadata.EnumField("Status", "status", []string{"ACTIVE", "INACTIVE"}),
	"created_by":           metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":           metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
