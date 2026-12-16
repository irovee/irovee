package valuationmovement

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "valuation_movements"

var ResourceDefinition = metadata.BaseResource("ValuationMovement", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"movement_id":              metadata.UUIDField("MovementID", "movement_id", false),
	"item_binding_id":          metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"cost_group_id":            metadata.UUIDField("CostGroupID", "cost_group_id", true),
	"policy_id":                metadata.UUIDField("PolicyID", "policy_id", false),
	"policy_version":           metadata.BigIntField("PolicyVersion", "policy_version", false),
	"method":                   metadata.EnumField("Method", "method", []string{"standard_cost", "weighted_average"}),
	"quantity":                 metadata.NumericField("Quantity", "quantity", false),
	"amount_minor":             metadata.BigIntField("AmountMinor", "amount_minor", false),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":        metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"source_cost_id":           metadata.UUIDField("SourceCostID", "source_cost_id", true),
	"related_valuation_id":     metadata.UUIDField("RelatedValuationID", "related_valuation_id", true),
	"reversal_of_valuation_id": metadata.UUIDField("ReversalOfValuationID", "reversal_of_valuation_id", true),
	"evidence_digest":          metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"effective_at":             metadata.TimeField("EffectiveAt", "effective_at"),
	"recorded_at":              metadata.TimeField("RecordedAt", "recorded_at"),
	"version":                  metadata.BigIntField("Version", "version", false),
	"reversal_reason":          metadata.NullableStringField("ReversalReason", "reversal_reason"),
	"idempotency_key":          metadata.NullableStringField("IdempotencyKey", "idempotency_key"),
	"command_payload_hash":     metadata.NullableStringField("CommandPayloadHash", "command_payload_hash"),
})
