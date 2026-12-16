package valuationpolicy

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "valuation_policies"

var ResourceDefinition = metadata.BaseResource("ValuationPolicy", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"item_binding_id":          metadata.UUIDField("ItemBindingID", "item_binding_id", false),
	"cost_group_id":            metadata.UUIDField("CostGroupID", "cost_group_id", true),
	"method":                   metadata.EnumField("Method", "method", []string{"standard_cost", "weighted_average"}),
	"currency_code":            metadata.StringField("CurrencyCode", "currency_code", ""),
	"currency_exponent":        metadata.IntField("CurrencyExponent", "currency_exponent", ""),
	"standard_unit_cost_minor": metadata.BigIntField("StandardUnitCostMinor", "standard_unit_cost_minor", false),
	"effective_from":           metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"approval_reference":       metadata.StringField("ApprovalReference", "approval_reference", ""),
	"evidence_digest":          metadata.StringField("EvidenceDigest", "evidence_digest", ""),
	"version":                  metadata.BigIntField("Version", "version", false),
	"published_at":             metadata.TimeField("PublishedAt", "published_at"),
	"idempotency_key":          metadata.StringField("IdempotencyKey", "idempotency_key", ""),
	"command_payload_hash":     metadata.StringField("CommandPayloadHash", "command_payload_hash", ""),
})
