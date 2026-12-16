package pipelinestage

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "pipeline_stages"

var ResourceDefinition = metadata.BaseResource("PipelineStage", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":             metadata.LegacyTenantField(false),
	"code":                  metadata.StringField("Code", "code", ""),
	"entry_workflow_key":    metadata.NullableStringField("EntryWorkflowKey", "entry_workflow_key"),
	"exit_workflow_key":     metadata.NullableStringField("ExitWorkflowKey", "exit_workflow_key"),
	"name":                  metadata.StringField("Name", "name", ""),
	"pipeline_id":           metadata.StringField("PipelineID", "pipeline_id", ""),
	"probability":           metadata.NumericField("Probability", "probability", false),
	"requires_close_reason": metadata.BoolField("RequiresCloseReason", "requires_close_reason", "false"),
	"sort_order":            metadata.IntField("SortOrder", "sort_order", "0"),
	"stage_type":            metadata.EnumField("StageType", "stage_type", []string{"open", "won", "lost"}),
	"stale_after_days":      metadata.IntField("StaleAfterDays", "stale_after_days", "30"),
	"status":                metadata.EnumField("Status", "status", []string{"active", "inactive", "archived"}),
	"deleted_at":            metadata.NullableTimeField("DeletedAt", "deleted_at"),
	"created_by":            metadata.StringField("CreatedBy", "created_by", ""),
	"updated_by":            metadata.StringField("UpdatedBy", "updated_by", ""),
	"organization_id":       metadata.UUIDField("OrganizationID", "organization_id", false),
})
