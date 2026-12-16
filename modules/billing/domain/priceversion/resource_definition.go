package priceversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "price_versions"

var ResourceDefinition = metadata.BaseResource("PriceVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"billing_interval":  metadata.EnumField("BillingInterval", "billing_interval", []string{"one_time", "day", "week", "month", "year", "custom"}),
	"checksum":          metadata.StringField("Checksum", "checksum", ""),
	"currency":          metadata.StringField("Currency", "currency", ""),
	"effective_from":    metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_until":   metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"idempotency_key":   metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"interval_count":    metadata.IntField("IntervalCount", "interval_count", "1"),
	"price_key":         metadata.StringField("PriceKey", "price_key", ""),
	"pricing_model":     metadata.EnumField("PricingModel", "pricing_model", []string{"flat", "per_unit", "package", "volume", "graduated"}),
	"published_at":      metadata.TimeField("PublishedAt", "published_at"),
	"published_by":      metadata.StringField("PublishedBy", "published_by", ""),
	"request_digest":    metadata.StringField("RequestDigest", "request_digest", ""),
	"status":            metadata.EnumField("Status", "status", []string{"published", "retired"}),
	"unit_amount_minor": metadata.BigIntField("UnitAmountMinor", "unit_amount_minor", false),
	"version":           metadata.IntField("Version", "version", ""),
})
