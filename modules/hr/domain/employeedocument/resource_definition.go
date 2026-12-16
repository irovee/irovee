package employeedocument

import (
	"github.com/irovee/starter-base/metadata"
)

const TableName = "employee_documents"

var ResourceDefinition = metadata.BaseResource("EmployeeDocument", TableName, map[string]metadata.FieldDefinition{
	"tenant_id":                     metadata.LegacyTenantField(false),
	"approval_decision":             metadata.NullableStringField("ApprovalDecision", "approval_decision"),
	"approval_status":               metadata.EnumField("ApprovalStatus", "approval_status", []string{"NOT_REQUIRED", "SUBMITTED", "PENDING_APPROVAL", "APPROVED", "REJECTED", "WITHDRAWN"}),
	"approval_workflow_instance_id": metadata.UUIDField("ApprovalWorkflowInstanceID", "approval_workflow_instance_id", true),
	"approved_at":                   metadata.NullableTimeField("ApprovedAt", "approved_at"),
	"approved_by":                   metadata.UUIDField("ApprovedBy", "approved_by", true),
	"comments":                      metadata.TextField("Comments", "comments"),
	"current_version_id":            metadata.UUIDField("CurrentVersionID", "current_version_id", true),
	"document_number_encrypted":     metadata.TextField("DocumentNumberEncrypted", "document_number_encrypted"),
	"document_number_hash":          metadata.NullableStringField("DocumentNumberHash", "document_number_hash"),
	"document_status":               metadata.EnumField("DocumentStatus", "document_status", []string{"ACTIVE", "EXPIRED", "REVOKED", "ARCHIVED", "DRAFT", "PENDING_VERIFICATION", "VERIFICATION_FAILED"}),
	"document_type_id":              metadata.UUIDField("DocumentTypeID", "document_type_id", false),
	"document_type_policy_id":       metadata.UUIDField("DocumentTypePolicyID", "document_type_policy_id", false),
	"effective_from":                metadata.TimeField("EffectiveFrom", "effective_from"),
	"effective_to":                  metadata.NullableTimeField("EffectiveTo", "effective_to"),
	"employee_id":                   metadata.UUIDField("EmployeeID", "employee_id", true),
	"employment_id":                 metadata.UUIDField("EmploymentID", "employment_id", true),
	"expiry_date":                   metadata.NullableTimeField("ExpiryDate", "expiry_date"),
	"issued_date":                   metadata.NullableTimeField("IssuedDate", "issued_date"),
	"issuing_country_code":          metadata.NullableStringField("IssuingCountryCode", "issuing_country_code"),
	"masked_document_number":        metadata.NullableStringField("MaskedDocumentNumber", "masked_document_number"),
	"policy_snapshot_json":          metadata.JSONField("PolicySnapshotJson", "policy_snapshot_json"),
	"policy_version":                metadata.IntField("PolicyVersion", "policy_version", ""),
	"start_date":                    metadata.NullableTimeField("StartDate", "start_date"),
	"submitted_at":                  metadata.NullableTimeField("SubmittedAt", "submitted_at"),
	"submitted_by":                  metadata.UUIDField("SubmittedBy", "submitted_by", true),
	"verification_status":           metadata.EnumField("VerificationStatus", "verification_status", []string{"NOT_REQUIRED", "PENDING", "VERIFIED", "FAILED"}),
	"version":                       metadata.BigIntField("Version", "version", false),
	"created_by":                    metadata.UUIDField("CreatedBy", "created_by", false),
	"updated_by":                    metadata.UUIDField("UpdatedBy", "updated_by", false),
	"deleted_at":                    metadata.NullableTimeField("DeletedAt", "deleted_at"),
})
