package price

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "prices"

var ResourceDefinition = metadata.BaseResource("Price", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"effective_from":    metadata.NullableTimeField("EffectiveFrom", "effective_from"),
	"effective_until":   metadata.NullableTimeField("EffectiveUntil", "effective_until"),
	"package_size":      metadata.IntField("PackageSize", "package_size", "1"),
	"plan_version_id":   metadata.UUIDField("PlanVersionID", "plan_version_id", false),
	"price_book_id":     metadata.UUIDField("PriceBookID", "price_book_id", false),
	"price_key":         metadata.StringField("PriceKey", "price_key", ""),
	"pricing_model":     metadata.EnumField("PricingModel", "pricing_model", []string{"flat", "per_unit", "package", "volume", "graduated"}),
	"status":            metadata.EnumField("Status", "status", []string{"draft", "published", "retired"}),
	"tiers":             metadata.JSONField("Tiers", "tiers"),
	"unit_amount_minor": metadata.BigIntField("UnitAmountMinor", "unit_amount_minor", false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
