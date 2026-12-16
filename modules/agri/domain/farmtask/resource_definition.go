package farmtask

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "farm_tasks"

var ResourceDefinition = metadata.BaseResource("FarmTask", TableName, map[string]metadata.FieldDefinition{
	"created_by":       metadata.NullableStringField("CreatedBy", "created_by"),
	"updated_by":       metadata.NullableStringField("UpdatedBy", "updated_by"),
	"tenant_id":        metadata.LegacyTenantField(false),
	"farm_id":          metadata.NullableStringField("FarmID", "farm_id"),
	"field_id":         metadata.NullableStringField("FieldID", "field_id"),
	"livestock_id":     metadata.NullableStringField("LivestockID", "livestock_id"),
	"crop_plan_id":     metadata.NullableStringField("CropPlanID", "crop_plan_id"),
	"advisory_id":      metadata.NullableStringField("AdvisoryID", "advisory_id"),
	"title":            metadata.StringField("Title", "title", ""),
	"task_type":        metadata.StringField("TaskType", "task_type", ""),
	"assignee_user_id": metadata.NullableStringField("AssigneeUserID", "assignee_user_id"),
	"due_at":           metadata.TimeField("DueAt", "due_at"),
	"completed_at":     metadata.NullableTimeField("CompletedAt", "completed_at"),
	"completed_by":     metadata.NullableStringField("CompletedBy", "completed_by"),
	"blocked_reason":   metadata.NullableStringField("BlockedReason", "blocked_reason"),
	"notes":            metadata.TextField("Notes", "notes"),
	"status":           metadata.EnumField("Status", "status", []string{"open", "assigned", "in_progress", "completed", "blocked", "cancelled", "overdue"}),
})
