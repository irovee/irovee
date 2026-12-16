package egovgrievancecase

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "egov_grievance_cases"

var ResourceDefinition = metadata.BaseResource("EgovGrievanceCase", TableName, map[string]metadata.FieldDefinition{
	"case_number":           metadata.TextField("CaseNumber", "case_number"),
	"complainant_actor_ref": metadata.TextField("ComplainantActorRef", "complainant_actor_ref"),
	"privacy_mode":          metadata.EnumField("PrivacyMode", "privacy_mode", []string{"PUBLIC_AFTER_APPROVAL", "CONFIDENTIAL", "RESTRICTED_REVIEWERS", "ANONYMOUS"}),
	"category_code":         metadata.TextField("CategoryCode", "category_code"),
	"jurisdiction_ref":      metadata.TextField("JurisdictionRef", "jurisdiction_ref"),
	"jurisdiction_snapshot": metadata.JSONField("JurisdictionSnapshot", "jurisdiction_snapshot"),
	"summary":               metadata.TextField("Summary", "summary"),
	"urgency":               metadata.EnumField("Urgency", "urgency", []string{"ROUTINE", "PRIORITY", "URGENT", "IMMEDIATE_SAFETY"}),
	"status":                metadata.EnumField("Status", "status", []string{"SUBMITTED", "SAFETY_REVIEW", "TRIAGE", "VERIFYING", "AWAITING_AGENCY", "DISCLOSURE_REVIEW", "PUBLISHED", "REMEDIATION_REVIEW", "RESOLVED", "CLOSED", "REOPENED", "WITHDRAWN"}),
	"submitted_at":          metadata.TimeField("SubmittedAt", "submitted_at"),
	"closed_at":             metadata.NullableTimeField("ClosedAt", "closed_at"),
	"reopened_from_case_id": metadata.UUIDField("ReopenedFromCaseID", "reopened_from_case_id", true),
	"row_version":           metadata.BigIntField("RowVersion", "row_version", false),
	"created_by":            metadata.TextField("CreatedBy", "created_by"),
	"updated_by":            metadata.TextField("UpdatedBy", "updated_by"),
	"tenant_id":             metadata.LegacyTenantField(false),
})
