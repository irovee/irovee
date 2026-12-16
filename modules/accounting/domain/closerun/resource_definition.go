package closerun

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "close_runs"

var ResourceDefinition = metadata.BaseResource("CloseRun", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"accounting_book_id":   metadata.UUIDField("AccountingBookID", "accounting_book_id", false),
	"fiscal_period_id":     metadata.UUIDField("FiscalPeriodID", "fiscal_period_id", false),
	"workflow_request_ref": metadata.StringField("WorkflowRequestRef", "workflow_request_ref", ""),
	"status":               metadata.EnumField("Status", "status", []string{"open", "blocked", "approved", "completed", "reopened", "failed"}),
	"control_digest":       metadata.NullableStringField("ControlDigest", "control_digest"),
	"started_by":           metadata.StringField("StartedBy", "started_by", ""),
	"started_at":           metadata.TimeField("StartedAt", "started_at"),
	"completed_at":         metadata.NullableTimeField("CompletedAt", "completed_at"),
})
