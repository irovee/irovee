package checkoutsagaevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "checkout_saga_events"

var ResourceDefinition = metadata.BaseResource("CheckoutSagaEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"saga_id":           metadata.StringField("SagaID", "saga_id", ""),
	"provider_event_id": metadata.StringField("ProviderEventID", "provider_event_id", ""),
	"event_type":        metadata.StringField("EventType", "event_type", ""),
	"payload":           metadata.JSONField("Payload", "payload"),
})
