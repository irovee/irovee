package order

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "orders"

var ResourceDefinition = metadata.BaseResource("Order", TableName, map[string]metadata.FieldDefinition{
	"created_by": metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by": metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":  metadata.LegacyTenantField(false),
	"store_id":   metadata.StringField("StoreID", "store_id", ""),
	"number":     metadata.StringField("Number", "number", ""),
	"cart_id":    metadata.NullableStringField("CartID", "cart_id"),
	// legacy: carried-over customer_id (descriptor/reference, not a scope discriminator).
	"customer_id":              metadata.LegacyCarried(metadata.NullableStringField("CustomerID", "customer_id")),
	"email":                    metadata.NullableStringField("Email", "email"),
	"status":                   metadata.StringField("Status", "status", ""),
	"financial_status":         metadata.StringField("FinancialStatus", "financial_status", ""),
	"fulfillment_status":       metadata.StringField("FulfillmentStatus", "fulfillment_status", ""),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"subtotal_cents":           metadata.BigIntField("SubtotalCents", "subtotal_cents", false),
	"discount_cents":           metadata.BigIntField("DiscountCents", "discount_cents", false),
	"tax_cents":                metadata.BigIntField("TaxCents", "tax_cents", false),
	"shipping_cents":           metadata.BigIntField("ShippingCents", "shipping_cents", false),
	"total_cents":              metadata.BigIntField("TotalCents", "total_cents", false),
	"placed_at":                metadata.NullableTimeField("PlacedAt", "placed_at"),
	"canceled_at":              metadata.NullableTimeField("CanceledAt", "canceled_at"),
	"source_channel_id":        metadata.NullableStringField("SourceChannelID", "source_channel_id"),
	"payment_reference_id":     metadata.NullableStringField("PaymentReferenceID", "payment_reference_id"),
	"snapshot_version":         metadata.BigIntField("SnapshotVersion", "snapshot_version", false),
	"checkout_idempotency_key": metadata.NullableStringField("CheckoutIdempotencyKey", "checkout_idempotency_key"),
	"checkout_payload_hash":    metadata.NullableStringField("CheckoutPayloadHash", "checkout_payload_hash"),
})
