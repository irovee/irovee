package mobilebuildhistory

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "mobile_build_history"

var ResourceDefinition = metadata.BaseResource("MobileBuildHistory", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"mobile_build_id": metadata.StringField("MobileBuildID", "mobile_build_id", ""),
	"from_status":     metadata.NullableStringField("FromStatus", "from_status"),
	"to_status":       metadata.StringField("ToStatus", "to_status", ""),
	"actor_id":        metadata.UUIDField("ActorID", "actor_id", true),
	"reason_code":     metadata.StringField("ReasonCode", "reason_code", ""),
	"correlation_id":  metadata.UUIDField("CorrelationID", "correlation_id", false),
	"base_job_run_id": metadata.UUIDField("BaseJobRunID", "base_job_run_id", true),
	"occurred_at":     metadata.TimeField("OccurredAt", "occurred_at"),
	"details_json":    metadata.JSONField("DetailsJson", "details_json"),
})
