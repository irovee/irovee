package tradefeatureversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_feature_versions"

var ResourceDefinition = metadata.BaseResource("TradeFeatureVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"availability_policy":  metadata.TextField("AvailabilityPolicy", "availability_policy"),
	"checksum":             metadata.TextField("Checksum", "checksum"),
	"dependencies":         metadata.JSONField("Dependencies", "dependencies"),
	"expression_spec":      metadata.JSONField("ExpressionSpec", "expression_spec"),
	"feature_key":          metadata.TextField("FeatureKey", "feature_key"),
	"lookback_sessions":    metadata.IntField("LookbackSessions", "lookback_sessions", ""),
	"missing_value_policy": metadata.TextField("MissingValuePolicy", "missing_value_policy"),
	"output_schema_ref":    metadata.TextField("OutputSchemaRef", "output_schema_ref"),
	"version":              metadata.IntField("Version", "version", ""),
	"created_by":           metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":           metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":           metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
