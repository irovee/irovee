package closetask

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "close_tasks"

var ResourceDefinition = metadata.BaseResource("CloseTask", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":        metadata.LegacyTenantField(false),
	"code":             metadata.StringField("Code", "code", ""),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"evidence":         metadata.JSONField("Evidence", "evidence"),
	"fiscal_period_id": metadata.TextField("FiscalPeriodID", "fiscal_period_id"),
	"name":             metadata.StringField("Name", "name", ""),
	"sequence":         metadata.IntField("Sequence", "sequence", "1"),
	"status":           metadata.EnumField("Status", "status", []string{"pending", "in_progress", "blocked", "completed", "waived"}),
	"deleted_at":       metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":       metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":       metadata.StringField("UpdatedBy", "updated_by", ""),
})
