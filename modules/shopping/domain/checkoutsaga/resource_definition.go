package checkoutsaga

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "checkout_sagas"

var ResourceDefinition = metadata.BaseResource("CheckoutSaga", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"store_id":        metadata.StringField("StoreID", "store_id", ""),
	"cart_id":         metadata.StringField("CartID", "cart_id", ""),
	"order_id":        metadata.StringField("OrderID", "order_id", ""),
	"idempotency_key": metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"payload_hash":    metadata.StringField("PayloadHash", "payload_hash", ""),
	"status":          metadata.EnumField("Status", "status", []string{"running", "compensating", "completed", "failed"}),
	"current_step":    metadata.EnumField("CurrentStep", "current_step", []string{"awaiting_inventory", "awaiting_payment", "awaiting_order_draft", "awaiting_order_confirmation", "awaiting_inventory_commit", "awaiting_invoice", "compensating_inventory", "completed", "failed"}),
	"version":         metadata.BigIntField("Version", "version", false),
	"request":         metadata.JSONField("Request", "request"),
	"last_error":      metadata.StringField("LastError", "last_error", ""),
})
