package tradefeaturecalculationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "trade_feature_calculation_runs"

var ResourceDefinition = metadata.BaseResource("TradeFeatureCalculationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":              metadata.LegacyTenantField(false),
	"calculation_key":        metadata.TextField("CalculationKey", "calculation_key"),
	"dataset_snapshot_id":    metadata.UUIDField("DatasetSnapshotID", "dataset_snapshot_id", false),
	"engine_version":         metadata.TextField("EngineVersion", "engine_version"),
	"feature_version_id":     metadata.UUIDField("FeatureVersionID", "feature_version_id", false),
	"input_manifest_hash":    metadata.TextField("InputManifestHash", "input_manifest_hash"),
	"input_manifest_ref":     metadata.TextField("InputManifestRef", "input_manifest_ref"),
	"parameters_hash":        metadata.TextField("ParametersHash", "parameters_hash"),
	"result_hash":            metadata.TextField("ResultHash", "result_hash"),
	"status":                 metadata.EnumField("Status", "status", []string{"running", "succeeded", "failed", "blocked"}),
	"universe_version_id":    metadata.UUIDField("UniverseVersionID", "universe_version_id", false),
	"created_by":             metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":             metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":             metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"blocking_reasons":       metadata.JSONField("BlockingReasons", "blocking_reasons"),
	"complete_count":         metadata.IntField("CompleteCount", "complete_count", ""),
	"completed_at":           metadata.NullableTimeField("CompletedAt", "completed_at"),
	"coverage":               metadata.NumericField("Coverage", "coverage", false),
	"decision_at":            metadata.TimeField("DecisionAt", "decision_at"),
	"eligible_denominator":   metadata.IntField("EligibleDenominator", "eligible_denominator", ""),
	"publication_fence":      metadata.IntField("PublicationFence", "publication_fence", ""),
	"publication_generation": metadata.IntField("PublicationGeneration", "publication_generation", ""),
	"assurance_level":        metadata.EnumField("AssuranceLevel", "assurance_level", []string{"research", "certified"}),
	"expected_resolved_hash": metadata.TextField("ExpectedResolvedHash", "expected_resolved_hash"),
	"strategy_version_id":    metadata.UUIDField("StrategyVersionID", "strategy_version_id", false),
	"input_available_at":     metadata.TimeField("InputAvailableAt", "input_available_at"),
	"input_deadline_at":      metadata.TimeField("InputDeadlineAt", "input_deadline_at"),
})
