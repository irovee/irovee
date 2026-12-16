package exceptionrequest

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "exception_requests"

var ResourceDefinition = metadata.BaseResource("ExceptionRequest", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":       metadata.LegacyTenantField(false),
	"report_id":       metadata.UUIDField("ReportID", "report_id", false),
	"finding_id":      metadata.UUIDField("FindingID", "finding_id", false),
	"reason":          metadata.TextField("Reason", "reason"),
	"workflow_ref":    metadata.StringField("WorkflowRef", "workflow_ref", ""),
	"decision":        metadata.NullableStringField("Decision", "decision"),
	"decided_by_ref":  metadata.NullableStringField("DecidedByRef", "decided_by_ref"),
	"decided_at":      metadata.NullableTimeField("DecidedAt", "decided_at"),
	"decision_reason": metadata.TextField("DecisionReason", "decision_reason"),
	"status":          metadata.EnumField("Status", "status", []string{"requested", "approved", "rejected", "cancelled"}),
	"row_version":     metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":  metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":  metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
