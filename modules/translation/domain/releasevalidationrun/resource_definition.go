package releasevalidationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "release_validation_runs"

var ResourceDefinition = metadata.BaseResource("ReleaseValidationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":          metadata.LegacyTenantField(false),
	"release_id":         metadata.StringField("ReleaseID", "release_id", ""),
	"quality_profile_id": metadata.NullableStringField("QualityProfileID", "quality_profile_id"),
	"started_at":         metadata.TimeField("StartedAt", "started_at"),
	"completed_at":       metadata.NullableTimeField("CompletedAt", "completed_at"),
	"missing_count":      metadata.IntField("MissingCount", "missing_count", "0"),
	"stale_count":        metadata.IntField("StaleCount", "stale_count", "0"),
	"invalid_count":      metadata.IntField("InvalidCount", "invalid_count", "0"),
	"blocking_count":     metadata.IntField("BlockingCount", "blocking_count", "0"),
	"status":             metadata.StringField("Status", "status", ""),
})
