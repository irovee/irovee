package cancellationreleasereceipt

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "cancellation_release_receipts"

var ResourceDefinition = metadata.BaseResource("CancellationReleaseReceipt", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"idempotency_key":   metadata.TextField("IdempotencyKey", "idempotency_key"),
	"request_digest":    metadata.StringField("RequestDigest", "request_digest", ""),
	"cancellation_id":   metadata.UUIDField("CancellationID", "cancellation_id", false),
	"reservation_id":    metadata.UUIDField("ReservationID", "reservation_id", false),
	"terminal_event_id": metadata.UUIDField("TerminalEventID", "terminal_event_id", false),
	"result_json":       metadata.JSONField("ResultJson", "result_json"),
})
