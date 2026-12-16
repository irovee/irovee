package refreshjob

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "refresh_jobs"

var ResourceDefinition = metadata.BaseResource("RefreshJob", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":     metadata.LegacyTenantField(false),
	"attempts":      metadata.IntField("Attempts", "attempts", "0"),
	"completed_at":  metadata.NullableTimeField("CompletedAt", "completed_at"),
	"dataset_id":    metadata.StringField("DatasetID", "dataset_id", ""),
	"error_message": metadata.TextField("ErrorMessage", "error_message"),
	"query_json":    metadata.JSONField("QueryJson", "query_json"),
	"requested_by":  metadata.StringField("RequestedBy", "requested_by", ""),
	"started_at":    metadata.NullableTimeField("StartedAt", "started_at"),
	"status":        metadata.EnumField("Status", "status", []string{"queued", "running", "completed", "failed", "cancelled"}),
	"deleted_at":    metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":    metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":    metadata.StringField("UpdatedBy", "updated_by", ""),
})
