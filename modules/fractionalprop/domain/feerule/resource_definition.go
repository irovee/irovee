package feerule

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "fee_rules"

var ResourceDefinition = metadata.BaseResource("FeeRule", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"asset_id":       metadata.UUIDField("AssetID", "asset_id", false),
	"currency":       metadata.StringField("Currency", "currency", ""),
	"effective_from": metadata.TimeField("EffectiveFrom", "effective_from"),
	"fixed_amount":   metadata.NumericField("FixedAmount", "fixed_amount", false),
	"platform_pct":   metadata.NumericField("PlatformPct", "platform_pct", false),
	"status":         metadata.EnumField("Status", "status", []string{"active", "archived"}),
	"version":        metadata.BigIntField("Version", "version", false),
	"created_by":     metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":     metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
