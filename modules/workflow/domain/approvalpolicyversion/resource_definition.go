package approvalpolicyversion

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "approval_policy_versions"

var ResourceDefinition = metadata.BaseResource("ApprovalPolicyVersion", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":               metadata.LegacyTenantField(false),
	"workflow_version_id":     metadata.StringField("WorkflowVersionID", "workflow_version_id", ""),
	"node_id":                 metadata.StringField("NodeID", "node_id", ""),
	"round_mode":              metadata.EnumField("RoundMode", "round_mode", []string{"sequential", "parallel", "mixed"}),
	"aggregation_mode":        metadata.EnumField("AggregationMode", "aggregation_mode", []string{"any", "all", "quorum", "percentage", "weighted"}),
	"quorum":                  metadata.NullableIntField("Quorum", "quorum"),
	"percentage":              metadata.NumericField("Percentage", "percentage", true),
	"required_weight":         metadata.NumericField("RequiredWeight", "required_weight", true),
	"reject_mode":             metadata.EnumField("RejectMode", "reject_mode", []string{"immediate", "threshold", "after_all"}),
	"reject_threshold":        metadata.NullableIntField("RejectThreshold", "reject_threshold"),
	"allow_self_approval":     metadata.BoolField("AllowSelfApproval", "allow_self_approval", "false"),
	"require_comment":         metadata.BoolField("RequireComment", "require_comment", "false"),
	"require_evidence":        metadata.BoolField("RequireEvidence", "require_evidence", "false"),
	"exclude_prior_approvers": metadata.BoolField("ExcludePriorApprovers", "exclude_prior_approvers", "false"),
	"subject_change_policy":   metadata.EnumField("SubjectChangePolicy", "subject_change_policy", []string{"restart", "reapprove", "block"}),
	"policy_json":             metadata.JSONField("PolicyJson", "policy_json"),
	"checksum":                metadata.StringField("Checksum", "checksum", ""),
	"published_at":            metadata.TimeField("PublishedAt", "published_at"),
})
