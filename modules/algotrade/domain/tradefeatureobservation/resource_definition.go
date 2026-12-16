package tradefeatureobservation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_feature_observations"

var ResourceDefinition = metadata.BaseResource("TradeFeatureObservation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"available_at":       metadata.TimeField("AvailableAt", "available_at"),
	"calculation_run_id": metadata.UUIDField("CalculationRunID", "calculation_run_id", false),
	"instrument_id":      metadata.UUIDField("InstrumentID", "instrument_id", false),
	"observation_at":     metadata.TimeField("ObservationAt", "observation_at"),
	"quality_status":     metadata.EnumField("QualityStatus", "quality_status", []string{"valid", "missing", "blocked", "invalid"}),
	"source_revision":    metadata.TextField("SourceRevision", "source_revision"),
	"value":              metadata.NumericField("Value", "value", true),
	"created_by":         metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":         metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":         metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"delivery_pct":       metadata.NumericField("DeliveryPct", "delivery_pct", true),
	"mwpl_pct":           metadata.NumericField("MwplPct", "mwpl_pct", true),
	"pcr_x100":           metadata.NumericField("PcrX100", "pcr_x100", true),
})
