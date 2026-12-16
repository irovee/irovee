package ordercancellation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "order_cancellations"

var ResourceDefinition = metadata.BaseResource("OrderCancellation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"order_id":                    metadata.UUIDField("OrderID", "order_id", false),
	"order_version":               metadata.BigIntField("OrderVersion", "order_version", false),
	"reason_code":                 metadata.StringField("ReasonCode", "reason_code", ""),
	"requested_by_ref":            metadata.StringField("RequestedByRef", "requested_by_ref", ""),
	"compensation_status":         metadata.EnumField("CompensationStatus", "compensation_status", []string{"pending", "inventory_released", "payment_voided", "refund_required", "completed", "reconciliation_required"}),
	"cancelled_at":                metadata.NullableTimeField("CancelledAt", "cancelled_at"),
	"idempotency_key":             metadata.TextField("IdempotencyKey", "idempotency_key"),
	"request_digest":              metadata.NullableStringField("RequestDigest", "request_digest"),
	"source_evidence":             metadata.JSONField("SourceEvidence", "source_evidence"),
	"lines_json":                  metadata.JSONField("LinesJson", "lines_json"),
	"stage":                       metadata.NullableStringField("Stage", "stage"),
	"outcome":                     metadata.NullableStringField("Outcome", "outcome"),
	"decision_digest":             metadata.NullableStringField("DecisionDigest", "decision_digest"),
	"requested_event_id":          metadata.UUIDField("RequestedEventID", "requested_event_id", true),
	"decision_event_id":           metadata.UUIDField("DecisionEventID", "decision_event_id", true),
	"result_json":                 metadata.JSONField("ResultJson", "result_json"),
	"inventory_required":          metadata.BoolField("InventoryRequired", "inventory_required", "false"),
	"tax_required":                metadata.BoolField("TaxRequired", "tax_required", "false"),
	"inventory_terminal_event_id": metadata.UUIDField("InventoryTerminalEventID", "inventory_terminal_event_id", true),
	"tax_terminal_event_id":       metadata.UUIDField("TaxTerminalEventID", "tax_terminal_event_id", true),
	"inventory_evidence":          metadata.JSONField("InventoryEvidence", "inventory_evidence"),
	"tax_evidence":                metadata.JSONField("TaxEvidence", "tax_evidence"),
	"applied_event_id":            metadata.UUIDField("AppliedEventID", "applied_event_id", true),
	"payment_required":            metadata.BoolField("PaymentRequired", "payment_required", "false"),
	"payment_action":              metadata.NullableStringField("PaymentAction", "payment_action"),
	"payment_request_event_id":    metadata.UUIDField("PaymentRequestEventID", "payment_request_event_id", true),
	"payment_terminal_event_id":   metadata.UUIDField("PaymentTerminalEventID", "payment_terminal_event_id", true),
	"payment_evidence":            metadata.JSONField("PaymentEvidence", "payment_evidence"),
})
