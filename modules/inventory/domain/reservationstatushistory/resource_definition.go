package reservationstatushistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reservation_status_history"

var ResourceDefinition = metadata.BaseResource("ReservationStatusHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"reservation_id": metadata.UUIDField("ReservationID", "reservation_id", false),
	"from_status":    metadata.TextField("FromStatus", "from_status"),
	"to_status":      metadata.EnumField("ToStatus", "to_status", []string{"pending", "active", "committed", "released", "rejected"}),
	"quantity":       metadata.NumericField("Quantity", "quantity", false),
	"reason_code":    metadata.NullableStringField("ReasonCode", "reason_code"),
	"effective_at":   metadata.TimeField("EffectiveAt", "effective_at"),
	"actor_id":       metadata.UUIDField("ActorID", "actor_id", true),
	"transaction_id": metadata.UUIDField("TransactionID", "transaction_id", true),
})
