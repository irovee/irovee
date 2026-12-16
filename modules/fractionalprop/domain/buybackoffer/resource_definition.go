package buybackoffer

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "buyback_offers"

var ResourceDefinition = metadata.BaseResource("BuybackOffer", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"asset_id":        metadata.UUIDField("AssetID", "asset_id", false),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"expires_at":      metadata.NullableTimeField("ExpiresAt", "expires_at"),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"max_units":       metadata.NumericField("MaxUnits", "max_units", false),
	"price_per_unit":  metadata.NumericField("PricePerUnit", "price_per_unit", false),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"settlement_ref":  metadata.NullableStringField("SettlementRef", "settlement_ref"),
	"status":          metadata.EnumField("Status", "status", []string{"open", "settled", "cancelled"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
