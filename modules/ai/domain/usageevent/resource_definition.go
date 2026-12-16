package usageevent

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "usage_events"

var ResourceDefinition = metadata.BaseResource("UsageEvent", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"request_id":             metadata.StringField("RequestID", "request_id", ""),
	"caller_module":          metadata.StringField("CallerModule", "caller_module", ""),
	"provider_id":            metadata.UUIDField("ProviderID", "provider_id", true),
	"model_id":               metadata.UUIDField("ModelID", "model_id", true),
	"pricing_version_id":     metadata.UUIDField("PricingVersionID", "pricing_version_id", true),
	"provider":               metadata.StringField("Provider", "provider", ""),
	"model":                  metadata.StringField("Model", "model", ""),
	"prompt_key":             metadata.StringField("PromptKey", "prompt_key", ""),
	"prompt_version_id":      metadata.UUIDField("PromptVersionID", "prompt_version_id", true),
	"input_tokens":           metadata.BigIntField("InputTokens", "input_tokens", false),
	"cached_input_tokens":    metadata.BigIntField("CachedInputTokens", "cached_input_tokens", false),
	"output_tokens":          metadata.BigIntField("OutputTokens", "output_tokens", false),
	"reasoning_tokens":       metadata.BigIntField("ReasoningTokens", "reasoning_tokens", false),
	"embedding_tokens":       metadata.BigIntField("EmbeddingTokens", "embedding_tokens", false),
	"audio_input_units":      metadata.NumericField("AudioInputUnits", "audio_input_units", false),
	"audio_output_units":     metadata.NumericField("AudioOutputUnits", "audio_output_units", false),
	"image_units":            metadata.NumericField("ImageUnits", "image_units", false),
	"latency_ms":             metadata.BigIntField("LatencyMs", "latency_ms", false),
	"provider_reported_cost": metadata.NumericField("ProviderReportedCost", "provider_reported_cost", false),
	"calculated_cost":        metadata.NumericField("CalculatedCost", "calculated_cost", false),
	"estimated_cost":         metadata.NumericField("EstimatedCost", "estimated_cost", false),
	"currency":               metadata.StringField("Currency", "currency", ""),
	"provider_request_id":    metadata.NullableStringField("ProviderRequestID", "provider_request_id"),
	"rate_limit_remaining":   metadata.BigIntField("RateLimitRemaining", "rate_limit_remaining", true),
	"unit_price_snapshot":    metadata.JSONField("UnitPriceSnapshot", "unit_price_snapshot"),
	"status":                 metadata.EnumField("Status", "status", []string{"pending", "running", "succeeded", "failed", "cancelled"}),
})
