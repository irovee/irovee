package policyfinding

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_findings"

var ResourceDefinition = metadata.BaseResource("PolicyFinding", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                metadata.LegacyTenantField(false),
	"policy_evaluation_id":     metadata.UUIDField("PolicyEvaluationID", "policy_evaluation_id", false),
	"report_line_id":           metadata.UUIDField("ReportLineID", "report_line_id", true),
	"finding_code":             metadata.StringField("FindingCode", "finding_code", ""),
	"severity":                 metadata.StringField("Severity", "severity", ""),
	"blocking":                 metadata.BoolField("Blocking", "blocking", ""),
	"observed_value_json":      metadata.JSONField("ObservedValueJson", "observed_value_json"),
	"limit_value_json":         metadata.JSONField("LimitValueJson", "limit_value_json"),
	"resolved_by_exception_id": metadata.UUIDField("ResolvedByExceptionID", "resolved_by_exception_id", true),
	"status":                   metadata.EnumField("Status", "status", []string{"open", "waived", "resolved"}),
	"row_version":              metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":           metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":           metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
