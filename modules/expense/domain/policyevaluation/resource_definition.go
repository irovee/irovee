package policyevaluation

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "policy_evaluations"

var ResourceDefinition = metadata.BaseResource("PolicyEvaluation", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":         metadata.LegacyTenantField(false),
	"report_id":         metadata.UUIDField("ReportID", "report_id", false),
	"policy_version_id": metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"input_digest":      metadata.StringField("InputDigest", "input_digest", ""),
	"decision":          metadata.EnumField("Decision", "decision", []string{"pass", "review", "fail"}),
	"evaluated_at":      metadata.TimeField("EvaluatedAt", "evaluated_at"),
	"result_digest":     metadata.StringField("ResultDigest", "result_digest", ""),
	"created_by_ref":    metadata.StringField("CreatedByRef", "created_by_ref", ""),
})
