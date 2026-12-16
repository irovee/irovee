package brokercanaryrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "broker_canary_runs"

var ResourceDefinition = metadata.BaseResource("BrokerCanaryRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"broker_account_id":       metadata.UUIDField("BrokerAccountID", "broker_account_id", false),
	"broker":                  metadata.StringField("Broker", "broker", ""),
	"state":                   metadata.EnumField("State", "state", []string{"prepared", "executing", "submission_unknown", "placed", "cleanup_pending", "cleanup_required", "failed", "succeeded"}),
	"scenario":                metadata.EnumField("Scenario", "scenario", []string{"cancel_only", "round_trip", "deep_cancel_only"}),
	"instrument_id":           metadata.UUIDField("InstrumentID", "instrument_id", false),
	"broker_instrument_id":    metadata.StringField("BrokerInstrumentID", "broker_instrument_id", ""),
	"quantity":                metadata.NumericField("Quantity", "quantity", false),
	"price":                   metadata.NumericField("Price", "price", false),
	"max_notional":            metadata.NumericField("MaxNotional", "max_notional", false),
	"baseline_quantity":       metadata.NumericField("BaselineQuantity", "baseline_quantity", false),
	"broker_order_id":         metadata.StringField("BrokerOrderID", "broker_order_id", ""),
	"cleanup_order_id":        metadata.StringField("CleanupOrderID", "cleanup_order_id", ""),
	"filled_quantity":         metadata.NumericField("FilledQuantity", "filled_quantity", false),
	"residual_quantity":       metadata.NumericField("ResidualQuantity", "residual_quantity", false),
	"failure":                 metadata.TextField("Failure", "failure"),
	"confirmation_hash":       metadata.StringField("ConfirmationHash", "confirmation_hash", ""),
	"confirmation_expires_at": metadata.TimeField("ConfirmationExpiresAt", "confirmation_expires_at"),
	"idempotency_key":         metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"recovery_attempts":       metadata.IntField("RecoveryAttempts", "recovery_attempts", "0"),
	"last_reconciled_at":      metadata.NullableTimeField("LastReconciledAt", "last_reconciled_at"),
	"recovery_lease_until":    metadata.NullableTimeField("RecoveryLeaseUntil", "recovery_lease_until"),
	"placement_evidence":      metadata.JSONField("PlacementEvidence", "placement_evidence"),
	"cleanup_evidence":        metadata.JSONField("CleanupEvidence", "cleanup_evidence"),
})
