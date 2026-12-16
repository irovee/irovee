package tradematche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_matches"

var ResourceDefinition = metadata.BaseResource("TradeMatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"asset_id":        metadata.UUIDField("AssetID", "asset_id", false),
	"buy_listing_id":  metadata.UUIDField("BuyListingID", "buy_listing_id", false),
	"buyer_ref":       metadata.StringField("BuyerRef", "buyer_ref", ""),
	"currency":        metadata.StringField("Currency", "currency", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"price":           metadata.NumericField("Price", "price", false),
	"quantity":        metadata.NumericField("Quantity", "quantity", false),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"sell_listing_id": metadata.UUIDField("SellListingID", "sell_listing_id", false),
	"seller_ref":      metadata.StringField("SellerRef", "seller_ref", ""),
	"settlement_ref":  metadata.NullableStringField("SettlementRef", "settlement_ref"),
	"status":          metadata.EnumField("Status", "status", []string{"matched", "settled", "failed"}),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
