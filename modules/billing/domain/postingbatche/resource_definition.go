package postingbatche

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "posting_batches"

var ResourceDefinition = metadata.BaseResource("PostingBatche", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"created_by":      metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":      metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":      metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"source_fact_id":  metadata.UUIDField("SourceFactID", "source_fact_id", true),
	"source_event_id": metadata.UUIDField("SourceEventID", "source_event_id", true),
	"fact_digest":     metadata.NullableStringField("FactDigest", "fact_digest"),
	"result_digest":   metadata.NullableStringField("ResultDigest", "result_digest"),
	"status":          metadata.NullableStringField("Status", "status"),
	"reason_code":     metadata.NullableStringField("ReasonCode", "reason_code"),
	"decided_at":      metadata.NullableTimeField("DecidedAt", "decided_at"),
})
