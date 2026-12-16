package balance

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "balances"

var ResourceDefinition = metadata.BaseResource("Balance", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"stock_identity_id":  metadata.UUIDField("StockIdentityID", "stock_identity_id", false),
	"bucket_id":          metadata.UUIDField("BucketID", "bucket_id", false),
	"quantity":           metadata.NumericField("Quantity", "quantity", false),
	"secondary_quantity": metadata.NumericField("SecondaryQuantity", "secondary_quantity", false),
	"last_entry_id":      metadata.UUIDField("LastEntryID", "last_entry_id", true),
	"last_occurred_at":   metadata.NullableTimeField("LastOccurredAt", "last_occurred_at"),
	"projection_version": metadata.BigIntField("ProjectionVersion", "projection_version", false),
})
