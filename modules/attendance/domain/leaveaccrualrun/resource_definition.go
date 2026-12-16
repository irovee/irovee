package leaveaccrualrun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "leave_accrual_runs"

var ResourceDefinition = metadata.BaseResource("LeaveAccrualRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":      metadata.LegacyTenantField(false),
	"completed_at":   metadata.NullableTimeField("CompletedAt", "completed_at"),
	"credited":       metadata.IntField("Credited", "credited", "0"),
	"effective_date": metadata.TimeField("EffectiveDate", "effective_date"),
	"error_summary":  metadata.TextField("ErrorSummary", "error_summary"),
	"failed":         metadata.IntField("Failed", "failed", "0"),
	"processed":      metadata.IntField("Processed", "processed", "0"),
	"skipped":        metadata.IntField("Skipped", "skipped", "0"),
	"started_at":     metadata.TimeField("StartedAt", "started_at"),
	"status":         metadata.EnumField("Status", "status", []string{"running", "completed", "completed_with_errors", "failed"}),
	"created_by":     metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":     metadata.StringField("UpdatedBy", "updated_by", ""),
	"deleted_at":     metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
