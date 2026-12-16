package qualityrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "quality_runs"

var ResourceDefinition = metadata.BaseResource("QualityRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"scope_type":              metadata.StringField("ScopeType", "scope_type", ""),
	"scope_id":                metadata.StringField("ScopeID", "scope_id", ""),
	"profile_version_id":      metadata.StringField("ProfileVersionID", "profile_version_id", ""),
	"source_snapshot_id":      metadata.NullableStringField("SourceSnapshotID", "source_snapshot_id"),
	"translation_snapshot_id": metadata.NullableStringField("TranslationSnapshotID", "translation_snapshot_id"),
	"started_at":              metadata.TimeField("StartedAt", "started_at"),
	"completed_at":            metadata.NullableTimeField("CompletedAt", "completed_at"),
	"missing_count":           metadata.IntField("MissingCount", "missing_count", "0"),
	"stale_count":             metadata.IntField("StaleCount", "stale_count", "0"),
	"invalid_count":           metadata.IntField("InvalidCount", "invalid_count", "0"),
	"blocking_count":          metadata.IntField("BlockingCount", "blocking_count", "0"),
	"status":                  metadata.StringField("Status", "status", ""),
})
