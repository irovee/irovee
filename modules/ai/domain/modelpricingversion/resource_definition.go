package modelpricingversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "model_pricing_versions"

var ResourceDefinition = metadata.BaseResource("ModelPricingVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"cached_input_token_price": metadata.NumericField("CachedInputTokenPrice", "cached_input_token_price", false),
	"currency":                 metadata.StringField("Currency", "currency", ""),
	"effective_from":           metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":             metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"embedding_token_price":    metadata.NumericField("EmbeddingTokenPrice", "embedding_token_price", false),
	"input_token_price":        metadata.NumericField("InputTokenPrice", "input_token_price", false),
	"model_id":                 metadata.UUIDField("ModelID", "model_id", false),
	"output_token_price":       metadata.NumericField("OutputTokenPrice", "output_token_price", false),
	"price_unit_tokens":        metadata.BigIntField("PriceUnitTokens", "price_unit_tokens", false),
	"reasoning_token_price":    metadata.NumericField("ReasoningTokenPrice", "reasoning_token_price", false),
	"source_reference":         metadata.NullableStringField("SourceReference", "source_reference"),
	"created_by":               metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":               metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":               metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
