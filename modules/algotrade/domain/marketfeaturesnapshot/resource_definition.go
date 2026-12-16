package marketfeaturesnapshot

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "market_feature_snapshots"

var ResourceDefinition = metadata.BaseResource("MarketFeatureSnapshot", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                   metadata.LegacyTenantField(false),
	"composite_version_id":        metadata.UUIDField("CompositeVersionID", "composite_version_id", false),
	"dataset_snapshot_id":         metadata.UUIDField("DatasetSnapshotID", "dataset_snapshot_id", false),
	"decision_at":                 metadata.TimeField("DecisionAt", "decision_at"),
	"feature_hash":                metadata.TextField("FeatureHash", "feature_hash"),
	"feature_values_document_ref": metadata.TextField("FeatureValuesDocumentRef", "feature_values_document_ref"),
	"instrument_id":               metadata.UUIDField("InstrumentID", "instrument_id", false),
	"publication_fence":           metadata.IntField("PublicationFence", "publication_fence", ""),
	"publication_generation":      metadata.IntField("PublicationGeneration", "publication_generation", ""),
	"publication_scope_hash":      metadata.TextField("PublicationScopeHash", "publication_scope_hash"),
	"snapshot_key":                metadata.TextField("SnapshotKey", "snapshot_key"),
	"source_watermarks":           metadata.JSONField("SourceWatermarks", "source_watermarks"),
	"strategy_run_id":             metadata.UUIDField("StrategyRunID", "strategy_run_id", true),
	"created_by":                  metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                  metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                  metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"assurance_level":             metadata.EnumField("AssuranceLevel", "assurance_level", []string{"research", "certified"}),
})
