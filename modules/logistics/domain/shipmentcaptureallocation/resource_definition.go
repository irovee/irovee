package shipmentcaptureallocation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "shipment_capture_allocations"

var ResourceDefinition = metadata.BaseResource("ShipmentCaptureAllocation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"shipment_id":            metadata.UUIDField("ShipmentID", "shipment_id", false),
	"fulfillment_demand_id":  metadata.UUIDField("FulfillmentDemandID", "fulfillment_demand_id", false),
	"sales_order_id":         metadata.UUIDField("SalesOrderID", "sales_order_id", false),
	"sales_order_version":    metadata.BigIntField("SalesOrderVersion", "sales_order_version", false),
	"payment_intent_id":      metadata.UUIDField("PaymentIntentID", "payment_intent_id", false),
	"authorization_id":       metadata.UUIDField("AuthorizationID", "authorization_id", false),
	"currency_code":          metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":      metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"authorized_total_minor": metadata.BigIntField("AuthorizedTotalMinor", "authorized_total_minor", false),
	"allocation_digest":      metadata.StringField("AllocationDigest", "allocation_digest", ""),
	"source_event_id":        metadata.UUIDField("SourceEventID", "source_event_id", false),
	"published_at":           metadata.TimeField("PublishedAt", "published_at"),
})
