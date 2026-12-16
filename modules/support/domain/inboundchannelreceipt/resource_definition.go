package inboundchannelreceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "inbound_channel_receipts"

var ResourceDefinition = metadata.BaseResource("InboundChannelReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"channel":           metadata.StringField("Channel", "channel", ""),
	"provider_event_id": metadata.StringField("ProviderEventID", "provider_event_id", ""),
	"payload_digest":    metadata.StringField("PayloadDigest", "payload_digest", ""),
	"received_at":       metadata.TimeField("ReceivedAt", "received_at"),
	"processing_status": metadata.StringField("ProcessingStatus", "processing_status", ""),
	"version":           metadata.BigIntField("Version", "version", false),
})
