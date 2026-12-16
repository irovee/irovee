package workflowshipment

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "workflow_shipments"

var ResourceDefinition = metadata.BaseResource("WorkflowShipment", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                      metadata.LegacyTenantField(false),
	"external_order_id":              metadata.StringField("ExternalOrderID", "external_order_id", ""),
	"provider":                       metadata.StringField("Provider", "provider", ""),
	"provider_account_code":          metadata.StringField("ProviderAccountCode", "provider_account_code", ""),
	"provider_order_id":              metadata.StringField("ProviderOrderID", "provider_order_id", ""),
	"provider_shipment_id":           metadata.StringField("ProviderShipmentID", "provider_shipment_id", ""),
	"awb":                            metadata.StringField("Awb", "awb", ""),
	"status":                         metadata.StringField("Status", "status", ""),
	"tracking_status":                metadata.StringField("TrackingStatus", "tracking_status", ""),
	"tracking_status_code":           metadata.IntField("TrackingStatusCode", "tracking_status_code", "0"),
	"tracking_activities":            metadata.JSONField("TrackingActivities", "tracking_activities"),
	"fulfillment_demand_id":          metadata.UUIDField("FulfillmentDemandID", "fulfillment_demand_id", true),
	"sales_order_id":                 metadata.UUIDField("SalesOrderID", "sales_order_id", true),
	"sales_order_version":            metadata.BigIntField("SalesOrderVersion", "sales_order_version", true),
	"shipment_number":                metadata.NullableStringField("ShipmentNumber", "shipment_number"),
	"shipment_version":               metadata.BigIntField("ShipmentVersion", "shipment_version", false),
	"carrier_service_ref":            metadata.NullableStringField("CarrierServiceRef", "carrier_service_ref"),
	"rate_quote_ref":                 metadata.UUIDField("RateQuoteRef", "rate_quote_ref", true),
	"destination":                    metadata.JSONField("Destination", "destination"),
	"freight_amount_minor":           metadata.BigIntField("FreightAmountMinor", "freight_amount_minor", true),
	"freight_currency_code":          metadata.NullableStringField("FreightCurrencyCode", "freight_currency_code"),
	"freight_currency_exponent":      metadata.NullableIntField("FreightCurrencyExponent", "freight_currency_exponent"),
	"capture_policy":                 metadata.NullableStringField("CapturePolicy", "capture_policy"),
	"order_currency_code":            metadata.NullableStringField("OrderCurrencyCode", "order_currency_code"),
	"order_currency_exponent":        metadata.NullableIntField("OrderCurrencyExponent", "order_currency_exponent"),
	"proof_of_delivery_document_ref": metadata.NullableStringField("ProofOfDeliveryDocumentRef", "proof_of_delivery_document_ref"),
})
