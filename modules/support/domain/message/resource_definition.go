package message

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "messages"

var ResourceDefinition = metadata.BaseResource("Message", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"conversation_id":      metadata.UUIDField("ConversationID", "conversation_id", false),
	"direction":            metadata.StringField("Direction", "direction", ""),
	"sender_ref":           metadata.NullableStringField("SenderRef", "sender_ref"),
	"body_text":            metadata.TextField("BodyText", "body_text"),
	"provider_message_ref": metadata.NullableStringField("ProviderMessageRef", "provider_message_ref"),
	"sent_at":              metadata.TimeField("SentAt", "sent_at"),
	"version":              metadata.BigIntField("Version", "version", false),
})
