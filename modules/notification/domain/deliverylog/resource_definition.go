package deliverylog

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "delivery_log"

var ResourceDefinition = metadata.BaseResource("DeliveryLog", TableName, map[string]metadata.FieldDefinition{
	"notification_id":     metadata.UUIDField("NotificationID", "notification_id", true),
	"channel":             metadata.StringField("Channel", "channel", ""),
	"status":              metadata.EnumField("Status", "status", []string{"pending", "sent", "failed"}),
	"provider_message_id": metadata.StringField("ProviderMessageID", "provider_message_id", ""),
	"error_message":       metadata.TextField("ErrorMessage", "error_message"),
	"metadata":            metadata.JSONField("Metadata", "metadata"),
	"sent_at":             {Name: "SentAt", JSONName: "sent_at", DBColumn: "sent_at", DataType: metadata.Datetime, GoType: "*time.Time", Nullable: true, Responseable: true},
	"delivered_at":        {Name: "DeliveredAt", JSONName: "delivered_at", DBColumn: "delivered_at", DataType: metadata.Datetime, GoType: "*time.Time", Nullable: true, Responseable: true},
})
