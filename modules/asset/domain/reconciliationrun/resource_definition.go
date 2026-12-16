package reconciliationrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reconciliation_runs"

var ResourceDefinition = metadata.BaseResource("ReconciliationRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":           metadata.LegacyTenantField(false),
	"version_no":          metadata.BigIntField("VersionNo", "version_no", false),
	"created_by":          metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":          metadata.UUIDField("UpdatedBy", "updated_by", false),
	"reconciliation_type": metadata.StringField("ReconciliationType", "reconciliation_type", ""),
	"source_watermark":    metadata.StringField("SourceWatermark", "source_watermark", ""),
	"started_at":          metadata.TimeField("StartedAt", "started_at"),
	"completed_at":        metadata.NullableTimeField("CompletedAt", "completed_at"),
	"status":              metadata.EnumField("Status", "status", []string{"running", "matched", "exceptions", "failed"}),
	"result_digest":       metadata.NullableStringField("ResultDigest", "result_digest"),
})
