package cartmutationidempotency

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cart_mutation_idempotencies"

var ResourceDefinition = metadata.BaseResource("CartMutationIdempotency", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"operation":       metadata.EnumField("Operation", "operation", []string{"add_item", "patch_item", "delete_item", "checkout"}),
	"cart_id":         metadata.StringField("CartID", "cart_id", ""),
	"item_id":         metadata.NullableStringField("ItemID", "item_id"),
	"order_id":        metadata.NullableStringField("OrderID", "order_id"),
	"payload_hash":    metadata.StringField("PayloadHash", "payload_hash", ""),
})
