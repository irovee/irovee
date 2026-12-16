package exchangerate

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exchange_rates"

var ResourceDefinition = metadata.BaseResource("ExchangeRate", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"base_currency":  metadata.StringField("BaseCurrency", "base_currency", ""),
	"effective_at":   metadata.TimeField("EffectiveAt", "effective_at"),
	"quote_currency": metadata.StringField("QuoteCurrency", "quote_currency", ""),
	"rate":           metadata.NumericField("Rate", "rate", false),
	"rate_type":      metadata.EnumField("RateType", "rate_type", []string{"spot", "average", "closing", "budget"}),
	"source":         metadata.StringField("Source", "source", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
})
