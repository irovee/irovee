package report

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "reports"

var ResourceDefinition = metadata.BaseResource("Report", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":            metadata.LegacyTenantField(false),
	"report_number":        metadata.StringField("ReportNumber", "report_number", ""),
	"claimant_snapshot_id": metadata.UUIDField("ClaimantSnapshotID", "claimant_snapshot_id", false),
	"policy_version_id":    metadata.UUIDField("PolicyVersionID", "policy_version_id", false),
	"purpose":              metadata.TextField("Purpose", "purpose"),
	"currency_code":        metadata.StringField("CurrencyCode", "currency_code", ""),
	"period_start":         metadata.TimeField("PeriodStart", "period_start"),
	"period_end":           metadata.TimeField("PeriodEnd", "period_end"),
	"claimed_amount":       metadata.NumericField("ClaimedAmount", "claimed_amount", false),
	"approved_amount":      metadata.NumericField("ApprovedAmount", "approved_amount", true),
	"submission_digest":    metadata.NullableStringField("SubmissionDigest", "submission_digest"),
	"workflow_ref":         metadata.NullableStringField("WorkflowRef", "workflow_ref"),
	"submitted_at":         metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"status":               metadata.EnumField("Status", "status", []string{"draft", "submitted", "in_review", "approved", "rejected", "withdrawn", "reimbursing", "settled", "cancelled"}),
	"row_version":          metadata.BigIntField("RowVersion", "row_version", false),
	"created_by_ref":       metadata.StringField("CreatedByRef", "created_by_ref", ""),
	"updated_by_ref":       metadata.StringField("UpdatedByRef", "updated_by_ref", ""),
})
