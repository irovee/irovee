package trademodelfeaturecontract

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_model_feature_contracts"

var ResourceDefinition = metadata.BaseResource("TradeModelFeatureContract", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"availability_policy": metadata.TextField("AvailabilityPolicy", "availability_policy"),
	"feature_version_id":  metadata.UUIDField("FeatureVersionID", "feature_version_id", true),
	"indicator_ref":       metadata.TextField("IndicatorRef", "indicator_ref"),
	"input_key":           metadata.TextField("InputKey", "input_key"),
	"lookback":            metadata.IntField("Lookback", "lookback", ""),
	"model_binding_id":    metadata.UUIDField("ModelBindingID", "model_binding_id", false),
	"null_policy":         metadata.TextField("NullPolicy", "null_policy"),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":          metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
