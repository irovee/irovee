package dunningrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "dunning_runs"

var ResourceDefinition = metadata.BaseResource("DunningRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"created_by":        metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":        metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":        metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"policy_version_id": metadata.UUIDField("PolicyVersionID", "policy_version_id", true),
	"as_of_date":        metadata.NullableTimeField("AsOfDate", "as_of_date"),
	"status":            metadata.NullableStringField("Status", "status"),
	"source_digest":     metadata.NullableStringField("SourceDigest", "source_digest"),
	"started_at":        metadata.NullableTimeField("StartedAt", "started_at"),
	"completed_at":      metadata.NullableTimeField("CompletedAt", "completed_at"),
})
